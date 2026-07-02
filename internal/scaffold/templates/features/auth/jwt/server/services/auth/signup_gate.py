[[ if .Auth.SignupGateWebhook -]]
from typing import Protocol

import httpx

from server.config import settings
from server.exceptions.auth import (
    SignupGateUnavailableException,
    SignupNotAuthorizedException,
)


class SignupGate(Protocol):
    """Anything that can veto a registration attempt by email address."""

    @property
    def enabled(self) -> bool: ...

    async def assert_email_authorized(self, email: str) -> None: ...


class HttpSignupGate:
    """Webhook-backed signup gate.

    POSTs the candidate email to an external allow/deny endpoint before an
    account is created. Disabled (no-op) unless both SIGNUP_GATE_URL and
    SIGNUP_GATE_API_KEY are configured. Fails closed: when the gate cannot
    be reached, registration is rejected rather than silently allowed.
    """

    @property
    def enabled(self) -> bool:
        return bool(settings.SIGNUP_GATE_URL and settings.SIGNUP_GATE_API_KEY)

    async def assert_email_authorized(self, email: str) -> None:
        """Raise unless `email` is authorized to register."""
        if not self.enabled:
            return
        try:
            async with httpx.AsyncClient(timeout=settings.SIGNUP_GATE_TIMEOUT) as client:
                response = await client.post(
                    settings.SIGNUP_GATE_URL,
                    headers={"X-API-Key": settings.SIGNUP_GATE_API_KEY},
                    json={"email": email},
                )
            response.raise_for_status()
            payload = response.json()
        except (httpx.HTTPError, ValueError) as exc:
            raise SignupGateUnavailableException() from exc
        if not isinstance(payload, dict):
            raise SignupGateUnavailableException()
        if not payload.get("authorized", False):
            raise SignupNotAuthorizedException()
[[- end ]]
