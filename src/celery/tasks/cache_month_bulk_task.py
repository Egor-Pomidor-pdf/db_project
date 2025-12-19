import json
from typing import List, Dict, Any

from src.celery.celery_app import app
from src.config import MSK
from src.db.cache import sync_redis_pool


@app.task(bind=True,max_retries=3)
def cache_month_bulk(
        self,
        year: int,
        month: int,
        location_id: int,
        workdays: List[Dict[str, Any]]
):
    """
    Массовое кэширование месяца через Redis Pipeline

    Используется при первой загрузке месяца (cache MISS).
    """
    if not workdays:
        return

    redis_client = sync_redis_pool.client()
    cache_key = f"schedule:{year}-{month:02d}:loc{location_id}"

    try:
        # Pipeline для батчинга команд
        pipeline = redis_client.pipeline(transaction=False)

        for workday in workdays:
            # Извлекаем день из даты
            work_date = workday.get('work_date')
            if isinstance(work_date, str): 
                day = int(work_date.split('-')[2])
            else:
                day = work_date.day

            employer_id = workday['employer_id']
            field = f"d{day:02d}:emp{employer_id}"

            pipeline.hset(
                cache_key,
                field,
                json.dumps(workday, default=str)
            )

        pipeline.expire(cache_key, 30 * 24 * 3600)

        pipeline.execute()

        from datetime import datetime
        meta_key = f"schedule:{year}-{month:02d}:loc{location_id}:meta"
        redis_client.setex(
            meta_key,
            30 * 24 * 3600,
            json.dumps({
                'total_count': len(workdays),
                'cached_at': datetime.now(MSK).isoformat()
            })
        )

        print(f"✅ Cached {len(workdays)} workdays for {cache_key}")

    except Exception as e:
        print(f"❌ Bulk cache failed: {e}")
        self.retry(countdown=60)
        raise