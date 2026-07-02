import os

# Environment must be set BEFORE importing `server`, otherwise
# pydantic-settings validation fails when no .env is present (e.g. CI).
os.environ["FASTAPI_ENV"] = "test"
[[- if .HasDB ]]
os.environ["DATABASE_URL"] = "sqlite+aiosqlite://"
[[- end ]]
[[- if .Cache.Redis ]]
os.environ.setdefault("REDIS_URL", "redis://localhost:6379/1")
[[- end ]]
[[- if .APIKey ]]
os.environ.setdefault("API_KEY", "test-api-key")
[[- end ]]
[[- if .JWT ]]
os.environ.setdefault("AUTH_SECRET", "test-secret-not-for-production")
[[- end ]]

from collections.abc import AsyncIterator

[[ if .Cache.Redis ]]import fakeredis.aioredis
[[ end ]]import pytest
import pytest_asyncio
from fastapi import FastAPI
from httpx import ASGITransport, AsyncClient
[[- if .HasDB ]]
from sqlmodel import SQLModel
[[- end ]]

[[ if .Cache.Redis ]]import server.cache as cache_module
[[ end ]][[ if and .JWT .HasDB ]]import server.db.auth.schema  # noqa: F401 -- register tables on SQLModel.metadata
[[ end ]]from server import create_app
[[- if .HasDB ]]
from server.db import engine
[[- end ]]
[[- if .HasDB ]]


@pytest_asyncio.fixture(autouse=True)
async def _database() -> AsyncIterator[None]:
    async with engine.begin() as conn:
        await conn.run_sync(SQLModel.metadata.create_all)
    yield
    async with engine.begin() as conn:
        await conn.run_sync(SQLModel.metadata.drop_all)
[[- end ]]
[[- if .Cache.Redis ]]


@pytest_asyncio.fixture(autouse=True)
async def _cache() -> AsyncIterator[None]:
    cache_module._cache = fakeredis.aioredis.FakeRedis(decode_responses=True)
    yield
    await cache_module._cache.aclose()
    cache_module._cache = None
[[- end ]]


@pytest.fixture
def app() -> FastAPI:
    return create_app()


@pytest_asyncio.fixture
async def client(app: FastAPI) -> AsyncIterator[AsyncClient]:
    async with AsyncClient(transport=ASGITransport(app=app), base_url="http://test") as c:
        yield c
