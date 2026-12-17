"""Run as the schema owner on a dedicated Futura database."""

import os

from alembic.config import Config
from psycopg2 import sql
from sqlalchemy import create_engine

from alembic import command
from src.config import DB_PASS, DB_USER, database_url


def migrate():
    if not DB_USER or not DB_PASS or DB_USER == os.environ["MIGRATION_USER"]:
        raise RuntimeError("Set distinct migration and application credentials")
    command.upgrade(Config("alembic.ini"), "head")
    engine = create_engine(database_url(migrate=True))
    with engine.begin() as conn:
        with conn.connection.cursor() as cur:
            role = sql.Identifier(DB_USER)
            cur.execute(
                "SELECT rolsuper,rolcreatedb,rolcreaterole FROM pg_roles WHERE rolname=%s",
                (DB_USER,),
            )
            row = cur.fetchone()
            if row and any(row):
                raise RuntimeError("Refusing privileged app role")
            if not row:
                cur.execute(
                    sql.SQL("CREATE ROLE {} LOGIN PASSWORD %s").format(role), (DB_PASS,)
                )
            for grant in [
                "USAGE ON SCHEMA public",
                "SELECT,INSERT,UPDATE ON employer,location,notifications",
                "SELECT,INSERT ON logs,events",
                "DELETE ON events",
                "UPDATE(name,description,location_id,date_start,capacity,registration_open) ON events",
                "SELECT,INSERT,UPDATE,DELETE ON residents,cards,workdays",
                "SELECT ON audit_log,event_registrations,event_passes,v_shift_details,v_event_occupancy,mv_location_attendance_monthly,report_refresh",
                "USAGE ON SEQUENCE employer_id_seq,location_id_seq,residents_id_seq,cards_id_seq,events_id_seq,workdays_id_seq,notifications_id_seq",
                "EXECUTE ON FUNCTION register_resident(int,int,int),cancel_event(int),process_pass(uuid,int,boolean),refresh_attendance()",
            ]:
                cur.execute(sql.SQL("GRANT " + grant + " TO {}").format(role))
            cur.execute("SELECT pg_get_serial_sequence('logs','id')::regclass::oid")
            seq = cur.fetchone()[0]
            cur.execute("SELECT relname FROM pg_class WHERE oid=%s", (seq,))
            cur.execute(
                sql.SQL("GRANT USAGE ON SEQUENCE {} TO {}").format(
                    sql.Identifier(cur.fetchone()[0]), role
                )
            )
    engine.dispose()


if __name__ == "__main__":
    migrate()
