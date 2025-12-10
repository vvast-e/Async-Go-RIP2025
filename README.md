# Async Service (Go)

Асинхронный сервис для обработки заявок на расчёт гелиоцентрического расстояния.

## Запуск

```bash
go run main.go
```

Или с переменными окружения:

```bash
BASE_URL=http://localhost:8000/api PORT=8080 go run main.go
```

## API

### POST /process

Принимает запрос на обработку заявки.

**Request:**
```json
{
  "request_id": 123
}
```

**Response:**
```json
{
  "status": "accepted",
  "request_id": 123
}
```

Сервис обрабатывает запрос асинхронно с задержкой 5-10 секунд, затем случайно выбирает результат (completed/rejected) и отправляет его в основной сервис через PUT /api/distance/{id}/async-result/.



