import uuid

from fastapi import HTTPException

from src.data.unitofwork import IUnitOfWork
from src.db_logs.loggers.employee_logger import EmployeeLogger
from src.utils.jwt_tokens import hash_password, matches


class EmployerService:
    async def get_list_employers(
        self,
        fio: str,
        uow: IUnitOfWork,
        page: int,
        limit: int,
        sort_by: str = "fio",
        sort_order: str = "asc",
        filter_by: dict | None = None,
    ):
        async with uow:
            list_employers = await uow.employers.get_employees(
                page=page,
                limit=limit,
                sort_by=sort_by,
                sort_order=sort_order,
                filter_by=filter_by or {},
                fio=fio,
            )
            return list_employers

    async def get_employers_by_work_type(
        self, work_type: str, uow: IUnitOfWork, fio: str | None = None
    ):
        async with uow:
            return await uow.employers.get_employer_by_work_type(work_type, fio)

    async def get_current_employer(self, uow: IUnitOfWork, id: int):
        async with uow:
            employer = await uow.employers.get_current_employer(id=id)
        return employer

    async def validate_email(self, email: str, uow: IUnitOfWork):
        async with uow:
            employer = await uow.employers.valid_employer(email=email)

            if not employer:
                return False
            return True

    async def authenticate(self, uow: IUnitOfWork, email: str, password: str):
        async with uow:
            employer = await uow.employers.valid_employer(email=email)
            if not employer:
                return False
            if not matches(password, employer.hashed_password):
                return False
            return employer

    async def is_exist_email(self, uow: IUnitOfWork, email: str):
        async with uow:
            employer = await uow.employers.valid_employer(email=email)
            if not employer:
                return False
            else:
                return True

    async def get_list_of_birth(self, uow: IUnitOfWork, page: int, limit: int):
        async with uow:
            list_of_birth = await uow.employers.get_list_of_birth(page, limit)
            return list_of_birth

    # ДЛЯ АДМИНА
    async def add_employer(self, uow, employer, admin_id):
        from src.services.notifications import enqueue

        async with uow:
            data = employer.model_dump()
            data.update(
                email=employer.email.lower(),
                work_type=employer.work_type.lower(),
                hashed_password=hash_password(uuid.uuid4().hex),
            )
            employee_id = await uow.employers.add_one(data)
            await EmployeeLogger(admin_id, uow).log_for_create(employer)
            await enqueue(uow, "invite", {"email": data["email"]})
            await uow.commit()
            return employee_id

    async def edit_employer(
        self, uow: IUnitOfWork, new_data: dict, id: int, admin_id: int
    ):
        async with uow:
            await EmployeeLogger(admin_id, uow).log_for_update(id, new_data)
            await uow.employers.edit_one(id=id, data=new_data)
            await uow.commit()

    async def edit_yourself(self, uow: IUnitOfWork, new_data: dict, id: int):
        async with uow:
            await uow.employers.edit_one(id=id, data=new_data)
            await uow.commit()

    async def edit_email(self, uow: IUnitOfWork, email: str, user_id: int):
        async with uow:
            id = await uow.employers.edit_one(id=user_id, data={"email": email})
            await uow.commit()
            return id

    async def edit_password(
        self, uow: IUnitOfWork, old_password: str, new_password: str, user_id: int
    ):
        async with uow:
            employer = await uow.employers.valid_employer(id=user_id)
            if not employer:
                return False
            if not matches(old_password, employer.hashed_password):
                return False
            hashed = hash_password(new_password)
            await uow.employers.edit_one(
                id=user_id,
                data={
                    "hashed_password": hashed,
                    "session_version": employer.session_version + 1,
                },
            )
            await uow.commit()
            return True

    async def edit_password_after_validate(
        self, uow: IUnitOfWork, new_password: str, email: str
    ):
        async with uow:
            hashed = hash_password(new_password)
            await uow.employers.change_password_by_email(email=email, password=hashed)
            await uow.commit()
            return True

    async def delete_employer(self, uow: IUnitOfWork, id: int, admin_id: int):
        async with uow:
            await EmployeeLogger(admin_id, uow).log_for_delete(id)
            from src.models.peoples import Employer

            if id == admin_id:
                raise HTTPException(409, "Cannot archive yourself")
            await uow.employers.edit_one(
                id, {"archived": True, "session_version": Employer.session_version + 1}
            )
            await uow.commit()
