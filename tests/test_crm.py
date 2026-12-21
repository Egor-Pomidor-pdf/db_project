from concurrent.futures import ThreadPoolExecutor
from datetime import date, timedelta
from threading import Barrier

import pytest
from sqlalchemy import create_engine, text
from sqlalchemy.exc import DBAPIError

from src.config import database_url


def event(c):
    return c.scalar(
        text("""INSERT INTO events(name,description,location_id,capacity,registration_open,date_start)
    VALUES('Race','demo',1,1,true,now()+interval '1 day') RETURNING id""")
    )


def test_permissions_and_constraints(db):
    engine = create_engine(database_url())
    for sql in [
        "DELETE FROM audit_log",
        "CREATE TABLE forbidden(i int)",
        "UPDATE event_registrations SET cancelled_at=now()",
        "INSERT INTO residents(fio,discount_value) VALUES('bad',110)",
    ]:
        with pytest.raises(DBAPIError), engine.begin() as c:
            c.exec_driver_sql(sql)
    engine.dispose()


def test_race(db):
    with db.begin() as c:
        ev = event(c)
    barrier = Barrier(2, timeout=10)

    def attempt(guest):
        try:
            with db.begin() as c:
                barrier.wait()
                c.execute(
                    text("SELECT register_resident(:ev,:g,1)"), {"ev": ev, "g": guest}
                )
            return "OK"
        except DBAPIError as e:
            return e.orig.pgcode

    with ThreadPoolExecutor(2) as pool:
        result = sorted(pool.map(attempt, [1, 2]))
        assert result == ["OK", "P1002"]
    with db.begin() as c:
        assert (
            c.scalar(
                text(
                    "SELECT count(*) FROM event_passes p JOIN event_registrations r ON r.id=p.registration_id WHERE event_id=:ev"
                ),
                {"ev": ev},
            )
            == 1
        )


def test_rollback(db):
    with db.begin() as c:
        ev = event(c)
        for table, op, call in [
            ("event_passes", "INSERT", "register_resident(:ev,1,1)"),
            ("events", "UPDATE", "cancel_event(:ev)"),
        ]:
            with pytest.raises(DBAPIError, match="forced failure"), c.begin_nested():
                c.exec_driver_sql(f"""CREATE FUNCTION fail_step() RETURNS trigger LANGUAGE plpgsql AS $$
                  BEGIN RAISE EXCEPTION 'forced failure'; END $$;
                  CREATE TRIGGER fail_second AFTER {op} ON {table} FOR EACH ROW EXECUTE FUNCTION fail_step()""")
                c.execute(text("SELECT " + call), {"ev": ev})
            assert c.scalar(
                text(
                    "SELECT count(*) FROM event_registrations WHERE event_id=:ev AND cancelled_at IS NULL"
                ),
                {"ev": ev},
            ) == int(table == "events")
            assert (
                c.scalar(
                    text(
                        "SELECT count(*) FROM audit_log WHERE entity='events' AND entity_id=:ev"
                    ),
                    {"ev": ev},
                )
                == 1
            )
            c.execute(text("SELECT " + call), {"ev": ev})
        assert c.scalar(
            text("SELECT cancelled_at FROM events WHERE id=:ev"), {"ev": ev}
        )


def test_api(client, db):
    assert "hashed_password" not in client.get("/auth/profile").text
    assert client.get("/health").status_code == 200
    paths = client.get("/openapi.json").json()["paths"]
    assert "/logs/admin/get_list" not in paths
    assert "/audit" in paths
    start = date.today()
    shifts = [
        dict(
            employer_id=1,
            location_id=1,
            work_date=str(start + timedelta(days=i)),
            number_work=1,
        )
        for i in [0, 7]
    ]
    path = "/workdays/admin/add_list_workdays"
    assert client.post(path, json=shifts).status_code == 200
    assert client.post(path, json=shifts).status_code == 409
    assert (
        len(
            client.get(f"/workdays/get_week_schedule_employer?week={start}&id=1").json()
        )
        == 1
    )
    assert (
        client.get("/workdays/get_workday_filter?location_id=1&limit=1").status_code
        == 200
    )
    data = dict(
        name="New",
        description="abc",
        location_id=1,
        date_start=str(start + timedelta(days=2)) + "T12:00",
        capacity=1,
        registration_open=True,
    )
    response = client.post("/events/admin/create_event", json=data)
    assert response.status_code == 200, response.text
    ev = response.json()["id"]
    assert (
        client.put(
            f"/events/admin/update_event?id={ev}", json={"name": "Test"}
        ).status_code
        == 200
    )
    assert client.post(f"/events/{ev}/registrations?resident_id=1").status_code == 201
    assert client.post(f"/events/{ev}/registrations?resident_id=2").status_code == 409
    assert client.post(f"/events/{ev}/cancel").json() == {"cancelled": 1}
    for i in range(1, 9):
        r = client.get(f"/reports/{i}?start=2024-01-01&finish=2028-01-01&location=1")
        assert r.status_code == 200, r.text
        assert (
            client.get(
                f"/reports/{i}?start=2024-01-01&finish=2028-01-01&location=1&descending=true"
            ).status_code
            == 200
        )


def test_reports(client, db):
    with db.begin() as c:
        c.exec_driver_sql("""
        INSERT INTO workdays(employer_id,location_id,work_date,number_work)
        VALUES(1,1,'2024-03-01',1),(1,1,'2024-03-02',1),(1,1,'2024-03-03',1),(2,1,'2024-03-03',1);
        INSERT INTO events(id,name,description,date_start,location_id,capacity)
        VALUES(777,'Test','D','2024-03-04 15:00+03',1,4),
        (778,'Previous','D','2024-02-04 15:00+03',1,4),
        (779,'Empty','D','2024-01-04 15:00+03',1,4);
        ALTER TABLE event_registrations DISABLE TRIGGER enforce_registration;
        INSERT INTO event_registrations(id,event_id,resident_id,registered_by,registered_at,cancelled_at)
        VALUES(70,778,1,1,'2024-02-01',null),(71,777,1,1,'2024-03-01',null),(72,777,2,1,'2024-03-01',null),(73,777,3,1,'2024-03-01','2024-03-02');
        ALTER TABLE event_registrations ENABLE TRIGGER enforce_registration;
        INSERT INTO event_passes(registration_id,issued_at,checked_by,checked_in_at)
        VALUES(70,'2024-02-02',1,'2024-02-04 15:00+03'),(71,'2024-03-02',1,'2024-03-04 15:00+03'),(72,'2024-03-02',null,null),(73,'2024-03-02',null,null);
        SELECT 1""")
    query = "/reports/7?start=2024-01-01&finish=2024-04-01&location=1"
    assert client.get(query).json() == []
    assert client.post("/reports/refresh").status_code == 200
    months = client.get(query).json()
    assert [r["rate"] for r in months] == [None, 100, 50]
    assert months[2]["change_pp"] == -50

    def report(i):
        return client.get(
            f"/reports/{i}?start=2024-03-01&finish=2024-04-01&location=1"
        ).json()

    assert [r["resident_id"] for r in report(5)] == [2]
    assert report(7)[0]["rate"] == 50
    assert [(r["share"], r["position"]) for r in report(8)] == [(75, 1), (25, 2)]
