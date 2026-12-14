# Order Service

Из корня репозитория запустить `make up` с заполненным `identity-service/.env`. Сервис применяет схему к собственной базе PostgreSQL. Traefik направляет `/orders` на порт 8083. Для прямого запуска задать `DATABASE_URL`, `KAFKA_BROKERS` и `IDENTITY_URL`, затем выполнить `go run ./cmd` из каталога сервиса.

## Создание и чтение

Передать access JWT покупателя в `Authorization: Bearer <token>`. В `POST /orders` указать существующий адрес покупателя из Identity.

```json
{"address_id":"00000000-0000-4000-8000-000000000001","items":[{"variant_id":1,"quantity":2}]}
```

Ответ `201` содержит заказ и заголовок `Location` для `GET /orders/{id}`. Суммы и цены указаны в копейках. Повторный POST создаёт новый заказ.

## Замена адаптера Product

`application/service/order.Product.Quote(ctx, variantIDs)` получает все варианты одним вызовом. Локальный адаптер знает варианты 1 и 2 по 19900 и 5500 копеек. Для подключения gRPC реализовать этот интерфейс и передать адаптер вместо `product.NewLocal()` в `internal/app.go`. Пропущенный вариант означает «товар не найден». Ошибка вызова прерывает оформление. SQL-транзакция начинается в `CreateWithOutbox` после получения и проверки котировок.

## События

Order сохраняет заказ и снимок `common/events/order.OrderCreated` одной транзакцией. Publisher отправляет JSON в `orders.events` с Kafka key = UUID заказа. Заголовки — `event_type=order.created`, `aggregate_type=order`, `event_id=order:<outbox.id>`. Будущий consumer остатков Product подписывается своей группой и применяет изменение остатков идемпотентно по `event_id`. Позиция содержит UUID строки, UUID артикула и количество. Цена и артикул остаются такими, какими были при оформлении.

Входной топик — `payments.events`, группа — `order-service-payments-v1`, обязательный заголовок — `event_type=payment.order-operation`. Формат сообщения:

```json
{"OrderId":"00000000-0000-4000-8000-000000000001","Status":{"IsSuccess":true,"Reason":""}}
```

Успех переводит CREATED в PAID, отказ оставляет возможность повторить оплату. Битые события направляются в `payments.events.dlq` с исходными байтами и координатами сообщения. Offset подтверждается после commit PostgreSQL или подтверждённой публикации в DLQ. Имена задаются через `ORDER_TOPIC`, `PAYMENT_TOPIC`, `PAYMENT_GROUP`, `PAYMENT_DLQ`. При отключённом автосоздании топиков создать их перед запуском. Для диагностики использовать логи сервиса, Kafka consumer lag для этой группы и строки outbox с `published_at IS NULL`.

Только при первом переходе `CREATED → PAID` Order записывает `order.paid` в тот же outbox вместе с изменением статуса и историей в одной транзакции. Топик аналитики задаёт `ANALYTIC_TOPIC` (по умолчанию `analytic.event`). Сумма и время создания берутся из заказа, время оплаты — из новой записи истории. Отказ и повторные подтверждения не создают событие. См. [описание Analytics](../analytic-service/README.md).

## Проверки

`go test ./order-service/... ./common/...` из корня запускает в том числе тест замены Product и проверки платежного контракта. `Amount` существующего события имеет тип `float64`. Сервис считает в `int64` и принимает сумму до `2^53 − 1` копеек включительно, чтобы сериализация события сохраняла точное значение.

Для проверки очереди outbox на PostgreSQL:

```sql
SELECT count(*) AS pending, now() - min(created_at) AS oldest_age
FROM outbox WHERE published_at IS NULL;
```
