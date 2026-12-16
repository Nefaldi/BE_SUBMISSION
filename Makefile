.PHONY: run build test vet tidy migrate-sql seed docker-up docker-down docker-logs docker-reset

run:
	go run ./cmd/api

build:
	go build -o bin/library-api ./cmd/api

test:
	go test -v ./...

vet:
	go vet ./...

tidy:
	go mod tidy

migrate-sql:
	mysql -u root -p < migrations/001_init.sql

seed:
	mysql -u root -p < migrations/002_seed.sql

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f api

docker-reset:
	docker compose down -v
