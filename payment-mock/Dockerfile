FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY common/ common/
COPY payment-mock/go.mod payment-mock/go.sum payment-mock/
WORKDIR /src/payment-mock
RUN go mod download
COPY payment-mock/ .
RUN CGO_ENABLED=0 go build -trimpath -o /worker ./cmd

FROM alpine:3.22
COPY --from=builder /worker /usr/local/bin/payment-mock
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/payment-mock"]
