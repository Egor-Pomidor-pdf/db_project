from datetime import date

from fastapi import APIRouter, Depends, Query

from src.api.dependses import UOWDep
from src.dto.schedule import WorkDayUpdateRequest
from src.schemas.items import WorkDayFilter
from src.schemas.work_day import WorkDayCreate, WorkDayDelete
from src.services.work_service import WorkService
from src.utils.jwt_tokens import get_current_admin, user_dep

router = APIRouter(
    tags=["workdays"],
    prefix="/workdays",
)


@router.get("/get_workday_filter")
async def get_workdays(
    uow: UOWDep,
    location_id: int,
    date_now: date | None = None,
    page: int = Query(1, ge=1),
    limit: int = Query(100, ge=1, le=500),
):
    workday_service = WorkService()
    filters = WorkDayFilter(
        location_id=location_id,
        page=page,
        limit=limit,
    )

    return await workday_service.get_schedule_filter(uow, filters, date_now)


@router.get("/schedule_admin", dependencies=[Depends(get_current_admin)])
async def get_schedule_admin(
    date_now: date,
    location_id: int,
    uow: UOWDep,
):
    workday_service = WorkService()
    return await workday_service.get_list_workdays_for_admin(uow, date_now, location_id)


@router.get("/get_week_schedule")
async def get_week_schedule(
    week: date,
    uow: UOWDep,
    user: user_dep,
):
    workday_service = WorkService()
    return await workday_service.get_week_schedule(week, uow, int(user.id))


@router.get("/get_week_schedule_employer", dependencies=[Depends(get_current_admin)])
async def get_week_schedule_for_employee(
    week: date,
    uow: UOWDep,
    id: int,
):
    workday_service = WorkService()
    return await workday_service.get_week_schedule(week, uow, id)


@router.post("/admin/add_workday", dependencies=[Depends(get_current_admin)])
async def add_workday(
    workday: WorkDayCreate,
    uow: UOWDep,
    user: user_dep,
):
    workday_service = WorkService()
    return await workday_service.add_employers_to_work(uow, workday, int(user.id))


@router.post("/admin/add_list_workdays", dependencies=[Depends(get_current_admin)])
async def add_workdays_list(
    workdays: list[WorkDayCreate],
    uow: UOWDep,
):

    workday_service = WorkService()
    return await workday_service.add_list_workdays(uow, workdays)


@router.delete("/admin/delete_workday", dependencies=[Depends(get_current_admin)])
async def delete_workday(
    uow: UOWDep,
    user: user_dep,
    data: WorkDayDelete,
):
    workday_service = WorkService()
    await workday_service.delete_work_day(uow, data, int(user.id))


@router.put(
    "/admin/{workday_id}/update_workday", dependencies=[Depends(get_current_admin)]
)
async def update_workday(
    workday_id: int,
    workday_update: WorkDayUpdateRequest,
    uow: UOWDep,
    user: user_dep,
):
    workday_service = WorkService()
    if workday_id != workday_update.id:
        from fastapi import HTTPException

        raise HTTPException(422, "ID mismatch")
    return await workday_service.update_work_day(
        uow, workday_update.id, workday_update, int(user.id)
    )
