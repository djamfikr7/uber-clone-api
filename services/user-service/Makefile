.PHONY: build run test docker-build

build:
	go build -o bin/user-service ./cmd/server/main.go

run:
	go run ./cmd/server/main.go

test:
	go test ./...

docker-build:
	docker build -t uber-clone/user-service .
