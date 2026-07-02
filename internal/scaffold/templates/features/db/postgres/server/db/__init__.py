from collections.abc import AsyncIterator

from sqlalchemy.ext.asyncio import AsyncEngine, create_async_engine
from sqlalchemy.pool import AsyncAdaptedQueuePool, StaticPool
from sqlmodel import literal_column, select
from sqlmodel.ext.asyncio.session import AsyncSession

from server.config import settings
from server.exceptions.health import DatabaseHealthCheckFailedException


def create_db_engine(url: str) -> AsyncEngine:
    """Async engine factory.

    Branches on the URL scheme so the same code serves postgres in real
    environments and sqlite (aiosqlite) in tests.
    """
    if url.startswith("sqlite"):
        return create_async_engine(
            url,
            connect_args={"check_same_thread": False},
            poolclass=StaticPool,
        )
    return create_async_engine(
        url,
        poolclass=AsyncAdaptedQueuePool,
        pool_size=10,
        max_overflow=20,
        pool_pre_ping=True,
        pool_recycle=3600,
        connect_args={"server_settings": {"application_name": settings.PROJECT_NAME}},
    )


engine = create_db_engine(settings.DATABASE_URL)


async def get_session() -> AsyncIterator[AsyncSession]:
    async with AsyncSession(engine, expire_on_commit=False) as session:
        yield session


async def check_database() -> None:
    try:
        async with AsyncSession(engine) as session:
            await session.exec(select(literal_column("1")))
    except Exception as exc:
        raise DatabaseHealthCheckFailedException() from exc
