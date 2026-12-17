from fastapi import APIRouter, Depends, Query
from sqlalchemy import select

from src.api.dependses import UOWDep
from src.models.items import Location
from src.schemas.items import LocationCreate, LocationUpdate
from src.utils.jwt_tokens import get_current_admin

router = APIRouter(tags=["location"], prefix="/locations")
admin = [Depends(get_current_admin)]


@router.get("/get_locations")
async def locations(
    uow: UOWDep,
    page: int = Query(1, ge=1),
    limit: int = Query(20, ge=1, le=200),
    name: str = "",
    descending: bool = False,
):
    async with uow:
        rows = await uow.session.scalars(
            select(Location)
            .where(Location.archived.is_(False), Location.name.ilike(f"%{name}%"))
            .order_by(Location.name.desc() if descending else Location.name)
            .offset((page - 1) * limit)
            .limit(limit)
        )
        return [r.to_read_model() for r in rows]


@router.post("/add_location", dependencies=admin)
async def add_location(location: LocationCreate, uow: UOWDep):
    async with uow:
        id = await uow.location.add_one(location.model_dump())
        await uow.commit()
        return {"id": id, "status": "ok"}


@router.get("/{id}")
async def location(id: int, uow: UOWDep):
    async with uow:
        return (
            (await uow.session.execute(select(Location).where(Location.id == id)))
            .scalar_one()
            .to_read_model()
        )


@router.patch("/{id}", dependencies=admin)
async def edit_location(id: int, data: LocationUpdate, uow: UOWDep):
    async with uow:
        await uow.location.edit_one(id, data.model_dump(exclude_unset=True))
        await uow.commit()
        return {"status": "ok"}


@router.delete("/{id}", dependencies=admin)
async def archive_location(id: int, uow: UOWDep):
    async with uow:
        await uow.location.edit_one(id, {"archived": True})
        await uow.commit()
        return {"status": "ok"}
