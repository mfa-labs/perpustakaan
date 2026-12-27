#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

DATA_DIR="${DATA_DIR:-data/dev}"
export CONTROL_DB_PATH="${CONTROL_DB_PATH:-$DATA_DIR/control.db}"
export PLATFORM_DOMAINS="${PLATFORM_DOMAINS:-su.gradiva.test}"
export TENANT_BASE_DOMAIN="${TENANT_BASE_DOMAIN:-gradiva.test}"
export DEFAULT_DOMAINS="${DEFAULT_DOMAINS:-demo.gradiva.test}"
export DEFAULT_TENANT_SLUG="${DEFAULT_TENANT_SLUG:-demo}"

lines="$(go run ./cmd/perpus dev-hosts)"

if [[ "${1:-}" == "--write" ]]; then
  tmp="$(mktemp)"
  awk '
    /^# perpus-dev-start$/ { skip=1; next }
    /^# perpus-dev-end$/   { skip=0; next }
    !skip { print }
  ' /etc/hosts > "$tmp"
  {
    cat "$tmp"
    echo "# perpus-dev-start"
    printf '%s\n' "$lines"
    echo "# perpus-dev-end"
  } | sudo tee /etc/hosts > /dev/null
  rm -f "$tmp"
  echo "Updated /etc/hosts:"
fi

printf '%s\n' "$lines"
