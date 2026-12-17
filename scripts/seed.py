"""Deterministic fixtures in a dedicated demo/bench database."""

import argparse
from datetime import date
from pathlib import Path

from sqlalchemy import create_engine, text

from src.config import DB_NAME, database_url


def seed(day, scale):
    if not DB_NAME.endswith(("_demo", "_bench", "_test")) or not 1 <= scale <= 1000:
        raise ValueError(
            "Use a dedicated *_demo, *_bench or *_test DB and scale 1..1000"
        )
    if scale > 1 and not DB_NAME.endswith("_bench"):
        raise ValueError("Use *_bench for load data")
    engine = create_engine(database_url(migrate=True))
    with engine.begin() as conn:
        conn.execute(text("SELECT pg_advisory_xact_lock(736274)"))
        if conn.scalar(text("SELECT EXISTS(SELECT FROM events WHERE id=-1)")):
            raise RuntimeError(
                "Dataset already present. Use a fresh database to change scale or date."
            )
        sql = Path("sql/seed.sql").read_text(encoding="utf8")
        conn.execute(text(sql), {"day": day, "scale": scale})
        for table in ("workdays", "events", "event_registrations", "event_passes"):
            print(table, conn.scalar(text(f"SELECT count(*) FROM {table}")))
    with engine.connect().execution_options(isolation_level="AUTOCOMMIT") as conn:
        conn.exec_driver_sql("ANALYZE")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--day", type=date.fromisoformat, default=date.today())
    parser.add_argument("--scale", type=int, default=1)
    args = parser.parse_args()
    seed(args.day, args.scale)
