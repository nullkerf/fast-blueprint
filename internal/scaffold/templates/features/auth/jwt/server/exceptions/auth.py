from typing import Any

from server.exceptions.base import ServerException


class InvalidCredentialsException(ServerException):
    """Username/password authentication failed."""


class TokenExpiredException(ServerException):
    """A presented token is past its expiry."""


class InvalidTokenException(ServerException):
    """A presented token is malformed, revoked, or otherwise unusable."""


class UserAlreadyExistsException(ServerException):
    """Registration collides with an existing username or email."""


class UserNotFoundException(ServerException):
    """No user row matches the given identifier."""


class AccountDisabledException(ServerException):
    """The account exists but has been disabled."""


class AdminAccessRequiredException(ServerException):
    """The authenticated user lacks the admin role."""
[[- if .Auth.EmailVerification ]]


class EmailNotVerifiedException(ServerException):
    """The account's email address has not been verified yet."""
[[- end ]]
[[- if .Auth.RefreshTokens ]]


class InvalidRefreshTokenException(ServerException):
    """The refresh token is missing, unknown, or revoked."""
[[- end ]]
[[- if .EmailFlows ]]


class InvalidValidationTokenException(ServerException):
    """The validation token is unknown, expired, or of the wrong type."""
[[- end ]]
[[- if .Auth.SignupGateWebhook ]]


class SignupGateUnavailableException(ServerException):
    """The signup gate webhook could not be reached; registration fails closed."""


class SignupNotAuthorizedException(ServerException):
    """The signup gate rejected this email address."""
[[- end ]]


AUTH_EXCEPTIONS: dict[type[ServerException], dict[str, Any]] = {
    InvalidCredentialsException: {
        "status_code": 401,
        "detail": {
            "message": "Invalid username or password.",
            "error_code": "invalid_credentials",
        },
        "headers": {"WWW-Authenticate": "Bearer"},
    },
    TokenExpiredException: {
        "status_code": 401,
        "detail": {
            "message": "The provided token has expired.",
            "error_code": "token_expired",
        },
    },
    InvalidTokenException: {
        "status_code": 401,
        "detail": {
            "message": "The provided token is invalid.",
            "error_code": "invalid_token",
        },
    },
    UserAlreadyExistsException: {
        "status_code": 409,
        "detail": {
            "message": "A user with this username or email already exists.",
            "error_code": "user_already_exists",
        },
    },
    UserNotFoundException: {
        "status_code": 404,
        "detail": {
            "message": "User not found.",
            "error_code": "user_not_found",
        },
    },
    AccountDisabledException: {
        "status_code": 403,
        "detail": {
            "message": "This account has been disabled.",
            "error_code": "account_disabled",
        },
    },
    AdminAccessRequiredException: {
        "status_code": 403,
        "detail": {
            "message": "Admin access is required for this operation.",
            "error_code": "admin_access_required",
        },
    },
[[- if .Auth.EmailVerification ]]
    EmailNotVerifiedException: {
        "status_code": 403,
        "detail": {
            "message": "Please verify your email address to activate your account.",
            "error_code": "email_not_verified",
        },
    },
[[- end ]]
[[- if .Auth.RefreshTokens ]]
    InvalidRefreshTokenException: {
        "status_code": 401,
        "detail": {
            "message": "The refresh token is invalid or has been revoked.",
            "error_code": "invalid_refresh_token",
        },
    },
[[- end ]]
[[- if .EmailFlows ]]
    InvalidValidationTokenException: {
        "status_code": 400,
        "detail": {
            "message": "This link is invalid or has expired. Please request a new one.",
            "error_code": "invalid_validation_token",
        },
    },
[[- end ]]
[[- if .Auth.SignupGateWebhook ]]
    SignupGateUnavailableException: {
        "status_code": 503,
        "detail": {
            "message": "Registration is temporarily unavailable. Please try again later.",
            "error_code": "signup_gate_unavailable",
        },
    },
    SignupNotAuthorizedException: {
        "status_code": 403,
        "detail": {
            "message": "This email address is not authorized to register.",
            "error_code": "signup_not_authorized",
        },
    },
[[- end ]]
}
