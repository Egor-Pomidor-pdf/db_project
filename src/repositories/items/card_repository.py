from sqlalchemy import delete, select

from src.data.repository import SQLAlchemyRepository
from src.models.items import Card


class CardRepository(SQLAlchemyRepository):
    model = Card

    async def find_cards_with_filter(
        self,
        page: int,
        limit: int,
        title: str | None = None,
        location_id: int | None = None,
    ):
        # Основной запрос для данных
        stmt = select(self.model).order_by(self.model.title.asc(), self.model.id)

        if title:
            stmt = stmt.where(self.model.title.ilike(f"%{title}%"))

        if location_id is not None:
            stmt = stmt.where(self.model.location_id == location_id)

        stmt = stmt.offset((page - 1) * limit).limit(limit)

        # Выполняем запросы
        cards_result = await self.session.execute(stmt)
        cards = cards_result.scalars().all()
        return [c.to_read_model() for c in cards] if cards else []

    async def delete_card(self, **filter_by):
        stmt = delete(self.model).filter_by(**filter_by).returning(self.model.title)
        title = await self.session.execute(stmt)
        return title
