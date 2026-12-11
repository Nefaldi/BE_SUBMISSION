.PHONY: run build test vet tidy migrate-sql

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
