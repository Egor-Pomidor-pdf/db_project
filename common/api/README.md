# Внутренние gRPC-контракты

Клиенты используют адреса в формате `host:port`. Каждый сервис слушает `server.grpcAddr`, который можно переопределить через `GRPC_ADDR`. Публичный HTTP API и Traefik работают на отдельных портах.

| Сервер | Адрес в Compose и Kubernetes | Переменная клиента | Методы |
| --- | --- | --- | --- |
| Identity | `identity-service:9080` | `IDENTITY_GRPC_ADDR` | [Validate, HasPoint](identity/v1/identity.proto) |
| Logistics | `logistic-gateway:9084` | `LOGISTICS_GRPC_ADDR` | [Check](pickup/v1/pickup.proto) |
| Order | `order-service:9083` | `ORDER_GRPC_ADDR` | [Handover](order/v1/order.proto) |

- Order и Logistics передают `authorization: Bearer <token>` в metadata. Identity проверяет сессию для каждого RPC. Метод `HasPoint` определяет пользователя по токену и возвращает только признак сохранённого ПВЗ.
- Identity и Order вызывают `Pickup.Check`. Неизвестный или отключённый ПВЗ даёт `NotFound`.
- Logistics передаёт `LOGISTICS_INTERNAL_KEY` в metadata `x-service-key`. При повторе выдачи сохраняются ID, версия и время исходного перехода.
- Соединения открываются лениво и переиспользуются до остановки сервиса. Тайм-ауты вызовов задаются через `IDENTITY_TIMEOUT`, `LOGISTICS_TIMEOUT` и `ORDER_TIMEOUT`.
- Внутри учебного стенда gRPC работает без TLS. Не публикуйте эти порты наружу. При выходе за пределы доверенной сети настройте TLS.

## Генерация Go-кода

После изменения `.proto` выполните из каталога `common/` с установленным `protoc` и стандартными protobuf-типами:

```sh
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.1
export PATH="$(go env GOPATH)/bin:$PATH"
protoc -I. --go_out=paths=source_relative:. --go-grpc_out=paths=source_relative:. api/*/v1/*.proto
```

Сохраните сгенерированные файлы рядом с контрактами. Для обычной сборки генераторы не нужны.
