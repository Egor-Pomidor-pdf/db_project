from typing import Annotated

from fastapi import Depends
from starlette.requests import Request

from src.app_state import AppState
from src.data.unitofwork import IUnitOfWork, UnitOfWork
from src.db.async_cache import RedisPool

UOWDep = Annotated[IUnitOfWork, Depends(UnitOfWork)]


def get_redis_pool(request: Request) -> RedisPool:
    state: AppState = request.app.state
    return state.redis_pool
