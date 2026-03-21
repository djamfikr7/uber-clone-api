.PHONY: build run test docker-build

build:
	go build -o bin/api-gateway ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

docker-build:
	docker build -t uber-clone/api-gateway:latest ./services/api-gateway