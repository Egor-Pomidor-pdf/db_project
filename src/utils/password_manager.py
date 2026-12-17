import os
import secrets

from fastapi import HTTPException, Request
from fastapi_mail import FastMail, MessageSchema
from redis.asyncio import Redis

from src.smtp_config import mail_conf


class PasswordManager:
    def __init__(self, redis: Redis):
        self.redis = redis

    async def save_code_and_send(self, request: Request, email: str):
        # Генерация 6-значного кода
        token = secrets.token_urlsafe(32)
        # Сохраняем код в Redis
        await self.redis.setex(
            f"password_reset:{token}",
            3600,
            email,
        )
        base = os.getenv("RESET_URL")
        reset_link = (
            base + "?token=" + token
            if base
            else "POST /auth/reset-password (http://localhost:8000/docs) token = "
            + token
        )

        # Отправка email с кодом
        message = MessageSchema(
            subject="Ссылка сброса для пароля",
            recipients=[email],
            body=f"Ваша ссылка для сброса пароля: {reset_link}",
            subtype="plain",
        )

        fm = FastMail(mail_conf)
        await fm.send_message(message)

    async def verify_reset_token(self, token: str):
        email = await self.redis.get(f"password_reset:{token}")
        if not email:
            raise HTTPException(
                status_code=400, detail="Недействительная или устаревшая ссылка"
            )

        return email

    async def clear_redis(self, token):
        email = await self.redis.getdel(f"password_reset:{token}")
        if not email:
            raise HTTPException(400, "Expired link")
        return email
