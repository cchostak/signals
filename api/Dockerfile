# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.22-alpine3.20 AS builder

RUN apk add --no-cache git ca-certificates gcc musl-dev librdkafka-dev

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY . .
RUN go mod tidy
RUN CGO_ENABLED=1 GOOS=linux go build -tags dynamic -ldflags="-s -w" -o signalroom-api ./cmd/server

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata librdkafka

WORKDIR /app
COPY --from=builder /app/signalroom-api .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8088
ENTRYPOINT ["./signalroom-api"]
