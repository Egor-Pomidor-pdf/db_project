FROM python:3.11-slim
COPY --from=ghcr.io/astral-sh/uv:0.13.17 /uv /usr/local/bin/uv
WORKDIR /app
COPY pyproject.toml uv.lock ./
RUN uv sync --frozen --no-install-project && useradd --create-home appuser
ENV PATH="/app/.venv/bin:$PATH" PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
COPY src src
COPY scripts scripts
COPY sql sql
COPY tests tests
COPY alembic alembic
COPY alembic.ini .
RUN mkdir docs uploads && chown appuser docs uploads
USER appuser
EXPOSE 8000
CMD ["uvicorn","src.main:app","--host","0.0.0.0","--port","8000","--no-access-log"]
