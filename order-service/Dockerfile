FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY common/ common/
COPY order-service/go.mod order-service/go.sum order-service/
WORKDIR /src/order-service
RUN go mod download
COPY order-service/ .
RUN CGO_ENABLED=0 go build -trimpath -o /order-service ./cmd

FROM alpine:3.19
RUN adduser -D order
USER order
COPY --from=builder /order-service /app/order-service
WORKDIR /app
COPY --from=builder /src/order-service/config/config.yaml config/config.yaml
EXPOSE 8083 9083
ENTRYPOINT ["/app/order-service"]
