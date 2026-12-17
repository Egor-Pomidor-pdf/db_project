"""Event registration, access control, audit and analytics."""

from pathlib import Path
from alembic import op

revision = "futura_03"
down_revision = "futura_02"


def upgrade():
    for name in ("schema", "business", "views"):
        sql = (Path(__file__).parents[2] / "sql" / (name + ".sql")).read_text(
            encoding="utf-8"
        )
        op.get_bind().exec_driver_sql(sql, execution_options={"no_parameters": True})


def downgrade():
    raise RuntimeError(
        "Restore the pre-upgrade backup to preserve registration history"
    )
