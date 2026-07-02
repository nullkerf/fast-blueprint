[[ if .Auth.RedisBlacklist -]]
import contextlib
[[ end -]]
from typing import Annotated

[[ if .Auth.RedisBlacklist -]]
import orjson
import redis.asyncio as aioredis
[[ end -]]
from fastapi import Depends
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer
[[ if .Auth.RedisBlacklist -]]
from redis.exceptions import RedisError
[[ end -]]
from sqlmodel.ext.asyncio.session import AsyncSession

[[ if .Auth.RedisBlacklist -]]
from server.cache import get_cache
from server.config import settings
[[ end -]]
from server.db import get_session
from server.db.auth.dao import [[ if or .Auth.RefreshTokens .EmailFlows ]]AuthDAO, [[ end ]]UserDAO
from server.db.auth.schema import User, UserRole
from server.exceptions.auth import (
    AccountDisabledException,
    AdminAccessRequiredException,
[[- if .Auth.EmailVerification ]]
    EmailNotVerifiedException,
[[- end ]]
    InvalidCredentialsException,
[[- if .Auth.RedisBlacklist ]]
    InvalidTokenException,
[[- end ]]
)
from server.utils.security.tokens import TokenManager

bearer_scheme = HTTPBearer()


async def get_current_user(
    credentials: Annotated[HTTPAuthorizationCredentials, Depends(bearer_scheme)],
    session: Annotated[AsyncSession, Depends(get_session)],
[[- if .Auth.RedisBlacklist ]]
    cache: Annotated[aioredis.Redis, Depends(get_cache)],
[[- end ]]
) -> User:
    """Resolve the Bearer access token to a `User` row."""
    token = credentials.credentials
    user_id = TokenManager([[ if or .Auth.RefreshTokens .EmailFlows ]]AuthDAO(session)[[ end ]]).verify_access_token(token)
[[- if .Auth.RedisBlacklist ]]
    try:
        blacklisted = await cache.get(f"blacklist:{token}")
    except RedisError:
        blacklisted = None
    if blacklisted is not None:
        raise InvalidTokenException()
    cache_key = f"user_id:{user_id}"
    try:
        cached = await cache.get(cache_key)
    except RedisError:
        cached = None
    if cached is not None:
        return User.model_validate(orjson.loads(cached))
[[- end ]]
    user = await UserDAO(session).get_by_id(user_id)
    if user is None:
        raise InvalidCredentialsException()
[[- if .Auth.RedisBlacklist ]]
    with contextlib.suppress(RedisError):
        await cache.set(
            cache_key,
            orjson.dumps(user.model_dump(mode="json")).decode(),
            ex=settings.CACHE_EXPIRATION_TIME,
        )
[[- end ]]
    return user


async def get_current_active_user(user: Annotated[User, Depends(get_current_user)]) -> User:
    """Reject disabled[[ if .Auth.EmailVerification ]] or unverified[[ end ]] accounts."""
    if user.disabled:
        raise AccountDisabledException()
[[- if .Auth.EmailVerification ]]
    if user.verified is None:
        raise EmailNotVerifiedException()
[[- end ]]
    return user


async def get_current_admin_user(
    user: Annotated[User, Depends(get_current_active_user)],
) -> User:
    """Require the `admin` role."""
    if user.role != UserRole.ADMIN:
        raise AdminAccessRequiredException()
    return user
