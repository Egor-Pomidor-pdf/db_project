FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY common/ common/
COPY logistic-gateway/go.mod logistic-gateway/go.sum logistic-gateway/
WORKDIR /src/logistic-gateway
RUN go mod download
COPY logistic-gateway/ .
RUN CGO_ENABLED=0 go build -trimpath -o /logistic-gateway ./cmd

FROM alpine:3.19
RUN adduser -D logistics
USER logistics
COPY --from=builder /logistic-gateway /app/logistic-gateway
WORKDIR /app
COPY --from=builder /src/logistic-gateway/config/config.yaml config/config.yaml
EXPOSE 8084 9084
ENTRYPOINT ["/app/logistic-gateway"]
