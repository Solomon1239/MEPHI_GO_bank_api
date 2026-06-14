.PHONY: tidy run build up down test

# подтянуть зависимости и собрать go.sum
tidy:
	go mod tidy

# локальный запуск, нужна поднятая база и переменные окружения
run:
	go run ./cmd/server

build:
	go build -o bank-api ./cmd/server

# поднять базу и приложение в docker
up:
	docker compose up --build

# остановить и удалить контейнеры вместе с данными
down:
	docker compose down -v

test:
	go test ./...
