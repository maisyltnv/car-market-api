.PHONY: run migrate docker-up tidy

run:
	go run cmd/api/main.go

tidy:
	go mod tidy

docker-up:
	docker compose up -d

migrate:
	@echo "Migrations run via GORM AutoMigrate on startup"
