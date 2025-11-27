
from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker, declarative_base
from src.config import DB_USER, DB_PASS, DB_HOST, DB_PORT, DB_NAME

SYNC_DATABASE_URL = f"postgresql://{DB_USER}:{DB_PASS}@{DB_HOST}:{DB_PORT}/{DB_NAME}"

sync_engine = create_engine(SYNC_DATABASE_URL)
SyncSessionLocal = sessionmaker(autocommit=False, autoflush=False, bind=sync_engine)
Base = declarative_base()

def get_sync_session():
    """Синхронная сессия для Celery"""
    session = SyncSessionLocal()
    try:
        yield session
    finally:
        session.close()