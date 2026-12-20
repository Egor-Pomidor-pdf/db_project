"""Run on the dedicated synthetic benchmark database."""

import argparse
import json
from pathlib import Path
from statistics import median

from sqlalchemy import create_engine, text

from scripts.report import report_query
from src.config import DB_NAME, database_url


def print_plan(node, indent=""):
    name = node.get("Relation Name", node.get("Index Name", ""))
    print(
        f"{indent}{node['Node Type']} {name}  rows={node['Actual Rows']} "
        f"loops={node['Actual Loops']}  hit={node['Shared Hit Blocks']} "
        f"read={node['Shared Read Blocks']}"
    )
    for child in node.get("Plans", []):
        print_plan(child, indent + "  ")


def measure(conn, sql, args, tag, plans):
    times = []
    for i in range(6):
        result = conn.execute(
            text("EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) " + sql), args
        ).scalar_one()[0]
        if i:
            times.append((result["Execution Time"], result))
    elapsed, plan = sorted(times, key=lambda x: x[0])[2]
    (plans / f"{tag}.json").write_text(
        json.dumps(plan, indent=2, ensure_ascii=False), encoding="utf8"
    )
    node = plan["Plan"]
    print(f"\n{tag}  {elapsed:.3f} ms")
    print_plan(node)
    return f"{elapsed:.3f} | {node['Shared Hit Blocks']} / {node['Shared Read Blocks']}"


def write_cost(conn):
    times = []
    for i in range(6):
        with conn.begin_nested() as sp:
            result = conn.exec_driver_sql("""EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON)
              INSERT INTO events(name,description,date_start,location_id)
              SELECT 'Benchmark','Demo',now(),-1 FROM generate_series(1,1000)""").scalar_one()
            if i:
                times.append(result[0]["Execution Time"])
            sp.rollback()
    return median(times)


def run(output=Path("docs")):
    if not DB_NAME.endswith("_bench"):
        raise ValueError("Requires *_bench")
    plans = output / "plans"
    plans.mkdir(exist_ok=True, parents=True)
    with create_engine(database_url(migrate=True)).connect() as conn:
        counts = [
            conn.scalar(text(f"SELECT count(*) FROM {table}"))
            for table in ("workdays", "events", "event_registrations", "event_passes")
        ]
        if sum(counts) < 100000:
            raise ValueError("Seed at scale 100 first")
        conn.exec_driver_sql("SET LOCAL TIME ZONE 'Europe/Moscow'")
        conn.exec_driver_sql("SELECT refresh_attendance()")
        conn.exec_driver_sql("ANALYZE")
        day = conn.scalar(text("SELECT current_date"))
        conn.exec_driver_sql("DROP INDEX IF EXISTS event_location_start")
        conn.exec_driver_sql("DROP INDEX idx_workdays_location_date")
        base = (
            conn.scalar(
                text(
                    "SELECT pg_get_viewdef('mv_location_attendance_monthly'::regclass)"
                )
            )
            .strip()
            .rstrip(";")
        )
        rows = []
        for i in [1, 4, 7]:
            sql, args = report_query(i, day)
            before = (
                sql.replace("mv_location_attendance_monthly", "(" + base + ") monthly")
                if i == 7
                else sql
            )
            expected = conn.execute(text(before), args).all()
            if not expected:
                raise ValueError(f"Q{i} returned no rows. Check the dataset date.")
            b = measure(conn, before, args, f"q{i}-before", plans)
            if i == 1:
                conn.exec_driver_sql(
                    "CREATE INDEX idx_workdays_location_date ON workdays(location_id,work_date)"
                )
            if i == 4:
                cost_before = write_cost(conn)
                conn.exec_driver_sql(
                    "CREATE INDEX event_location_start ON events(location_id,date_start)"
                )
                cost_after = write_cost(conn)
            if expected != conn.execute(text(sql), args).all():
                raise RuntimeError(f"Q{i} results differ after optimization")
            a = measure(conn, sql, args, f"q{i}-after", plans)
            rows.append(f"| Q{i} | {len(expected)} | {b} | {a} |")
        refresh = conn.exec_driver_sql(
            "EXPLAIN (ANALYZE, FORMAT JSON) SELECT refresh_attendance()"
        ).scalar_one()[0]["Execution Time"]
        size = conn.scalar(
            text("SELECT pg_size_pretty(pg_relation_size('event_location_start'))")
        )
        version = conn.scalar(text("SHOW server_version"))
        conn.rollback()
    result = f"""# Измерения PostgreSQL {version}

Дата {day}. Набор из {sum(counts)} строк. Смены, события, регистрации и пропуска соответственно {counts}.
Точка −1. Для Q1 начало за 7 дней до замера, Q4 с даты замера. Конец через 15 дней.
Для Q7 границы по началам месяцев [{args["start"]}, {args["finish"]}).
После ANALYZE и одного прогрева взята медиана пяти запусков EXPLAIN (ANALYZE, BUFFERS). Буферы показаны как hit / read. Результаты до и после совпали.

| Запрос | Строк | До, мс | Буферы | После, мс | Буферы |
|---|---:|---:|---:|---:|---:|
{chr(10).join(rows)}

Q1 проверяет уже имеющийся индекс смен по точке и дате. Q4 проверяет индекс событий по тем же критериям ({size}).
Для Q7 сравнивается вычисление агрегатов по исходным таблицам и чтение материализованной сводки. Её обновление заняло {refresh:.3f} мс.
Вставка 1000 событий с аудитом до и после индекса Q4 заняла {cost_before:.3f} и {cost_after:.3f} мс. Разницу одного локального прогона следует перепроверять на целевом сервере.
Файлы планов находятся в plans/. Все изменения индексов и тестовые вставки выполняются в откатываемой транзакции.
"""
    (output / "performance.md").write_text(result, encoding="utf8")
    print(result)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--output", type=Path, default=Path("docs"))
    run(parser.parse_args().output)
