from argon2 import PasswordHasher
from argon2.exceptions import InvalidHashError, VerificationError


class PasswordManager:
    """Argon2id password hashing (argon2-cffi defaults)."""

    def __init__(self) -> None:
        self._hasher = PasswordHasher()

    def hash(self, password: str) -> str:
        """Hash a plaintext password for storage."""
        return self._hasher.hash(password)

    def verify(self, hashed: str, password: str) -> bool:
        """True when `password` matches `hashed`. Never raises on mismatch."""
        try:
            return self._hasher.verify(hashed, password)
        except (InvalidHashError, VerificationError):
            return False
