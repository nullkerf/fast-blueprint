[[ if .Auth.RateLimiting -]]
from slowapi import Limiter
from slowapi.util import get_remote_address
[[- if .Cache.Redis ]]

from server.config import settings

# Shared limits via redis; falls back to per-process in-memory limits when
# redis is unreachable (e.g. tests/CI) instead of failing requests.
limiter = Limiter(
    key_func=get_remote_address,
    storage_uri=settings.REDIS_URL,
    in_memory_fallback_enabled=True,
)
[[- else ]]

limiter = Limiter(key_func=get_remote_address)
[[- end ]]
[[- end ]]
