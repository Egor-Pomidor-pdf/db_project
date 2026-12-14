# Identity Service

Сервис обслуживает парольную авторизацию и профили пользователей. PostgreSQL хранит пользователей и их адреса, Redis хранит сессии и состояние токенов. HTTP-обработчики Gin вызывают сценарии в `internal/application/`, которые работают через интерфейсы репозиториев. Схема PostgreSQL рассчитана на новую пустую БД `identity_service`.

## Локальный запуск

Из корня репозитория подготовьте настройки и запустите стек.

```sh
cp identity-service/.env.example identity-service/.env
```

Заполните `JWT_SECRET` и `JWT_REFRESH_SECRET` разными значениями, сгенерированными командой `openssl rand -hex 32`. Команда `make up` поднимает Identity, Order, Analytics и их зависимости, включая Kafka. API доступно по `http://localhost`. Команда `make build` пересобирает сервис, `make logs` показывает его логи.

Compose автоматически применяет SQL при создании пустого тома PostgreSQL. При запуске сервиса напрямую укажите параметры PostgreSQL и Redis и экспортируйте JWT-секреты. Из `identity-service/` выполните `go run ./cmd`. Сервис применяет идемпотентную схему при старте. Отдельная команда `go run ./cmd migrate` использует тот же SQL.

Техническое описание JWT, refresh-ротации, Redis и отзыва сессий приведено в [документации по сессиям и токенам](SESSIONS_AND_TOKENS.md).

## Регистрация и Kafka

При регистрации Identity добавляет пользователя и событие `user.registered` в PostgreSQL одной транзакцией. Отдельный процесс публикации внутри сервиса читает `outbox` и отправляет UUID пользователя и время регистрации в `analytic.event`. В событии нет пароля, имени, почты и телефона. Если Kafka недоступна, регистрация продолжает работать, а событие ждёт отправки в outbox.

Брокеры задаёт `KAFKA_BROKERS`, топик задаёт `ANALYTIC_TOPIC`. Подробнее в [описании Analytics](../analytic-service/README.md).

## HTTP API

| Метод и путь | Назначение |
|---|---|
| `POST /auth/register` | Создать пользователя с `email`, `password`, `first_name`, `last_name` и необязательным `phone`. |
| `POST /auth/login`, `POST /auth/refresh` | Войти по email и паролю или обновить токены. Refresh принимает `X-Refresh-Token`, cookie `refresh_token` или одноимённое поле JSON в этом порядке. |
| `GET /auth/validate`, `POST /auth/introspect` | Проверить access JWT. |
| `POST /auth/logout`, `POST /auth/logout-all` | Отозвать текущую сессию или все сессии пользователя. |
| `GET /auth/sessions`, `DELETE /auth/sessions/{id}` | Посмотреть активные сессии или отозвать выбранную. |
| `GET /users/me`, `PATCH /users/me/profile` | Получить профиль или изменить имя и фамилию. |
| `GET /users/me/addresses`, `POST /users/me/addresses` | Получить адреса или создать адрес с полями `city`, `address` и необязательным `is_default`. |
| `PATCH /users/me/addresses/{id}`, `DELETE /users/me/addresses/{id}` | Изменить переданные поля адреса или удалить его. Чтобы назначить адрес основным, передайте `is_default: true`. |

Профиль, адреса, список и отзыв сессий требуют `Authorization: Bearer <access_token>`. Поле `account_id` в существующих ответах Auth содержит UUID пользователя. При входе и refresh передавайте одинаковый `X-Device-Fingerprint`, если используете этот заголовок. По умолчанию в качестве fingerprint используется User-Agent.

Инструкции Kubernetes приведены в [k8s/start.md](../k8s/start.md).
