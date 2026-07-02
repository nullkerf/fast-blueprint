from httpx import AsyncClient
[[- if and .Auth.OpenRegistration .Auth.EmailVerification ]]
from sqlmodel import select
from sqlmodel.ext.asyncio.session import AsyncSession

from server.db import engine
from server.db.auth.schema import User, ValidationToken
[[- end ]]
[[- if not .Auth.OpenRegistration ]]
from sqlmodel.ext.asyncio.session import AsyncSession

from server.db import engine
from server.db.auth.schema import User
[[- if .Auth.EmailVerification ]]
from server.utils import nowutc
[[- end ]]
from server.utils.security.password import PasswordManager
[[- end ]]

USERNAME = "alice"
EMAIL = "alice@example.com"
PASSWORD = "correct-horse-battery-staple"


[[ if and .Auth.OpenRegistration .Auth.EmailVerification -]]
async def _activation_token() -> str:
    """Read the pending activation token straight from the test database."""
    async with AsyncSession(engine) as session:
        users = await session.exec(select(User).where(User.email == EMAIL))
        user = users.first()
        assert user is not None
        tokens = await session.exec(
            select(ValidationToken).where(ValidationToken.user_id == user.id)
        )
        token = tokens.first()
        assert token is not None
        return token.token


[[ end -]]
[[ if .Auth.OpenRegistration -]]
async def _create_user(client: AsyncClient) -> None:
    """Register[[ if .Auth.EmailVerification ]] and activate[[ end ]] a user through the public API."""
    response = await client.post(
        "/api/v1/auth/register",
        json={"username": USERNAME, "email": EMAIL, "password": PASSWORD},
    )
    assert response.status_code == 201
[[- if .Auth.EmailVerification ]]
    token = await _activation_token()
    response = await client.get(f"/api/v1/auth/account-activation/{token}")
    assert response.status_code == 200
[[- end ]]


[[ end -]]
[[ if not .Auth.OpenRegistration -]]
async def _create_user(_client: AsyncClient) -> None:
    """Seed a ready-to-log-in user directly through the database engine."""
    async with AsyncSession(engine) as session:
        session.add(
            User(
                username=USERNAME,
                email=EMAIL,
                password=PasswordManager().hash(PASSWORD),
[[- if .Auth.EmailVerification ]]
                verified=nowutc(),
[[- end ]]
            )
        )
        await session.commit()


[[ end -]]
[[ if .Auth.OpenRegistration -]]
async def test_register_login_me_happy_path(client: AsyncClient) -> None:
    await _create_user(client)

    response = await client.post(
        "/api/v1/auth/login",
        json={"username": USERNAME, "password": PASSWORD},
    )
    assert response.status_code == 200
    body = response.json()
    assert body["token_type"] == "bearer"

    response = await client.get(
        "/api/v1/auth/me",
        headers={"Authorization": f"Bearer {body['access_token']}"},
    )
    assert response.status_code == 200
    assert response.json()["email"] == EMAIL


async def test_register_duplicate_username_conflict(client: AsyncClient) -> None:
    await _create_user(client)

    response = await client.post(
        "/api/v1/auth/register",
        json={"username": USERNAME, "email": "other@example.com", "password": PASSWORD},
    )
    assert response.status_code == 409


[[ end -]]
[[ if not .Auth.OpenRegistration -]]
async def test_login_and_me_with_seeded_user(client: AsyncClient) -> None:
    await _create_user(client)

    response = await client.post(
        "/api/v1/auth/login",
        json={"username": USERNAME, "password": PASSWORD},
    )
    assert response.status_code == 200
    body = response.json()
    assert body["token_type"] == "bearer"

    response = await client.get(
        "/api/v1/auth/me",
        headers={"Authorization": f"Bearer {body['access_token']}"},
    )
    assert response.status_code == 200
    assert response.json()["email"] == EMAIL


[[ end -]]
async def test_login_wrong_password_unauthorized(client: AsyncClient) -> None:
    await _create_user(client)

    response = await client.post(
        "/api/v1/auth/login",
        json={"username": USERNAME, "password": "definitely-not-the-password"},
    )
    assert response.status_code == 401


async def test_me_without_token_rejected(client: AsyncClient) -> None:
    response = await client.get("/api/v1/auth/me")
    assert response.status_code in (401, 403)
[[- if .Auth.DeviceTracking ]]


async def test_devices_lists_login_device(client: AsyncClient) -> None:
    await _create_user(client)

    response = await client.post(
        "/api/v1/auth/login",
        json={"username": USERNAME, "password": PASSWORD},
    )
    assert response.status_code == 200
    token = response.json()["access_token"]

    response = await client.get(
        "/api/v1/auth/devices",
        headers={"Authorization": f"Bearer {token}"},
    )
    assert response.status_code == 200
    devices = response.json()
    assert len(devices) == 1
    assert devices[0]["browser"]
[[- end ]]
