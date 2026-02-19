# Wise Downloader (Go)

Приложение на Go, которое подключается к Wise API и позволяет скачивать выписки в форматах **JSON**, **CSV** и **PDF**.

## Возможности

- `GET /health` — проверка состояния
- `GET /profiles` — список профилей Wise
- `GET /profiles/{profile_id}/balances` — балансы профиля
- `POST /statements` — выгрузка выписки

## Настройка

Скопируйте пример окружения:

```bash
cp .env.example .env
```

Параметры:

- `WISE_API_TOKEN` — API токен Wise (обязателен)
- `WISE_API_BASE_URL` — базовый URL API (по умолчанию `https://api.transferwise.com`)
- `DEFAULT_PROFILE_ID` — профиль по умолчанию (опционально)
- `DEFAULT_ACCOUNT_ID` — аккаунт по умолчанию (опционально)
- `PORT` — порт сервера (по умолчанию `8080`)

## Запуск

```bash
export WISE_API_TOKEN=your_token
go run ./cmd/server
```

## Пример запроса на выписку

```bash
curl -X POST "http://127.0.0.1:8080/statements" \
  -H "Content-Type: application/json" \
  -o statement.csv \
  -d '{
    "profile_id": 123456,
    "account_id": 987654,
    "currency": "USD",
    "interval_start": "2024-01-01",
    "interval_end": "2024-01-31",
    "format": "csv"
  }'
```

`format` поддерживает `json`, `csv`, `pdf`.
