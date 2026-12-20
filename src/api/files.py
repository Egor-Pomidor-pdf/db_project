import os

from fastapi import APIRouter, HTTPException, UploadFile

from src.api.dependses import UOWDep
from src.db_logs.loggers.file_logger import FileLogger
from src.utils.file_manager import LocalFiles, S3Client
from src.utils.jwt_tokens import user_dep

router = APIRouter(tags=["files"], prefix="/files")
types = {
    "pdf": b"%PDF-",
    "jpg": b"\xff\xd8\xff",
    "jpeg": b"\xff\xd8\xff",
    "png": b"\x89PNG\r\n\x1a\n",
    "webp": b"RIFF",
}


async def authorize(uow, user, category, file_id, expansion, write=True):
    if category not in ("manuals", "resident", "employer") or expansion not in types:
        raise HTTPException(422, "Unsupported category or extension")
    if (
        not user.is_admin
        and not (category == "employer" and int(user.id) == file_id)
        and (write or category != "manuals")
    ):
        raise HTTPException(403, "Forbidden")
    async with uow:
        if category == "employer":
            await uow.employers.get_current_employer(file_id)
        else:
            repo = uow.card if category == "manuals" else uow.residents
            await repo.find_one(id=file_id)
    directory = os.getenv("LOCAL_FILES_DIR")
    if directory and not os.getenv("S3_ENDPOINT"):
        return LocalFiles(directory)
    return S3Client()


async def store(uow, user, category, file_id, expansion, photo, old=None):
    if old and old not in types:
        raise HTTPException(422, "Unsupported extension")
    manager = await authorize(uow, user, category, file_id, expansion)
    data = await photo.read(5 * 1024 * 1024 + 1)
    if len(data) > 5 * 1024 * 1024:
        raise HTTPException(413, "File too large")
    if not data.startswith(types[expansion]) or (
        expansion == "webp" and data[8:12] != b"WEBP"
    ):
        raise HTTPException(422, "Invalid file")
    url = await manager.upload_file(data, file_id, category, expansion)
    if old and old != expansion:
        await manager.delete_file(category, file_id, old)
    logger = FileLogger(int(user.id), uow)
    if category == "resident":
        await logger.log_for_resident(file_id)
    if category == "manuals":
        await logger.log_for_manual(file_id)
    return {"status": "success", "file_url": url}


@router.post("/{category}/{file_id}/upload-photo")
async def upload(
    user: user_dep,
    uow: UOWDep,
    category: str,
    file_id: int,
    expansion: str,
    photo: UploadFile,
):
    return await store(uow, user, category, file_id, expansion, photo)


@router.post("/{category}/{file_id}/update-file")
async def update(
    user: user_dep,
    uow: UOWDep,
    category: str,
    file_id: int,
    expansion: str,
    old_expansion: str,
    photo: UploadFile,
):
    return await store(uow, user, category, file_id, expansion, photo, old_expansion)


@router.get("/{category}/{file_id}/get-photo")
async def read(
    user: user_dep, uow: UOWDep, category: str, file_id: int, expansion: str
):
    client = await authorize(uow, user, category, file_id, expansion, False)
    return {
        "status": "success",
        "file_url": await client.get_presigned_url(category, file_id, expansion),
    }


@router.delete("/{category}/{file_id}/delete-photo")
async def delete(
    user: user_dep, uow: UOWDep, category: str, file_id: int, expansion: str
):
    client = await authorize(uow, user, category, file_id, expansion)
    await client.delete_file(category, file_id, expansion)
    return {"status": "success"}
