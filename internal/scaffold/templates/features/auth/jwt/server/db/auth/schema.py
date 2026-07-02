from datetime import datetime
from enum import StrEnum

from sqlmodel import Field, SQLModel

from server.utils import cuid, nowutc


class UserRole(StrEnum):
    USER = "user"
    ADMIN = "admin"


class User(SQLModel, table=True):
    """An account. `password` always holds the argon2 hash, never plaintext."""

    __tablename__ = "users"

    id: str = Field(default_factory=cuid, primary_key=True, max_length=24)
    username: str = Field(unique=True, index=True, max_length=128)
    email: str = Field(unique=True, index=True, max_length=128)
    password: str
    role: UserRole = Field(default=UserRole.USER)
    disabled: bool = Field(default=False)
[[- if .Auth.EmailVerification ]]
    verified: datetime | None = Field(default=None)
[[- end ]]
    created_at: datetime = Field(default_factory=nowutc)
    updated_at: datetime = Field(default_factory=nowutc)
[[- if .Auth.DeviceTracking ]]


class Device(SQLModel, table=True):
    """A distinct client (user-agent + IP) a user has authenticated from."""

    __tablename__ = "devices"

    id: str = Field(default_factory=cuid, primary_key=True, max_length=24)
    user_id: str = Field(foreign_key="users.id", ondelete="CASCADE", index=True)
    browser: str = Field(max_length=64)
    os: str = Field(max_length=64)
    device_type: str = Field(max_length=64)
    raw_user_agent: str
    ip_address: str = Field(max_length=64)
    last_seen: datetime = Field(default_factory=nowutc)
[[- end ]]
[[- if .Auth.RefreshTokens ]]


class RefreshToken(SQLModel, table=True):
    """Server-side record of an issued refresh token (rotated on every use)."""

    __tablename__ = "refresh_tokens"

    jti: str = Field(primary_key=True, max_length=24)
    user_id: str = Field(foreign_key="users.id", ondelete="CASCADE", index=True)
[[- if .Auth.DeviceTracking ]]
    device_id: str = Field(foreign_key="devices.id", ondelete="CASCADE")
[[- end ]]
    expires_at: datetime
[[- end ]]
[[- if .EmailFlows ]]


class ValidationTokenType(StrEnum):
[[- if .Auth.EmailVerification ]]
    VERIFICATION = "verification"
[[- end ]]
[[- if .Auth.PasswordReset ]]
    PASSWORD_RESET = "password_reset"
[[- end ]]


class ValidationToken(SQLModel, table=True):
    """Single-use, expiring token backing the email-driven auth flows."""

    __tablename__ = "validation_tokens"

    user_id: str = Field(foreign_key="users.id", primary_key=True, ondelete="CASCADE")
    token: str = Field(primary_key=True, unique=True, max_length=24)
    token_type: ValidationTokenType
    expires_at: datetime
[[- end ]]
