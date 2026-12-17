# Logistic Gateway

Сервис создаёт отправление после оплаты, выдаёт этикетку, принимает сканы и подтверждает выдачу. Подробный [план и диаграммы](../docs/order/order-v2-logistic-gateway-plan.md) описывают границы Order, Identity и Logistics.

## Структура сервиса

| Слой в `internal/` | Справочник ПВЗ | Отправления |
|---|---|---|
| Модель | [entity/pickup.go](internal/domain/entity/pickup.go) | [entity/shipment.go](internal/domain/entity/shipment.go) |
| HTTP | [app/pickup](internal/app/pickup) | [app/shipment](internal/app/shipment) |
| Сценарии | [service/pickup](internal/application/service/pickup) | [service/shipment](internal/application/service/shipment) |
| PostgreSQL | [storage/pickup](internal/infrastructure/storage/pickup) | [storage/shipment](internal/infrastructure/storage/shipment) |

`pickup` обслуживает публичный каталог `/logistics/pickup-points`. Список содержит активные точки с фильтром по городу. Запрос по ID возвращает также признак `is_active`, который проверяют Identity и Order.

`shipment` получает задание из Kafka и ведёт отправление от создания до выдачи. Покупатель обращается к `/logistics/orders/:id/*` с JWT. Оператор использует `/logistics/operator/*` с ключом своей локации. Одноразовый код относится к отправлению. Проверка кода и переход в `DELIVERED` выполняются в одной транзакции.

[Реестр](internal/infrastructure/storage/registry.go) создаёт оба хранилища на одном пуле PostgreSQL. [Схема](internal/infrastructure/migrations/schema.sql) применяется до запуска обработчиков.

## Локальный запуск

Из корня проекта подготовьте `identity-service/.env` по [инструкции Identity](../identity-service/README.md). Для Logistics скопируйте `logistic-gateway/.env.example` в `logistic-gateway/.env`. Сгенерируйте командой `openssl rand -hex 32` три разных значения.

- `LOGISTICS_INTERNAL_KEY` используют только Logistics и Order для внутреннего gRPC-вызова.
- В JSON `SCANNER_KEYS` замените `REPLACE_WAREHOUSE_KEY` и `REPLACE_PICKUP_KEY` на разные ключи. Значения UUID соответствуют тестовому складу и первому ПВЗ. Для второй точки добавьте отдельную пару ключа и UUID, заканчивающегося на `0002`.

Запустите `make build`. Compose передаёт переменные сервисам из нужных файлов. Схемы Identity и Order рассчитаны на пустые БД. Старые адреса не переносятся. Compose создаёт отдельные тома PostgreSQL `identity_pg_v2` и `orders-data-v2`, сохраняя прежние тома на диске. Внешний маршрут Traefik — `http://localhost/logistics/`, внутренний порт Logistics — 8084.

## Конфигурация и запуск

[Внутренний gRPC-сервер](../common/api/README.md) слушает `GRPC_ADDR` (по умолчанию `:9084`). Проверка сессии идёт через `IDENTITY_GRPC_ADDR`, подтверждение выдачи через `ORDER_GRPC_ADDR`.

В [config/config.yaml](config/config.yaml) блок `kafka.fulfillment` задаёт подписку на оплаченные заказы, `kafka.consumer` задаёт [настройки пула воркеров и повторов](../docs/order/order-v2-logistic-gateway-plan.md#пул-воркеров-и-ручной-commit), `kafka.outbox` управляет размером пачки и отправкой статусов. Для подтверждения выдачи в Order используется gRPC. Интервал повторных запросов задаёт `handoverRetryInterval`.

`internal/init.go` собирает зависимости, `internal/app.go` запускает HTTP, gRPC, обработчик заданий, publisher и повторы выдачи. Параметры из `CONFIG_PATH` дополняют базовый YAML. Переменные окружения из [ConfigMap](../k8s/logistic-gateway/configmap.yaml) и Secret имеют высший приоритет.

## Проверка одного заказа

1. Получите access JWT через Identity. В примерах ниже `TOKEN` — JWT покупателя, `WAREHOUSE_KEY` и `POINT_KEY` — ключи сканеров из `SCANNER_KEYS`.
2. Запросите `GET /logistics/pickup-points`. Сохраните ПВЗ и передайте его UUID при оформлении.

```sh
POINT=20000000-0000-4000-8000-000000000001
curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"pickup_point_id\":\"$POINT\"}" http://localhost/users/me/addresses
curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"pickup_point_id\":\"$POINT\",\"items\":[{\"variant_id\":1,\"quantity\":2}]}" http://localhost/orders
```

3. Подставьте UUID заказа в `ORDER_ID`. В Compose и [Kubernetes](../k8s/start.md) оплату автоматически эмулирует [payment-mock](../payment-mock/README.md). Для гарантированной успешной оплаты в Compose укажите `PAYMENT_SUCCESS_PERCENT=100` в `order-service/.env` до запуска. Следующая команда нужна только для ручного подтверждения, если эмулятор выключен или вернул отказ.

```sh
printf 'event_type:payment.order-operation\t{"OrderId":"%s","Status":{"IsSuccess":true,"Reason":""}}\n' "$ORDER_ID" |
  docker compose -f infra/docker-compose.yaml exec -T kafka \
  /opt/kafka/bin/kafka-console-producer.sh --bootstrap-server localhost:9092 \
  --topic payments.events --property parse.headers=true
```

4. Дождитесь отправления в `GET /logistics/operator/shipments` с заголовком `X-Scanner-Key: $WAREHOUSE_KEY`. Поле `id` — UUID отправления, `barcode` — значение для сканирования. Этикетка доступна по `GET /logistics/operator/shipments/{id}/label`. Для примеров установите `BARCODE`.
5. Выполните четыре операции. При сетевом повторе используйте тот же `scan_id`. Для новой физической операции нужен новый UUID.

```sh
scan_shipment() {
  curl -fsS -H "X-Scanner-Key: $1" -H 'Content-Type: application/json' \
    -d "{\"scan_id\":\"$2\",\"barcode\":\"$BARCODE\",\"operation\":\"$3\",\"pickup_code\":\"$4\"}" \
    http://localhost/logistics/operator/scans
}
scan_shipment "$WAREHOUSE_KEY" "$(uuidgen)" START_PROCESSING ""
scan_shipment "$WAREHOUSE_KEY" "$(uuidgen)" CONFIRM_PACKING ""
scan_shipment "$WAREHOUSE_KEY" "$(uuidgen)" DISPATCH ""
scan_shipment "$POINT_KEY" "$(uuidgen)" RECEIVE_AT_PICKUP ""
```

6. От имени покупателя получите шестизначный код. Он действует 10 минут. Допускаются пять неверных попыток, новый код можно запросить через 30 секунд. Передайте значение `pickup_code` строкой в `CODE`, сохраняя начальные нули.

```sh
curl -fsS -X POST -H "Authorization: Bearer $TOKEN" "http://localhost/logistics/orders/$ORDER_ID/pickup-code"
scan_shipment "$POINT_KEY" "$(uuidgen)" HANDOVER "$CODE"
curl -fsS -H "Authorization: Bearer $TOKEN" "http://localhost/logistics/orders/$ORDER_ID/tracking"
curl -fsS -H "Authorization: Bearer $TOKEN" "http://localhost/orders/$ORDER_ID/history"
```

Первые четыре скана попадают в Kafka через пакетный outbox. Статус Order может отставать от трекинга. При выдаче Logistics фиксирует `DELIVERED` и вызывает `Order.Handover` с ключом в metadata `x-service-key`. Запрос не опубликован через Traefik. При сбое фоновая задача повторяет его до получения gRPC-статуса `OK`. Для диагностики проверьте `shipments` с заполненным `delivered_at` и пустым `order_synced_at`.
