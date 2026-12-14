# Analytics

Сервис читает Kafka, сохраняет регистрации и оплаченные заказы в ClickHouse и отдаёт статистику по HTTP.

## Запуск

Подготовьте `identity-service/.env` по [инструкции Identity](../identity-service/README.md). Из корня репозитория выполните `make build`. Для следующих запусков без пересборки используйте `make up`. Таблицы создаются при запуске. Исторические данные из PostgreSQL автоматически не импортируются.

## События

Контракты описаны в [common/events/analytic](../common/events/analytic/event.go). После успешной записи в БД оба сервиса передают событие асинхронному producer через ограниченную очередь в памяти. При сбое или переполнении событие может потеряться. Топик по умолчанию — `analytic.event`.

| Событие | Условие публикации | Ключ Kafka | Таблица ClickHouse |
|---|---|---|---|
| `user.registered` | Identity создал пользователя | UUID пользователя | `user_registrations` |
| `order.paid` | Order подтвердил оплату и сменил статус с `CREATED` на `PAID` | UUID заказа | `paid_orders` |

В обоих событиях есть `event_id`, `event_type`, `service`, `user_id` и `timestamp`. У оплаченного заказа `timestamp` соответствует времени оплаты. В `payload` передаются `order_id`, `amount_kopecks` и `created_at` заказа. Событие `order.created` остаётся в `orders.events` для других потребителей.

Настройки чтения и накопления пакетов находятся в разделах `kafka` и `batcher` файла [config/config.yaml](config/config.yaml). В Kubernetes их переопределяет [ConfigMap](../k8s/analytic-service/configmap.yaml). В Compose для всех сервисов можно экспортировать `ANALYTIC_TOPIC`. При запуске без Compose используйте `ANALYTIC_TOPIC` у отправителей и `KAFKA_TOPIC` у Analytics. Укажите доступные брокеры в `KAFKA_BROKERS`. Если автосоздание топиков выключено, создайте топик заранее.

## Доставка и проверка

Группа `analytic-service` собирает до 500 сообщений за 5 секунд с момента получения первого сообщения. Параметры задают `BATCHER_SIZE` и `BATCHER_FLUSH_INTERVAL`. При сбое ClickHouse consumer повторяет запись пакета. Он подтверждает offsets после записи всех корректных событий. Неизвестные и повреждённые сообщения пропускает с предупреждением в логах.

При повторной доставке `ReplacingMergeTree` объединяет записи по UUID пользователя или заказа. Для точных результатов до фонового слияния используйте `FINAL`, как в HTTP API.

```sql
SELECT count() FROM analytics.user_registrations FINAL;
SELECT count(), sum(amount_kopecks) FROM analytics.paid_orders FINAL;
```

## HTTP API

Локальный Traefik проверяет access JWT через Identity. Отдельной проверки роли администратора нет. Ограничьте доступ к этим маршрутам перед публикацией за пределами локального окружения.

```sh
curl -H "Authorization: Bearer $TOKEN" http://localhost/analytics/stats
curl -H "Authorization: Bearer $TOKEN" 'http://localhost/analytics/events?event_type=order.paid&limit=10'
```

Статистика и список поддерживают `from` и `to` в RFC3339. Список также принимает `service`, `user_id`, `event_type`, `limit` и `offset`. Фильтрация для заказов идёт по времени оплаты.

Ручные события из `POST /analytics/events` хранятся в `analytic_events` и входят в общую статистику. Имена двух событий Kafka зарезервированы. `DELETE /analytics/events/{id}` удаляет событие по `event_id`. Повторная доставка из Kafka может восстановить удалённую запись.
