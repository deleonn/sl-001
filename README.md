# Calculator

A full-stack calculator application with a React frontend and a Go (Gin) backend microservice.

## Features

- Basic arithmetic operations: addition, subtraction, multiplication, division
- Advanced operations: exponentiation, square root, percentage
- Clean, responsive UI built with TailwindCSS
- REST API with Swagger documentation
- Stateless architecture — calculations computed on each request

## Quick Start

### Prerequisites

- Docker and Docker Compose

### Running with Docker Compose

```bash
docker compose up -d
```

This starts:
- **Frontend** — http://localhost:5173
- **Backend API** — http://localhost:8080

### Stopping

```bash
docker compose down
```

## Project Structure

```
/packages
  /frontend          # React SPA (Vite, TypeScript, TailwindCSS)
  /backend           # Go REST API (Gin, swaggo)
docker-compose.yml
```

## API Usage

### Perform a Calculation

**Request**

```bash
curl -X POST http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{
    "operation": "add",
    "operands": [10, 5],
    "precision": 2
  }'
```

**Response**

```json
{
  "result": 15,
  "operation": "add",
  "operands": [10, 5]
}
```

### Supported Operations

| Operation | Key | Operands |
|-----------|-----|----------|
| Addition | `add` | 2 |
| Subtraction | `subtract` | 2 |
| Multiplication | `multiply` | 2 |
| Division | `divide` | 2 |
| Exponentiation | `power` | 2 |
| Square Root | `sqrt` | 1 |
| Percentage | `percentage` | 1 |

### Health Check

```bash
curl http://localhost:8080/api/v1/health
```

### Swagger Docs

Visit http://localhost:8080/swagger/index.html

## Architecture

See [ARCHITECTURE.md](./ARCHITECTURE.md) for detailed architecture, design decisions, and API specifications.
