run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

migrate:
	@echo "Migrations are applied automatically via docker-entrypoint-initdb.d"

test:
	go test ./...

tidy:
	go mod tidy
