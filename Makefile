.PHONY: run-api run-worker build test swagger tidy migrate-up migrate-down migrate-status migrate-create migrate-baseline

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

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-status:
	go run ./cmd/migrate status

migrate-create:
	go run ./cmd/migrate create $(name)

migrate-baseline:
	go run ./cmd/migrate baseline
