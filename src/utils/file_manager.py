import os
from contextlib import asynccontextmanager

from aiobotocore.session import get_session
from fastapi import HTTPException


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
