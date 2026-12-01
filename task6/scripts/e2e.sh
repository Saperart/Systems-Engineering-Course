#!/usr/bin/env bash
# Disposable only: own project name, ephemeral HTTP port, private DB volume and accounts.
set -euo pipefail

cd "$(dirname "$0")/.."
export COMPOSE_PROJECT_NAME="keys-e2e-$(openssl rand -hex 6)"
export HTTP_PORT=0
export DB_PASSWORD=$(openssl rand -hex 24)
export REP_EMAIL="rep-$(openssl rand -hex 4)@example.test"
export REP_PASSWORD=$(openssl rand -hex 20)
export DISPOSABLE_KEYS_LAB=yes

compose=(docker compose --env-file /dev/null)
cleanup() {
  "${compose[@]}" down -v --remove-orphans --rmi local >/dev/null 2>&1 || true
}
trap cleanup EXIT

"${compose[@]}" up --build -d --wait --wait-timeout 120
export APP_URL="http://$("${compose[@]}" port stay 8080)"

"${compose[@]}" run --rm --no-deps -e REP_EMAIL -e REP_PASSWORD migrate provision
python3 scripts/http_e2e.py

if [[ ${WITH_BROWSER:-0} == 1 ]]; then
  export REP_EMAIL="browser-$(openssl rand -hex 4)@example.test"
  export REP_PASSWORD=$(openssl rand -hex 20)
  "${compose[@]}" run --rm --no-deps -e REP_EMAIL -e REP_PASSWORD migrate provision
  BROWSER_ISOLATED=1 node scripts/browser.cjs --live
fi
