.PHONY: build run test docker-build

build:
	go build -o bin/pricing-service ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

docker-build:
	docker build -t uber-clone/pricing-service:latest ./services/pricing-service