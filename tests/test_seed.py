from uuid import uuid4

from sqlalchemy import create_engine, text

from scripts.migrate import migrate
from scripts.report import report_query
from scripts.seed import seed
from src import config


def check_demo_profiles(conn):
    staff = conn.exec_driver_sql("""
        SELECT count(*), count(date_of_birth), count(contacts), count(description),
               count(DISTINCT contacts->>0)
        FROM employer WHERE id < 0
    """).one()
    assert staff == (200, 190, 195, 195, 195)
    complete = conn.exec_driver_sql("""
        SELECT count(*) FROM employer
        WHERE id < 0 AND date_of_birth IS NOT NULL AND contacts IS NOT NULL
          AND description IS NOT NULL
        GROUP BY location_id
    """).scalars().all()
    assert complete == [18] * 10
    residents = conn.exec_driver_sql("""
        SELECT count(*), count(description) FROM residents WHERE id < 0
    """).one()
    assert residents == (500, 475)


def test_repeat_setup_and_reports(db, monkeypatch):
    name = f"seed_{uuid4().hex}_test"
    monkeypatch.setattr(config, "DB_NAME", name)
    with db.connect().execution_options(isolation_level="AUTOCOMMIT") as owner:
        owner.exec_driver_sql("CREATE DATABASE " + name)
        try:
            migrate()
            seed(None, 1, if_missing=True)
            app = create_engine(config.database_url())
            with app.begin() as conn:
                check_demo_profiles(conn)
                # Simulate missing fields from the old seed alongside manual edits.
                conn.exec_driver_sql("""
                    UPDATE employer SET date_of_birth=NULL, contacts=NULL,
                        description='Моя заметка' WHERE id=-1;
                    UPDATE residents SET description=NULL WHERE id=-1;
                    UPDATE residents SET description='Моя заметка' WHERE id=-2;
                    INSERT INTO residents(fio, discount_value) VALUES('Новый гость', 0);
                """)
            migrate()
            seed(None, 1, if_missing=True)
            with app.begin() as conn:
                check_demo_profiles(conn)
                assert conn.exec_driver_sql(
                    "SELECT description FROM employer WHERE id=-1"
                ).scalar_one() == "Моя заметка"
                assert conn.exec_driver_sql(
                    "SELECT description FROM residents WHERE id=-2"
                ).scalar_one() == "Моя заметка"
                assert conn.exec_driver_sql(
                    "SELECT description FROM residents WHERE id>0"
                ).scalar_one() is None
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
