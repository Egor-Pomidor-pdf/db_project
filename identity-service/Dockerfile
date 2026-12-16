# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

ENV GOPROXY=https://proxy.golang.org,direct
# Copy go mod files
COPY common/ /common/
COPY identity-service/go.mod identity-service/go.sum ./
RUN go mod download

# Copy source code
COPY identity-service/ .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /identity-service ./cmd

# Runtime stage
FROM alpine:3.19

WORKDIR /app


# Copy binary from builder
COPY --from=builder /identity-service /app/identity-service
COPY --from=builder /app/config/config.yaml /app/config/config.yaml

# Create non-root user
RUN adduser -D -g '' appuser
USER appuser

EXPOSE 8080 9080

ENTRYPOINT ["/app/identity-service"]
