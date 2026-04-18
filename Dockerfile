FROM golang:1.25-alpine AS builder

WORKDIR /src

RUN apk add --no-cache build-base git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o /out/acendio ./cmd/server/main.go

FROM alpine:3.22

RUN addgroup -S acendio && adduser -S -G acendio acendio
RUN apk add --no-cache ca-certificates tzdata sqlite-libs

WORKDIR /app

COPY --from=builder /out/acendio /app/acendio

ENV ACENDIO_DB_PATH=/data/acendio.db
ENV ACENDIO_BUILD_WORKSPACE=/tmp/acendio-builds
ENV ACENDIO_TRAEFIK_CONFIG_DIR=/data/traefik-configs
ENV ACENDIO_BASE_DOMAIN=127.0.0.1.nip.io
ENV ACENDIO_PORT=8080

RUN mkdir -p /data /tmp/acendio-builds && chown -R acendio:acendio /app /data /tmp/acendio-builds

USER acendio

EXPOSE 8080

ENTRYPOINT ["/app/acendio"]
