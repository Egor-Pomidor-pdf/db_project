from datetime import date

from pydantic import BaseModel, EmailStr, Field


class ResidentCreate(BaseModel):
    fio: str
    discount_value: int = Field(ge=0, le=100)
    description: str | None = None


class ResidentRead(BaseModel):
    id: int
    fio: str
    discount_value: int = Field(ge=0, le=100)
    description: str | None

    model_config = {"from_attributes": True}


class ResidentReadForCards(BaseModel):
    id: int
    fio: str
    discount_value: int = Field(ge=0, le=100)


class ResidentUpdate(BaseModel):
    fio: str | None = None
    discount_value: int | None = Field(None, ge=0, le=100)
    description: str | None = None


class EmployerCreate(BaseModel):
    email: EmailStr
    is_admin: bool
    date_of_birth: date
    fio: str
    work_type: str
    contacts: list[str] | None = None
    description: str | None = None
    location_id: int


class EmployerRead(BaseModel):
    id: int
    email: EmailStr
    date_of_birth: date | None
    is_admin: bool
    fio: str
    work_type: str
    contacts: list[str] | None
    description: str | None
    location_name: str

    model_config = {"from_attributes": True}


class EmployerReadForValidate(BaseModel):
    id: int
    email: EmailStr
    hashed_password: str
    session_version: int
    is_admin: bool
    fio: str

    model_config = {"from_attributes": True}


class EmployerReadForBirth(BaseModel):
    id: int
    fio: str
    work_type: str
    date_of_birth: date


class EmployerReadForCards(BaseModel):
    id: int
    fio: str
    work_type: str
    is_admin: bool


class EmployerReadLogs(BaseModel):
    id: int
    fio: str
    work_type: str
    is_admin: bool
    location_id: int


class EmployerUpdateAdmin(BaseModel):
    is_admin: bool | None = None
    work_type: str | None = None
    location_id: int | None = None


class EmployerUpdateBasic(BaseModel):
    fio: str | None = None
    contacts: list[str] | None = None
    description: str | None = None
