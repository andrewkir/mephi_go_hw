# Banking Service

REST API банковского сервиса на Go с поддержкой счетов, карт, кредитов и аналитики.

## Стек

- **Go 1.23**, gorilla/mux, lib/pq
- **PostgreSQL 17** + pgcrypto
- **JWT** аутентификация (golang-jwt/jwt/v5)
- **Logrus** — структурированное логирование
- **Шифрование**: bcrypt (пароли, CVV), PGP (номера карт), HMAC-SHA256 (целостность)
- **Интеграции**: SOAP API ЦБ РФ, SMTP (gomail)

---

## Быстрый старт

### 1. Предварительные требования

- Go 1.23+
- Docker Desktop

### 2. Клонировать и настроить окружение

```bash
git clone https://github.com/andrewkir/mephi_go_hw
cd mephi_go_hw
```

Файл `.env` уже содержит сгенерированные секреты. При необходимости отредактируйте SMTP-настройки:

```env
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USER=noreply@example.com
SMTP_PASSWORD=your_password
```

### 3. Запустить базу данных

```bash
docker-compose up -d
```

PostgreSQL поднимается на порту `5433`, схема создаётся автоматически из `db/init/01-init.sql`.

### 4. Установить зависимости и запустить сервер

```bash
go mod tidy
go run ./cmd/main.go
```

Сервер запускается на `http://localhost:8080`.

### 5. Остановить базу данных

```bash
docker-compose down
```

Полный сброс (удаление данных):

```bash
docker-compose down -v
```

---

## API

Все защищённые эндпоинты требуют заголовок:
```
Authorization: Bearer <token>
```

### Аутентификация

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/register` | Регистрация |
| POST | `/login` | Вход, возвращает JWT-токен (24 ч) |

**Регистрация:**
```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"ivan","email":"ivan@example.com","password":"password123"}'
```

**Вход:**
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ivan@example.com","password":"password123"}'
# → {"success":true,"data":{"token":"eyJ..."}}
```

---

### Счета

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/accounts` | Создать счёт |
| GET | `/accounts/{id}` | Получить счёт |
| POST | `/accounts/{id}/deposit` | Пополнить баланс |
| POST | `/accounts/{id}/withdraw` | Списать средства |
| GET | `/accounts/{id}/transactions` | История операций |
| GET | `/accounts/{id}/predict?days=N` | Прогноз баланса на N дней (макс. 365) |

```bash
# Создать счёт
curl -X POST http://localhost:8080/accounts \
  -H "Authorization: Bearer $TOKEN"

# Пополнить на 50 000 ₽
curl -X POST http://localhost:8080/accounts/$ACCOUNT_ID/deposit \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":50000}'

# Прогноз баланса на 30 дней
curl "http://localhost:8080/accounts/$ACCOUNT_ID/predict?days=30" \
  -H "Authorization: Bearer $TOKEN"
```

---

### Карты

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/accounts/{account_id}/cards` | Выпустить виртуальную карту |
| GET | `/cards` | Список карт пользователя |

Номер карты генерируется с проверочной цифрой (алгоритм Луна), хранится в зашифрованном виде (pgp_sym_encrypt), CVV хешируется bcrypt, целостность защищена HMAC-SHA256.

```bash
curl -X POST http://localhost:8080/accounts/$ACCOUNT_ID/cards \
  -H "Authorization: Bearer $TOKEN"
```

---

### Переводы

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/transfer` | Перевод между счетами |

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "from_account_id": "'$ACCOUNT_ID'",
    "to_account_id":   "'$ACCOUNT2_ID'",
    "amount": 10000
  }'
```

---

### Кредиты

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/credits` | Оформить кредит |
| GET | `/credits/{credit_id}/schedule` | График платежей |

Ставка = ставка ЦБ РФ (SOAP) + 5%. Платёж рассчитывается по аннуитетной формуле. Каждые 12 часов шедулер проверяет просроченные платежи: при достаточном балансе — списывает, при нехватке — начисляет штраф +10%.

```bash
# Кредит 100 000 ₽ на 12 месяцев
curl -X POST http://localhost:8080/credits \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"account_id":"'$ACCOUNT_ID'","amount":100000,"term_months":12}'

# График платежей
curl http://localhost:8080/credits/$CREDIT_ID/schedule \
  -H "Authorization: Bearer $TOKEN"
```

---

### Аналитика

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/analytics/monthly` | Доходы и расходы за текущий месяц |
| GET | `/analytics/credit-load` | Кредитная нагрузка |

```bash
curl http://localhost:8080/analytics/monthly \
  -H "Authorization: Bearer $TOKEN"

curl http://localhost:8080/analytics/credit-load \
  -H "Authorization: Bearer $TOKEN"
```

---

## Тестирование

### Юнит-тесты

Запуск всех тестов:

```bash
go test ./...
```

Запуск с подробным выводом:

```bash
go test ./... -v
```

Запуск конкретного пакета:

```bash
go test ./internal/services/... -v
go test ./internal/handlers/... -v
go test ./internal/middleware/... -v
```

Запуск конкретного теста:

```bash
go test ./internal/services/... -run TestCreditService_CreateCredit_Success -v
```

Покрытие кода:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Тесты в Postman

1. Импортировать файл `banking_api.postman_collection.json` в Postman
2. Убедиться что сервер запущен (`go run ./cmd/main.go`)
3. Открыть коллекцию → **Run collection**
4. Нажать **Run Banking API**

Тесты выполняются последовательно: каждый шаг автоматически сохраняет `token`, `accountId`, `creditId` в переменные коллекции для использования в следующих запросах.

---

## Структура проекта

```
.
├── cmd/
│   └── main.go                  # Точка входа, инициализация, шедулер
├── db/
│   └── init/01-init.sql         # Схема БД
├── internal/
│   ├── config/config.go         # Конфигурация из .env
│   ├── handlers/                # HTTP-обработчики
│   ├── middleware/              # JWT-аутентификация, логирование
│   ├── models/                  # Структуры данных
│   ├── repositories/            # SQL-запросы к БД
│   ├── router/router.go         # Маршрутизация
│   └── services/                # Бизнес-логика
├── .env                         # Секреты (не коммитить)
├── .gitignore
├── docker-compose.yml
├── go.mod
└── banking_api.postman_collection.json
```

---

## Переменные окружения

| Переменная | Описание | Обязательная |
|---|---|---|
| `DB_HOST` | Хост PostgreSQL | нет (localhost) |
| `DB_PORT` | Порт PostgreSQL | нет (5433) |
| `DB_USER` | Пользователь БД | нет (banking_user) |
| `DB_PASSWORD` | Пароль БД | **да** |
| `DB_NAME` | Имя базы данных | нет (banking_db) |
| `JWT_SECRET` | Секрет для подписи токенов | **да** |
| `CARD_SECRET_KEY` | Ключ HMAC для карт | **да** |
| `CENTRAL_BANK_BASE_RATE` | Резервная ставка ЦБ (%) | нет (7.5) |
| `SERVER_PORT` | Порт сервера | нет (8080) |
| `SMTP_HOST` | SMTP-хост | нет |
| `SMTP_PORT` | SMTP-порт | нет (587) |
| `SMTP_USER` | SMTP-логин | нет |
| `SMTP_PASSWORD` | SMTP-пароль | нет |
