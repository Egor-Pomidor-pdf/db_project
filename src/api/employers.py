from fastapi import APIRouter, Depends, Query

from src.api.dependses import UOWDep
from src.schemas.peoples import (
    EmployerUpdateAdmin,
    EmployerUpdateBasic,
)
from src.services.employer_service import EmployerService
from src.utils.jwt_tokens import get_current_admin, user_dep

router = APIRouter(
    tags=["employers"],
    prefix="/employers",
)


@router.get("/get_list_employers/{location_id}")
async def list_employers(
    uow: UOWDep,
    location_id: int,
    page: int = Query(1, ge=1),
    limit: int = Query(100, ge=1, le=500),
    sort_by: str = "fio",
    sort_order: str = "asc",
    work_type: str | None = None,
    fio: str | None = None,
):
    filter_by = {"location_id": location_id}

    if work_type:
        filter_by["work_type"] = work_type.lower()

    employer_service = EmployerService()
    employers = await employer_service.get_list_employers(
        uow=uow,
        page=page,
        limit=limit,
        sort_by=sort_by,
        sort_order=sort_order,
        filter_by=filter_by,
        fio=fio,
    )
    return employers


@router.get("/get_employer_by_work_type")
async def get_employer_by_work_type(
    uow: UOWDep, work_type: str, fio: str | None = None
):
    employer_service = EmployerService()
    employers = await employer_service.get_employers_by_work_type(
        work_type.lower(), uow, fio
    )
    return employers


@router.get("/get_employer", dependencies=[Depends(get_current_admin)])
async def get_employer(uow: UOWDep, id: int):
    employer_service = EmployerService()
    employer = await employer_service.get_current_employer(uow, id)
    return employer


@router.put("/edit_employer")
async def edit_employer(uow: UOWDep, user: user_dep, new_data: EmployerUpdateBasic):
    new_data_dict = new_data.model_dump(exclude_unset=True)
    await EmployerService().edit_yourself(uow, new_data_dict, int(user.id))
    return {"status": "ok"}


@router.put("/admin/edit_employer", dependencies=[Depends(get_current_admin)])
async def edit_employee_as_admin(
    employer_id: int, new_data: EmployerUpdateAdmin, uow: UOWDep, user: user_dep
):
    new_data_dict = new_data.model_dump(exclude_unset=True)
    await EmployerService().edit_employer(uow, new_data_dict, employer_id, int(user.id))
    return {"status": "ok"}


@router.get("/get_list_birth")
async def get_list_birth(
    uow: UOWDep, page: int = Query(1, ge=1), limit: int = Query(100, ge=1, le=500)
):
    list_birth = await EmployerService().get_list_of_birth(uow, page, limit)
    return list_birth


@router.delete("/admin/delete_employer", dependencies=[Depends(get_current_admin)])
async def delete_employer(employer_id: int, uow: UOWDep, user: user_dep):
    await EmployerService().delete_employer(uow, employer_id, int(user.id))
    return {"status": "ok"}
