# Identity Service

Сервис обслуживает парольную авторизацию и профили пользователей. PostgreSQL хранит пользователей и связи с ПВЗ, Redis хранит сессии и состояние токенов. HTTP-обработчики Gin вызывают сценарии в `internal/application/`, которые работают через интерфейсы репозиториев. Схема PostgreSQL рассчитана на новую пустую БД `identity_service`.

## Локальный запуск

Из корня репозитория подготовьте настройки и запустите стек.

```sh
cp identity-service/.env.example identity-service/.env
cp order-service/.env.example order-service/.env
```

Заполните `POSTGRES_PASSWORD`, `JWT_SECRET` и `JWT_REFRESH_SECRET` разными значениями, сгенерированными командой `openssl rand -hex 32`. Настройте [ключи Logistics](../logistic-gateway/README.md) и [переменные Order](../ORDER_ANALYTICS.md). Команда `make up` поднимает сервисы и их зависимости, включая Kafka. API доступно по `http://localhost`. Команда `make build` пересобирает сервисы, `make logs` показывает логи Identity.

Compose автоматически применяет SQL при создании пустого тома PostgreSQL. При запуске сервиса напрямую укажите параметры PostgreSQL и Redis и экспортируйте JWT-секреты. Из `identity-service/` выполните `go run ./cmd`. Сервис применяет идемпотентную схему при старте. Отдельная команда `go run ./cmd migrate` использует тот же SQL.

Техническое описание JWT, refresh-ротации, Redis и отзыва сессий приведено в [документации по сессиям и токенам](SESSIONS_AND_TOKENS.md).

## Регистрация и Kafka

После записи пользователя Identity передаёт UUID и время регистрации в асинхронную очередь `user.registered`. Ошибка отправки не отменяет регистрацию. При переполнении или перезапуске возможна потеря события. В Identity нет outbox.

Настройки очереди и таймаутов находятся в `kafka.analytics` файла [config/config.yaml](config/config.yaml). [ConfigMap](../k8s/identity-service/configmap.yaml) переопределяет их в Kubernetes. Брокеры задаёт `KAFKA_BROKERS`, топик задаёт `ANALYTIC_TOPIC`. Подробнее в [описании Analytics](../analytic-service/README.md).

## Внутренний API

[Методы gRPC](../common/api/README.md) `Identity.Validate` и `Identity.HasPoint` доступны на `GRPC_ADDR` (по умолчанию `:9080`). Они используют ту же проверку сессии, что и HTTP.

## HTTP API

| Метод и путь | Назначение |
|---|---|
| `POST /auth/register` | Создать пользователя с `email`, `password`, `first_name`, `last_name` и необязательным `phone`. |
| `POST /auth/login`, `POST /auth/refresh` | Войти по email и паролю или обновить токены. Refresh принимает `X-Refresh-Token`, cookie `refresh_token` или одноимённое поле JSON в этом порядке. |
| `GET /auth/validate`, `POST /auth/introspect` | Проверить access JWT. |
| `POST /auth/logout`, `POST /auth/logout-all` | Отозвать текущую сессию или все сессии пользователя. |
| `GET /auth/sessions`, `DELETE /auth/sessions/{id}` | Посмотреть активные сессии или отозвать выбранную. |
| `GET /users/me`, `PATCH /users/me/profile` | Получить профиль или изменить имя и фамилию. |
| `GET /users/me/addresses`, `POST /users/me/addresses` | Список сохранённых ПВЗ или добавление по `pickup_point_id`. Проверка через gRPC `Pickup.Check` по адресу `LOGISTICS_GRPC_ADDR`. |
| `DELETE /users/me/addresses/{id}` | Удалить связь по её UUID. Уже оформленные заказы сохраняют свой ПВЗ. |

Профиль, адреса, список и отзыв сессий требуют `Authorization: Bearer <access_token>`. Поле `account_id` в существующих ответах Auth содержит UUID пользователя. При входе и refresh передавайте одинаковый `X-Device-Fingerprint`, если используете этот заголовок. По умолчанию в качестве fingerprint используется User-Agent.

Инструкции Kubernetes приведены в [k8s/start.md](../k8s/start.md).
