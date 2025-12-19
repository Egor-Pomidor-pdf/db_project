# src/middlewares/logging_middleware.py
import uuid
import time
from fastapi import Request
from starlette.middleware.base import BaseHTTPMiddleware
from structlog import get_logger

from src.logs.config import request_context

logger = get_logger(__name__)


class LoggingMiddleware(BaseHTTPMiddleware):
    """
    Middleware для добавления request_id, user_id, latency в логи
    (аналог Go middleware с context enrichment)
    """

    async def dispatch(self, request: Request, call_next):
        # Генерируем request_id (или берём из заголовка X-Request-ID)
        request_id = request.headers.get("X-Request-ID", str(uuid.uuid4()))

        # Извлекаем user_id из токена (если есть)
        user_id = None
        if hasattr(request.state, "user"):
            # Если user — объект TokenData
            if hasattr(request.state.user, "id"):
                user_id = request.state.user.id
            # Если user — dict
            elif isinstance(request.state.user, dict):
                user_id = request.state.user.get("user_id")

        # Контекст для всех логов в этом запросе
        ctx = {
            "request_id": request_id,
            "method": request.method,
            "path": request.url.path,
            "client_ip": request.client.host if request.client else None,
        }

        if user_id:
            ctx["user_id"] = user_id

        request_context.set(ctx)  # ← сохраняем в contextvars

        # Логируем начало запроса
        logger.info("request_started")

        start_time = time.time()

        try:
            response = await call_next(request)
            latency = time.time() - start_time
            status_code = response.status_code

            # Определяем уровень логирования по статус-коду
            log_data = {
                "status_code": status_code,
                "latency_ms": round(latency * 1000, 2)
            }

            if 200 <= status_code < 300:
                # 2xx — успешный запрос
                logger.info("request_completed", **log_data)

            elif status_code == 401:
                # 401 — ожидаемая ошибка аутентификации (info/warning)
                logger.info("request_unauthorized", **log_data)

            elif status_code == 403:
                # 403 — ожидаемая ошибка авторизации
                logger.warning("request_forbidden", **log_data)

            elif status_code == 404:
                # 404 — не найдено (может быть warning или info)
                logger.warning("request_not_found", **log_data)

            elif 400 <= status_code < 500:
                # Остальные 4xx — клиентские ошибки (warning)
                logger.warning(
                    "request_client_error",
                    **log_data
                )

            else:
                # 5xx — серверные ошибки (error)
                logger.error(
                    "request_server_error",
                    **log_data
                )

            # Добавляем request_id в заголовки ответа
            response.headers["X-Request-ID"] = request_id

            return response

        except Exception as e:
            latency = time.time() - start_time

            # Необработанное исключение — всегда error
            logger.error(
                "request_failed",
                error=str(e),
                error_type=type(e).__name__,
                latency_ms=round(latency * 1000, 2),
                exc_info=True  # ← добавит полный traceback
            )
            raise

        finally:
            # Очищаем контекст после запроса
            request_context.set({})
