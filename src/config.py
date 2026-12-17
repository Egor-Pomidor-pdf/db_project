import os
from datetime import timedelta, timezone
from typing import Literal

from dotenv import load_dotenv
from pydantic_settings import BaseSettings

load_dotenv()

DB_HOST = os.environ.get("DB_HOST")
DB_PORT = os.environ.get("DB_PORT")
DB_NAME = os.environ.get("DB_NAME")
DB_USER = os.environ.get("DB_USER")
DB_PASS = os.environ.get("DB_PASS")

SECRET_KEY = os.environ.get("SECRET_KEY")
REFRESH_SECRET_KEY = os.environ.get("REFRESH_SECRET_KEY")

MAIL_USERNAME = os.environ.get("MAIL_USERNAME")
MAIL_PASSWORD = os.environ.get("MAIL_PASSWORD")
MAIL_FROM = os.environ.get("MAIL_FROM")
MAIL_PORT = int(os.environ.get("MAIL_PORT", "587"))
MAIL_SERVER = os.environ.get("MAIL_SERVER")
MAIL_FROM_NAME = os.environ.get("MAIL_FROM_NAME", "Futura")
MAIL_STARTTLS = os.environ.get("MAIL_STARTTLS", "True") == "True"
MAIL_SSL_TLS = os.environ.get("MAIL_SSL_TLS", "False") == "True"
USE_CREDENTIALS = os.environ.get("USE_CREDENTIALS", "True") == "True"
VALIDATE_CERTS = os.environ.get("VALIDATE_CERTS", "True") == "True"

VERIFICATION_CODE_TTL = 600

REDIS_URL = os.environ.get("REDIS_URL", "redis://redis:6379/0")
BOT_URL = os.environ.get("BOT_URL")

MSK = timezone(timedelta(hours=3))


class Settings(BaseSettings):
    # Cookie настройки
    COOKIE_SECURE: bool = True  # В production обязательно True (HTTPS)
    COOKIE_SAMESITE: Literal["lax", "strict", "none"] = "lax"
    COOKIE_DOMAIN: str | None = None  # ".yourdomain.com" для поддоменов

    # CORS
    CORS_ORIGINS: list = [
        "http://localhost:3000",
        "http://localhost:5173",
        "https://futura-employees.ru",
        "https://www.futura-employees.ru",
    ]


settings = Settings()


def database_url(migrate=False, asynchronous=False):
    from sqlalchemy import URL

    return URL.create(
        "postgresql+asyncpg" if asynchronous else "postgresql+psycopg2",
        username=os.getenv("MIGRATION_USER") if migrate else DB_USER,
        password=os.getenv("MIGRATION_PASS") if migrate else DB_PASS,
        host=DB_HOST,
        port=int(DB_PORT or 5432),
        database=DB_NAME,
    )
