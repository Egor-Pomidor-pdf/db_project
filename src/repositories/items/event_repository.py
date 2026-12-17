from datetime import date, datetime, timedelta

from sqlalchemy import and_, select, update
from sqlalchemy.orm import selectinload

from src.config import MSK
from src.data.repository import SQLAlchemyRepository
from src.models.items import Events
from src.schemas.items import EventFilter


class EventRepository(SQLAlchemyRepository):
    model = Events

    async def get_latest_event(self, **filter_by):
        stmt = (
            select(Events)
            .options(
                selectinload(Events.location),  # Загружаем связанный Location
            )
            .filter_by(**filter_by)  # Фильтруем по атрибутам Events
            .where(Events.cancelled_at.is_(None))
            .order_by(
                Events.date_start.desc(), Events.id
            )  # Сортируем по дате в убывающем порядке
            .limit(1)  # Берём только первую запись
        )

        result = await self.session.execute(stmt)
        event = result.scalars().first()
        return event.to_read_model() if event else None

    async def get_event_with_filters(
        self, filters: EventFilter, date_filter: date | None = None
    ):
        stmt = (
            select(Events)
            .options(selectinload(Events.location))
            .order_by(Events.date_start.desc(), Events.id)
        )
        conditions = []
        start = datetime.combine(
            date_filter or datetime.now(MSK).date(), datetime.min.time(), tzinfo=MSK
        )
        conditions.append(self.model.date_start >= start)
        if date_filter:
            conditions.append(self.model.date_start < start + timedelta(days=1))

        # Фильтр по названию события
        if filters.name:
            conditions.append(self.model.name.ilike(f"%{filters.name}%"))

        # Фильтр по location_id (включая None)
        if filters.location_id is not None:
            conditions.append(self.model.location_id == filters.location_id)
        conditions.append(self.model.cancelled_at.is_(None))
        if conditions:
            stmt = stmt.where(and_(*conditions))

        stmt = stmt.offset((filters.page - 1) * filters.limit).limit(filters.limit)

        result = await self.session.execute(stmt)
        events = result.scalars().all()
        return [ev.to_read_model() for ev in events] if events else []

    async def update_event(self, data: dict, id: int):
        if not data:
            from fastapi import HTTPException

            raise HTTPException(422, "Empty update")
        stmt = update(self.model).values(data).filter_by(id=id).returning(self.model.id)
        res = await self.session.execute(stmt)
        return res.scalar_one()

    async def get_event_for_logs(self, id: int):
        stmt = (
            select(Events)
            .where(self.model.id == id)
            .limit(1)  # Берём только первую запись
        )

        result = await self.session.execute(stmt)
        event = result.scalars().first()
        return event.read_for_logs() if event else None
