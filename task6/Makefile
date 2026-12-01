.PHONY: init up down demo test vet integration generate

init:
	@set -e; \
	if [ -e .env ]; then \
		printf '%s\n' '.env already exists; not modified'; \
	else \
		( \
			umask 077; \
			set -C; \
			pw=$$(openssl rand -hex 24); \
			printf 'DB_PASSWORD=%s\n' "$$pw" > .env; \
		); \
	fi

up:
	docker compose up --build -d --wait

down:
	docker compose down

demo:
	docker compose exec -T db \
		psql -U keys -d keys -v ON_ERROR_STOP=1 < scripts/demo.sql

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

integration:
	bash scripts/integration.sh

generate:
	sqlc generate
	module="$$(go list -m)" && protoc \
		--go_out=. \
		--go_opt=module="$$module" \
		--go-grpc_out=. \
		--go-grpc_opt=module="$$module" \
		api/identity.proto
