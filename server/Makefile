.PHONY: build run clean test deps docker

# Build the server
build:
	go build -o bin/server ./cmd/server

# Run the server
run:
	go run ./cmd/server

# Download dependencies
deps:
	go mod download
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/

# Run tests
test:
	go test -v ./...

# Build Docker image
docker:
	docker build -t pixelrealm-server .

# Start all services with Docker Compose
up:
	docker-compose up -d

# Stop all services
down:
	docker-compose down

# View logs
logs:
	docker-compose logs -f

# Initialize database (run migrations)
migrate:
	docker-compose exec postgres psql -U pixelrealm -d pixelrealm -f /docker-entrypoint-initdb.d/001_init.sql
