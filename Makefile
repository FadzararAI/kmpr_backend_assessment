.PHONY: up down run test seed explain tidy

up:
	docker compose up -d

down:
	docker compose down

tidy:
	go mod tidy

run:
	go run ./cmd/server

test:
	go test ./...

seed:
	go run ./cmd/seed -n 1000000

explain:
	go run ./cmd/explain
