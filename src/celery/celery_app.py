import asyncio

import httpx
from redis.asyncio import Redis
from sqlalchemy import text

from celery import Celery
from src.config import BOT_URL, REDIS_URL
from src.db.sync_database import sync_engine

app = Celery("futura", broker=REDIS_URL)
app.conf.beat_schedule = {
    "notifications": {"task": "deliver", "schedule": 10.0},
    "reports": {"task": "refresh", "schedule": 3600.0},
}


@app.task(name="refresh")
def refresh():
    with sync_engine.begin() as conn:
        conn.execute(text("SELECT refresh_attendance()"))


async def invite(email):
    from src.utils.password_manager import PasswordManager

    async with Redis.from_url(REDIS_URL, decode_responses=True) as redis:
        await PasswordManager(redis).save_code_and_send(None, email)


@app.task(name="deliver")
def deliver():
    with sync_engine.begin() as conn:
        row = (
            conn.execute(
                text("""SELECT * FROM notifications WHERE delivered_at IS NULL
         AND attempts<5 ORDER BY attempts,id LIMIT 1 FOR UPDATE SKIP LOCKED""")
            )
            .mappings()
            .first()
        )
        if not row:
            return
        try:
            if row.kind == "invite":
                asyncio.run(invite(row.payload["email"]))
            elif BOT_URL:
                httpx.post(
                    BOT_URL.rstrip("/") + "/send_message",
                    json=row.payload,
                    headers={"Idempotency-Key": str(row.id)},
                    timeout=10,
                ).raise_for_status()
        except Exception:
            conn.execute(
                text("UPDATE notifications SET attempts=attempts+1 WHERE id=:id"),
                {"id": row.id},
            )
            return False
        conn.execute(
            text("UPDATE notifications SET delivered_at=now() WHERE id=:id"),
            {"id": row.id},
        )
        return True
