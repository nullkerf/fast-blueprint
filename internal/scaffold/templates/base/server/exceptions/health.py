from typing import Any

from server.exceptions.base import ServerException
[[- if .HasDB ]]


class DatabaseHealthCheckFailedException(ServerException):
    """The database did not answer the health probe."""
[[- end ]]
[[- if .Cache.Redis ]]


class CacheHealthCheckFailedException(ServerException):
    """The cache did not answer the health probe (or is uninitialized)."""
[[- end ]]
[[ if or .HasDB .Cache.Redis ]]

HEALTH_EXCEPTIONS: dict[type[ServerException], dict[str, Any]] = {
[[- if .HasDB ]]
    DatabaseHealthCheckFailedException: {
        "status_code": 503,
        "detail": {"message": "Database is unavailable.", "error_code": "database_unavailable"},
    },
[[- end ]]
[[- if .Cache.Redis ]]
    CacheHealthCheckFailedException: {
        "status_code": 503,
        "detail": {"message": "Cache is unavailable.", "error_code": "cache_unavailable"},
    },
[[- end ]]
}
[[- else ]]
HEALTH_EXCEPTIONS: dict[type[ServerException], dict[str, Any]] = {}
[[- end ]]
