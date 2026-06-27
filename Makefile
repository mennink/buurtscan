.PHONY: help build run test clean migrate seed deploy dev

help:
	@echo "BuurtScan Development Commands"
	@echo "=============================="
	@echo "make dev          - Run development server with docker-compose"
	@echo "make build        - Build the Docker image"
	@echo "make run          - Run the application"
	@echo "make test         - Run tests"
	@echo "make clean        - Clean build artifacts"
	@echo "make migrate      - Run database migrations"
	@echo "make seed         - Seed database with sample data"
	@echo "make deploy       - Deploy to Fly.io"
	@echo "make logs         - View Fly.io logs"

dev:
	docker-compose up -d
	@echo "🚀 Development server running at http://localhost:8080"
	@echo "📦 PostgreSQL running on localhost:5432"

build:
	docker build -t buurtscan:latest .

run:
	docker-compose up

test:
	cd backend && go test ./...

clean:
	docker-compose down
	docker rmi buurtscan:latest
	rm -f backend/server

migrate:
	psql $(DATABASE_URL) -f db/schema.sql

seed:
	@echo "🌱 Seeding database with sample data..."
	psql $(DATABASE_URL) -f db/seed.sql

deploy:
	flyctl deploy

logs:
	flyctl logs

dev-logs:
	docker-compose logs -f app

db-shell:
	docker-compose exec postgres psql -U buurtscan -d buurtscan

app-shell:
	docker-compose exec app sh

stop:
	docker-compose down

restart:
	docker-compose restart

backend-run:
	cd backend && go run ./cmd/server

backend-watch:
	@which air > /dev/null || go install github.com/cosmtrek/air@latest
	cd backend && air
