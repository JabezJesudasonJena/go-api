#Datbase migrations

SERVICE ?= products

DB_URL ?=  postgres://products:products@localhost:5432/${SERVICE}?sslmode=disable

MIGRATE := migrate -path internal/adapters/postgresql/migrations -database ${DB_URL}

.PHONY: migrate-up migrate-down migrate-version run
	
migrate-up:
	${MIGRATE} up

migrate-down:
	${MIGRATE} down

migrate-version:
	${MIGRATE} version

run:
	go run ./cmd