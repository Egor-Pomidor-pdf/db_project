from pydantic import BaseModel


class WorkDayUpdateRequest(BaseModel):
    id: int
    location_id: int
    employer_id: int
    old_employer_id: int
