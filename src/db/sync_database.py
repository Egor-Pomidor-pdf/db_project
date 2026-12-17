from sqlalchemy import create_engine

from src.config import database_url

SYNC_DATABASE_URL = database_url(asynchronous=False)

sync_engine = create_engine(SYNC_DATABASE_URL)
