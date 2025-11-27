from fastapi import APIRouter, HTTPException

from src.api.dependses import UOWDep
from src.schemas.logs import LogsFilters
from src.services.log_service import LogService
from src.utils.log_enum import LogType, LogAction

router = APIRouter(
    tags=['logs'],
    prefix='/logs',
)


@router.post('/admin/get_list')
async def get_list_logs(
        uow: UOWDep,
        filters: LogsFilters
):
    res = await LogService(uow).get_logs(filters)
    return res
