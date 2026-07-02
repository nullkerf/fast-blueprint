from server.services.email.service import EmailService


def get_email_service() -> EmailService:
    """FastAPI dependency factory for the SMTP email service."""
    return EmailService()
