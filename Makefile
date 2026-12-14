include .env

.PHONY: migrate-up migrate-down migrate-version

migrate-up:
	migrate -path ./migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path ./migrations -database "$(DATABASE_URL)" down 1

migrate-version:
	migrate -path ./migrations -database "$(DATABASE_URL)" version

migrate-force:
	migrate -path ./migrations -database "$(DATABASE_URL)" force -- $(version)

dev:
	air

worker:
	go run ./cmd/worker