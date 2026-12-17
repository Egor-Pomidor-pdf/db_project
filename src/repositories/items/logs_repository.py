from sqlalchemy import select
from sqlalchemy.orm import joinedload

from src.data.repository import SQLAlchemyRepository
from src.models.items import Logs
from src.schemas.logs import LogsFilters


class LogsRepository(SQLAlchemyRepository):
    model = Logs

    async def get_logs(self, filters: LogsFilters):
        stmt = select(self.model).options(
            joinedload(self.model.employer),  # загружаем связанного пользователя
            joinedload(self.model.location),
        )
        if filters.type:
            stmt = stmt.where(self.model.type == filters.type)
        if filters.action:
            stmt = stmt.where(self.model.action == filters.action)
        if filters.date_created:
            stmt = stmt.where(self.model.date_created == filters.date_created)

        if filters.location_id is not None:
            stmt = stmt.where(self.model.location_id == filters.location_id)

        stmt = stmt.order_by(
            self.model.date_created.desc(), self.model.time_created.desc()
        )
        offset = (filters.page - 1) * filters.limit
        stmt = stmt.limit(filters.limit).offset(offset)
        result = await self.session.execute(stmt)
        return [log.to_read_model() for log in result.scalars().all()]
