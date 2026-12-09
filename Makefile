.PHONY: product build lint fmt clean

product:
	go run ./cmd/product

build:
	go build -o bin/product ./cmd/product

lint:
	golangci-lint run

fmt:
	golangci-lint fmt

clean:
	rm -rf bin
