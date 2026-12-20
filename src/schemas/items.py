from datetime import date, datetime, time

from pydantic import BaseModel, Field


class CardCreate(BaseModel):
    title: str
    description: str
    exp: str
    location_id: int | None


class CardRead(BaseModel):
    id: int
    title: str
    description: str
    exp: str
    location_id: int | None


class CardUpdate(BaseModel):
    id: int
    title: str
    description: str
    exp: str
    location_id: int | None


class EventCreate(BaseModel):
    capacity: int | None = Field(None, gt=0)
    registration_open: bool = False
    name: str = Field(min_length=1, max_length=255)
    date_start: datetime
    description: str
    location_id: int | None = None


class EventReadLogs(BaseModel):
    id: int
    name: str = Field(min_length=1, max_length=255)
    date_start: datetime
    description: str
    location_id: int | None = None


class EventRead(BaseModel):
    location_id: int | None
    capacity: int | None
    registration_open: bool
    cancelled_at: datetime | None
    id: int
    name: str = Field(min_length=1, max_length=255)
    date_start: datetime
    description: str
    location_name: str | None

    model_config = {"from_attributes": True}


class WorkDayUpdate(BaseModel):
    location_id: int
    employer_id: int


class EventReadMain(BaseModel):
    id: int
    name: str = Field(min_length=1, max_length=255)
    date_start: datetime
    description: str


class EventUpdate(BaseModel):
    capacity: int | None = Field(None, gt=0)
    registration_open: bool | None = None
    name: str | None = None
    date_start: datetime | None = None
    description: str | None = None
    location_id: int | None = None


class WorkDayRead(BaseModel):
    id: int
    work_date: date
    employer_fio: str  # ФИО из таблицы Employer
    employer_id: int
    employer_work_type: str  # Должность из Employer (work_type)
    number_work: int

    model_config = {"from_attributes": True}

    def model_dump_ext(self, **kwargs):
        # Переопределяем метод dict для преобразования datetime и time в строки
        data = super().model_dump(**kwargs)
        for key, value in data.items():
            if isinstance(
                value, (datetime, time)
            ):  # Если значение — это datetime или time
                data[key] = value.isoformat()  # Преобразуем в строку в формате ISO
        return data


class WorkDayLogsRead(BaseModel):
    id: int
    work_date: date
    employer_fio: str
    location_id: int
    number_work: int


class WorkDayProfileRead(BaseModel):
    id: int
    work_date: date
    number_work: int
    location_name: str


class LocationCreate(BaseModel):
    name: str = Field(min_length=1, max_length=255)
    address: str
    description: str


class LocationRead(BaseModel):
    id: int
    name: str = Field(min_length=1, max_length=255)
    address: str
    description: str

    model_config = {"from_attributes": True}


class LocationUpdate(BaseModel):
    name: str | None = None
    address: str | None = None
    description: str | None = None


# ПРИВАТНАЯ СХЕМА


class WorkDayFilter(BaseModel):
    location_id: int | None = None
    page: int | None = None
    limit: int | None = None


class EventFilter(BaseModel):
    name: str | None = None
    page: int = 1
    location_id: int | None = None
    limit: int = 10
