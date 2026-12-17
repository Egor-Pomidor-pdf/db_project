from datetime import date

from fastapi import APIRouter, Depends, Query

from src.api.dependses import UOWDep
from src.schemas.items import EventCreate, EventFilter, EventUpdate
from src.services.event_service import EventService
from src.utils.jwt_tokens import get_current_admin, user_dep

router = APIRouter(tags=["events"], prefix="/events")


@router.get("/get_events_with_filters")
async def get_events_with_filters(
    uow: UOWDep,
    page: int = Query(1, ge=1),
    limit: int = Query(100, ge=1, le=500),
    target_date: date | None = None,
    name: str | None = None,
    location_id: int | None = None,
):
    events_service = EventService()
    filters = EventFilter(
        page=page,
        limit=limit,
        location_id=location_id,
        name=name,
    )
    events = await events_service.get_events_filters(uow, filters, target_date)
    return events


@router.get("/get_latest")
async def get_latest(
    uow: UOWDep,
):
    events_service = EventService()
    event = await events_service.get_latest_event(uow)
    return event


@router.get("/{id}")
async def event_details(id: int, uow: UOWDep):
    async with uow:
        event = await uow.event.get_latest_event(id=id)
        if event is None:
            from fastapi import HTTPException

            raise HTTPException(404, "Event not found")
        return event


@router.post("/admin/create_event", dependencies=[Depends(get_current_admin)])
async def create_event(event: EventCreate, uow: UOWDep, user: user_dep):
    events_service = EventService()
    id = await events_service.add_event(uow, event, int(user.id))
    return {"id": id, "status": "success"}


@router.delete("/admin/delete_event", dependencies=[Depends(get_current_admin)])
async def delete_event(id: int, user: user_dep, uow: UOWDep):
    events_service = EventService()
    await events_service.delete_event(uow, id, int(user.id))
    return {
        "status": "success",
    }


@router.put("/admin/update_event", dependencies=[Depends(get_current_admin)])
async def update_event(id: int, event: EventUpdate, user: user_dep, uow: UOWDep):
    events_service = EventService()
    await events_service.update_event(uow, id, event, int(user.id))
    return {
        "status": "success",
    }
