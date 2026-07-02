from datetime import [[ if or .Auth.RefreshTokens .EmailFlows ]]UTC, datetime, [[ end ]]timedelta

import jwt

from server.config import settings
[[ if or .Auth.RefreshTokens .EmailFlows -]]
from server.db.auth.dao import AuthDAO
from server.db.auth.schema import (
[[- if .Auth.RefreshTokens ]]
    RefreshToken,
[[- end ]]
[[- if .EmailFlows ]]
    ValidationToken,
    ValidationTokenType,
[[- end ]]
)
[[ end -]]
from server.exceptions.auth import (
[[- if .Auth.RefreshTokens ]]
    InvalidRefreshTokenException,
[[- end ]]
    InvalidTokenException,
[[- if .EmailFlows ]]
    InvalidValidationTokenException,
[[- end ]]
    TokenExpiredException,
)
from server.utils import [[ if or .Auth.RefreshTokens .EmailFlows ]]cuid, [[ end ]]nowutc


[[ if or .Auth.RefreshTokens .EmailFlows -]]
def _as_utc(value: datetime) -> datetime:
    """Normalize naive DB timestamps (e.g. sqlite in tests) to aware UTC."""
    if value.tzinfo is None:
        return value.replace(tzinfo=UTC)
    return value


[[ end -]]
class TokenManager:
    """Issues and verifies the tokens behind the auth flows."""
[[- if or .Auth.RefreshTokens .EmailFlows ]]

    def __init__(self, auth_dao: AuthDAO) -> None:
        self._auth_dao = auth_dao
[[- end ]]

    def create_access_token(self, user_id: str, role: str) -> str:
        """Mint a short-lived HS256 JWT with `sub`, `role` and `exp` claims."""
        expires_at = nowutc() + timedelta(minutes=settings.ACCESS_TOKEN_EXPIRE_MINUTES)
        payload = {"sub": user_id, "role": role, "exp": expires_at}
        return jwt.encode(payload, settings.AUTH_SECRET, algorithm=settings.ALGORITHM)

    def verify_access_token(self, token: str) -> str:
        """Return the `sub` (user id) claim of a valid, unexpired access token."""
        try:
            payload = jwt.decode(token, settings.AUTH_SECRET, algorithms=[settings.ALGORITHM])
        except jwt.ExpiredSignatureError as exc:
            raise TokenExpiredException() from exc
        except jwt.InvalidTokenError as exc:
            raise InvalidTokenException() from exc
        user_id = payload.get("sub")
        if not isinstance(user_id, str):
            raise InvalidTokenException()
        return user_id
[[- if and .Auth.RefreshTokens .Auth.RedisBlacklist ]]

    def access_token_remaining_seconds(self, token: str) -> int:
        """Seconds until `exp`; 0 when the token is invalid or already expired."""
        try:
            payload = jwt.decode(token, settings.AUTH_SECRET, algorithms=[settings.ALGORITHM])
        except jwt.InvalidTokenError:
            return 0
        return max(0, int(payload.get("exp", 0) - nowutc().timestamp()))
[[- end ]]
[[- if .Auth.RefreshTokens ]]

    async def create_refresh_token(self, user_id: str[[ if .Auth.DeviceTracking ]], device_id: str[[ end ]]) -> str:
        """Mint a refresh JWT and persist its `jti` server-side for revocation."""
        jti = cuid()
        expires_at = nowutc() + timedelta(minutes=settings.REFRESH_TOKEN_EXPIRE_MINUTES)
        await self._auth_dao.insert_refresh_token(
            RefreshToken(
                jti=jti,
                user_id=user_id,
[[- if .Auth.DeviceTracking ]]
                device_id=device_id,
[[- end ]]
                expires_at=expires_at,
            )
        )
        payload = {"sub": user_id, "jti": jti, "exp": expires_at}
        return jwt.encode(payload, settings.AUTH_SECRET, algorithm=settings.ALGORITHM)

    async def verify_refresh_token(self, token: str) -> RefreshToken:
        """Return the stored row backing a valid refresh JWT."""
        try:
            payload = jwt.decode(token, settings.AUTH_SECRET, algorithms=[settings.ALGORITHM])
        except jwt.InvalidTokenError as exc:
            raise InvalidRefreshTokenException() from exc
        jti = payload.get("jti")
        if not isinstance(jti, str):
            raise InvalidRefreshTokenException()
        stored = await self._auth_dao.get_refresh_token_by_jti(jti)
        if stored is None:
            raise InvalidRefreshTokenException()
        if _as_utc(stored.expires_at) < nowutc():
            await self._auth_dao.delete_refresh_token(jti)
            raise TokenExpiredException()
        return stored

    async def invalidate_refresh_token(self, jti: str) -> None:
        """Revoke a refresh token by deleting its server-side record."""
        await self._auth_dao.delete_refresh_token(jti)
[[- end ]]
[[- if .EmailFlows ]]

    async def create_validation_token(self, user_id: str, token_type: ValidationTokenType) -> str:
        """Create a single-use validation token, replacing any pending one."""
        existing = await self._auth_dao.get_validation_token_for_user(user_id, token_type)
        if existing is not None:
            await self._auth_dao.delete_validation_token(existing)
        expires_at = nowutc() + timedelta(minutes=self._validation_token_minutes(token_type))
        stored = await self._auth_dao.insert_validation_token(
            ValidationToken(
                user_id=user_id, token=cuid(), token_type=token_type, expires_at=expires_at
            )
        )
        return stored.token

    async def verify_validation_token(
        self, token: str, token_type: ValidationTokenType
    ) -> ValidationToken:
        """Return the stored token row; reject unknown, mismatched or expired tokens."""
        stored = await self._auth_dao.get_validation_token(token)
        if stored is None or stored.token_type != token_type:
            raise InvalidValidationTokenException()
        if _as_utc(stored.expires_at) < nowutc():
            await self._auth_dao.delete_validation_token(stored)
            raise InvalidValidationTokenException()
        return stored

    async def invalidate_validation_token(self, token: ValidationToken) -> None:
        """Burn a validation token after successful use."""
        await self._auth_dao.delete_validation_token(token)

    def _validation_token_minutes(self, token_type: ValidationTokenType) -> int:
[[- if and .Auth.EmailVerification .Auth.PasswordReset ]]
        if token_type is ValidationTokenType.VERIFICATION:
            return settings.VERIFICATION_TOKEN_EXPIRE_MINUTES
        return settings.PASSWORD_RESET_TOKEN_EXPIRE_MINUTES
[[- else if .Auth.EmailVerification ]]
        return settings.VERIFICATION_TOKEN_EXPIRE_MINUTES
[[- else ]]
        return settings.PASSWORD_RESET_TOKEN_EXPIRE_MINUTES
[[- end ]]
[[- end ]]
