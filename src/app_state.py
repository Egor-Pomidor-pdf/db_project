from pydantic import BaseModel

from src.db.async_cache import RedisPool


class AppState(BaseModel):
    """Typed state для FastAPI"""

    model_config = {"arbitrary_types_allowed": True}

    redis_pool: RedisPool
