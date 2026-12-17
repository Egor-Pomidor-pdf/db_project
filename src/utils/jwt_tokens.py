from datetime import UTC, datetime, timedelta
from typing import Annotated
from uuid import uuid4

import bcrypt
from fastapi import Depends, HTTPException, Request, Response
from fastapi.security import OAuth2PasswordBearer
from jose import JWTError, jwt
from pydantic import BaseModel
from redis.asyncio import Redis

from src.api.dependses import UOWDep
from src.config import REFRESH_SECRET_KEY, SECRET_KEY, settings

ALGORITHM = "HS256"
REFRESH_TOKEN_COOKIE_NAME = "refresh_token"
oauth2_bearer = OAuth2PasswordBearer(tokenUrl="/auth/token")


class Token(BaseModel):
    access_token: str
    token_type: str = "bearer"
    status: bool = True


class TokenData(BaseModel):
    id: str
    is_admin: bool


def hash_password(password):
    if not 12 <= len(password.encode()) <= 72:
        raise HTTPException(422, "Пароль должен содержать от 12 до 72 байт")
    return bcrypt.hashpw(password.encode(), bcrypt.gensalt()).decode()


def matches(password, hashed):
    return (
        hashed.startswith(("$2a$", "$2b$", "$2y$"))
        and len(password.encode()) <= 72
        and bcrypt.checkpw(password.encode(), hashed.encode())
    )


def create_tokens(user, response):
    def issue(kind, key, minutes):
        now = datetime.now(UTC)
        return jwt.encode(
            dict(
                sub=str(user.id),
                type=kind,
                jti=str(uuid4()),
                ver=user.session_version,
                iat=now,
                exp=now + timedelta(minutes=minutes),
            ),
            key,
            algorithm=ALGORITHM,
        )

    response.set_cookie(
        REFRESH_TOKEN_COOKIE_NAME,
        issue("refresh", REFRESH_SECRET_KEY, 10080),
        httponly=True,
        secure=settings.COOKIE_SECURE,
        samesite=settings.COOKIE_SAMESITE,
        max_age=604800,
    )
    return Token(access_token=issue("access", SECRET_KEY, 15))


async def validate(token, kind, uow, redis: Redis | None = None):
    try:
        data = jwt.decode(
            token or "",
            SECRET_KEY if kind == "access" else REFRESH_SECRET_KEY,
            algorithms=[ALGORITHM],
        )
        if data["type"] != kind:
            raise ValueError
        async with uow:
            user = await uow.employers.valid_employer(id=int(data["sub"]))
        if not user or user.session_version != data["ver"]:
            raise ValueError
        if redis is not None and not await redis.set(
            "used:" + data["jti"], "1", ex=604800, nx=True
        ):
            raise ValueError
        return user
    except (JWTError, ValueError, KeyError, TypeError):
        raise HTTPException(401, "Недействительный токен")


async def get_current_user(
    uow: UOWDep, token: str = Depends(oauth2_bearer)
) -> TokenData:
    user = await validate(token, "access", uow)
    uow.actor_id = user.id
    return TokenData(id=str(user.id), is_admin=user.is_admin)


user_dep = Annotated[TokenData, Depends(get_current_user)]


async def get_current_admin(user: user_dep):
    if not user.is_admin:
        raise HTTPException(403, "Нужны права администратора")
    return user


async def refresh_tokens(request: Request, response: Response, uow):
    async with request.app.state.redis_pool.client() as redis:
        user = await validate(
            request.cookies.get(REFRESH_TOKEN_COOKIE_NAME), "refresh", uow, redis
        )
    return create_tokens(user, response)
