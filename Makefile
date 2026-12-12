.PHONY: product counter barista up down build lint fmt clean

product:
	go run ./cmd/product

counter:
	go run ./cmd/counter

barista:
	go run ./cmd/barista

up:
	docker compose up --build

down:
	docker compose down

build:
	go build -o bin/product ./cmd/product
	go build -o bin/counter ./cmd/counter
	go build -o bin/barista ./cmd/barista

lint:
	golangci-lint run

fmt:
	golangci-lint fmt

clean:
	rm -rf bin
