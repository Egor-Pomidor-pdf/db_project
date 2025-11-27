from celery import Celery, signals
from celery.schedules import crontab

from src.config import REDIS_URL
from src.db.cache import init_sync_redis, close_sync_redis

app = Celery(
    'celery_app',
    broker=REDIS_URL,
    backend=REDIS_URL,
    include=[
        'src.celery.tasks.redis_update_task',
        'src.celery.tasks.bot_send_task',
        'src.celery.tasks.delete_scheduler_task',
        'src.celery.tasks.delete_logs_task',

    ]
)

app.conf.update(
    task_serializer='json',
    result_serializer='json',
    timezone='UTC',
    enable_utc=True,
    worker_concurrency=8,
    task_default_queue='default',
    broker_transport_options={'visibility_timeout': 3600},

    beat_schedule={
        # Очистка расписаний - 1 число каждого месяца в 3:00
        'delete-old-schedules-monthly': {
            'task': 'src.celery.tasks.delete_scheduler_task',
            'schedule': crontab(day_of_month=1, hour=3, minute=0),
            'options': {'queue': 'cleanup'}
        },

        # Очистка логов - 1 число каждого месяца в 4:00
        'delete-old-logs-monthly': {
            'task': 'src.celery.tasks.delete_logs_task',
            'schedule': crontab(day_of_month=1, hour=4, minute=0),
            'options': {'queue': 'cleanup'}
        },
    }
)

@signals.worker_process_init.connect
def worker_init(**kwargs):
    init_sync_redis()


@signals.worker_process_shutdown.connect
def worker_shutdown(**kwargs):
    close_sync_redis()
