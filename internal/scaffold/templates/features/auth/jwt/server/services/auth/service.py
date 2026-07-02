[[ if .Auth.RefreshTokens -]]
import contextlib
[[- if .Auth.RedisBlacklist ]]

import redis.asyncio as aioredis
from fastapi import Request, Response
from redis.exceptions import RedisError
[[- else ]]

from fastapi import Request, Response
[[- end ]]

from server.config import settings
[[ end -]]
[[ if and .Auth.DeviceTracking (not .Auth.RefreshTokens) -]]
from fastapi import Request

[[ end -]]
from server.db.auth.dao import UserDAO
[[ if or .Auth.OpenRegistration .EmailFlows -]]
from server.db.auth.schema import (
[[- if .Auth.OpenRegistration ]]
    User,
[[- end ]]
[[- if .EmailFlows ]]
    ValidationTokenType,
[[- end ]]
)
[[ end -]]
from server.exceptions.auth import (
    AccountDisabledException,
[[- if .Auth.EmailVerification ]]
    EmailNotVerifiedException,
[[- end ]]
    InvalidCredentialsException,
[[- if .Auth.RefreshTokens ]]
    InvalidRefreshTokenException,
    TokenExpiredException,
[[- end ]]
[[- if .Auth.OpenRegistration ]]
    UserAlreadyExistsException,
[[- end ]]
)
from server.models.auth import (
    LoginRequest,
[[- if .Auth.PasswordReset ]]
    PasswordResetConfirm,
[[- end ]]
    TokenResponse,
[[- if .Auth.OpenRegistration ]]
    UserCreate,
[[- end ]]
)
[[ if .Auth.SignupGateWebhook -]]
from server.services.auth.signup_gate import SignupGate
[[ end -]]
[[ if .EmailFlows -]]
from server.services.email.service import EmailService
[[ end -]]
[[ if .Auth.DeviceTracking -]]
from server.utils.security.devices import DeviceManager
[[ end -]]
from server.utils.security.password import PasswordManager
from server.utils.security.tokens import TokenManager


class AuthService:
    """Application-level auth flows on top of the DAOs and security managers."""

    def __init__(
        self,
        user_dao: UserDAO,
        pwd_manager: PasswordManager,
        token_manager: TokenManager,
[[- if .Auth.DeviceTracking ]]
        device_manager: DeviceManager,
[[- end ]]
[[- if .EmailFlows ]]
        email_service: EmailService,
[[- end ]]
[[- if .Auth.SignupGateWebhook ]]
        signup_gate: SignupGate,
[[- end ]]
[[- if and .Auth.RefreshTokens .Auth.RedisBlacklist ]]
        cache: aioredis.Redis,
[[- end ]]
    ) -> None:
        self._user_dao = user_dao
        self._pwd_manager = pwd_manager
        self._token_manager = token_manager
[[- if .Auth.DeviceTracking ]]
        self._device_manager = device_manager
[[- end ]]
[[- if .EmailFlows ]]
        self._email_service = email_service
[[- end ]]
[[- if .Auth.SignupGateWebhook ]]
        self._signup_gate = signup_gate
[[- end ]]
[[- if and .Auth.RefreshTokens .Auth.RedisBlacklist ]]
        self._cache = cache
[[- end ]]
[[- if .Auth.OpenRegistration ]]

    async def register(self, data: UserCreate) -> User:
        """Create a new account[[ if .Auth.EmailVerification ]] and send its activation email[[ end ]]."""
[[- if .Auth.SignupGateWebhook ]]
        await self._signup_gate.assert_email_authorized(data.email)
[[- end ]]
        if await self._user_dao.get_by_username(data.username) is not None:
            raise UserAlreadyExistsException()
        if await self._user_dao.get_by_email(data.email) is not None:
            raise UserAlreadyExistsException()
        user = await self._user_dao.insert(
            User(
                username=data.username,
                email=data.email,
                password=self._pwd_manager.hash(data.password),
            )
        )
[[- if .Auth.EmailVerification ]]
        token = await self._token_manager.create_validation_token(
            user.id, ValidationTokenType.VERIFICATION
        )
        await self._email_service.send_verification_email(user.email, token)
[[- end ]]
        return user
[[- end ]]

    async def login(
        self,
        data: LoginRequest,
[[- if .Auth.DeviceTracking ]]
        request: Request,
[[- end ]]
[[- if .Auth.RefreshTokens ]]
        response: Response,
[[- end ]]
    ) -> TokenResponse:
        """Authenticate and issue an access token[[ if .Auth.RefreshTokens ]] plus a refresh-token cookie[[ end ]]."""
        user = await self._user_dao.get_by_username(data.username)
        if user is None or not self._pwd_manager.verify(user.password, data.password):
            raise InvalidCredentialsException()
        if user.disabled:
            raise AccountDisabledException()
[[- if .Auth.EmailVerification ]]
        if user.verified is None:
            raise EmailNotVerifiedException()
[[- end ]]
[[- if and .Auth.DeviceTracking .Auth.RefreshTokens ]]
        device = await self._device_manager.get_or_create_device(request, user.id)
[[- end ]]
[[- if and .Auth.DeviceTracking (not .Auth.RefreshTokens) ]]
        await self._device_manager.get_or_create_device(request, user.id)
[[- end ]]
        access_token = self._token_manager.create_access_token(user.id, user.role)
[[- if .Auth.RefreshTokens ]]
        refresh_token = await self._token_manager.create_refresh_token(user.id[[ if .Auth.DeviceTracking ]], device.id[[ end ]])
        self.set_refresh_cookie(response, refresh_token)
[[- end ]]
        return TokenResponse(access_token=access_token)
[[- if .Auth.RefreshTokens ]]

    def set_refresh_cookie(self, response: Response, refresh_token: str) -> None:
        """Attach the refresh token as a scoped, httponly cookie."""
        response.set_cookie(
            key="refresh_token",
            value=refresh_token,
            max_age=settings.REFRESH_TOKEN_EXPIRE_MINUTES * 60,
            httponly=True,
            secure=True,
            samesite="lax",
            path=f"{settings.API_PREFIX}/auth",
        )

    async def refresh_access_token(self, token: str, response: Response) -> TokenResponse:
        """Rotate the refresh token and mint a new access token."""
        stored = await self._token_manager.verify_refresh_token(token)
        user = await self._user_dao.get_by_id(stored.user_id)
        if user is None:
            raise InvalidRefreshTokenException()
        if user.disabled:
            raise AccountDisabledException()
        access_token = self._token_manager.create_access_token(user.id, user.role)
[[- if .Auth.DeviceTracking ]]
        new_refresh_token = await self._token_manager.create_refresh_token(
            user.id, stored.device_id
        )
[[- else ]]
        new_refresh_token = await self._token_manager.create_refresh_token(user.id)
[[- end ]]
        await self._token_manager.invalidate_refresh_token(stored.jti)
        self.set_refresh_cookie(response, new_refresh_token)
        return TokenResponse(access_token=access_token)

    async def logout(
        self,
        request: Request,
        response: Response,
[[- if .Auth.RedisBlacklist ]]
        access_token: str,
[[- end ]]
    ) -> None:
        """Invalidate the refresh token[[ if .Auth.RedisBlacklist ]], blacklist the access token,[[ end ]] and clear the cookie."""
        refresh_token = request.cookies.get("refresh_token")
        if refresh_token is not None:
            with contextlib.suppress(InvalidRefreshTokenException, TokenExpiredException):
                stored = await self._token_manager.verify_refresh_token(refresh_token)
                await self._token_manager.invalidate_refresh_token(stored.jti)
[[- if .Auth.RedisBlacklist ]]
        await self._blacklist_access_token(access_token)
[[- end ]]
        response.delete_cookie(
            key="refresh_token",
            path=f"{settings.API_PREFIX}/auth",
            httponly=True,
            secure=True,
            samesite="lax",
        )
[[- end ]]
[[- if .Auth.EmailVerification ]]

    async def activate_account(self, token: str) -> None:
        """Mark the account verified and burn the validation token."""
        stored = await self._token_manager.verify_validation_token(
            token, ValidationTokenType.VERIFICATION
        )
        await self._user_dao.mark_verified(stored.user_id)
        await self._token_manager.invalidate_validation_token(stored)
[[- end ]]
[[- if .Auth.PasswordReset ]]

    async def request_password_reset(self, email: str) -> None:
        """Email a reset link. Silently no-ops for unknown addresses (no enumeration)."""
        user = await self._user_dao.get_by_email(email)
        if user is None:
            return
        token = await self._token_manager.create_validation_token(
            user.id, ValidationTokenType.PASSWORD_RESET
        )
        await self._email_service.send_password_reset_email(user.email, token)

    async def reset_password(self, token: str, data: PasswordResetConfirm) -> None:
        """Set a new password and burn the reset token."""
        stored = await self._token_manager.verify_validation_token(
            token, ValidationTokenType.PASSWORD_RESET
        )
        await self._user_dao.update_password(stored.user_id, self._pwd_manager.hash(data.password))
        await self._token_manager.invalidate_validation_token(stored)
[[- end ]]
[[- if and .Auth.RefreshTokens .Auth.RedisBlacklist ]]

    async def _blacklist_access_token(self, token: str) -> None:
        """Best-effort revocation: an unreachable redis never blocks logout."""
        ttl = self._token_manager.access_token_remaining_seconds(token)
        if ttl <= 0:
            return
        with contextlib.suppress(RedisError):
            await self._cache.set(f"blacklist:{token}", "1", ex=ttl)
[[- end ]]
