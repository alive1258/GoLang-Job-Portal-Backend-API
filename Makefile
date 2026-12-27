.PHONY: build run test migrate-up migrate-down seed docker-up docker-down swagger

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd/api

test:
	go test -v ./...

migrate-up:
	migrate -path ./internal/infrastructure/database/migrations -database "postgresql://postgres:postgres@localhost:5432/job_portal?sslmode=disable" up

migrate-down:
	migrate -path ./internal/infrastructure/database/migrations -database "postgresql://postgres:postgres@localhost:5432/job_portal?sslmode=disable" down

seed:
	go run ./scripts/seed.go

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down

swagger:
	swag init -g ./cmd/api/main.go -o ./api/docs

tidy:
	go mod tidy