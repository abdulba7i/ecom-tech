# ECOM-TECH | Тестовое задание
---

## Запуск
Команды `Makefile`:

```bash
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
```


После запуска сервис будет доступен по адресу  `http://localhost:8080/api/v1/todos/`

---

## Структура проекта

Архитектура сервиса основана на подходах, используемых в production-командах от Avito


Ознакомиться с документацией архитектуры можете [тут](https://drive.google.com/drive/folders/10WHW-ncrVZfct4Y0OkV5LUTIKXTvosOB?usp=sharing)

- `cmd/service/app/main.go` - точка входа приложения
- `inits/` - инициализация хранилище, сервисов и маршрутов
- `internal/api/` - HTTP handlers для всех эндпоинтов и dto-модели
- `internal/routes/` - регистрация api-маршрутов
- `internal/service/` - бизнес-логика
- `internal/store/` - работа с хранилищем
- `internal/models/` - модели данных
- `internal/utils/` - кастомные функции для облегченной работы
- `internal/validation` - валидации данных на уровне бизнес-логики

---

## API Endpoints

- #### Создание заметки
```http
POST http://localhost:8080/api/v1/todos/
Content-Type: application/json

{
    "title": "English",
    "description": "online lesson at 9 o'clock"
}
```
- #### Получение заметки по ID
```http
GET http://localhost:8080/api/v1/todos/{id}
Content-Type: application/json
```

- #### Получение списка заметок
```
GET http://localhost:8080/api/v1/todos/
Content-Type: application/json
```

- #### Изменение заметки по ID
```http
PUT http://localhost:8080/api/v1/todos/{id}
Content-Type: application/json

{
    "title": "English",
    "description": "online lesson at 9 o'clock",
    "done": true
}
```

- #### Удаление заметки по ID
```http
DELETE http://localhost:8080/api/v1/todos/{id}
Content-Type: application/json
```

---

### Структура ответов

#### Успешный ответ
```json
{
  "id": 1,
  "title": "English",
  "description": "online conference in 9:00",
  "done": false
}
```

#### Ответ с ошибкой
```json
{
    "error": "not found"
}
```

#### Ответ ошибки при валидации
```json
{
    "error": "validation error: title must not be empty"
}
```

---

## Тесты
Unit-тесты покрывают бизнес-логику и валидацию.
HTTP-слой намеренно не покрывался unit-тестами, так как это уже интеграционные сценарии, которые не получается проверить в силу ограничение использование стандартными библиотеками

Также важно отметить, что кейс с дублированием идентификатора отсутсвует, так как идентификатор генерируется системой, а не передаётся пользователем.