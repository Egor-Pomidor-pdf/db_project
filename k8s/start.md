# Запуск Identity Service в Kubernetes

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

Order Service запускается через Compose. Аналитика использует Kafka и ClickHouse.
