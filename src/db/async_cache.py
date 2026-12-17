# src/infrastructure/redis/pool.py
import logging

from redis.asyncio import ConnectionPool, Redis

logger = logging.getLogger(__name__)


class RedisPool:
    """Управление единым пулом соединений Redis"""

    def __init__(self, url: str, max_connections: int = 100):
        self._url = url
        self._max_connections = max_connections
        self._pool: ConnectionPool | None = None

    async def init(self) -> None:
        """Создать пул при старте приложения"""
        try:
            self._pool = ConnectionPool.from_url(
                self._url,
                decode_responses=True,
                max_connections=self._max_connections,
                socket_timeout=5,
                socket_connect_timeout=5,
            )
            # Проверяем соединение
            async with self.client() as redis:
                await redis.ping()
            logger.info("✅ Redis async pool initialized")
        except Exception as e:
            logger.error(f"❌ Failed to init Redis pool: {e}")
            raise

    async def close(self) -> None:
        """Закрыть пул при остановке приложения"""
        if self._pool:
            await self._pool.aclose()
            logger.info("🔌 Redis async pool closed")

    def client(self) -> Redis:
        """Получить клиент из пула (для использования в async with)"""
        if self._pool is None:
            raise RuntimeError("Redis pool not initialized. Call init() first.")
        return Redis(connection_pool=self._pool)
