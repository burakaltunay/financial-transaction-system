# Financial Transaction System

A robust Go-based financial transaction system with PostgreSQL backend, featuring user authentication, balance management, and secure transaction processing.

## Features

- **User Management**: Registration, authentication, and profile management
- **Balance Operations**: Credit, debit, and transfer operations with proper validation
- **Transaction History**: Complete audit trail of all financial operations
- **Security**: JWT-based authentication, password hashing, and rate limiting
- **Database**: PostgreSQL with proper indexing and row-level locking
- **Observability**: Health checks, metrics, and structured logging
- **Docker**: Containerized deployment with docker-compose

## Architecture

```
cmd/
├── main.go                 # Application entry point
internal/
├── config/                 # Configuration management
├── database/               # Database connection and migrations
├── handlers/               # HTTP request handlers
├── middleware/             # HTTP middleware (auth, logging, etc.)
├── models/                 # Data models and DTOs
├── repository/             # Data access layer
└── services/               # Business logic layer
pkg/
└── logger/                 # Logging utilities
migrations/                 # Database migrations
```

## Prerequisites

- Go 1.21+
- Docker and Docker Compose
- PostgreSQL 15+ (if running locally)

## Quick Start

### Using Docker Compose (Recommended)

1. Clone the repository:
```bash
git clone <repository-url>
cd financial-system
```

2. Create environment file:
```bash
cp env.example .env
# Edit .env with your configuration
```

3. Start the services:
```bash
docker-compose up -d
```

4. Check health:
```bash
curl http://localhost:8080/healthz
```

### Local Development

1. Install dependencies:
```bash
go mod download
```

2. Set up PostgreSQL database and update `.env` file

3. Run migrations:
```bash
go run cmd/main.go
```

## API Endpoints

### Authentication

- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh access token

### Users

- `GET /api/v1/users/me` - Get user profile (protected)

### Balances

- `GET /api/v1/balances/current` - Get current balance (protected)

### Transactions

- `POST /api/v1/transactions/credit` - Credit account (protected)
- `POST /api/v1/transactions/debit` - Debit account (protected)
- `POST /api/v1/transactions/transfer` - Transfer between accounts (protected)
- `GET /api/v1/transactions/history` - Get transaction history (protected)
- `GET /api/v1/transactions/{id}` - Get specific transaction (protected)

### System

- `GET /healthz` - Health check
- `GET /metrics` - Prometheus metrics

## Example Usage

### 1. Register a new user

**Linux/Mac (curl):**
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "securepassword123"
  }'
```

**Windows PowerShell:**
```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/auth/register" -Method POST -Headers @{"Content-Type"="application/json"} -Body '{"username":"john_doe","email":"john@example.com","password":"securepassword123"}'
```

### 2. Login

**Linux/Mac (curl):**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "securepassword123"
  }'
```

**Windows PowerShell:**
```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/auth/login" -Method POST -Headers @{"Content-Type"="application/json"} -Body '{"email":"john@example.com","password":"securepassword123"}'
```

### 3. Credit account (using access token)

**Linux/Mac (curl):**
```bash
curl -X POST http://localhost:8080/api/v1/transactions/credit \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{
    "amount": 100.50
  }'
```

**Windows PowerShell:**
```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/transactions/credit" -Method POST -Headers @{"Content-Type"="application/json"; "Authorization"="Bearer YOUR_TOKEN_HERE"} -Body '{"amount":100.50}'
```

### 4. Check balance

**Linux/Mac (curl):**
```bash
curl -X GET http://localhost:8080/api/v1/balances/current \
  -H "Authorization: Bearer <access_token>"
```

**Windows PowerShell:**
```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/balances/current" -Method GET -Headers @{"Authorization"="Bearer YOUR_TOKEN_HERE"}
```

## Configuration

The application can be configured using environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_HOST` | `0.0.0.0` | Server host address |
| `SERVER_PORT` | `8080` | Server port |
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_USER` | `postgres` | Database username |
| `DB_PASSWORD` | `postgres` | Database password |
| `DB_NAME` | `financial_system` | Database name |
| `JWT_SECRET` | `default-secret` | JWT signing secret |
| `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |
| `LOG_FORMAT` | `json` | Log format (json, console) |

## Database Schema

### Users Table
- `id`: Primary key
- `username`: Unique username
- `email`: Unique email address
- `password_hash`: Bcrypt hashed password
- `role`: User role (user/admin)
- `created_at`, `updated_at`: Timestamps

### Balances Table
- `user_id`: Foreign key to users (primary key)
- `amount`: Current balance (NUMERIC(20,2))
- `last_updated_at`: Last update timestamp

### Transactions Table
- `id`: Primary key
- `from_user_id`: Sender user ID (nullable)
- `to_user_id`: Recipient user ID (nullable)
- `amount`: Transaction amount
- `type`: Transaction type (credit/debit/transfer)
- `status`: Transaction status (pending/success/failed)
- `created_at`: Creation timestamp

## Security Features

- **Password Hashing**: Bcrypt with configurable cost
- **JWT Authentication**: Access and refresh tokens
- **Rate Limiting**: IP and user-based rate limiting
- **Row-Level Locking**: Database-level concurrency control
- **CORS Protection**: Configurable origin whitelist
- **Request Validation**: Input validation and sanitization

## Performance Features

- **Database Indexing**: Optimized queries with proper indexes
- **Connection Pooling**: Configurable database connection pool
- **Transaction Batching**: Efficient batch operations
- **Graceful Shutdown**: Proper cleanup on application termination

## Monitoring and Observability

- **Health Checks**: Database connectivity and service status
- **Metrics**: Prometheus-compatible metrics endpoint
- **Structured Logging**: JSON-formatted logs with request tracking
- **Request IDs**: Unique identifier for each request



