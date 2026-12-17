from alembic import context
from sqlalchemy import create_engine, pool
from src.config import database_url
from src.db.database import Base
from src.models import items, peoples  # noqa: F401

url = database_url(migrate=True)
if context.is_offline_mode():
    context.configure(url=url, target_metadata=Base.metadata, literal_binds=True)
    with context.begin_transaction():
        context.run_migrations()
else:
    engine = create_engine(url, poolclass=pool.NullPool)
    with engine.connect() as connection:
        context.configure(connection=connection, target_metadata=Base.metadata)
        with context.begin_transaction():
            context.run_migrations()
