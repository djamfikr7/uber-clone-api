.PHONY: build run test docker-build

build:
	go build -o bin/map-service ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

docker-build:
	docker build -t uber-clone/map-service:latest ./services/map-service