# Bank API

REST API банковского сервиса на Go.

## Возможности

- Регистрация пользователей
- JWT авторизация
- Создание банковских счетов
- Пополнение баланса
- Переводы между счетами
- Генерация виртуальных карт
- Аналитика операций
- Кредиты
- SOAP интеграция с ЦБ РФ
- SMTP уведомления
- Scheduler для обработки платежей

---

# Стек

- Go 1.23
- PostgreSQL
- gorilla/mux
- JWT
- bcrypt
- PostgreSQL
- etree
- gomail

---

# Структура проекта

```text
cmd/server
internal/
    handlers/
    middleware/
    models/
    repository/
    service/
    utils/
```

---

# Установка

## 1. Клонирование

```bash
git clone https://github.com/YOUR_USERNAME/bank-api.git
```

---

## 2. Установка зависимостей

```bash
go mod tidy
```

---

## 3. PostgreSQL

Создать БД:

```sql
CREATE DATABASE bank_api;
```

---

## 4. Выполнить init.sql

```bash
psql -U postgres -d bank_api -f init.sql
```

---

## 5. Настроить подключение

Файл:

```text
internal/repository/db.go
```

Изменить:

```go
password=YOUR_PASSWORD
```

---

# Запуск

```bash
go run cmd/server/main.go
```

---

# Endpoints

## Public

### Register

POST `/register`

### Login

POST `/login`

---

## Protected

### Accounts

POST `/accounts`

GET `/accounts`

### Deposit

POST `/deposit`

### Transfer

POST `/transfer`

### Cards

POST `/cards`

### Analytics

GET `/analytics`

### CBR Rate

GET `/cbr-rate`

### Credits

POST `/credits`

### Send Email

GET `/send-email`

---

# JWT

Для защищенных endpoints:

```text
Authorization: Bearer TOKEN
```

---

# Проверка БД

```sql
SELECT * FROM users;
SELECT * FROM accounts;
SELECT * FROM transactions;
SELECT * FROM cards;
SELECT * FROM credits;
```

---

# Автор

Student backend project on Go.