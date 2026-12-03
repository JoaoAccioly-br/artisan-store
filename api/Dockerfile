# syntax=docker/dockerfile:1.7

FROM golang:1.27-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/server ./cmd/server \
    && mkdir -p /out/uploads

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /out/server /app/server
COPY --from=builder --chown=nonroot:nonroot /out/uploads /app/uploads

ENV APP_ENV=production \
    API_HOST=0.0.0.0 \
    API_PORT=8080 \
    STORAGE_LOCAL_DIR=/app/uploads

USER nonroot:nonroot

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD ["/app/server", "-healthcheck"]

ENTRYPOINT ["/app/server"]
