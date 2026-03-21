.PHONY: build run test docker-build

build:
	go build -o bin/driver-service ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

docker-build:
	docker build -t uber-clone/driver-service:latest ./services/driver-service