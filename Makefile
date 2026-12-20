.PHONY: help setup demo migrate psql psql-bench walkthrough report explain benchmark test race status down

Q ?= 1
TOOLS = docker compose run --rm --no-deps -T
BENCH = $(TOOLS) -e DB_NAME=futura_bench tools

help:
	@echo 'make setup             Поднять проект, заполнить демо и нагрузочную БД'
	@echo 'make demo              Поднять проект только с демоданными'
	@echo 'make status / down     Состояние / остановка с сохранением данных'
	@echo 'make migrate           Обновить схему основной БД на запущенном стенде'
	@echo 'make psql / psql-bench Открыть PostgreSQL для демо / замеров'
	@echo 'make walkthrough       Запись, конфликт, отмена, аудит и откат'
	@echo 'make report Q=7        Показать запрос и первые строки (1–8, демо)'
	@echo 'make explain Q=1       Выполнить EXPLAIN ANALYZE BUFFERS (1–8, нагрузка)'
	@echo 'make benchmark         Сравнить Q1, Q4, Q7 до и после в docs/local/'
	@echo 'make test / race       Все тесты / только конкуренция и откат'

setup:
	sh scripts/setup.sh

demo:
	sh scripts/setup.sh demo

migrate:
	$(TOOLS) --build migrate

psql:
	docker compose exec db sh -c 'exec psql -X -U futura_app -d "$$POSTGRES_DB" -P pager=off'

psql-bench:
	docker compose exec db psql -X -U futura_app -d futura_bench -P pager=off

walkthrough:
	docker compose exec -T db sh -c 'exec psql -X -a -v ON_ERROR_STOP=1 -U futura_app -d "$$POSTGRES_DB"' < sql/demo.sql

report:
	$(TOOLS) tools python -m scripts.report "$(Q)"

explain:
	$(BENCH) python -m scripts.report "$(Q)" --explain

benchmark:
	mkdir -p docs/local
	$(TOOLS) --user "$$(id -u):$$(id -g)" -e DB_NAME=futura_bench tools python -m scripts.benchmark --output docs/local

test:
	$(TOOLS) tools

race:
	$(TOOLS) tools python -m pytest -v -k 'unprotected or race or waiter or rollback'

status:
	docker compose ps -a

down:
	docker compose down
