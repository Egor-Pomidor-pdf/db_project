"""Remove the retired text log. Downgrade restores only its schema."""

import sqlalchemy as sa

from alembic import op

revision = "futura_05"
down_revision = "futura_04"


def upgrade():
    op.drop_table("logs")


def downgrade():
    op.create_table(
        "logs",
        sa.Column("id", sa.Integer, primary_key=True),
        sa.Column("location_id", sa.Integer, sa.ForeignKey("location.id")),
        sa.Column("admin_id", sa.Integer, sa.ForeignKey("employer.id"), nullable=False),
        sa.Column("type", sa.String(9), nullable=False),
        sa.Column("action", sa.String(7), nullable=False),
        sa.Column("object_action", sa.String, nullable=False),
        sa.Column(
            "date_created", sa.Date, server_default=sa.func.current_date(), nullable=False
        ),
        sa.Column(
            "time_created", sa.Time, server_default=sa.func.current_time(), nullable=False
        ),
    )
    op.create_index("ix_logs_date_created", "logs", ["date_created"])
