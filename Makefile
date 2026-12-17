DC_TRAEFIK = docker compose -f ./traefikV3/docker-compose.yaml
DC_IDENTITY = docker compose --env-file ./identity-service/.env -f ./identity-service/docker-compose.yaml

DC_ANALYTIC = docker compose -f ./analytic-service/docker-compose.yaml
DC_LOGISTICS = docker compose --env-file ./logistic-gateway/.env -f ./logistic-gateway/docker-compose.yaml
DC_ORDER = docker compose --env-file ./logistic-gateway/.env --env-file ./order-service/.env -f ./order-service/docker-compose.yaml
DC_INFRA = docker compose -f ./infra/docker-compose.yaml

.PHONY: network up down restart build logs ps order-refresh k8s-up

network:
	docker network inspect traefik-net >/dev/null 2>&1 || docker network create traefik-net

k8s-up:
	node k8s/deploy.mjs

order-refresh:
	$(DC_ORDER) run --rm --no-deps order-analytics-refresh psql -X -v ON_ERROR_STOP=1 -f /db/refresh-analytics.sql

up: network
	$(DC_TRAEFIK) up -d
	$(DC_INFRA) up -d kafka
	$(DC_IDENTITY) up -d
	$(DC_LOGISTICS) up -d
	$(DC_ORDER) up -d
	$(DC_ANALYTIC) up -d

down:
	$(DC_LOGISTICS) down
	$(DC_ORDER) down
	$(DC_IDENTITY) down
	$(DC_ANALYTIC) down
	$(DC_INFRA) stop kafka
	$(DC_TRAEFIK) down

restart:
	$(MAKE) down
	$(MAKE) up

build: network
	$(DC_TRAEFIK) up -d
	$(DC_INFRA) up -d kafka
	$(DC_IDENTITY) up -d --build
	$(DC_LOGISTICS) up -d --build
	$(DC_ORDER) up -d --build
	$(DC_ANALYTIC) up -d --build

logs:
	$(DC_IDENTITY) logs -f

ps:
	$(DC_IDENTITY) ps
	$(DC_ORDER) ps
	$(DC_LOGISTICS) ps
	$(DC_ANALYTIC) ps
