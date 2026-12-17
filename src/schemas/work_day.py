import json
from datetime import date, datetime

from pydantic import BaseModel, Field


class WorkDayCreate(BaseModel):
    work_date: date
    employer_id: int
    location_id: int
    number_work: int = Field(gt=0)


class WorkDayDelete(BaseModel):
    id: int
    work_date: date
    employer_id: int
    location_id: int


class CustomJSONEncoder(json.JSONEncoder):
    def default(self, obj):
        if isinstance(obj, (date, datetime)):
            return obj.isoformat()
        elif isinstance(obj, BaseModel):
            return obj.model_dump()
        return super().default(obj)
