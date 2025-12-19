# src/infrastructure/celery/redis_client.py
import logging
from redis import Redis, ConnectionPool
from redis.exceptions import ConnectionError

from src.config import REDIS_URL

logger = logging.getLogger(__name__)


class SyncRedisPool:
    """Синхронный пул для Celery workers"""

    def __init__(self, url: str, max_connections: int = 50):
        self._url = url
        self._max_connections = max_connections
        self._pool: ConnectionPool | None = None

    def init(self) -> None:
        """Создать sync пул (вызывать в worker_process_init)"""
        try:
            self._pool = ConnectionPool.from_url(
                self._url,
                decode_responses=True,
                max_connections=self._max_connections,
                socket_timeout=5,
                socket_connect_timeout=5,
            )
            with self.client() as redis:
                redis.ping()
            logger.info("✅ Sync Redis pool initialized (Celery)")
        except ConnectionError as e:
            logger.error(f"❌ Failed to init sync Redis: {e}")
            raise

    def close(self) -> None:
        if self._pool:
            self._pool.disconnect()
            logger.info("🔌 Sync Redis pool closed")

    def client(self) -> Redis:
        if self._pool is None:
            raise RuntimeError("Sync Redis pool not initialized")
        return Redis(connection_pool=self._pool)


# Глобальный экземпляр для Celery
sync_redis_pool = SyncRedisPool(REDIS_URL)
