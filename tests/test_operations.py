import secrets
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timedelta, timezone
from threading import Barrier, Event

import pytest
from sqlalchemy import text


def test_unprotected(db):
    with db.begin() as c:
        c.exec_driver_sql("CREATE TABLE race_demo(guest int)")
    barrier = Barrier(2, timeout=10)

    def attempt(guest):
        with db.begin() as c:
            assert c.scalar(text("SELECT count(*) FROM race_demo")) == 0
            barrier.wait()
            c.execute(text("INSERT INTO race_demo VALUES(:guest)"), {"guest": guest})

    with ThreadPoolExecutor(2) as pool:
        list(pool.map(attempt, [1, 2]))
    with db.begin() as c:
        assert c.scalar(text("SELECT count(*) FROM race_demo")) == 2
        c.exec_driver_sql("DROP TABLE race_demo")


@pytest.mark.parametrize(
    "first,rollback,cancel", [(1, True, False), (2, True, False), (1, False, True)]
)
def test_waiter(db, first, rollback, cancel):
    with db.begin() as c:
        ev = c.scalar(
            text("""INSERT INTO events(name,description,location_id,capacity,registration_open,date_start)
         VALUES('Wait','demo',1,1,true,now()+interval '1 day') RETURNING id""")
        )
    started = Event()

    def second():
        with db.begin() as other:
            started.set()
            query = (
                "SELECT cancel_event(:ev)"
                if cancel
                else "SELECT register_resident(:ev,:guest,1)"
            )
            return other.scalar(text(query), {"ev": ev, "guest": 3 - first})

    with ThreadPoolExecutor(1) as pool, db.connect() as c:
        c.execute(
            text("SELECT register_resident(:ev,:guest,1)"), {"ev": ev, "guest": first}
        )
        future = pool.submit(second)
        assert started.wait(5)
        if rollback:
            c.rollback()
        else:
            c.commit()
        assert future.result(timeout=5)
        assert c.scalar(
            text(
                "SELECT count(*) FROM event_registrations WHERE event_id=:ev AND cancelled_at IS NULL"
            ),
            {"ev": ev},
        ) == int(not cancel)


def test_crud(client):
    loc = dict(name="New place", address="Lake", description="Test")
    lid = client.post("/locations/add_location", json=loc).json()["id"]
    assert (
        client.patch(f"/locations/{lid}", json={"name": "Changed"}).status_code == 200
    )
    assert client.get(f"/locations/{lid}").json()["name"] == "Changed"
    card = dict(title="Test", description="Demo", exp="pdf", location_id=lid)
    cid = client.post("/cards/admin/add_card", json=card).json()["id"]
    assert (
        client.put(
            "/cards/admin/update_manual", json=dict(card, id=cid, title="New")
        ).status_code
        == 200
    )
    assert client.get("/cards/get_list_cards?title=New").json()[0]["id"] == cid
    assert client.delete(f"/cards/admin/delete_card?id={cid}").status_code == 200
    assert client.delete(f"/locations/{lid}").status_code == 200
    guest = dict(fio="Test", discount_value=10)
    rid = client.post("/residents/admin/add_resident", json=guest).json()["id"]
    assert (
        client.put(
            f"/residents/admin/update_resident?id={rid}", json={"discount_value": 0}
        ).status_code
        == 200
    )
    assert client.get(f"/residents/get_resident?id={rid}").json()["discount_value"] == 0
    assert (
        client.delete(f"/residents/admin/delete_resident?id={rid}").status_code == 200
    )
    assert client.get(f"/residents/get_resident?id={rid}").status_code == 404
    assert client.get("/residents/get_list_residents?page=0").status_code == 422


def test_roles_and_auth(client, db, monkeypatch):
    from src.celery import celery_app
    from src.utils.jwt_tokens import hash_password

    email = "new@example.com"
    data = dict(
        email=email,
        fio="Old",
        is_admin=False,
        work_type="staff",
        date_of_birth="1998-01-01",
        location_id=1,
    )
    emp = client.post("/auth/admin/register", json=data).json()["id"]
    delivered = []

    async def invite(address):
        delivered.append(address)

    monkeypatch.setattr(celery_app, "invite", invite)
    assert celery_app.deliver.run()
    assert delivered == [email]
    password = secrets.token_urlsafe(24)
    with db.begin() as c:
        c.execute(
            text("UPDATE employer SET hashed_password=:pw WHERE id=:emp"),
            {"pw": hash_password(password), "emp": emp},
        )
    auth = client.post(
        "/auth/token", data=dict(username=email, password=password)
    ).json()
    headers = {"Authorization": "Bearer " + auth["access_token"]}
    assert client.get("/audit", headers=headers).status_code == 403
    assert (
        client.post("/locations/add_location", headers=headers, json={}).status_code
        == 403
    )
    assert (
        client.get("/audit", headers={"Authorization": "Bearer bad"}).status_code == 401
    )
    assert client.post("/auth/refresh").status_code == 200
    assert (
        client.post(
            "/auth/change-password",
            headers=headers,
            json={
                "current_password": password,
                "new_password": secrets.token_urlsafe(20),
            },
        ).status_code
        == 200
    )
    assert client.post("/auth/refresh").status_code == 401
    assert (
        client.delete(f"/employers/admin/delete_employer?employer_id={emp}").status_code
        == 200
    )


def test_import(db, tmp_path):
    from scripts.shifts import load

    csv = tmp_path / "shifts.csv"
    first = "employer_id,location_id,work_date,number_work\n1,1,2035-02-02,1\n"
    csv.write_text(first + "1,1,2035-02-02,1\n")
    with pytest.raises(ValueError, match="Line 3"):
        load(csv)
    csv.write_text(first)
    assert load(csv) == 1
    with pytest.raises(ValueError, match="Line 2"):
        load(csv)


def test_admission(client, db):
    start = datetime.now(timezone(timedelta(hours=3))).replace(
        hour=23, minute=59, second=59
    )
    event = dict(
        name="Pass",
        description="abc",
        location_id=1,
        date_start=start.isoformat(),
        capacity=1,
        registration_open=True,
    )
    ev = client.post("/events/admin/create_event", json=event).json()["id"]
    ticket = client.post(f"/events/{ev}/registrations?resident_id=2").json()["code"]
    assert client.delete(f"/passes/{ticket}").status_code == 200
    assert client.post(f"/passes/{ticket}/check-in").status_code == 409
    ticket = client.post(f"/events/{ev}/registrations?resident_id=1").json()["code"]
    assert client.post(f"/passes/{ticket}/check-in").status_code == 200
    assert client.post(f"/passes/{ticket}/check-in").status_code == 409
    assert client.post(f"/events/{ev}/cancel").status_code == 409
