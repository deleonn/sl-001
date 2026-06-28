# Architecture

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Frontend | React 18, TypeScript, Vite, TailwindCSS, Vitest |
| Backend | Go (latest stable), Gin, swaggo (Swagger) |
| Containerization | Docker Compose |
| Testing | Go standard library (`testing`), Vitest |

## Project Structure

```
/packages
  /frontend          # React SPA
    /src
      /components    # UI components (Calculator, Display, Button, etc.)
      /hooks         # Custom hooks (useCalculator)
      /context       # React Context for calculator state
      /services      # API client (calculator service)
      /types         # TypeScript types/interfaces
      /utils         # Helper functions
      /styles        # TailwindCSS config and globals
      App.tsx
      main.tsx
    index.html
    vite.config.ts
    tailwind.config.ts
    vitest.config.ts
    package.json
  /backend           # Go REST API
    /cmd
      /server        # Main entry point
    /internal
      /handler       # HTTP handlers (Gin routes)
      /service       # Business logic (calculator operations)
      /model         # Request/Response models
      /middleware    # Gin middleware (validation, error handling)
    /docs            # Auto-generated Swagger docs
    /tests           # Go standard library tests
    go.mod
    go.sum
docker-compose.yml
```

## Architecture Overview

```
┌─────────────┐     HTTP/JSON      ┌──────────────┐
│   Browser   │ ◄────────────────► │  Gin Server  │
│  (React SPA)│     REST API       │   (Go API)   │
└─────────────┘                    └──────────────┘
        │                                 │
        └── Vite Dev Server ──────────────┘
```

## Frontend Architecture

### State Management
- `useReducer` + `Context` for calculator state (current input, previous result, operation)
- Custom `useCalculator` hook exposes state and actions to components
- No external state management library — keeps dependencies minimal

### Component Hierarchy
```
App
├── Display          # Shows current input and result
├── ButtonGrid       # Renders calculator buttons
│   └── Button       # Individual button component
└── History          # Optional: shows recent calculations
```

### API Client
- Thin wrapper around `fetch` for calling backend endpoints
- Typed request/response interfaces match backend models
- Centralized error handling for network and validation errors

### Styling
- TailwindCSS with utility-first approach
- Responsive design using Tailwind's responsive prefixes
- Mobile-first breakpoints for calculator layout

## Backend Architecture

### Layered Design
```
Handler (HTTP/Gin) → Service (Business Logic) → Response (JSON)
```

### Calculator Engine
- Pure functions in the `service` package — no HTTP coupling
- Each operation is a separate function with input validation
- Returns errors for edge cases (division by zero, overflow, invalid input)

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/calculate` | Perform a calculation |
| GET | `/api/v1/health` | Health check endpoint |
| GET | `/swagger/*any` | Swagger UI docs |

### Request Format
```json
{
  "operation": "add",
  "operands": [10, 5],
  "precision": 2
}
```

Supported operations: `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, `percentage`

### Response Format
```json
{
  "result": 15,
  "operation": "add",
  "operands": [10, 5]
}
```

Error response:
```json
{
  "error": "division by zero",
  "code": "DIVISION_BY_ZERO"
}
```

### Validation
- Request validation via Gin bindings and custom validators
- Numeric range checks (prevent overflow for extreme values)
- Operation type validation against allowed operations list
- Struct-level validation for operand count per operation

### Middleware Stack
```
Gin Engine
├── Recovery (panic handling)
├── CORS (development)
├── Request Logger
└── Routes
    ├── /api/v1/*
    └── /swagger/*any
```

## Docker Compose

Two services run together:

```yaml
services:
  backend:
    build: ./packages/backend
    ports:
      - "8080:8080"
    environment:
      - APP_ENV=development
      - SERVER_PORT=8080

  frontend:
    build: ./packages/frontend
    ports:
      - "5173:5173"
    environment:
      - VITE_API_URL=http://backend:8080/api/v1
    depends_on:
      - backend
```

- In development: Vite dev server with hot reload
- In production: Nginx serving static build + Go binary
- Frontend proxy configuration routes `/api` requests to backend during development

## Testing Strategy

### Backend (Go)
- Table-driven tests using `testing` package
- Mock HTTP handlers with `net/http/httptest`
- Test coverage targets:
  - Calculator service functions: 100%
  - HTTP handlers: 80%+
  - Edge cases (division by zero, overflow, invalid input): all covered

### Frontend (Vitest)
- Unit tests for components using React Testing Library
- Hook tests for `useCalculator`
- Service/API client tests with mocked fetch
- Test coverage targets:
  - Calculator logic/hooks: 100%
  - UI components: 80%+

## Design Decisions

1. **Stateless backend** — No database; calculations are ephemeral and computed on each request
2. **Go standard library testing** — No test frameworks; keeps backend lean and idiomatic
3. **React Context + useReducer** — Avoids Redux/Zustand overhead for a calculator app
4. **Vite** — Fast HMR, modern tooling, excellent TypeScript support
5. **swaggo** — Swagger docs auto-generated from Go code annotations; no separate spec to maintain
6. **TailwindCSS** — Utility-first styling reduces CSS file count and keeps styles close to components
7. **REST over GraphQL** — Calculator operations are simple CRUD-like requests; REST is simpler and sufficient
