FROM golang:1.24-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /out/perpus ./cmd/perpus

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=build /out/perpus /app/perpus

ENV PORT=8080 \
    DB_PATH=/data/perpus.db \
    UPLOAD_DIR=/data/uploads \
    CONTROL_DB_PATH=/data/control.db \
    TENANTS_DIR=/data/tenants \
    SEED_DIR=/data/seed \
    PLATFORM_DOMAINS=su.gradiva.test \
    TENANT_BASE_DOMAIN=gradiva.test \
    DEFAULT_DOMAINS=demo.gradiva.test \
    DEFAULT_TENANT_SLUG=demo

RUN mkdir -p /data/uploads /data/tenants /data/seed

EXPOSE 8080
CMD ["/app/perpus"]
