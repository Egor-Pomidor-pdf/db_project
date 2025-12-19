from typing import Optional, List
from src.data.unitofwork import IUnitOfWork
from src.db.async_cache import  RedisPool
from src.dto.schedule import WorkDayUpdateRequest
from src.db_logs.loggers.schedule_logger import ScheduleLogger
from src.repositories.cache.schedule_cache_repository import ScheduleCacheRepository
from src.schemas.items import WorkDayFilter, WorkDayUpdate

from src.schemas.work_day import WorkDayCreate, WorkDayDelete
from datetime import date
from redis.asyncio import ConnectionError
from src.celery.tasks.cache_month_bulk_task import cache_month_bulk


class WorkService:
    def __init__(self,pool:RedisPool):
        self._cache = ScheduleCacheRepository(pool)

    async def get_week_schedule(self, week: date, uow: IUnitOfWork, user_id: int):
        async with uow:
            res = await uow.work_day.get_week_schedule(week, user_id)
            return res

    async def get_schedule_filter(self, uow: IUnitOfWork, filters: WorkDayFilter,
                                  date_filter: Optional[date] = None,
                                  ):
        year = date_filter.year if date_filter else date.today().year
        month = date_filter.month if date_filter else date.today().month
        location_id = filters.location_id
        key = f"schedule:{year}-{month}:{location_id}"
        try:
            cached_data = await self._cache.get_month(
                year=year, month=month, location_id=location_id
            )
            if cached_data:
                print(f"Cache hit for {key}")
                return cached_data
        except ConnectionError as e:
            print(f"Redis connection error: {e}")
        async with uow:
            schedule = await uow.work_day.get_filtered(filters=filters, month_date=date_filter)
            data = [x.model_dump() for x in schedule]
            cache_month_bulk.delay(year, month, location_id, data)
            return schedule

    async def get_list_workdays_for_admin(self, uow: IUnitOfWork, date_now: date, location_id: int):
        async with uow:
            res = await uow.work_day.get_workdays_for_admin(date=date_now, location_id=location_id)
            return res

    async def add_employers_to_work(self, uow: IUnitOfWork, workday: WorkDayCreate, admin_id: int):
        async with uow:
            await ScheduleLogger(admin_id, uow).log_for_create(workday)
            workday_read = await uow.work_day.add_shift_with_return_model(workday)
            await self._cache.set_workday(workday.location_id,workday_read)
            await uow.commit()


    async def add_list_workdays(self, uow: IUnitOfWork, workdays: List[WorkDayCreate]):
        data = [x.model_dump() for x in workdays]
        async with uow:
            await uow.work_day.add_all(data_list=data)
            await uow.commit()

    async def delete_work_day(self, uow: IUnitOfWork, data:WorkDayDelete, admin_id: int):
        async with uow:
            await ScheduleLogger(admin_id, uow).log_for_delete(data.id)
            await uow.work_day.delete_one(id=data.id)
            await self._cache.delete_workday(
                data.work_date.year,
                data.work_date.month,
                data.work_date.day,
                data.location_id,
                data.employer_id,
            )
            await uow.commit()

    async def update_work_day(self, uow: IUnitOfWork, id: int, request: WorkDayUpdateRequest, admin_id: int):
        data = WorkDayUpdate(
            location_id=request.location_id,
            employer_id=request.employer_id,
        )
        async with (uow):
            await ScheduleLogger(admin_id, uow).log_for_update(id, data)
            workday = await uow.work_day.update_shift_with_return_model(id, data)
            await self._cache.update_workday(workday.work_date,request.old_employer_id,workday)
            await uow.commit()
