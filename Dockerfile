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
    UPLOAD_DIR=/data/uploads

RUN mkdir -p /data/uploads

EXPOSE 8080
CMD ["/app/perpus"]
