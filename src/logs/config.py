import logging
from contextvars import ContextVar
from typing import Any

import structlog

request_context: ContextVar[dict[str, Any]] = ContextVar("request_context", default={})


def add_request_context(logger, method_name, event_dict):
    """
    Processor: добавляет данные из contextvars в каждый лог
    (аналог slog.With() в Go)
    """
    ctx = request_context.get({})
    event_dict.update(ctx)
    return event_dict


def configure_logging(env: str = "prod"):
    """
    Конфигурация structlog (аналог slog.New() в Go)
    """
    processors = [
        structlog.contextvars.merge_contextvars,
        structlog.stdlib.add_log_level,
        structlog.stdlib.add_logger_name,
        structlog.processors.TimeStamper(fmt="iso"),
        structlog.processors.StackInfoRenderer(),
        add_request_context,
    ]

    if env == "prod":
        # JSON для ELK/Loki
        processors.append(structlog.processors.JSONRenderer())
    else:
        # Красивый вывод для разработки
        processors.append(structlog.dev.ConsoleRenderer())

    structlog.configure(
        processors=processors,
        wrapper_class=structlog.make_filtering_bound_logger(logging.INFO),
        context_class=dict,
        logger_factory=structlog.stdlib.LoggerFactory(),
        cache_logger_on_first_use=True,
    )

    logging.basicConfig(
        format="%(message)s",
        level=logging.INFO,
        handlers=[logging.StreamHandler()],
    )
