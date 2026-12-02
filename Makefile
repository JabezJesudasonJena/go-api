#Datbase migrations

SERVICE ?= products

DB_URL ?=  postgres://products:products@localhost:5432/${SERVICE}?sslmode=disable

MIGRATE := migrate -path internal/adapters/postgresql/migrations -database ${DB_URL}
name := create_orders

.PHONY: migrate-up migrate-down migrate-version migrate-create run
	
migrate-up:
	${MIGRATE} up

migrate-down:
	${MIGRATE} down

migrate-version:
	${MIGRATE} version

run:
	go run ./cmd

migrate-create:
	${MIGRATE} create -ext sql -dir internal/adapters/postgresql/migrations -seq ${name}