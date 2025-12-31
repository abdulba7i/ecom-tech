.PHONY: local-up docker-build docker-up test

# Запуск локально
local-up:
	go run cmd/app/main.go

# Сборка Dockerfile
docker-build:
	docker build -t todo-app .

# Запуск Dockerfile
docker-up:
	docker run -p 8080:8080 todo-app

# Запуск тестов
test:
	go test ./...