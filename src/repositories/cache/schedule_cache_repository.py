# src/infrastructure/redis/schedule_cache.py
import json
from datetime import date
from typing import Optional, Dict, Any, List

from src.config import MSK
from src.db.async_cache import RedisPool
from src.schemas.items import WorkDayRead, WorkDayUpdate
from src.schemas.work_day import WorkDayCreate


class ScheduleCacheRepository:
    """Репозиторий кэша расписания (infrastructure layer)"""

    def __init__(self, pool: RedisPool, ttl: int = 30 * 24 * 3600):
        self._pool = pool
        self.ttl = ttl

    def _get_month_key(self, year: int, month: int, location_id: int) -> str:
        return f"schedule:{year}-{month:02d}:loc{location_id}"

    def _get_day_field(self, day: int, employer_id: int) -> str:
        return f"d{day:02d}:emp{employer_id}"

    def _get_metadata_key(self, year: int, month: int, location_id: int) -> str:
        return f"schedule:{year}-{month:02d}:loc{location_id}:meta"

    async def get_workday(
            self,
            year: int,
            month: int,
            day: int,
            location_id: int,
            employer_id: int
    ) -> Optional[Dict[str, Any]]:
        try:
            cache_key = self._get_month_key(year, month, location_id)
            field = self._get_day_field(day, employer_id)

            async with self._pool.client() as redis:
                cached = await redis.hget(cache_key, field)

            return json.loads(cached) if cached else None

        except Exception as e:
            print(f"⚠️ Cache read error: {e}")
            return None

    async def get_month(
            self,
            year: int,
            month: int,
            location_id: int
    ) -> Optional[List[Dict[str, Any]]]:
        try:
            cache_key = self._get_month_key(year, month, location_id)

            async with self._pool.client() as redis:
                cached_data = await redis.hgetall(cache_key)

            if not cached_data:
                return None

            workdays = [
                json.loads(value)
                for field, value in cached_data.items()
                if (field if isinstance(field, str) else field.decode()).startswith('d')
            ]

            return workdays if workdays else None

        except Exception as e:
            print(f"⚠️ Cache read error: {e}")
            return None

    async def exists(self, year: int, month: int, location_id: int) -> bool:
        try:
            cache_key = self._get_month_key(year, month, location_id)
            async with self._pool.client() as redis:
                return await redis.exists(cache_key) > 0
        except Exception as e:
            print(f"⚠️ Cache exists check error: {e}")
            return False

    async def delete_workday(
            self,
            year: int,
            month: int,
            day: int,
            location_id: int,
            employer_id: int
    ) -> bool:
        try:
            cache_key = self._get_month_key(year, month, location_id)
            field = self._get_day_field(day, employer_id)

            async with self._pool.client() as redis:
                await redis.hdel(cache_key, field)
            return True

        except Exception as e:
            print(f"⚠️ Cache delete error: {e}")
            return False

    async def set_workday(self, location_id:int,workday: WorkDayRead) -> bool:
        try:
            year = workday.work_date.year
            month = workday.work_date.month
            day = workday.work_date.day
            employer_id = workday.employer_id

            cache_key = self._get_month_key(year, month, location_id)
            field = self._get_day_field(day, employer_id)

            workday_dict = workday.model_dump()
            workday_dict["location_id"] = location_id
            if isinstance(workday_dict.get('work_date'), date):
                workday_dict['work_date'] = workday_dict['work_date'].isoformat()

            workday_json = json.dumps(workday_dict, ensure_ascii=False, default=str)

            async with self._pool.client() as redis:
                await redis.hset(cache_key, field, workday_json)
                await redis.expire(cache_key, self.ttl)

            return True

        except Exception as e:
            print(f"⚠️ Cache write error: {e}")
            return False

    async def update_workday(
            self,
            work_date: date,
            old_employer_id: int,
            workday_data: WorkDayRead
    ) -> bool:
        try:
            year = work_date.year
            month = work_date.month
            day = work_date.day

            cache_key = self._get_month_key(year, month, workday_data.location_id)
            old_field = self._get_day_field(day, old_employer_id)
            new_field = self._get_day_field(day, workday_data.employer_id)

            workday_dict = workday_data.model_dump()
            if isinstance(workday_dict.get('work_date'), date):
                workday_dict['work_date'] = workday_dict['work_date'].isoformat()

            workday_json = json.dumps(workday_dict, ensure_ascii=False)

            async with self._pool.client() as redis:
                await redis.hdel(cache_key, old_field)
                await redis.hset(cache_key, new_field, workday_json)
                await redis.expire(cache_key, self.ttl)

            return True

        except Exception as e:
            print(f"⚠️ Cache update error: {e}")
            return False

    async def set_metadata(
            self,
            year: int,
            month: int,
            location_id: int,
            total_count: int,
            cached_at: Optional[str] = None
    ) -> bool:
        try:
            from datetime import datetime

            meta_key = self._get_metadata_key(year, month, location_id)
            metadata = {
                'total_count': total_count,
                'cached_at': cached_at or datetime.now(MSK).isoformat(),
                'year': year,
                'month': month,
                'location_id': location_id
            }

            async with self._pool.client() as redis:
                await redis.setex(meta_key, self.ttl, json.dumps(metadata))

            return True

        except Exception as e:
            print(f"⚠️ Metadata write error: {e}")
            return False

    async def get_metadata(
            self,
            year: int,
            month: int,
            location_id: int
    ) -> Optional[Dict[str, Any]]:
        try:
            meta_key = self._get_metadata_key(year, month, location_id)

            async with self._pool.client() as redis:
                cached = await redis.get(meta_key)

            return json.loads(cached) if cached else None

        except Exception as e:
            print(f"⚠️ Metadata read error: {e}")
            return None
