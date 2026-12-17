"""Idempotent bootstrap. Run after Alembic."""

import os

import bcrypt
from sqlalchemy import text

from src.db.sync_database import sync_engine


def bootstrap():
    email = os.getenv("ADMIN_EMAIL", "admin@example.com").strip().lower()
    password = os.environ["ADMIN_PASSWORD"].encode()
    if not 12 <= len(password) <= 72:
        raise ValueError("ADMIN_PASSWORD must be 12-72 bytes")
    with sync_engine.begin() as conn:
        for i in range(1, 4):
            conn.execute(
                text("""INSERT INTO location(name,address,description)
            VALUES(:name,:addr,'Futura') ON CONFLICT(name) DO NOTHING"""),
                {"name": f"Futura {i}", "addr": f"Москва, ул. Садовая, {i}"},
            )
        conn.execute(
            text("""INSERT INTO employer(email,hashed_password,is_admin,fio,work_type,location_id)
         SELECT :email,:password,true,'Администратор','администратор',id
         FROM location WHERE name='Futura 1' ON CONFLICT DO NOTHING"""),
            {
                "email": email,
                "password": bcrypt.hashpw(password, bcrypt.gensalt()).decode(),
            },
        )


if __name__ == "__main__":
    bootstrap()
