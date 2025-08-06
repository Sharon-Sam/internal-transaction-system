
# Internal Transfer System

A GoLang-based HTTP service to handle **account creation**, **balance queries**, and **internal fund transfers** using **PostgreSQL** as the database.

## Features
- Account creation with validations.
- Query account balance.
- Internal fund transfers between accounts with transactional consistency.
- Database and tables auto-created on startup if not present.
- Unit tests for handlers and services.

## Folder Structure
```
internal-transfer-system/
├── cmd/
│   └── main.go
├── internal/
│   ├── app/
│   │   ├── account/
│   │   │   ├── dto/
│   │   │   │   └── create_account_request.go
│   │   │   ├── handler/
│   │   │   │   └── account_handler.go
|   |       |   └── account_handler_test.go
│   │   │   ├── mocks/
│   │   │   │   └── mock_account_service.go
│   │   │   ├── models/
│   │   │   │   └── account_repository.go
│   │   │   └── services/
│   │   │       └── account_service.go
|   |           └── account_service_test.go
│   │   └── transaction/
│   │       ├── dto/
│   │       │   └── create_transaction_request.go
│   │       ├── handler/
│   │       │   └── transaction_handler.go
|   |       |   └── transaction_handler_test.go
│   │       ├── mocks/
│   │       │   └── mock_transaction_service.go
│   │       ├── models/
│   │       │   └── transaction_repository.go
│   │       └── services/
│   │           └── transaction_service.go
|   |       |   └── transaction_service_test.go
│   └── pkg/
│       ├── database/
│       │   └── setup.go
│       └── errors/
│           └── api_errors.go
├── .env
├── go.mod
├── go.sum
├── README.md
```

## Prerequisites
- Go 1.20+
- PostgreSQL installed and running
- Git

## Setup Instructions

### 1. Clone the Repository
```bash
git clone https://github.com/Sharon-Sam/internal-transaction-system.git
cd internal-transfer-system
```

### 2. Configure `.env` File
```env
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=internal_transfer
DB_HOST=localhost
DB_PORT=5432
SSL_MODE=disable
```

### 3. Run the Application
```bash
go mod tidy
go run cmd/main.go
```

The service will start on `http://localhost:8080`.

---

## Automatic Database & Table Creation
On application startup, it will:
- Connect to PostgreSQL.
- If the database `internal_transfer_db` does **not exist**, it will create it.
- Ensure tables `accounts` and `transactions` exist. If not, they'll be created.

### Tables Schema:
- **accounts**
  ```sql
  CREATE TABLE IF NOT EXISTS accounts (
    account_id BIGINT PRIMARY KEY,
    balance DECIMAL NOT NULL
  );
  ```

- **transactions**
  ```sql
  CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    source_account_id BIGINT NOT NULL,
    destination_account_id BIGINT NOT NULL,
    amount DECIMAL NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
  );
  ```

---

## API Endpoints

### 1. Create Account
```
POST /accounts
```
**Body:**
```json
{
  "account_id": 123,
  "initial_balance": "100.00"
}
```

### 2. Get Account Balance
```
GET /accounts/:account_id
```

### 3. Process Transaction
```
POST /transactions
```
**Body:**
```json
{
  "source_account_id": 123,
  "destination_account_id": 456,
  "amount": "50.00"
}
```

---

## Running Unit Tests
```bash
go test ./...
```

Test files are located in the respective `handler/` and `services/` packages.

---

## Author
- Sharon Sam (samsharon128@gmail.com)
