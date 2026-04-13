# Backend - CSV File Processor

This is the Go-based backend for the CSV File Processor project. It provides a RESTful API for user authentication, CSV
data uploading, and data visualization.

## Features Implemented
- **Authentication:** JWT-based login with Access Token (15 mins) and Refresh Token (7 days).
- **CSV Processing:** Secure endpoint to upload CSV files and bulk-save transactions to PostgreSQL. Example CSV in `..docs/sample_data.csv`.
- **Data Visualization:** Aggregated statistics including total revenue, volume by category, and operator market share.
- **Auto-Migrations:** Database schema is automatically updated on startup using `golang-migrate`.
- **API Documentation:** Full OpenAPI 3.0 specification available in `api/openapi.yaml`.

## Architecture
- `api/`: OpenAPI contract in YAML format.
- `cmd/main/`: Application entry point.
- `internal/`:
    - `controller/`: HTTP handlers using Gin.
    - `dto/`: Data Transfer Objects for API requests/responses.
    - `model/`: Database entity definitions.
    - `repository/`: Database abstraction layer.
    - `service/`: Core business logic and CSV parsing.
- `pkg/`: Shared utilities (database connections, JWT middleware).
- `db/migrations/`: SQL migration files.

## Tech Stack
- **Language:** Go 1.25+
- **Framework:** Gin (HTTP)
- **Database:** PostgreSQL 17
- **Authentication:** JWT (golang-jwt)
- **Migrations:** golang-migrate
- **Containerization:** Docker & Docker Compose

## Getting Started
`.env` already setup. See the available variable on `.env.example`.

### Running Locally
From the `backend/` directory:
```bash
go run cmd/main/main.go
```

### Running Test
```bash
go test ./...
```

### Docker
The backend can be containerized using the provided `Dockerfile`. It is integrated into the root `docker-compose.yml`
for easy full-stack orchestration.

## API Endpoints
- `POST /login`: Get Access & Refresh tokens.
- `POST /refresh`: Refresh Access Token.
- `POST /api/upload`: Upload CSV (Protected).
- `GET /api/transactions`: List all transactions (Protected).
- `GET /api/visualization`: Aggregated stats (Protected).
