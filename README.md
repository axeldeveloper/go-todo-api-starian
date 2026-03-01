# TODO List API
## Teste Tecnico

REST API for a TODO list application built with
    **Go**, **Gin**, and **PostgreSQL**,following **TDD**,**DDD**, and clean architecture principles.


## Architecture

```
PROJECT-api/
├── cmd/api/              # Application entrypoint
├── internal/
│   ├── domain/           # Core domain: entities, errors, repository interface (port)
│   ├── service/          # Business logic (use cases)
│   │   └── mocks/        # Testify mocks for unit tests
│   ├── repository/       # PostgreSQL adapter (implements domain.TodoRepository)
│   ├── handler/          # HTTP handlers and DTOs (Gin)
│   └── middleware/       # Logger, recovery
├── migrations/           # SQL migration files
├── docker-compose.yml.   # Orchestrator container
├── Dockerfile
└── Makefile              # Custom commands
```

### Design Decisions

| Concern | Decision |
|---|---|
| Architecture | Hexagonal (ports & adapters) |
| Testing | TDD — tests written first, then implementation |
| Dependency direction | Always inward toward domain |
| Circular dependency detection | DFS traversal of dependency chain |
| Cascade date update | Recursive BFS level-by-level via `UpdateMany` (single transaction per level) |
| Delete strategy | **Block** — reject deletion if item has dependents (clear and explicit error) |
| Date format | RFC3339 / UTC throughout |

## API Endpoints

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/v1/todos` | Create a new todo |
| `GET` | `/api/v1/todos` | List all todos |
| `GET` | `/api/v1/todos/:id` | Get a specific todo |
| `PUT` | `/api/v1/todos/:id` | Update a todo |
| `DELETE` | `/api/v1/todos/:id` | Delete a todo |
| `GET` | `/health` | Health check |

## Request / Response Examples

### Create

```json
POST /api/v1/todos
{
  "title": "Task A",
  "description": "Optional description",
  "date": "2025-10-20T00:00:00Z"
}
```

```json
POST /api/v1/todos
{
  "title": "Task B",
  "date": "2025-10-21T00:00:00Z",
  "depends_on_id": "<task-a-uuid>"
}
```

### Update (with cascading date)

```json
PUT /api/v1/todos/<task-a-uuid>
{
  "date": "2025-10-25T00:00:00Z"
}
```

Task B will automatically be updated from `2025-10-21` → `2025-10-26` (delta of +5 days).

### Clear dependency

```json
PUT /api/v1/todos/<id>
{
  "clear_dependency": true
}
```

### Response shape

```json
{
  "id": "uuid",
  "title": "Task A",
  "description": "",
  "date": "2025-10-20T00:00:00Z",
  "done": false,
  "depends_on_id": null,
  "depends_on": null,
  "created_at": "2025-10-01T12:00:00Z",
  "updated_at": "2025-10-01T12:00:00Z"
}
```


# Running Application
## Before using any command CLI, consult the **Makefile**.

### Prerequisites
- Docker & Docker Compose
- Go 1.22+
- **IMPORTANT** <i>Set database information in .env. rename .env-example to .env<i>

## Manual Locally

```bash
# content .env  fora case using local host
# LOCALHOST USE
# DATABASE_URL=postgres://postgres:pg7663@localhost:5432/todo_api_db?sslmode=disable

# Start PostgreSQL
make infra-up-db

# Run migrations (auto-applied via docker-entrypoint-initdb.d in compose)
psql -U postgres -d todo_db -f migrations/001_create_todos_table.sql

# run app application
$ make run
# OR
$ go run ./cmd/api


# run test
$ make test

# run test unit
$ make test-unit

```

## With Docker Compose (recommended)

```bash
# content .env  fora case using docker or set im docker-compose.yml
# LOCALHOST USE
# DATABASE_URL=postgres://postgres:pg7663@db:5432/todo_api_db?sslmode=disable

# run app application
$ make up
# OR
$ docker-compose up --build

```

## Running Tests

```bash
# Unit tests (no database required)
make test-unit

# All tests with coverage
go test ./internal/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8003` | HTTP listen port |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/todo_db?sslmode=disable` | PostgreSQL connection string |

## Error Codes

| HTTP Status | Scenario |
|---|---|
| `400 Bad Request` | Invalid input or UUID format |
| `404 Not Found` | Todo item does not exist |
| `409 Conflict` | Deleting an item that has dependents |
| `422 Unprocessable Entity` | Circular dependency detected |
| `500 Internal Server Error` | Unexpected server error |


# Next steps
- Include ORM (maybe)
- Include job and worker information to exclude dependents


# Roles
Golden Rule: The production container should be as "dumb" as possible—it should only know how to run the application. All the intelligence (compilation, Swagger generation, testing) should happen beforehand, in disposable build stages.