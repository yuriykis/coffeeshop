-include .env

COUNTER_DB_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5432/$(POSTGRES_DB)?sslmode=disable&x-migrations-table=counter_schema_migrations

.PHONY: product counter barista kitchen proxy visualizer up down migrate-up migrate-down build lint fmt clean

product:
	go run ./cmd/product

counter:
	go run ./cmd/counter

barista:
	go run ./cmd/barista

kitchen:
	go run ./cmd/kitchen

proxy:
	go run ./cmd/proxy

visualizer:
	cd visualizer && watchexec -r -e blood blood run --slot watch

up:
	docker compose up --build

down:
	docker compose down

migrate-up:
	migrate -path internal/counter/db/migrations -database "$(COUNTER_DB_URL)" up

migrate-down:
	migrate -path internal/counter/db/migrations -database "$(COUNTER_DB_URL)" down 1

build:
	go build -o bin/product ./cmd/product
	go build -o bin/counter ./cmd/counter
	go build -o bin/barista ./cmd/barista
	go build -o bin/kitchen ./cmd/kitchen
	go build -o bin/proxy ./cmd/proxy

lint:
	golangci-lint run

fmt:
	golangci-lint fmt

clean:
	rm -rf bin
