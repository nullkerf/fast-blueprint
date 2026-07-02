from typing import Annotated

[[ if and .Auth.RefreshTokens .Auth.RedisBlacklist -]]
import redis.asyncio as aioredis
[[ end -]]
from fastapi import Depends
from sqlmodel.ext.asyncio.session import AsyncSession

[[ if and .Auth.RefreshTokens .Auth.RedisBlacklist -]]
from server.cache import get_cache
[[ end -]]
from server.db import get_session
from server.db.auth.dao import [[ if or .Auth.RefreshTokens .Auth.DeviceTracking .EmailFlows ]]AuthDAO, [[ end ]]UserDAO
from server.services.auth.service import AuthService
[[ if .Auth.SignupGateWebhook -]]
from server.services.auth.signup_gate import HttpSignupGate
[[ end -]]
[[ if .EmailFlows -]]
from server.services.email import get_email_service
from server.services.email.service import EmailService
[[ end -]]
[[ if .Auth.DeviceTracking -]]
from server.utils.security.devices import DeviceManager
[[ end -]]
from server.utils.security.password import PasswordManager
from server.utils.security.tokens import TokenManager


def get_auth_service(
    session: Annotated[AsyncSession, Depends(get_session)],
[[- if .EmailFlows ]]
    email_service: Annotated[EmailService, Depends(get_email_service)],
[[- end ]]
[[- if and .Auth.RefreshTokens .Auth.RedisBlacklist ]]
    cache: Annotated[aioredis.Redis, Depends(get_cache)],
[[- end ]]
) -> AuthService:
    """Manual dependency wiring: request session -> DAOs -> managers -> service."""
[[- if or .Auth.RefreshTokens .Auth.DeviceTracking .EmailFlows ]]
    auth_dao = AuthDAO(session)
[[- end ]]
    return AuthService(
        user_dao=UserDAO(session),
        pwd_manager=PasswordManager(),
        token_manager=TokenManager([[ if or .Auth.RefreshTokens .EmailFlows ]]auth_dao[[ end ]]),
[[- if .Auth.DeviceTracking ]]
        device_manager=DeviceManager(auth_dao),
[[- end ]]
[[- if .EmailFlows ]]
        email_service=email_service,
[[- end ]]
[[- if .Auth.SignupGateWebhook ]]
        signup_gate=HttpSignupGate(),
[[- end ]]
[[- if and .Auth.RefreshTokens .Auth.RedisBlacklist ]]
        cache=cache,
[[- end ]]
    )
