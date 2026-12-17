import csv
import sys
from pathlib import Path

from pydantic import ValidationError
from sqlalchemy import insert
from sqlalchemy.exc import IntegrityError

from src.db.sync_database import sync_engine
from src.models import peoples  # noqa: F401
from src.models.items import WorkDay
from src.schemas.work_day import WorkDayCreate


def load(path):
    with (
        Path(path).open(encoding="utf-8-sig", newline="") as file,
        sync_engine.begin() as conn,
    ):
        reader = csv.DictReader(file)
        if sorted(reader.fieldnames or []) != sorted(WorkDayCreate.model_fields):
            raise ValueError(
                "Line 1: expected employer_id,location_id,work_date,number_work"
            )
        count = 0
        for row in reader:
            try:
                data = WorkDayCreate.model_validate(row)
                conn.execute(insert(WorkDay).values(**data.model_dump()))
                count += 1
            except ValidationError as exc:
                err = exc.errors()[0]
                raise ValueError(
                    f"Line {reader.line_num}: {err['loc']} {err['msg']}"
                ) from None
            except IntegrityError as exc:
                raise ValueError(
                    f"Line {reader.line_num}: {exc.orig.diag.constraint_name} {exc.orig.diag.message_detail}"
                ) from None
        if not count:
            raise ValueError("No rows")
        return count


if __name__ == "__main__":
    print(load(sys.argv[1]))
