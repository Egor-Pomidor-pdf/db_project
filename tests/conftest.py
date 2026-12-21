import os
from uuid import uuid4

import pytest
from alembic.config import Config
from sqlalchemy import create_engine, text

from alembic import command
from src.config import database_url


@pytest.fixture(scope="session")
def db():
    url = database_url(migrate=True)
    name = "futura_" + uuid4().hex + "_test"
    root = create_engine(url, isolation_level="AUTOCOMMIT")
    with root.connect() as c:
        c.exec_driver_sql("CREATE DATABASE " + name)
    from src import config

    config.DB_NAME = name
    os.environ["DB_NAME"] = name
    engine = create_engine(url.set(database=name))
    try:
        command.upgrade(Config("alembic.ini"), "7574eb44ad62")
        with engine.begin() as c:
            c.exec_driver_sql("""
            INSERT INTO location(name,address,description) VALUES('Test','A','B');
            INSERT INTO employer(email,hashed_password,is_admin,fio,work_type,location_id)
            VALUES('old@example.com','!',false,'Old','staff',1);
            INSERT INTO db_logs(admin_id,type,action,object_action) VALUES(1,'EVENTS','CREATED','old');
            INSERT INTO events(name,date_start,description) VALUES('legacy','2024-01-10 10:00','old');
            """)
        from scripts.migrate import migrate

        command.upgrade(Config("alembic.ini"), "futura_04")
        with engine.begin() as c:
            assert c.scalar(text("SELECT object_action FROM logs WHERE id=1")) == "old"
            c.exec_driver_sql("UPDATE events SET description='updated' WHERE id=1")

        migrate()
        from src.init_data import bootstrap

        bootstrap()
        bootstrap()
        with engine.begin() as c:
            assert c.scalar(text("SELECT to_regclass('public.logs')")) is None
            assert c.scalar(text("SELECT to_regclass('public.db_logs')")) is None
            previous = c.scalar(
                text(
                    "SELECT before_data->>'description' FROM audit_log "
                    "WHERE entity='events' AND entity_id=1 AND operation='UPDATE'"
                )
            )
            assert previous == "old"
            assert c.scalar(text("SELECT count(*) FROM employer WHERE is_admin")) == 1
            assert (
                c.scalar(
                    text(
                        "SELECT date_start AT TIME ZONE 'Europe/Moscow' FROM events WHERE id=1"
                    )
                ).hour
                == 10
            )
            c.exec_driver_sql(
                "INSERT INTO residents(fio,discount_value) VALUES('Alice',10),('Bob',15),('Eve',20)"
            )
        yield engine
    finally:
        engine.dispose()
        with root.connect() as c:
            c.exec_driver_sql("DROP DATABASE " + name + " WITH (FORCE)")
        config.DB_NAME = url.database
        os.environ["DB_NAME"] = url.database
        root.dispose()


@pytest.fixture(scope="session")
def client(db):
    from fakeredis.aioredis import FakeRedis
    from fastapi.testclient import TestClient

    from src.db.async_cache import RedisPool
    from src.main import app

    async def init(self):
        self._pool = FakeRedis(decode_responses=True).connection_pool

    with pytest.MonkeyPatch.context() as mp:
        mp.setattr(RedisPool, "init", init)
        with TestClient(app) as client:
            response = client.post(
                "/auth/token",
                data={
                    "username": os.getenv("ADMIN_EMAIL", "admin@example.com"),
                    "password": os.environ["ADMIN_PASSWORD"],
                },
            )
            assert response.status_code == 200, response.text[:100]
            client.headers["Authorization"] = (
                "Bearer " + response.json()["access_token"]
            )
            yield client
