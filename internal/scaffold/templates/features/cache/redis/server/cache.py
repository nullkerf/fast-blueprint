import redis.asyncio as aioredis

from server.config import settings
from server.exceptions.health import CacheHealthCheckFailedException

_cache: aioredis.Redis | None = None


async def init_cache() -> None:
    global _cache
    pool = aioredis.ConnectionPool.from_url(
        settings.REDIS_URL,
        decode_responses=True,
        max_connections=20,
    )
    _cache = aioredis.Redis(connection_pool=pool)


async def close_cache() -> None:
    global _cache
    if _cache is not None:
        await _cache.aclose()
        _cache = None


def get_cache() -> aioredis.Redis:
    if _cache is None:
        raise CacheHealthCheckFailedException()
    return _cache


async def check_cache() -> None:
    try:
        await get_cache().ping()
    except Exception as exc:
        raise CacheHealthCheckFailedException() from exc
