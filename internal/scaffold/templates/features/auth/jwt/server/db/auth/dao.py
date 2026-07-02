from sqlmodel import [[ if .Auth.DeviceTracking ]]col, [[ end ]]select
from sqlmodel.ext.asyncio.session import AsyncSession

from server.db.auth.schema import (
[[- if .Auth.DeviceTracking ]]
    Device,
[[- end ]]
[[- if .Auth.RefreshTokens ]]
    RefreshToken,
[[- end ]]
    User,
[[- if .EmailFlows ]]
    ValidationToken,
    ValidationTokenType,
[[- end ]]
)
from server.exceptions.auth import UserNotFoundException
from server.utils import nowutc


class UserDAO:
    """Data access for `User` rows. One instance per request-scoped session."""

    def __init__(self, session: AsyncSession) -> None:
        self._session = session

    async def get_by_id(self, user_id: str) -> User | None:
        result = await self._session.exec(select(User).where(User.id == user_id))
        return result.first()

    async def get_by_username(self, username: str) -> User | None:
        result = await self._session.exec(select(User).where(User.username == username))
        return result.first()

    async def get_by_email(self, email: str) -> User | None:
        result = await self._session.exec(select(User).where(User.email == email))
        return result.first()

    async def insert(self, user: User) -> User:
        self._session.add(user)
        await self._session.commit()
        await self._session.refresh(user)
        return user

    async def update_password(self, user_id: str, hashed_password: str) -> User:
        user = await self.get_by_id(user_id)
        if user is None:
            raise UserNotFoundException()
        user.password = hashed_password
        user.updated_at = nowutc()
        self._session.add(user)
        await self._session.commit()
        return user
[[- if .Auth.EmailVerification ]]

    async def mark_verified(self, user_id: str) -> User:
        user = await self.get_by_id(user_id)
        if user is None:
            raise UserNotFoundException()
        user.verified = nowutc()
        user.updated_at = nowutc()
        self._session.add(user)
        await self._session.commit()
        return user
[[- end ]]
[[- if or .Auth.RefreshTokens .Auth.DeviceTracking .EmailFlows ]]


class AuthDAO:
    """Data access for the auth support tables."""

    def __init__(self, session: AsyncSession) -> None:
        self._session = session
[[- if .Auth.RefreshTokens ]]

    async def insert_refresh_token(self, token: RefreshToken) -> RefreshToken:
        self._session.add(token)
        await self._session.commit()
        return token

    async def get_refresh_token_by_jti(self, jti: str) -> RefreshToken | None:
        result = await self._session.exec(select(RefreshToken).where(RefreshToken.jti == jti))
        return result.first()

    async def delete_refresh_token(self, jti: str) -> None:
        token = await self.get_refresh_token_by_jti(jti)
        if token is not None:
            await self._session.delete(token)
            await self._session.commit()
[[- end ]]
[[- if .EmailFlows ]]

    async def insert_validation_token(self, token: ValidationToken) -> ValidationToken:
        self._session.add(token)
        await self._session.commit()
        return token

    async def get_validation_token(self, token: str) -> ValidationToken | None:
        result = await self._session.exec(
            select(ValidationToken).where(ValidationToken.token == token)
        )
        return result.first()

    async def get_validation_token_for_user(
        self, user_id: str, token_type: ValidationTokenType
    ) -> ValidationToken | None:
        result = await self._session.exec(
            select(ValidationToken).where(
                ValidationToken.user_id == user_id,
                ValidationToken.token_type == token_type,
            )
        )
        return result.first()

    async def delete_validation_token(self, token: ValidationToken) -> None:
        await self._session.delete(token)
        await self._session.commit()
[[- end ]]
[[- if .Auth.DeviceTracking ]]

    async def find_device(
        self, user_id: str, raw_user_agent: str, ip_address: str
    ) -> Device | None:
        result = await self._session.exec(
            select(Device).where(
                Device.user_id == user_id,
                Device.raw_user_agent == raw_user_agent,
                Device.ip_address == ip_address,
            )
        )
        return result.first()

    async def list_devices(self, user_id: str) -> list[Device]:
        result = await self._session.exec(
            select(Device).where(Device.user_id == user_id).order_by(col(Device.last_seen).desc())
        )
        return list(result.all())

    async def insert_device(self, device: Device) -> Device:
        self._session.add(device)
        await self._session.commit()
        await self._session.refresh(device)
        return device

    async def touch_device(self, device: Device) -> Device:
        device.last_seen = nowutc()
        self._session.add(device)
        await self._session.commit()
        return device
[[- end ]]
[[- end ]]
