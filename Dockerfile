FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/weather-alert-bot ./cmd

FROM alpine:3.21

RUN apk add --no-cache ca-certificates \
    && addgroup -g 1000 -S app \
    && adduser -u 1000 -S app -G app \
    && mkdir -p /app/data \
    && chown -R app:app /app

WORKDIR /app

COPY --from=builder /out/weather-alert-bot /app/weather-alert-bot

USER app

ENV GIN_MODE=release
EXPOSE 8080

CMD ["/app/weather-alert-bot"]
