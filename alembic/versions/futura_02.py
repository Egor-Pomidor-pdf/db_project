"""Align log table names without discarding history."""

from alembic import op
from sqlalchemy import inspect

revision = "futura_02"
down_revision = "7574eb44ad62"


def upgrade():
    tables = set(inspect(op.get_bind()).get_table_names())
    names = tables & {"logs", "db_logs"}
    if len(names) != 1:
        raise RuntimeError(
            "Expected exactly one log table. Inspect logs and db_logs before merging."
        )
    name = names.pop()
    cols = {c["name"] for c in inspect(op.get_bind()).get_columns(name)}
    if (
        not {
            "id",
            "admin_id",
            "location_id",
            "type",
            "action",
            "object_action",
            "date_created",
            "time_created",
        }
        <= cols
    ):
        raise RuntimeError("Incompatible log columns")
    if name == "db_logs":
        op.rename_table(name, "logs")


def downgrade():
    op.rename_table("logs", "db_logs")
