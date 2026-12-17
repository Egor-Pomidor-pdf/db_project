FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /reports ./cmd

FROM alpine:3.22
COPY --from=builder /reports /usr/local/bin/reports
USER 65532:65532
EXPOSE 8085
ENTRYPOINT ["/usr/local/bin/reports"]
