.PHONY: product counter build lint fmt clean

product:
	go run ./cmd/product

counter:
	go run ./cmd/counter

build:
	go build -o bin/product ./cmd/product
	go build -o bin/counter ./cmd/counter

lint:
	golangci-lint run

fmt:
	golangci-lint fmt

clean:
	rm -rf bin
