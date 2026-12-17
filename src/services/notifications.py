import json

from sqlalchemy import text


async def enqueue(uow, kind, payload):
    await uow.session.execute(
        text(
            "INSERT INTO notifications(kind,payload) VALUES(:kind,CAST(:payload AS jsonb))"
        ),
        {"kind": kind, "payload": json.dumps(payload)},
    )
