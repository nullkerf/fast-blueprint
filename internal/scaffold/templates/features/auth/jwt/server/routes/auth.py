from typing import Annotated

from fastapi import APIRouter, Depends[[ if or .Auth.RateLimiting .Auth.DeviceTracking .Auth.RefreshTokens ]], Request[[ end ]][[ if .Auth.RefreshTokens ]], Response[[ end ]][[ if .Auth.OpenRegistration ]], status[[ end ]]
[[- if and .Auth.RefreshTokens .Auth.RedisBlacklist ]]
from fastapi.security import HTTPAuthorizationCredentials
[[- end ]]
[[- if .Auth.DeviceTracking ]]
from sqlmodel.ext.asyncio.session import AsyncSession
[[- end ]]

[[ if .Auth.DeviceTracking -]]
from server.db import get_session
from server.db.auth.dao import AuthDAO
[[ end -]]
from server.db.auth.schema import User
[[ if .Auth.RefreshTokens -]]
from server.exceptions.auth import InvalidRefreshTokenException
[[ end -]]
from server.models.auth import (
[[- if .Auth.DeviceTracking ]]
    DeviceRead,
[[- end ]]
    LoginRequest,
[[- if .Auth.PasswordReset ]]
    PasswordResetConfirm,
    PasswordResetRequest,
[[- end ]]
    TokenResponse,
[[- if .Auth.OpenRegistration ]]
    UserCreate,
[[- end ]]
    UserRead,
)
from server.services.auth import get_auth_service
from server.services.auth.dependencies import [[ if and .Auth.RefreshTokens .Auth.RedisBlacklist ]]bearer_scheme, [[ end ]]get_current_active_user
[[ if .Auth.RateLimiting -]]
from server.services.auth.rate_limit import limiter
[[ end -]]
from server.services.auth.service import AuthService

router = APIRouter()


@router.post("/login")
[[- if .Auth.RateLimiting ]]
@limiter.limit("5/minute")
[[- end ]]
async def login(
[[- if or .Auth.RateLimiting .Auth.DeviceTracking ]]
    request: Request,
[[- end ]]
[[- if .Auth.RefreshTokens ]]
    response: Response,
[[- end ]]
    data: LoginRequest,
    auth_service: Annotated[AuthService, Depends(get_auth_service)],
) -> TokenResponse:
    """Authenticate with username and password; returns a bearer access token."""
    return await auth_service.login(data[[ if .Auth.DeviceTracking ]], request[[ end ]][[ if .Auth.RefreshTokens ]], response[[ end ]])
[[- if .Auth.OpenRegistration ]]


@router.post("/register", status_code=status.HTTP_201_CREATED)
[[- if .Auth.RateLimiting ]]
@limiter.limit("10/minute")
[[- end ]]
async def register(
[[- if .Auth.RateLimiting ]]
    request: Request,
[[- end ]]
    data: UserCreate,
    auth_service: Annotated[AuthService, Depends(get_auth_service)],
) -> UserRead:
    """Create an account[[ if .Auth.EmailVerification ]] and send the activation email[[ end ]]."""
    user = await auth_service.register(data)
    return UserRead.model_validate(user.model_dump())
[[- end ]]


@router.get("/me")
async def me(user: Annotated[User, Depends(get_current_active_user)]) -> UserRead:
    """Return the authenticated user's profile."""
    return UserRead.model_validate(user.model_dump())
[[- if .Auth.DeviceTracking ]]


@router.get("/devices")
async def devices(
    user: Annotated[User, Depends(get_current_active_user)],
    session: Annotated[AsyncSession, Depends(get_session)],
) -> list[DeviceRead]:
    """List the devices this account has authenticated from."""
    rows = await AuthDAO(session).list_devices(user.id)
    return [DeviceRead.model_validate(d.model_dump()) for d in rows]
[[- end ]]
[[- if .Auth.RefreshTokens ]]


@router.post("/refresh")
async def refresh(
    request: Request,
    response: Response,
    auth_service: Annotated[AuthService, Depends(get_auth_service)],
) -> TokenResponse:
    """Rotate the refresh-token cookie and mint a new access token."""
    refresh_token = request.cookies.get("refresh_token")
    if refresh_token is None:
        raise InvalidRefreshTokenException()
    return await auth_service.refresh_access_token(refresh_token, response)


@router.post("/logout")
async def logout(
    request: Request,
    response: Response,
[[- if .Auth.RedisBlacklist ]]
    credentials: Annotated[HTTPAuthorizationCredentials, Depends(bearer_scheme)],
[[- end ]]
    auth_service: Annotated[AuthService, Depends(get_auth_service)],
) -> dict[str, str]:
    """Invalidate the refresh token and clear its cookie."""
    await auth_service.logout(request, response[[ if .Auth.RedisBlacklist ]], credentials.credentials[[ end ]])
    return {"message": "Successfully logged out."}
[[- end ]]
[[- if .Auth.EmailVerification ]]


@router.get("/account-activation/{token}")
async def activate_account(
    token: str,
    auth_service: Annotated[AuthService, Depends(get_auth_service)],
) -> dict[str, str]:
    """Verify the email address tied to an activation token."""
    await auth_service.activate_account(token)
    return {"message": "Account activated. You can now log in."}
[[- end ]]
[[- if .Auth.PasswordReset ]]


@router.post("/reset-password-request")
async def request_password_reset(
    data: PasswordResetRequest,
    auth_service: Annotated[AuthService, Depends(get_auth_service)],
) -> dict[str, str]:
    """Send a reset link; identical response whether or not the account exists."""
    await auth_service.request_password_reset(data.email)
    return {"message": "If an account exists for that address, a reset link has been sent."}


@router.post("/reset-password/{token}")
async def reset_password(
    token: str,
    data: PasswordResetConfirm,
    auth_service: Annotated[AuthService, Depends(get_auth_service)],
) -> dict[str, str]:
    """Set a new password using a valid reset token."""
    await auth_service.reset_password(token, data)
    return {"message": "Password updated. You can now log in with your new password."}
[[- end ]]
