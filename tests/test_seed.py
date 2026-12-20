from uuid import uuid4

from sqlalchemy import create_engine, text

from scripts.migrate import migrate
from scripts.report import report_query
from scripts.seed import seed
from src import config


def test_repeat_setup_and_reports(db, monkeypatch):
    name = f"seed_{uuid4().hex}_test"
    monkeypatch.setattr(config, "DB_NAME", name)
    with db.connect().execution_options(isolation_level="AUTOCOMMIT") as owner:
        owner.exec_driver_sql("CREATE DATABASE " + name)
        try:
            for _ in range(2):
                migrate()
                seed(None, 1, if_missing=True)
            with create_engine(config.database_url()).begin() as conn:
                conn.exec_driver_sql("SET LOCAL TIME ZONE 'Europe/Moscow'")
                day = conn.scalar(text("SELECT current_date"))
                for number in range(1, 9):
                    query, args = report_query(number, day)
                    assert conn.execute(text(query), args).first(), f"Empty Q{number}"
                assert conn.scalar(text("SELECT count(*) FROM workdays")) == 600
                maximum = conn.scalar(text("SELECT max(id) FROM event_registrations"))
                event = conn.scalar(
                    text("""
                    INSERT INTO events(name,description,location_id,capacity,
                                       registration_open,date_start)
                    VALUES('New','Demo',-1,1,true,now()+interval '1 day') RETURNING id
                """)
                )
                code = conn.scalar(
                    text("SELECT register_resident(:ev,-1,-1)"), {"ev": event}
                )
                assert (
                    conn.scalar(
                        text(
                            "SELECT registration_id FROM event_passes WHERE code=:code"
                        ),
                        {"code": code},
                    )
                    > maximum
                )
        finally:
            owner.exec_driver_sql("DROP DATABASE " + name + " WITH (FORCE)")
