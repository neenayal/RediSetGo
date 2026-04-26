.PHONY: up down run test

# Start Redis container
up:
	docker compose -f docker-compose.yaml up -d

# Stop Redis container
down:
	docker compose -f docker-compose.yaml down

# Run the API server
run:
	go run cmd/server/main.go

# Run tests
test:
	go test ./...
