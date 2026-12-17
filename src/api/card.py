from fastapi import APIRouter, Depends, Query

from src.api.dependses import UOWDep
from src.schemas.items import CardCreate, CardUpdate
from src.services.card_service import CardService
from src.utils.jwt_tokens import get_current_admin, user_dep

router = APIRouter(
    tags=["cards"],
    prefix="/cards",
)


@router.post("/admin/add_card", dependencies=[Depends(get_current_admin)])
async def add_card(uow: UOWDep, card: CardCreate, user: user_dep):
    card_service = CardService()
    id = await card_service.add_card(uow, card, int(user.id))

    return {"status": "success", "id": id}


@router.put("/admin/update_manual", dependencies=[Depends(get_current_admin)])
async def update_card(uow: UOWDep, card: CardUpdate, user: user_dep):
    card_service = CardService()
    id = await card_service.update_card(uow, card, int(user.id))

    return {"status": "success", "id": id}


@router.get("/get_list_cards")
async def get_list_cards(
    uow: UOWDep,
    page: int = Query(1, ge=1),
    limit: int = Query(100, ge=1, le=500),
    title: str | None = None,
    location_id: int | None = None,
):
    card_service = CardService()

    list_cards = await card_service.get_list_cards(
        uow=uow, page=page, limit=limit, title=title, location_id=location_id
    )
    return list_cards


@router.get("/{id}")
async def get_card(id: int, uow: UOWDep):
    async with uow:
        return await uow.card.find_one(id=id)


@router.delete("/admin/delete_card", dependencies=[Depends(get_current_admin)])
async def delete_product(uow: UOWDep, id: int, user: user_dep):
    card_service = CardService()
    await card_service.delete_card(uow=uow, id=id, admin_id=int(user.id))
    return {
        "status": "success",
    }
