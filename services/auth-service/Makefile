.PHONY: build test lint run docker-build migrate

build:
	go build -o bin/server ./cmd/server
	go build -o bin/migrate ./cmd/migrate

test:
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...

lint:
	golangci-lint run ./... || true
	go vet ./...

run:
	go run ./cmd/server

docker-build:
	docker build -t auth-service:latest .

migrate-up:
	go run ./cmd/migrate -up

migrate-down:
	go run ./cmd/migrate -down

tidy:
	go mod tidy

coverage: test
	@go tool cover -func=coverage.out | grep total | awk '{print $$3}'
