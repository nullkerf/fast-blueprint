from collections.abc import AsyncIterator
from contextlib import asynccontextmanager

from fastapi import FastAPI
[[- if .Auth.RateLimiting ]]
from slowapi import _rate_limit_exceeded_handler
from slowapi.errors import RateLimitExceeded
[[- end ]]

[[ if .Cache.Redis -]]
from server.cache import close_cache, init_cache
[[ end -]]
from server.config import settings
from server.exceptions import register_exceptions
from server.middlewares import register_middlewares
[[- if .JWT ]]
from server.routes import auth, health
[[- else ]]
from server.routes import health
[[- end ]]
[[- if .Auth.RateLimiting ]]
from server.services.auth.rate_limit import limiter
[[- end ]]


@asynccontextmanager
async def lifespan(_app: FastAPI) -> AsyncIterator[None]:
[[- if .Cache.Redis ]]
    await init_cache()
    yield
    await close_cache()
[[- else ]]
    yield
[[- end ]]


def create_app() -> FastAPI:
    app = FastAPI(
        title=settings.PROJECT_TITLE,
        docs_url=f"{settings.API_PREFIX}/docs",
        openapi_url=f"{settings.API_PREFIX}/openapi.json",
        lifespan=lifespan,
    )

    register_exceptions(app)
    register_middlewares(app)
[[- if .Auth.RateLimiting ]]

    app.state.limiter = limiter
    app.add_exception_handler(RateLimitExceeded, _rate_limit_exceeded_handler)  # type: ignore[arg-type]
[[- end ]]

    app.include_router(health.router, prefix=f"{settings.API_PREFIX}/health", tags=["health"])
[[- if .JWT ]]
    app.include_router(auth.router, prefix=f"{settings.API_PREFIX}/auth", tags=["auth"])
[[- end ]]

    return app
