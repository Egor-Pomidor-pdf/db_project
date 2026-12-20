#!/bin/sh
# Run from macOS or Linux. All PostgreSQL and application commands run in Compose.
set -eu
cd "$(dirname "$0")/.."

case "${1:-all}" in
    all|demo) ;;
    *) echo "Usage: sh scripts/setup.sh [all|demo]" >&2; exit 2 ;;
esac

if [ ! -f .env ]; then
    umask 077
    if command -v python3 >/dev/null 2>&1; then
        python3 scripts/configure.py
    else
        docker run --rm -v "$PWD:/app" -w /app python:3.11-slim python scripts/configure.py
    fi
fi

# Compose waits for db -> migrate -> init before starting the API.
docker compose build tools frontend
docker compose up -d --no-build
docker compose run --rm --no-deps -T tools python -m scripts.seed --if-missing

if [ "${1:-all}" = all ]; then
    docker compose exec -T db psql -X -U postgres -d postgres -v ON_ERROR_STOP=1 <<'SQL'
SELECT 'CREATE DATABASE futura_bench'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'futura_bench')
\gexec
SQL
    docker compose run --rm --no-deps -T -e DB_NAME=futura_bench tools python -m scripts.migrate
    docker compose run --rm --no-deps -T -e DB_NAME=futura_bench tools python -m scripts.seed --scale 100 --if-missing
fi

docker compose exec -T frontend nginx -t
docker compose exec -T frontend sh -ec '
  for attempt in 1 2 3 4 5; do
    if wget -qO- http://127.0.0.1/api/health | grep -q "ok"; then
      wget -qO- http://127.0.0.1/login | grep -q "id=\"root\""
      exit 0
    fi
    sleep 2
  done
  echo "Nginx cannot reach /api/health" >&2
  exit 1
'
echo
echo "Futura   http://127.0.0.1:8080"
echo "Swagger  http://127.0.0.1:8000/docs"
echo "Mailpit  http://127.0.0.1:8025"
