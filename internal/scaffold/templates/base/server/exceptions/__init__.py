from collections.abc import Awaitable, Callable
from typing import Any

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse
[[ if .HasAuth ]]
from server.exceptions.auth import AUTH_EXCEPTIONS
[[- end ]]
from server.exceptions.base import ServerException
from server.exceptions.health import HEALTH_EXCEPTIONS

# Declarative registry: exception class -> {status_code, detail, headers?}.
# Domain modules contribute their own mapping dicts; a single handler
# factory turns each entry into a consistent JSON error response.
_REGISTRY: dict[type[ServerException], dict[str, Any]] = {
    **HEALTH_EXCEPTIONS,
[[- if .HasAuth ]]
    **AUTH_EXCEPTIONS,
[[- end ]]
}

Handler = Callable[[ `[[` ]]Request, Exception], Awaitable[JSONResponse]]


def _handler_for(spec: dict[str, Any]) -> Handler:
    async def handler(_request: Request, _exc: Exception) -> JSONResponse:
        return JSONResponse(
            status_code=spec["status_code"],
            content={"detail": spec["detail"]},
            headers=spec.get("headers"),
        )

    return handler


def register_exceptions(app: FastAPI) -> None:
    for exc_class, spec in _REGISTRY.items():
        app.add_exception_handler(exc_class, _handler_for(spec))
