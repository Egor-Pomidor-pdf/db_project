from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from src.api.auth import router as auth_router
from src.api.employers import router as employer_router
from src.api.workday import router as workday_router
from src.api.events import router as event_router
from src.api.card import router as product_router
from src.api.residents import router as residents_router
from src.api.locations import router as location_router
from src.api.logs import router as logs_router
from src.api.files import router as files_router
from src.app_state import AppState
from src.config import REDIS_URL
from src.db.async_cache import RedisPool
from src.middlewares.token_validator import TokenValidationMiddleware
from src.middlewares.admin_cheker import AdminRoleMiddleware

redis_pool = RedisPool(REDIS_URL, max_connections=100)

@asynccontextmanager
async def lifespan(app: FastAPI):
    # Startup
    await redis_pool.init()
    app.state.redis_pool = redis_pool

    yield

    # Shutdown
    await redis_pool.close()
app = FastAPI(lifespan=lifespan)
app.state = AppState(redis_pool=redis_pool)


app.add_middleware(AdminRoleMiddleware)
app.add_middleware(TokenValidationMiddleware)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["http://localhost:5173","https://futura-employees.ru","https://www.futura-employees.ru"],  # Разрешить все источники (замените на конкретный домен для безопасности)
    allow_credentials=True,
    allow_methods=["*"],  # Разрешить все методы
    allow_headers=["*"],  # Разрешить все заголовки
)
app.include_router(auth_router)
app.include_router(employer_router)
app.include_router(workday_router)

app.include_router(event_router)
app.include_router(product_router)
app.include_router(residents_router)

app.include_router(location_router)

app.include_router(files_router)

app.include_router(logs_router)

@app.get("/favicon.ico")
async def favicon():
    return {}