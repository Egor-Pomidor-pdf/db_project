import asyncio
from sqlalchemy.ext.asyncio import create_async_engine, AsyncSession
from sqlalchemy.orm import sessionmaker
from src.config import DB_USER, DB_PASS, DB_HOST, DB_PORT, DB_NAME
from passlib.context import CryptContext

from src.db.database import Base
from src.models.items import Location
from src.models.peoples import Employer

DATABASE_URL = f'postgresql+asyncpg://{DB_USER}:{DB_PASS}@{DB_HOST}:{DB_PORT}/{DB_NAME}'
pwd_context = CryptContext(schemes=["bcrypt"], deprecated="auto")


async def init_db():
    engine = create_async_engine(DATABASE_URL, echo=True)

    # Создать все таблицы
    async with engine.begin() as conn:
        await conn.run_sync(Base.metadata.drop_all)  # осторожно! удалит все данные
        await conn.run_sync(Base.metadata.create_all)

    # Добавить начальные данные
    async_session = sessionmaker(
        engine, class_=AsyncSession, expire_on_commit=False
    )

    async with async_session() as session:
        locations = [
            Location(
                name="Проспект мира",
                address="Проспект мира",
                description="Центральный офис компании"
            ),
            Location(
                name="Страстной",
                address="Страстной",
                description="Северный филиал"
            ),
            Location(
                name="Никольская",
                address="Никольская",
                description="Южный филиал"
            ),
        ]
        session.add_all(locations)
        await session.flush()  # чтобы получить location.id

        # Создать администратора
        admin = Employer(
            email="admin@gmail.com",
            hashed_password=pwd_context.hash("admin123"),
            fio="Роман Эдуардович",
            work_type="Администратор",
            is_admin=True,
            location_id=locations[0].id,
            contacts=["telegram: @admin"],
            description="Главный администратор системы"
        )
        session.add(admin)

        await session.commit()
        print("✅ База данных инициализирована!")

    await engine.dispose()


if __name__ == "__main__":
    asyncio.run(init_db())
