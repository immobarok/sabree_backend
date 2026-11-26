.PHONY: run-api run-worker build test swagger tidy

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker

build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker

test:
	go test -v -race ./...

swagger:
	swag init -g cmd/api/main.go -o docs

tidy:
	go mod tidy
