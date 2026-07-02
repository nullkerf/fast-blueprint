from fastapi_mail import ConnectionConfig, FastMail, MessageSchema, MessageType
from pydantic import SecretStr

from server.config import settings


def _connection_config() -> ConnectionConfig:
    return ConnectionConfig(
        MAIL_USERNAME=settings.MAIL_USERNAME,
        MAIL_PASSWORD=SecretStr(settings.MAIL_PASSWORD),
        MAIL_FROM=settings.MAIL_FROM,
        MAIL_PORT=settings.MAIL_PORT,
        MAIL_SERVER=settings.MAIL_SERVER,
        MAIL_STARTTLS=settings.MAIL_STARTTLS,
        MAIL_SSL_TLS=settings.MAIL_SSL_TLS,
        USE_CREDENTIALS=settings.USE_CREDENTIALS,
        # Suppress real SMTP traffic in the test environment.
        SUPPRESS_SEND=1 if settings.is_test else 0,
    )


class EmailService:
    """Transactional email over SMTP via fastapi-mail."""

    def __init__(self) -> None:
        self._mail = FastMail(_connection_config())

    async def send(self, recipient: str, subject: str, html_body: str) -> None:
        """Send a single HTML email."""
        # model_validate keeps this compatible with fastapi-mail's recipient
        # typing across versions (EmailStr vs NameEmail); validation is identical.
        message = MessageSchema.model_validate(
            {
                "subject": subject,
                "recipients": [recipient],
                "body": html_body,
                "subtype": MessageType.html,
            }
        )
        await self._mail.send_message(message)
[[- if and .JWT .Auth.EmailVerification ]]

    async def send_verification_email(self, email: str, token: str) -> None:
        """Send the account-activation link for a freshly registered user."""
        link = f"{settings.FRONTEND_URL}/activate/{token}"
        await self.send(
            recipient=email,
            subject=f"Activate your {settings.PROJECT_TITLE} account",
            html_body=(
                "<p>Welcome! Please confirm your email address to activate your account.</p>"
                f'<p><a href="{link}">Activate my account</a></p>'
                f"<p>If the button does not work, copy this link: {link}</p>"
            ),
        )
[[- end ]]
[[- if and .JWT .Auth.PasswordReset ]]

    async def send_password_reset_email(self, email: str, token: str) -> None:
        """Send a password-reset link."""
        link = f"{settings.FRONTEND_URL}/reset-password/{token}"
        await self.send(
            recipient=email,
            subject=f"Reset your {settings.PROJECT_TITLE} password",
            html_body=(
                "<p>We received a request to reset your password.</p>"
                f'<p><a href="{link}">Choose a new password</a></p>'
                "<p>If you did not request this, you can safely ignore this email.</p>"
            ),
        )
[[- end ]]
