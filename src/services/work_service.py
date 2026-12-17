from datetime import date

from fastapi import HTTPException

from src.schemas.items import WorkDayUpdate


class WorkService:
    async def get_week_schedule(self, week, uow, user_id):
        async with uow:
            return await uow.work_day.get_week_schedule(week, user_id)

    async def get_schedule_filter(self, uow, filters, date_filter=None):
        async with uow:
            return await uow.work_day.get_filtered(filters, date_filter or date.today())

    async def get_list_workdays_for_admin(self, uow, date_now, location_id):
        async with uow:
            return await uow.work_day.get_workdays_for_admin(date_now, location_id)

    async def add_employers_to_work(self, uow, workday, admin_id):
        return await self.add_list_workdays(uow, [workday])

    async def add_list_workdays(self, uow, workdays):
        if not 1 <= len(workdays) <= 1000:
            raise HTTPException(422, "Expected 1-1000 shifts")
        async with uow:
            ids = await uow.work_day.add_all([row.model_dump() for row in workdays])
            await uow.commit()
            return ids

    async def delete_work_day(self, uow, data, admin_id):
        async with uow:
            await uow.work_day.delete_one(id=data.id)
            await uow.commit()

    async def update_work_day(self, uow, id, request, admin_id):
        async with uow:
            from sqlalchemy import select

            from src.models.items import WorkDay

            previous = (
                await uow.session.execute(
                    select(WorkDay.employer_id)
                    .where(WorkDay.id == id)
                    .with_for_update()
                )
            ).scalar_one()
            if previous != request.old_employer_id:
                raise HTTPException(409, "Shift changed")
            data = WorkDayUpdate(
                location_id=request.location_id, employer_id=request.employer_id
            )
            result = await uow.work_day.update_shift_with_return_model(id, data)
            await uow.commit()
            return result
