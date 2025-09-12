# TestRabbit API

A simple Go API that queries a PostgreSQL database for country information.

## Features

- REST API endpoint to fetch countries
- PostgreSQL database integration
- Docker containerization
- Health check endpoint
- Environment variable configuration

## API Endpoints

- `GET /api/v1/countries` - Fetch first 20 active countries ordered by ordinal
- `GET /health` - Health check endpoint

## Quick Start with Docker Compose

1. Clone the repository and navigate to the project directory
2. Run the application with Docker Compose:

```bash
docker-compose up --build
```

This will:
- Build the Go application
- Start PostgreSQL database with sample data
- Start the API server on port 8080

## Manual Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL database

### Environment Variables

Copy `env.example` to `.env` and configure your database settings:

```bash
cp env.example .env
```

### Running the Application

1. Install dependencies:
```bash
go mod tidy
```

2. Run the application:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Usage

### Get Countries

```bash
curl http://localhost:8080/api/v1/countries
```

Response:
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "code": "US",
      "created_at": "2024-01-01T00:00:00Z",
      "description": "United States of America",
      "image_url": null,
      "name": "United States",
      "ordinal": 1,
      "phone_code": "+1",
      "status": 1,
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "count": 20
}
```

### Health Check

```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "ok",
  "service": "testrabbit-api"
}
```

## Docker

### Build Docker Image

```bash
docker build -t testrabbit-api .
```

### Run with Docker

```bash
docker run -p 8080:8080 \
  -e DB_HOST=host.docker.internal \
  -e DB_PORT=5432 \
  -e DB_USER=postgres \
  -e DB_PASSWORD=password \
  -e DB_NAME=testrabbit \
  testrabbit-api
```

## Database Schema

The application expects a `country` table with the following structure:

```sql
CREATE TABLE country (
    id SERIAL PRIMARY KEY,
    code VARCHAR(10) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    description TEXT,
    image_url VARCHAR(255),
    name VARCHAR(100) NOT NULL,
    ordinal INTEGER DEFAULT 0,
    phone_code VARCHAR(10),
    status INTEGER DEFAULT 1,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Configuration

Environment variables:

- `DB_HOST` - Database host (default: localhost)
- `DB_PORT` - Database port (default: 5432)
- `DB_USER` - Database user (default: postgres)
- `DB_PASSWORD` - Database password (default: password)
- `DB_NAME` - Database name (default: testrabbit)
- `DB_SSLMODE` - SSL mode (default: disable)
- `PORT` - Server port (default: 8080)
