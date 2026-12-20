import asyncio
import base64
import os
from contextlib import asynccontextmanager
from pathlib import Path
from tempfile import NamedTemporaryFile

from aiobotocore.session import get_session
from fastapi import HTTPException


class LocalFiles:
    """Files for the local demo. Access still goes through /files authorization."""

    def __init__(self, directory):
        self.directory = Path(directory)

    def path(self, category, file_id, extension):
        # The API restricts category and extension to a list and parses ID as int.
        return self.directory / f"{category}_{file_id}.{extension}"

    async def upload_file(self, data, file_id, category, extension):
        path = self.path(category, file_id, extension)

        def write():
            with NamedTemporaryFile(dir=self.directory, delete=False) as tmp:
                tmp.write(data)
            os.replace(tmp.name, path)

        await asyncio.to_thread(write)
        return self.data_url(data, extension)

    async def delete_file(self, category, file_id, extension):
        path = self.path(category, file_id, extension)
        await asyncio.to_thread(path.unlink, missing_ok=True)

    @staticmethod
    def data_url(data, extension):
        mime = {"jpg": "image/jpeg", "pdf": "application/pdf"}.get(
            extension, f"image/{extension}"
        )
        return f"data:{mime};base64," + base64.b64encode(data).decode("ascii")

    async def get_presigned_url(self, category, file_id, extension):
        path = self.path(category, file_id, extension)
        try:
            data = await asyncio.to_thread(path.read_bytes)
        except FileNotFoundError:
            return None
        return self.data_url(data, extension)


class S3Client:
    def __init__(self):
        try:
            if not all(
                os.getenv(key)
                for key in [
                    "S3_BUCKET",
                    "S3_ENDPOINT",
                    "S3_ACCESS_KEY",
                    "S3_SECRET_KEY",
                ]
            ):
                raise KeyError
            self.bucket = os.environ["S3_BUCKET"]
            self.config = dict(
                endpoint_url=os.environ["S3_ENDPOINT"],
                aws_access_key_id=os.environ["S3_ACCESS_KEY"],
                aws_secret_access_key=os.environ["S3_SECRET_KEY"],
                region_name=os.getenv("S3_REGION", "gis-1"),
            )
        except KeyError:
            raise HTTPException(503, "Хранилище отключено")

    @asynccontextmanager
    async def client(self):
        try:
            async with get_session().create_client("s3", **self.config) as client:
                yield client
        except Exception:
            raise HTTPException(503, "Хранилище временно недоступно") from None

    async def upload_file(self, data, file_id, category, extension):
        async with self.client() as client:
            await client.put_object(
                Bucket=self.bucket, Key=f"{category}_{file_id}.{extension}", Body=data
            )
        return await self.get_presigned_url(category, file_id, extension)

    async def delete_file(self, category, file_id, extension):
        async with self.client() as client:
            await client.delete_object(
                Bucket=self.bucket, Key=f"{category}_{file_id}.{extension}"
            )

    async def get_presigned_url(self, category, file_id, extension):
        async with self.client() as client:
            return await client.generate_presigned_url(
                "get_object",
                Params={
                    "Bucket": self.bucket,
                    "Key": f"{category}_{file_id}.{extension}",
                },
                ExpiresIn=3600,
            )
