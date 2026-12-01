#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
c="keys-it-$(date +%s)-$$"
pw=$(openssl rand -hex 20)
trap 'docker rm -fv "$c" >/dev/null 2>&1 || true' EXIT

docker run -d \
  --name "$c" \
  -e POSTGRES_PASSWORD="$pw" \
  -p 127.0.0.1::5432 \
  "${PG_IMAGE:-postgres:17-alpine}" >/dev/null

for i in {1..60}; do
  if docker exec "$c" pg_isready -h 127.0.0.1 -U postgres >/dev/null; then
    break
  fi
  sleep 1
done

port=$(docker port "$c" 5432/tcp)
docker exec "$c" createdb -U postgres schema_check

TEST_DATABASE_URL="postgres://postgres:$pw@$port/schema_check?sslmode=disable" \
  go test -tags=integration -race -v -count=1 \
  -run '^TestMigratePopulatedModel$' ./tools/admin

TEST_DATABASE_URL="postgres://postgres:$pw@$port/postgres?sslmode=disable" \
  go test -tags=integration -race -v -count=1 ./stay/integration

TEST_DATABASE_URL="postgres://postgres:$pw@$port/schema_check?sslmode=disable" \
  go test -tags=integration -race -v -count=1 \
  -run '^TestAvailabilityUsesPostLockLocalDate$' ./stay/internal/repository/postgres

IDENTITY_TEST_DATABASE_URL="postgres://postgres:$pw@$port/schema_check?sslmode=disable" \
  go test -tags=integration -race -v -count=1 \
  -run '^TestFailedSessionInsertRollsBackNewGuest$' ./identity/internal/repository/postgres
