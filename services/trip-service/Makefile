.PHONY: build run test docker-build

build:
	go build -o bin/trip-service ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

docker-build:
	docker build -t uber-clone/trip-service:latest ./services/trip-service