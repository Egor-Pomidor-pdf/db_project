from datetime import date

from src.celery.celery_app import app
from src.data.unitofwork import SyncUnitOfWork


@app.task(bind=True,max_retries=3)
def delete_schedule(self):
    today = date.today()
    sync_uow = SyncUnitOfWork()
    try:
        with sync_uow:
            count = sync_uow.sync_schedule_repo.delete_by_date(today)
            sync_uow.commit()
            return count
    except Exception as e:
        print(e)
        self.retry(countdown=60)

