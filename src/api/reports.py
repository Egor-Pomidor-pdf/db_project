from datetime import date
from pathlib import Path
from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, HTTPException, Query
from sqlalchemy import text

from src.api.dependses import UOWDep
from src.utils.jwt_tokens import TokenData, get_current_admin, user_dep

router = APIRouter(tags=["Регистрации и аналитика"])
Admin = Annotated[TokenData, Depends(get_current_admin)]
REPORTS = {
    i: (Path(__file__).parents[2] / "sql" / "reports" / f"q{i}.sql").read_text(
        encoding="utf8"
    )
    for i in range(1, 9)
}


async def operation(uow, query, **args):
    async with uow:
        result = await uow.session.scalar(text(query), args)
        await uow.commit()
        return result


@router.post("/events/{event_id}/registrations", status_code=201)
async def register_guest(
    event_id: int, resident_id: int, user: user_dep, uow: UOWDep
) -> dict[str, UUID]:
    code = await operation(
        uow,
        "SELECT register_resident(:ev,:guest,:actor)",
        ev=event_id,
        guest=resident_id,
        actor=int(user.id),
    )
    return {"code": code}


@router.post("/events/{event_id}/cancel")
async def cancel_event(event_id: int, user: Admin, uow: UOWDep) -> dict[str, int]:
    return {"cancelled": await operation(uow, "SELECT cancel_event(:ev)", ev=event_id)}


@router.post("/passes/{code}/check-in")
async def admit(code: UUID, user: user_dep, uow: UOWDep) -> dict[str, int]:
    return {
        "registration_id": await operation(
            uow, "SELECT process_pass(:code,:actor,true)", code=code, actor=int(user.id)
        )
    }


@router.delete("/passes/{code}")
async def cancel_registration(
    code: UUID, user: user_dep, uow: UOWDep
) -> dict[str, int]:
    return {
        "registration_id": await operation(
            uow,
            "SELECT process_pass(:code,:actor,false)",
            code=code,
            actor=int(user.id),
        )
    }


@router.post("/reports/refresh")
async def refresh(user: Admin, uow: UOWDep):
    await operation(uow, "SELECT refresh_attendance()")
    return {"status": "ok"}


@router.get("/reports/{number}")
async def report(
    number: int,
    location: int,
    start: date,
    finish: date,
    user: Admin,
    uow: UOWDep,
    threshold: int = Query(0, ge=0),
    descending: bool | None = None,
    page: int = Query(1, ge=1),
    limit: int = Query(50, ge=1, le=200),
):
    """1 смены, 2 дни без смен, 3 нагрузка выше порога, 4 места, 5 неявки,
    6 вернувшиеся гости, 7 явка, 8 рейтинг. Конец периода исключён.
    Для 7 и 8 задайте первые числа месяцев."""
    if (
        number not in REPORTS
        or not 0 < (finish - start).days <= 3660
        or (number >= 7 and (start.day != 1 or finish.day != 1))
    ):
        raise HTTPException(422, "Проверьте номер и границы периода")
    async with uow:
        query = REPORTS[number]
        if descending is not None:
            sort_columns = {
                1: "work_date,id",
                2: "missing_date",
                3: "shifts,id",
                4: "date_start,id",
                5: "event_id,resident_id",
                6: "latest,id",
                7: "month",
                8: "month,position,employer_id",
            }
            direction = " DESC" if descending else " ASC"
            order = ", ".join(
                col + direction for col in sort_columns[number].split(",")
            )
            query = f"SELECT * FROM ({query}) result ORDER BY {order}"
        rows = await uow.session.execute(
            text(query + " LIMIT :limit OFFSET :offset"),
            dict(
                location=location,
                start=start,
                finish=finish,
                threshold=threshold,
                limit=limit,
                offset=(page - 1) * limit,
            ),
        )
        return rows.mappings().all()


@router.get("/audit")
async def audit(
    user: Admin,
    uow: UOWDep,
    page: int = Query(1, ge=1),
    limit: int = Query(50, ge=1, le=200),
):
    async with uow:
        rows = await uow.session.execute(
            text(
                "SELECT * FROM audit_log ORDER BY id DESC LIMIT :limit OFFSET :offset"
            ),
            {"limit": limit, "offset": (page - 1) * limit},
        )
        return rows.mappings().all()
