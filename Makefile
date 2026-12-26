.SILENT:
.PHONY: vet test build up down logs ps

vet:
	go vet ./...

test:
	go test ./...

build:
	docker compose build

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps -a