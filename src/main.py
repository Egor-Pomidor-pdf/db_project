from contextlib import asynccontextmanager

from fastapi import Depends, FastAPI, Request
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse
from redis.exceptions import RedisError
from sqlalchemy.exc import DBAPIError, NoResultFound

from src.api import (
    auth,
    card,
    employers,
    events,
    files,
    locations,
    logs,
    reports,
    residents,
    workday,
)
from src.config import REDIS_URL, REFRESH_SECRET_KEY, SECRET_KEY, settings
from src.db.async_cache import RedisPool
from src.db.database import engine
from src.logs.config import configure_logging
from src.middlewares.logging_middleware import LoggingMiddleware
from src.utils.jwt_tokens import get_current_admin, get_current_user


@asynccontextmanager
async def lifespan(app):
    if (
        not SECRET_KEY
        or not REFRESH_SECRET_KEY
        or SECRET_KEY == REFRESH_SECRET_KEY
        or min(len(SECRET_KEY), len(REFRESH_SECRET_KEY)) < 32
    ):
        raise RuntimeError(
            "Two distinct JWT secrets of at least 32 characters required"
        )
    configure_logging()
    pool = RedisPool(REDIS_URL)
    await pool.init()
    app.state.redis_pool = pool
    try:
        yield
    finally:
        await pool.close()
        await engine.dispose()


app = FastAPI(title="Futura CRM", lifespan=lifespan)
app.add_middleware(LoggingMiddleware)
app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.CORS_ORIGINS,
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


@app.exception_handler(DBAPIError)
async def db_error(request: Request, error):
    state = getattr(error.orig, "sqlstate", "")
    messages = {
        "P1005": "Archived record",
        "P1001": "Запись закрыта или событие началось",
        "P1002": "Мест нет",
        "P1003": "Пропуск недействителен или уже использован",
        "P1004": "Есть активные регистрации",
        "23505": "Дубликат записи",
        "23503": "Нарушена связь записей",
        "P0002": "Запись не найдена",
        "23514": "Нарушено ограничение",
        "23502": "Обязательное поле",
        "40001": "Повторите операцию",
        "40P01": "Повторите операцию",
    }
    status = (
        404
        if state == "P0002"
        else 422
        if state in ("23514", "23502", "22003")
        else 409
        if state in messages
        else 503
    )
    return JSONResponse(
        {"detail": messages.get(state, "Ошибка БД")}, status_code=status
    )


@app.exception_handler(NoResultFound)
async def missing(request, error):
    return JSONResponse({"detail": "Запись не найдена"}, status_code=404)


@app.exception_handler(RedisError)
async def redis_error(request, error):
    return JSONResponse({"detail": "Redis временно недоступен"}, status_code=503)


app.include_router(auth.router)
for module in (employers, events, card, residents, workday, locations, files, reports):
    app.include_router(module.router, dependencies=[Depends(get_current_user)])
app.include_router(logs.router, dependencies=[Depends(get_current_admin)])


@app.get("/health")
async def health():
    from sqlalchemy import text

    async with engine.connect() as conn:
        await conn.execute(text("SELECT 1 FROM events LIMIT 1"))
    return {"status": "ok"}
