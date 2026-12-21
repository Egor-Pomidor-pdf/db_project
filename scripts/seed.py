"""Deterministic fixtures in a dedicated demo/bench database."""

import argparse
from datetime import date
from pathlib import Path

from sqlalchemy import create_engine, text

from src.config import database_url


def seed(day, scale, *, if_missing=False):
    url = database_url(migrate=True)
    name = url.database or ""
    if not name.endswith(("_demo", "_bench", "_test")) or not 1 <= scale <= 1000:
        raise ValueError(
            "Use a dedicated *_demo, *_bench or *_test DB and scale 1..1000"
        )
    if scale > 1 and not name.endswith("_bench"):
        raise ValueError("Use *_bench for load data")
    if if_missing and scale == 1 and name.endswith("_bench"):
        raise ValueError("Set DB_NAME to a dedicated *_demo database for setup")
    engine = create_engine(url)
    with engine.begin() as conn:
        conn.execute(text("SELECT pg_advisory_xact_lock(736274)"))
        conn.exec_driver_sql("SET LOCAL TIME ZONE 'Europe/Moscow'")
        day = day or conn.scalar(text("SELECT current_date"))
        if conn.scalar(text("SELECT EXISTS(SELECT FROM location WHERE id=-1)")):
            if not if_missing:
                raise RuntimeError(
                    "Dataset already present. Use a fresh database to change scale or date."
                )
            print(f"{name} — existing dataset, filling missing demo profile fields")
        else:
            print(f"{name} — loading day={day}, scale={scale}")
            sql = Path("sql/seed.sql").read_text(encoding="utf8")
            conn.execute(text(sql), {"day": day, "scale": scale})

        # Older datasets omitted all optional fields on staff and residents.
        profiles = Path("sql/seed_profiles.sql").read_text(encoding="utf8")
        conn.execute(text(profiles), {"day": day})

        # Explicit fixture IDs bypass IDENTITY. Also repair earlier demo imports.
        conn.exec_driver_sql(
            "LOCK TABLE event_registrations IN SHARE ROW EXCLUSIVE MODE"
        )
        maximum = conn.scalar(text("SELECT max(id) FROM event_registrations"))
        next_id = conn.scalar(
            text("SELECT last_value + is_called::int FROM event_registrations_id_seq")
        )
        if maximum is not None and next_id <= maximum:
            conn.exec_driver_sql(
                f"ALTER TABLE event_registrations ALTER COLUMN id RESTART WITH {maximum + 1}"
            )
        total = 0
        for table in ("workdays", "events", "event_registrations", "event_passes"):
            count = conn.scalar(text(f"SELECT count(*) FROM {table}"))
            total += count
            print(table, count)
        minimum = 100000 if scale >= 100 else 1000
        if total < minimum:
            raise RuntimeError(
                f"Expected at least {minimum} operational rows, got {total}"
            )
        print(
            "total",
            total,
            "revision",
            conn.scalar(text("SELECT version_num FROM alembic_version")),
        )
    with engine.connect().execution_options(isolation_level="AUTOCOMMIT") as conn:
        conn.exec_driver_sql("ANALYZE")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--day", type=date.fromisoformat)
    parser.add_argument("--scale", type=int, default=1)
    parser.add_argument("--if-missing", action="store_true")
    args = parser.parse_args()
    seed(args.day, args.scale, if_missing=args.if_missing)
