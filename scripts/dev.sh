#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

DATA_DIR="${DATA_DIR:-data/dev}"

export PORT="${PORT:-8080}"
export DB_PATH="${DB_PATH:-$DATA_DIR/legacy.db}"
export UPLOAD_DIR="${UPLOAD_DIR:-$DATA_DIR/uploads}"
export CONTROL_DB_PATH="${CONTROL_DB_PATH:-$DATA_DIR/control.db}"
export TENANTS_DIR="${TENANTS_DIR:-$DATA_DIR/tenants}"
export SEED_DIR="${SEED_DIR:-$DATA_DIR/seed}"

export PLATFORM_DOMAINS="${PLATFORM_DOMAINS:-su.gradiva.test}"
export TENANT_BASE_DOMAIN="${TENANT_BASE_DOMAIN:-gradiva.test}"
export DEFAULT_DOMAINS="${DEFAULT_DOMAINS:-demo.gradiva.test}"
export DEFAULT_TENANT_SLUG="${DEFAULT_TENANT_SLUG:-demo}"
export PLATFORM_ADMIN_EMAIL="${PLATFORM_ADMIN_EMAIL:-superadmin@gradiva.test}"
export PLATFORM_ADMIN_PASSWORD="${PLATFORM_ADMIN_PASSWORD:-password}"

# Domain automation stays off locally unless you explicitly provide tokens.
export CLOUDFLARE_API_TOKEN="${CLOUDFLARE_API_TOKEN:-}"
export CLOUDFLARE_ZONE_ID="${CLOUDFLARE_ZONE_ID:-}"
export FLY_API_TOKEN="${FLY_API_TOKEN:-}"
export FLY_APP_NAME="${FLY_APP_NAME:-}"

exec go run ./cmd/perpus "$@"
