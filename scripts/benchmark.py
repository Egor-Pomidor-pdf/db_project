"""Run on the dedicated synthetic benchmark database."""

import json
from datetime import timedelta
from pathlib import Path
from statistics import median

from sqlalchemy import create_engine, text

from src.config import DB_NAME, database_url

OUT = Path("docs/plans")


def measure(conn, sql, args, tag):
    times = []
    for i in range(6):
        result = conn.execute(
            text("EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) " + sql), args
        ).scalar_one()[0]
        if i:
            times.append((result["Execution Time"], result))
    elapsed, plan = sorted(times, key=lambda x: x[0])[2]
    (OUT / f"{tag}.json").write_text(
        json.dumps(plan, indent=2, ensure_ascii=False), encoding="utf8"
    )
    node = plan["Plan"]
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


def run():
    if not DB_NAME.endswith("_bench"):
        raise ValueError("Requires *_bench")
    OUT.mkdir(exist_ok=True, parents=True)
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
            sql = Path(f"sql/reports/q{i}.sql").read_text(encoding="utf8")
            before = (
                sql.replace("mv_location_attendance_monthly", "(" + base + ") monthly")
                if i == 7
                else sql
            )
            args = dict(
                location=-1,
                start=day - timedelta(days={1: 7, 4: 0, 7: 365}[i]),
                finish=day + timedelta(days=15),
            )
            expected = conn.execute(text(before), args).all()
            assert expected
            b = measure(conn, before, args, f"q{i}-before")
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
            assert expected == conn.execute(text(sql), args).all()
            a = measure(conn, sql, args, f"q{i}-after")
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
Точка −1. Для Q1 начало за 7 дней до замера, Q4 с даты замера, Q7 за 365 дней. Конец через 15 дней.
После ANALYZE и одного прогрева взята медиана пяти запусков EXPLAIN (ANALYZE, BUFFERS). Буферы показаны как hit / read. Результаты до и после совпали.

| Запрос | Строк | До, мс | Буферы | После, мс | Буферы |
|---|---:|---:|---:|---:|---:|
{chr(10).join(rows)}

Q1 проверяет уже имеющийся индекс смен по точке и дате. Q4 проверяет индекс событий по тем же критериям ({size}).
Для Q7 сравнивается вычисление агрегатов по исходным таблицам и чтение материализованной сводки. Её обновление заняло {refresh:.3f} мс.
Вставка 1000 событий с аудитом до и после индекса Q4 заняла {cost_before:.3f} и {cost_after:.3f} мс. Разницу одного локального прогона следует перепроверять на целевом сервере.
Файлы планов находятся в plans/. Все изменения индексов и тестовые вставки выполняются в откатываемой транзакции.
"""
    Path("docs/performance.md").write_text(result, encoding="utf8")
    print(result)


if __name__ == "__main__":
    run()
