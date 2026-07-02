from datetime import UTC, datetime

[[- if .HasDB ]]

from cuid2 import Cuid

_CUID = Cuid(length=24)


def cuid() -> str:
    """Collision-resistant string primary key (CUID2, 24 chars)."""
    return _CUID.generate()
[[- end ]]


def nowutc() -> datetime:
    """Timezone-aware UTC now — the only clock this service uses."""
    return datetime.now(UTC)
