from typing import Any

from server.exceptions.base import ServerException


class InvalidApiKeyException(ServerException):
    """The X-API-Key header is missing or wrong."""


AUTH_EXCEPTIONS: dict[type[ServerException], dict[str, Any]] = {
    InvalidApiKeyException: {
        "status_code": 401,
        "detail": {
            "message": "A valid API key is required (X-API-Key header).",
            "error_code": "invalid_api_key",
        },
    },
}
