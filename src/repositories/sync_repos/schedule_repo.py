from calendar import month
from datetime import date

from sqlalchemy import delete

from src.models.items import WorkDay


class SyncScheduleRepo:
    model = WorkDay
    def __init__(self, session):
        self.session = session

    def delete_by_date(self, now_date:date):
        if now_date.month > 2:
            delete_year = now_date.year
            delete_month = now_date.month - 2
        else:
            delete_year = now_date.year - 1
            delete_month = now_date.month + 10

        result = self.session.execute(
            delete(self.model).where(
                self.model.work_date >= date(delete_year, delete_month, 1),
                self.model.work_date < date(delete_year, delete_month + 1, 1)
            )
        )
        return result.rowcount
