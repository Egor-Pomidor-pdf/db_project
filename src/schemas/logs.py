from datetime import date, time

from pydantic import BaseModel, Field

from src.utils.log_enum import LogAction, LogType


class LogsCreate(BaseModel):
    admin_id: int
    type: LogType
    action: LogAction
    object_action: str
    location_id: int | None = None


class LogsRead(BaseModel):
    id: int
    admin_name: str
    type: LogType
    action: LogAction
    object_action: str
    date_created: date
    time_created: time
    location_name: str | None = None


class LogsFilters(BaseModel):
    type: str | None = None
    action: str | None = None
    date_created: date | None = None
    location_id: int | None = None
    page: int = Field(1, ge=1)
    limit: int = Field(20, ge=1, le=500)
