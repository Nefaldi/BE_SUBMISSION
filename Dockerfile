# Stage 1: Build binary statis Go
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/library-api ./cmd/api

# Stage 2: Runtime image minimal & aman (non-root)
FROM alpine:3.25

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /app/library-api ./library-api

USER appuser

EXPOSE 8080

CMD ["./library-api"]
