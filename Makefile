.PHONY: dev-backend dev-frontend test build docker-up

dev-backend:
	cd backend && go run ./cmd/api

dev-frontend:
	cd frontend && npm run dev

test:
	cd backend && go test -v ./...

build:
	cd backend && go build -o bin/order-pulse-api ./cmd/api
	cd frontend && npm run build

docker-up:
	docker compose up --build
