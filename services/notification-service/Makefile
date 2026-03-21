.PHONY: build run test docker-build

build:
	go build -o bin/notification-service ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

docker-build:
	docker build -t uber-clone/notification-service:latest ./services/notification-service