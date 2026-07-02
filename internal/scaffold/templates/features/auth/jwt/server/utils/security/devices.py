[[ if .Auth.DeviceTracking -]]
from fastapi import Request
from user_agents import parse

from server.db.auth.dao import AuthDAO
from server.db.auth.schema import Device
from server.utils import nowutc


class DeviceManager:
    """Resolves the requesting client to a persistent `Device` row."""

    def __init__(self, auth_dao: AuthDAO) -> None:
        self._auth_dao = auth_dao

    async def get_or_create_device(self, request: Request, user_id: str) -> Device:
        """Match on (user, user-agent, ip); create the device on first sight."""
        raw_user_agent = request.headers.get("user-agent", "unknown")
        ip_address = request.client.host if request.client is not None else "unknown"
        device = await self._auth_dao.find_device(user_id, raw_user_agent, ip_address)
        if device is not None:
            return await self._auth_dao.touch_device(device)
        user_agent = parse(raw_user_agent)
        return await self._auth_dao.insert_device(
            Device(
                user_id=user_id,
                browser=user_agent.browser.family,
                os=user_agent.os.family,
                device_type=user_agent.device.family,
                raw_user_agent=raw_user_agent,
                ip_address=ip_address,
                last_seen=nowutc(),
            )
        )
[[- end ]]
