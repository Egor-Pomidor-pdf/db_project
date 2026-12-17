from datetime import date

from sqlalchemy import Date, ForeignKey
from sqlalchemy.orm import Mapped, mapped_column, relationship
from sqlalchemy.types import JSON, Boolean, Integer, String

from src.db.database import Base
from src.schemas.peoples import (
    EmployerRead,
    EmployerReadForBirth,
    EmployerReadForCards,
    EmployerReadForValidate,
    EmployerReadLogs,
    ResidentRead,
)


class Employer(Base):
    __tablename__ = "employer"
    archived: Mapped[bool] = mapped_column(default=False)
    session_version: Mapped[int] = mapped_column(default=0)
    id: Mapped[int] = mapped_column(Integer, primary_key=True, autoincrement=True)
    email: Mapped[str] = mapped_column(String, unique=True, nullable=False)
    hashed_password: Mapped[str] = mapped_column(String, nullable=False)
    date_of_birth: Mapped[date | None] = mapped_column(Date, nullable=True)
    is_admin: Mapped[bool] = mapped_column(Boolean, default=False, nullable=False)
    fio: Mapped[str] = mapped_column(String, nullable=False)
    work_type: Mapped[str] = mapped_column(String, nullable=False)
    contacts: Mapped[list[str] | None] = mapped_column(JSON, nullable=True)
    description: Mapped[str | None] = mapped_column(String, nullable=True)
    location_id: Mapped[int] = mapped_column(
        Integer, ForeignKey("location.id"), nullable=False
    )

    location = relationship("Location")
    workdays = relationship("WorkDay", back_populates="employer")

    def to_read_model(self) -> "EmployerRead":
        return EmployerRead(
            id=self.id,
            date_of_birth=self.date_of_birth,
            email=self.email,
            fio=self.fio,
            is_admin=self.is_admin,
            work_type=self.work_type,
            contacts=self.contacts,
            description=self.description,
            location_name=self.location.name,
        )

    def to_read_model_for_birth(self) -> EmployerReadForBirth:
        return EmployerReadForBirth(
            id=self.id,
            date_of_birth=self.date_of_birth,
            fio=self.fio,
            work_type=self.work_type,
        )

    def to_read_model_for_cards(self) -> EmployerReadForCards:
        return EmployerReadForCards(
            id=self.id, fio=self.fio, work_type=self.work_type, is_admin=self.is_admin
        )

    def to_read_model_for_validate(self) -> EmployerReadForValidate:
        return EmployerReadForValidate(
            id=self.id,
            email=self.email,
            hashed_password=self.hashed_password,
            session_version=self.session_version,
            is_admin=self.is_admin,
            fio=self.fio,
        )

    def for_logs_read(self) -> "EmployerReadLogs":
        return EmployerReadLogs(
            id=self.id,
            fio=self.fio,
            work_type=self.work_type,
            is_admin=self.is_admin,
            location_id=self.location_id,
        )


class Residents(Base):
    __tablename__ = "residents"
    id: Mapped[int] = mapped_column(Integer, primary_key=True, autoincrement=True)
    fio: Mapped[str] = mapped_column(String, nullable=False)
    discount_value: Mapped[int] = mapped_column(Integer, nullable=False)
    description: Mapped[str | None] = mapped_column(String, nullable=True)

    def to_read_model(self) -> "ResidentRead":
        return ResidentRead(
            id=self.id,
            fio=self.fio,
            discount_value=self.discount_value,
            description=self.description,
        )
