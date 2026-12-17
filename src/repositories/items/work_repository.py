from datetime import date, timedelta

from sqlalchemy import select
from sqlalchemy.orm import joinedload, selectinload

from src.data.repository import SQLAlchemyRepository
from src.models.items import WorkDay
from src.models.peoples import Employer
from src.schemas.items import WorkDayFilter, WorkDayRead, WorkDayUpdate


class WorkRepository(SQLAlchemyRepository):
    model = WorkDay

    async def get_workdays_for_admin(self, date: date, location_id: int):

        stmt = (
            select(WorkDay)
            .options(
                selectinload(WorkDay.employer),
            )
            .where(WorkDay.work_date == date, WorkDay.location_id == location_id)
        )
        result = await self.session.execute(stmt)
        res_ready = [row[0].to_read_model() for row in result.all()]
        return res_ready

    async def update_shift_with_return_model(
        self, workday_id: int, update_data: WorkDayUpdate
    ) -> WorkDayRead:
        """
        Обновляет смену и возвращает WorkDayRead с актуальными данными

        Args:
            workday_id: ID смены для обновления
            update_data: Данные для обновления (Pydantic модель)

        Returns:
            WorkDayRead с обновлёнными данными и связанным Employer

        Raises:
            ValueError: если смена не найдена
        """
        # 1. Загружаем существующий объект
        workday = await self.session.get(WorkDay, workday_id)

        if not workday:
            from sqlalchemy.exc import NoResultFound

            raise NoResultFound

        # 2. Обновляем поля
        update_dict = update_data.model_dump(
            exclude_unset=True
        )  # только заполненные поля

        for field, value in update_dict.items():
            setattr(workday, field, value)

        # 3. Flush — выполняет UPDATE
        await self.session.flush()

        # 4. Refresh с загрузкой employer (на случай если employer_id изменился)
        await self.session.refresh(workday, attribute_names=["employer"])

        return workday.to_read_model()

    async def get_filtered(self, filters: WorkDayFilter, month_date: date):
        """
        Получает рабочие дни за указанный месяц с фильтрацией
        """
        year = month_date.year
        month = month_date.month
        first_day = date(year, month, 1)
        last_day = (
            date(year, month + 1, 1) - timedelta(days=1)
            if month != 12
            else date(year, 12, 31)
        )

        stmt = (
            select(WorkDay)
            .join(WorkDay.employer)  # INNER JOIN для фильтрации
            .options(
                joinedload(WorkDay.employer),  # ← Eager load employer (LEFT OUTER JOIN)
                joinedload(WorkDay.location),  # ← Eager load location (LEFT OUTER JOIN)
            )
            .where(WorkDay.work_date >= first_day, WorkDay.work_date <= last_day)
        )

        if filters.location_id:
            stmt = stmt.where(WorkDay.location_id == filters.location_id)

        # Сортировка по employer.fio
        stmt = stmt.order_by(Employer.fio.asc(), WorkDay.id)

        # Пагинация
        if filters.limit and filters.limit != 0:
            stmt = stmt.offset((filters.page - 1) * filters.limit).limit(
                filters.limit
            )  # ← фикс: page * limit

        result = await self.session.execute(stmt)
        return [
            wd.to_read_model() for wd in result.unique().scalars().all()
        ]  # ← .unique() важен!

    async def get_week_schedule(self, week: date, user_id: int):
        delta_date = week + timedelta(days=7)
        stmt = select(self.model).options(joinedload(self.model.location))
        stmt = stmt.where(
            self.model.work_date >= week,
            self.model.work_date < delta_date,
            self.model.employer_id == user_id,
        ).order_by(WorkDay.work_date, WorkDay.number_work)
        result = await self.session.execute(stmt)
        return [wd.to_read_for_profile() for wd in result.scalars().all()]
