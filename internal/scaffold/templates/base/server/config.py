from functools import lru_cache

from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", extra="ignore")

    PROJECT_NAME: str = "[[ .ProjectSlug ]]"
    PROJECT_TITLE: str = "[[ .ProjectTitle ]]"
    API_PREFIX: str = "/api/v1"
    FASTAPI_ENV: str = "development"
    HOST: str = "0.0.0.0"  # bind on all interfaces (container-friendly)
    PORT: int = 8000
    ALLOWED_ORIGINS: list[str] = ["http://localhost:5173", "http://localhost:3000"]
    ALLOWED_HOSTS: list[str] = ["*"]
[[- if .HasDB ]]

    DATABASE_URL: str
[[- end ]]
[[- if .Cache.Redis ]]

    REDIS_URL: str = "redis://localhost:6379/0"
    CACHE_EXPIRATION_TIME: int = 3600
[[- end ]]
[[- if .APIKey ]]

    API_KEY: str
[[- end ]]
[[- if .JWT ]]

    AUTH_SECRET: str
    ALGORITHM: str = "HS256"
    ACCESS_TOKEN_EXPIRE_MINUTES: int = 60
[[- if .Auth.RefreshTokens ]]
    REFRESH_TOKEN_EXPIRE_MINUTES: int = 60 * 24 * 7
[[- end ]]
[[- if .Auth.EmailVerification ]]
    VERIFICATION_TOKEN_EXPIRE_MINUTES: int = 60
[[- end ]]
[[- if .Auth.PasswordReset ]]
    PASSWORD_RESET_TOKEN_EXPIRE_MINUTES: int = 60 * 24
[[- end ]]
[[- if .EmailFlows ]]
    FRONTEND_URL: str = "http://localhost:5173"
[[- end ]]
[[- if .Auth.SignupGateWebhook ]]

    # Signup gate: external allow/deny webhook consulted before registration.
    # Leave empty to disable the gate entirely (no-op).
    SIGNUP_GATE_URL: str = ""
    SIGNUP_GATE_API_KEY: str = ""
    SIGNUP_GATE_TIMEOUT: float = 10.0
[[- end ]]
[[- end ]]
[[- if .Email.Enabled ]]

    MAIL_USERNAME: str = ""
    MAIL_PASSWORD: str = ""
    MAIL_FROM: str = "noreply@example.com"
    MAIL_PORT: int = 587
    MAIL_SERVER: str = ""
    MAIL_STARTTLS: bool = True
    MAIL_SSL_TLS: bool = False
    USE_CREDENTIALS: bool = True
[[- end ]]

    @property
    def is_development(self) -> bool:
        return self.FASTAPI_ENV == "development"

    @property
    def is_production(self) -> bool:
        return self.FASTAPI_ENV == "production"

    @property
    def is_test(self) -> bool:
        return self.FASTAPI_ENV == "test"


@lru_cache
def get_settings() -> Settings:
    return Settings()


settings = get_settings()
