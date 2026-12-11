# lms-api

LMS REST API: Go, Gin, GORM, PostgreSQL, JWT, and RBAC.

## Running the Application

```bash
cp .env.example .env   # fill in DB_* and JWT_SECRET
make migrate-up        # requires golang-migrate
make run
make test
```

Health check: `GET /health`. API Base URL: `/api/v1`.

## Module Structure

`internal/modules/<name>/` always contains:

| File | Responsibility |
| --- | --- |
| `route.go` | Dependency wiring, `Authenticate` middleware, and per-endpoint permissions |
| `handler.go` | Reading requests (`pkg/httpx`), invoking services, and sending responses (`pkg/response`) |
| `service.go` | Business logic and module-specific errors (`apperror`) |
| `repository.go` | Database queries only |
| `dto.go` | Request/response data transfer objects |
| `model.go` | Database table structs |

## Rules

- Business errors must be created using `pkg/apperror` and returned via `response.Error`.
- Middleware should be applied to the module's specific route group; do not use `router.Use` on shared/global groups.
- Permission logic is defined exclusively within `internal/rbac`.
- Once a migration has been executed, it must not be modified; create a new migration instead.