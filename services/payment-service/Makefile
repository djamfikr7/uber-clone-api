.PHONY: build run test docker-build

build:
	go build -o bin/payment-service ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

docker-build:
	docker build -t uber-clone/payment-service:latest ./services/payment-service