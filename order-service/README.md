# Order Service

Для Compose заполнить `identity-service/.env`, [`logistic-gateway/.env`](../logistic-gateway/README.md) и [`order-service/.env`](.env.example). Для существующего тома PostgreSQL в `ORDER_DB_PASSWORD` указать действующий пароль владельца. Из корня репозитория запустить `make build`. При следующих запусках использовать `make up`. Отдельный [сервис отчётов](../ORDER_ANALYTICS.md) читает данные из схемы `analytics` той же базы.

Order применяет схему к собственной базе PostgreSQL. Traefik направляет `/orders` на порт 8083. Для прямого запуска задать `DATABASE_URL`, `KAFKA_BROKERS`, `IDENTITY_GRPC_ADDR`, `LOGISTICS_GRPC_ADDR` и `LOGISTICS_INTERNAL_KEY`, затем выполнить `go run ./cmd` из каталога сервиса.

## Инициализация и настройки

`internal/init.go` собирает хранилище, gRPC-клиенты, продюсеры, сервис заказов, консьюмеры и маршруты. `App.Run` в `internal/app.go` запускает обработку, при остановке дожидается работников Kafka, завершает отправку аналитики и закрывает PostgreSQL.

[Внутренние вызовы](../common/api/README.md) идут по gRPC. Order проверяет токен и связь пользователя с ПВЗ в Identity, активность ПВЗ в Logistics. Сервер Order слушает `GRPC_ADDR` (по умолчанию `:9083`).

Базовые параметры заданы в [config/config.yaml](config/config.yaml). `CONFIG_PATH` позволяет подключить файл с частичными изменениями. Переменные окружения, включая [ConfigMap](../k8s/order-service/configmap.yaml), имеют высший приоритет. Пароль БД передавайте через `DATABASE_URL` или `PGPASSWORD`.

- `kafka.outbox.batchSize` и `flushInterval` задают предел пачки и время накопления. `flushFrequency` управляет внутренним буфером Sarama.
- `kafka.payments` и `kafka.logistics` задают подписки. По умолчанию DLQ получает имя `<topic>.dlq`. Для отдельного топика укажите `dlq` в подписке или задайте `PAYMENT_DLQ` и `LOGISTICS_DLQ`.
- `kafka.consumer` задаёт [размер пула, очередей и число попыток](../docs/order/order-v2-logistic-gateway-plan.md#пул-воркеров-и-ручной-commit) отдельно для каждой подписки. `kafka.analytics` задаёт очередь и параметры асинхронной отправки.

## Создание и чтение

Передать access JWT покупателя в `Authorization: Bearer <token>`. В `POST /orders` указать `pickup_point_id` из сохранённых ПВЗ (UUID самой точки).

```json
{"pickup_point_id":"00000000-0000-4000-8000-000000000001","items":[{"variant_id":1,"quantity":2}]}
```

Ответ `201` содержит заказ и заголовок `Location` для `GET /orders/{id}`. Суммы и цены указаны в копейках. Повторный POST создаёт новый заказ.

## Замена адаптера Product

`application/service/order.Product.Quote(ctx, variantIDs)` получает все варианты одним вызовом. Локальный адаптер знает варианты 1 и 2 по 19900 и 5500 копеек. Для подключения gRPC реализовать этот интерфейс и передать адаптер вместо `product.NewLocal()` в `initGateways` файла `internal/init.go`. Пропущенный вариант означает «товар не найден». Ошибка вызова прерывает оформление. SQL-транзакция начинается в `CreateWithOutbox` после получения и проверки котировок.

## События

В Compose и [Kubernetes](../k8s/start.md) работает [payment-mock](../payment-mock/README.md). При создании заказа он автоматически публикует результат в `payments.events`. По умолчанию успешны около 90% заказов. Для демонстрации отмены до оплаты установите `PAYMENT_SUCCESS_PERCENT=0` перед созданием заказа.

Order сохраняет заказ и снимок `common/events/order.OrderCreated` одной транзакцией. Publisher отправляет JSON в `orders.events` с Kafka key = UUID заказа. Заголовки — `event_type=order.created`, `aggregate_type=order`, `event_id=order:<outbox.id>`. Будущий consumer остатков Product подписывается своей группой и применяет изменение остатков идемпотентно по `event_id`. Позиция содержит UUID строки, UUID артикула и количество. Цена и артикул остаются такими, какими были при оформлении.

Входной топик — `payments.events`, группа — `order-service-payments-v1`, обязательный заголовок — `event_type=payment.order-operation`. Формат сообщения:

```json
{"OrderId":"00000000-0000-4000-8000-000000000001","Status":{"IsSuccess":true,"Reason":""}}
```

Успех переводит CREATED в PAID, отказ оставляет возможность повторить оплату. Воркеры обрабатывают платежи одного заказа последовательно по `OrderId`. Для нескольких реплик передавайте UUID заказа в Kafka key. Битые события и сообщения, исчерпавшие попытки обработки, направляются в `payments.events.dlq` с исходными байтами и координатами сообщения. Offset подтверждается после commit PostgreSQL или подтверждённой публикации в DLQ. Имена задаются через `ORDER_TOPIC`, `PAYMENT_TOPIC`, `PAYMENT_GROUP`, `PAYMENT_DLQ`. При отключённом автосоздании топиков создать их перед запуском. Для диагностики использовать логи сервиса, Kafka consumer lag для этой группы и строки outbox с `published_at IS NULL`.

Первый переход `CREATED → PAID` создаёт задание `order.fulfillment.requested` в outbox для `orders.fulfillment`. Событие `order.paid` уходит в Analytics через асинхронный producer после commit. События `logistics.events` обновляют состояние до `READY_FOR_PICKUP`. Выдачу подтверждает Logistics через gRPC `Order.Handover`. См. [маршрут заказа](../docs/order/order-v2-logistic-gateway-plan.md).

История доступна по `GET /orders/{id}/history`. Отменить неоплаченный заказ можно через `POST /orders/{id}/cancel`.

## Проверки

`go test ./order-service/... ./common/...` из корня запускает в том числе тест замены Product и проверки платежного контракта. `Amount` существующего события имеет тип `float64`. Сервис считает в `int64` и принимает сумму до `2^53 − 1` копеек включительно, чтобы сериализация события сохраняла точное значение.

Для проверки очереди outbox на PostgreSQL:

```sql
SELECT count(*) AS pending, now() - min(created_at) AS oldest_age
FROM outbox WHERE published_at IS NULL;
```
