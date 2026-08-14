.PHONY: build up down restart logs test lint fmt clean db-shell backend-shell seed db-reset migrate migrate-down migrate-status

db-reset:
	docker compose down -v && docker compose up --build -d

build:
	docker compose build

up:
	docker compose up --build -d

down:
	docker compose down

restart:
	docker compose down && docker compose up --build -d

logs:
	docker compose logs -f

test:
	cd src/backend && go test ./... -v -count=1

lint:
	cd src/backend && go vet ./...
	cd src/frontend && npx tsc --noEmit

fmt:
	cd src/backend && gofmt -w .
	cd src/frontend && npx prettier --write 'src/**/*.{ts,tsx}'

clean:
	docker compose down -v
	rm -rf src/frontend/dist src/frontend/node_modules

db-shell:
	docker compose exec db psql -U judge code_judge

backend-shell:
	docker compose exec backend sh

seed:
	docker compose exec db psql -U judge code_judge -f /docker-entrypoint-initdb.d/02-seed.sql

migrate:
	cd src/backend && go run ./cmd/migrate up

migrate-down:
	cd src/backend && go run ./cmd/migrate down

migrate-status:
	cd src/backend && go run ./cmd/migrate status
