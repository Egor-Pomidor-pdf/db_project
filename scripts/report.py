"""Show the same SQL as the reports API, without HTTP pagination."""

import argparse
from datetime import timedelta
from pathlib import Path

from sqlalchemy import create_engine, text

from src.config import DB_NAME, database_url


def report_query(number, day):
    sql = Path(f"sql/reports/q{number}.sql").read_text(encoding="utf8").strip()
    start = day - timedelta(days={1: 7, 2: 7, 3: 7, 4: 0, 6: 21}.get(number, 365))
    finish = day + timedelta(days=15)
    if number in (7, 8):
        start = day.replace(year=day.year - 1, day=1)
        finish = (finish.replace(day=1) + timedelta(days=32)).replace(day=1)
    args = dict(location=-1, start=start, finish=finish)
    if number == 3:
        args["threshold"] = 0
    return sql, args


def show(number, explain=False):
    with create_engine(database_url()).connect() as conn:
        conn.exec_driver_sql("SET TRANSACTION READ ONLY")
        conn.exec_driver_sql("SET LOCAL TIME ZONE 'Europe/Moscow'")
        day = conn.scalar(text("SELECT current_date"))
        sql, args = report_query(number, day)
        if explain:
            sql = "EXPLAIN (ANALYZE, BUFFERS)\n" + sql
        query = text(sql).bindparams(**args)
        print(f"{DB_NAME} / Q{number}")
        print(
            query.compile(conn, compile_kwargs={"literal_binds": True}), ";\n", sep=""
        )
        rows = conn.execute(query)
        if explain:
            for line in rows.scalars():
                print(line)
        else:
            print(" | ".join(rows.keys()))
            for row in rows.fetchmany(10):
                print(" | ".join("NULL" if v is None else str(v) for v in row))
            print(f"Показано до 10 строк из {rows.rowcount}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("number", type=int, choices=range(1, 9))
    parser.add_argument("--explain", action="store_true")
    args = parser.parse_args()
    show(args.number, args.explain)
