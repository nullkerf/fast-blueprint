import secrets
from typing import Annotated

from fastapi import Security
from fastapi.security import APIKeyHeader

from server.config import settings
from server.exceptions.auth import InvalidApiKeyException

_api_key_header = APIKeyHeader(name="X-API-Key", auto_error=False)


def require_api_key(api_key: Annotated[str | None, Security(_api_key_header)]) -> None:
    """Router-level dependency: constant-time shared-secret check.

    Usage:
        app.include_router(my_router, dependencies=[Depends(require_api_key)])
    """
    if not api_key or not secrets.compare_digest(api_key, settings.API_KEY):
        raise InvalidApiKeyException()
