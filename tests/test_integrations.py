from datetime import date, timedelta

from fastapi import HTTPException


def test_schedule_change(client):
    day = "2032-05-01"
    data = dict(work_date=day, employer_id=1, location_id=1, number_work=2)
    shift = client.post("/workdays/admin/add_workday", json=data).json()[0]
    change = dict(id=shift, location_id=1, employer_id=2, old_employer_id=1)
    url = f"/workdays/admin/{shift}/update_workday"
    assert client.put(url, json=dict(change, id=shift + 1)).status_code == 422
    assert client.put(url, json=change).json()["employer_id"] == 2
    assert client.put(url, json=change).status_code == 409
    assert (
        client.request(
            "DELETE",
            "/workdays/admin/delete_workday",
            json=dict(data, id=shift, employer_id=2),
        ).status_code
        == 200
    )
    assert client.get("/audit").json()[0]["operation"] == "DELETE"


def test_file_replace(client, monkeypatch):
    from src.api import files

    calls = []

    class MockStorage:
        async def upload_file(self, *args):
            calls.append("upload")
            raise HTTPException(503, "Unavailable")

        async def delete_file(self, *args):
            calls.append("delete")

    monkeypatch.setattr(files, "S3Client", MockStorage)
    path = "/files/resident/1/update-file?expansion=png&old_expansion=jpg"
    assert client.post(path, files={"photo": ("bad.png", b"bad")}).status_code == 422
    assert (
        client.post(
            path, files={"photo": ("test.png", b"\x89PNG\r\n\x1a\n")}
        ).status_code
        == 503
    )
    assert calls == ["upload"]


def test_local_upload(client, monkeypatch, tmp_path):
    monkeypatch.setenv("LOCAL_FILES_DIR", str(tmp_path))
    monkeypatch.delenv("S3_ENDPOINT", raising=False)
    prefix = "/files/resident/1/"
    read = prefix + "get-photo?expansion=png"
    assert client.get(read).json()["file_url"] is None
    content = b"\x89PNG\r\n\x1a\n"
    upload = client.post(
        prefix + "upload-photo?expansion=png", files={"photo": ("image.png", content)}
    )
    assert upload.status_code == 200
    assert client.get(read).json()["file_url"] == "data:image/png;base64,iVBORw0KGgo="
    assert client.delete(prefix + "delete-photo?expansion=png").status_code == 200
    assert client.get(read).json()["file_url"] is None


def test_event_list(client):
    day = date.today() + timedelta(days=21)
    payload = dict(
        name="Listing",
        description="Test",
        date_start=day.isoformat() + "T14:00:00",
        location_id=1,
    )
    ev = client.post("/events/admin/create_event", json=payload).json()["id"]
    assert client.get(f"/events/{ev}").json()["name"] == "Listing"
    assert client.get(f"/events/{ev}").json()["location_id"] == 1
    assert (
        client.get(
            f"/events/get_events_with_filters?target_date={day}&name=Listing"
        ).json()[0]["id"]
        == ev
    )
    assert client.delete(f"/events/admin/delete_event?id={ev}").status_code == 200
    assert client.get(f"/events/{ev}").status_code == 404
