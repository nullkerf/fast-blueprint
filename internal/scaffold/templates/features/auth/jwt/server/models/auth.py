import re
from datetime import datetime
[[- if .Auth.PasswordReset ]]
from typing import Self
[[- end ]]

from pydantic import BaseModel, Field, field_validator[[ if .Auth.PasswordReset ]], model_validator[[ end ]]

from server.db.auth.schema import UserRole

_EMAIL_RE = re.compile(r"^[^@\s]+@[^@\s]+\.[^@\s]+$")


def _validated_email(value: str) -> str:
    """Lightweight email shape check (avoids the email-validator dependency)."""
    if _EMAIL_RE.fullmatch(value) is None:
        raise ValueError("value is not a valid email address")
    return value.lower()


class UserCreate(BaseModel):
    """Payload for creating an account."""

    username: str = Field(min_length=3, max_length=128)
    email: str = Field(max_length=128)
    password: str = Field(min_length=8, max_length=128)

    @field_validator("email")
    @classmethod
    def _check_email(cls, value: str) -> str:
        return _validated_email(value)


class UserRead(BaseModel):
    """Public view of a user. Never exposes the password hash."""

    id: str
    username: str
    email: str
    role: UserRole
    disabled: bool
[[- if .Auth.EmailVerification ]]
    verified: datetime | None = None
[[- end ]]
    created_at: datetime


class LoginRequest(BaseModel):
    username: str
    password: str


class TokenResponse(BaseModel):
    access_token: str
    token_type: str = "bearer"
[[- if .Auth.DeviceTracking ]]


class DeviceRead(BaseModel):
    """A client the account has authenticated from (see /auth/devices)."""

    id: str
    browser: str
    os: str
    device_type: str
    last_seen: datetime
[[- end ]]
[[- if .Auth.PasswordReset ]]


class PasswordResetRequest(BaseModel):
    email: str

    @field_validator("email")
    @classmethod
    def _check_email(cls, value: str) -> str:
        return _validated_email(value)


class PasswordResetConfirm(BaseModel):
    password: str = Field(min_length=8, max_length=128)
    confirm_password: str

    @model_validator(mode="after")
    def _passwords_match(self) -> Self:
        if self.password != self.confirm_password:
            raise ValueError("passwords do not match")
        return self
[[- end ]]
