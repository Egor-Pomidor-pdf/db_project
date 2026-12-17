import datetime

from src.data.unitofwork import IUnitOfWork
from src.schemas.items import EventCreate, EventFilter, EventUpdate


class EventService:
    async def get_events_filters(
        self, uow: IUnitOfWork, filters: EventFilter, date_filter: datetime.date
    ):
        async with uow:
            list_events = await uow.event.get_event_with_filters(
                filters=filters, date_filter=date_filter
            )
            return list_events

    async def get_latest_event(self, uow: IUnitOfWork):
        async with uow:
            event = await uow.event.get_latest_event()
            return event

    async def add_event(self, uow: IUnitOfWork, event: EventCreate, admin_id: int):
        data = event.model_dump(exclude_unset=True)
        from src.config import MSK

        if data.get("date_start") and data["date_start"].tzinfo is None:
            data["date_start"] = data["date_start"].replace(tzinfo=MSK)
        async with uow:
            id = await uow.event.add_one(data)
            from src.config import BOT_URL
            from src.services.notifications import enqueue

            if BOT_URL:
                await enqueue(uow, "bot", {"text": f"{event.name} {event.date_start}"})
            await uow.commit()
            return id

    async def delete_event(self, uow: IUnitOfWork, id: int, admin_id: int):
        async with uow:
            await uow.event.delete_one(id=id)
            await uow.commit()

    async def update_event(
        self, uow: IUnitOfWork, id: int, event: EventUpdate, admin_id: int
    ):
        data = event.model_dump(exclude_unset=True)
        from src.config import MSK

        if data.get("date_start") and data["date_start"].tzinfo is None:
            data["date_start"] = data["date_start"].replace(tzinfo=MSK)
        async with uow:
            await uow.event.update_event(data, id)
            await uow.commit()
