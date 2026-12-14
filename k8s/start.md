# Запуск сервисов в Kubernetes

Identity Service обслуживает `/auth/*` и `/users/*` за Traefik. Для чистого запуска нужны PostgreSQL, Redis и Vault с настроенным Kubernetes auth. Traefik должен поддерживать CRD `IngressRoute` и `Middleware`.

## Подготовка

1. Создайте namespace командой `kubectl apply -f k8s/namespace.yaml`. Настройте Vault и его роли `postgres` и `auth-service` по инструкциям в [vault/start.md](vault/start.md). Identity использует ServiceAccount `auth-service`.
2. В `secret/friend-net/postgres` задайте `postgres_db=identity_service`. В `secret/friend-net/auth` задайте тот же пароль PostgreSQL и независимые `jwt_secret` и `jwt_refresh_secret`. PostgreSQL создаёт БД из этого параметра при инициализации пустого тома. Для уже работающего экземпляра PostgreSQL создайте отдельную пустую БД `identity_service`.
3. Соберите образ командой `docker build -t identity-service:local -f identity-service/Dockerfile .` и загрузите его в локальный кластер. Для удалённого кластера используйте доступный ему образ как в Deployment, так и в Job.

## Применение манифестов

Из корня репозитория, после подготовки Vault и Traefik, выполните:

```sh
kubectl apply -f k8s/vault/serviceaccounts.yaml
kubectl apply -f k8s/infra/postgres/pvc.yaml -f k8s/infra/postgres/service.yaml -f k8s/infra/postgres/statefulset.yaml
kubectl apply -f k8s/infra/redis/
kubectl -n friend-net rollout status statefulset/postgres --timeout=180s
kubectl -n friend-net rollout status deployment/redis --timeout=180s
kubectl apply -f k8s/identity-service/configmap.yaml -f k8s/identity-service/migration-job.yaml
kubectl -n friend-net wait --for=condition=complete job/identity-migrate --timeout=180s
kubectl apply -f k8s/traefik/middlewares.yaml
kubectl apply -f k8s/identity-service/deployment.yaml -f k8s/identity-service/service.yaml -f k8s/identity-service/ingressroute.yaml
kubectl -n friend-net rollout status deployment/identity-service --timeout=180s
```

## Order, Logistics и Analytics

Соберите и загрузите в кластер образы `order-service:local`, `logistic-gateway:local` и `analytic-service:local` по примеру Identity. Подготовьте отдельные базы PostgreSQL `orders` и `logistics`. Для Analytics нужна база `analytics` в доступном ClickHouse. По умолчанию сервис ищет `clickhouse:9000`. В репозитории нет манифеста самого ClickHouse.

Создайте в `friend-net` следующие Secret. Указывайте ключи в точности как в таблице.

| Secret | Ключи |
|---|---|
| `order-service-secrets` | `DATABASE_URL` для базы заказов |
| `logistic-gateway-secrets` | `DATABASE_URL` для базы логистики, `SCANNER_KEYS` в [формате Logistics](../logistic-gateway/README.md) |
| `logistics-internal` | `LOGISTICS_INTERNAL_KEY` для Order и Logistics |
| `analytic-service-secrets` | `CLICKHOUSE_USERNAME`, `CLICKHOUSE_PASSWORD` |

```sh
kubectl apply -f k8s/infra/kafka/
kubectl apply -f k8s/order-service/ -f k8s/logistic-gateway/ -f k8s/analytic-service/
```

Сервисы доступны внутри кластера. Внешние маршруты для новых сервисов здесь не создаются.

## Приоритет настроек Kafka

Каждый сервис читает свой `config/config.yaml`. При запуске из другой директории используется встроенная копия. Через `CONFIG_PATH` можно указать файл с изменениями. Переменные окружения имеют наивысший приоритет. Deployment получает их через `envFrom` из `k8s/<сервис>/configmap.yaml`.

При смене топиков согласуйте `LOGISTICS_TOPIC` и `FULFILLMENT_TOPIC` между Order и Logistics. Для аналитики задайте одинаковое значение `ANALYTIC_TOPIC` у Identity и Order и `KAFKA_TOPIC` у Analytics.

После изменения ConfigMap примените манифест и перезапустите соответствующий Deployment. Например, для Order выполните

```sh
kubectl apply -f k8s/order-service/configmap.yaml
kubectl -n friend-net rollout restart deployment/order-service
kubectl -n friend-net rollout status deployment/order-service
```
