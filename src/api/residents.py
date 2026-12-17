from fastapi import APIRouter, Depends, Query

from src.api.dependses import UOWDep
from src.schemas.peoples import ResidentCreate, ResidentUpdate
from src.services.residents_service import ResidentsService
from src.utils.jwt_tokens import get_current_admin, user_dep

router = APIRouter(
    tags=["residents"],
    prefix="/residents",
)


@router.get("/get_list_residents")
async def get_list_residents(
    uow: UOWDep, page: int = Query(1, ge=1), limit: int = Query(100, ge=1, le=500)
):
    list_residents = await ResidentsService().get_list_residents(uow, page, limit)
    return list_residents


@router.get("/get_residents_by_filters")
async def get_residents_by_filters(
    uow: UOWDep,
    page: int = Query(1, ge=1),
    limit: int = Query(100, ge=1, le=500),
    fio: str | None = None,
):
    residents = await ResidentsService().get_residents_with_filter(
        uow, fio, page, limit
    )
    return residents


@router.get("/get_resident")
async def get_resident(id: int, uow: UOWDep):
    resident = await ResidentsService().get_current_resident(uow, id)
    return resident


@router.post("/admin/add_resident", dependencies=[Depends(get_current_admin)])
async def add_new_resident(resident: ResidentCreate, uow: UOWDep, user: user_dep):
    id = await ResidentsService().add_resident(uow, resident, int(user.id))
    return {"status": "ok", "id": id}


@router.delete("/admin/delete_resident", dependencies=[Depends(get_current_admin)])
async def delete_resident(id: int, uow: UOWDep, user: user_dep):
    await ResidentsService().delete_resident(uow, id, int(user.id))
    return {
        "status": "ok",
    }


@router.put("/admin/update_resident", dependencies=[Depends(get_current_admin)])
async def update_resident(
    id: int, resident: ResidentUpdate, uow: UOWDep, user: user_dep
):
    await ResidentsService().update_resident(uow, resident, id, int(user.id))
    return {
        "status": "ok",
    }
