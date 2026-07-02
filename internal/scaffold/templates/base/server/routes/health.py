from fastapi import APIRouter
[[- if .Cache.Redis ]]

from server.cache import check_cache
[[- end ]]
[[- if .HasDB ]]
[[- if .Cache.Redis ]]
from server.db import check_database
[[- else ]]

from server.db import check_database
[[- end ]]
[[- end ]]

router = APIRouter()


@router.get("/")
async def health() -> dict[str, str]:
    """Liveness/readiness probe. Intentionally unauthenticated."""
[[- if .HasDB ]]
    await check_database()
[[- end ]]
[[- if .Cache.Redis ]]
    await check_cache()
[[- end ]]
    return {"status": "ok"}
