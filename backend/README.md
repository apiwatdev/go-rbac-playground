# Backend – go-rbac-playground

This is the **Go backend** for the `go-rbac-playground` project.  
It focuses on:

- Verifying Google ID Tokens (Google Login)
- Issuing application JWTs for your own system
- Implementing RBAC (Role-Based Access Control)
- Providing HTTP APIs protected by authentication and authorization

The backend is intentionally simple and is meant for practice and experimentation.

## Architecture

### Directory Layout

```text
backend/
├── cmd/
│   └── server/
│       └── main.go          # Entry point
├── internal/
│   ├── config/              # App configuration & environment loading
│   ├── auth/                # Google verifier + JWT signer and parser
│   ├── rbac/                # Role, Action, and policy logic
│   ├── domain/              # Domain models (User, Project, Task, ...)
│   ├── repository/          # Database access (UserRepository, etc.)
│   ├── service/             # Business logic (AuthService, UserService, ...)
│   └── http/                # Router, handlers, and middleware
└── go.mod
```

You can adjust the exact structure as you refine your design, but this layout is a good starting point for a clean, layered architecture.

## Environment Variables

Create a `.env` file (or use any other configuration mechanism you like) with values such as:

```env
APP_ENV=dev
APP_PORT=8080

GOOGLE_OAUTH_CLIENT_ID=your-google-client-id.apps.googleusercontent.com
APP_JWT_SECRET=replace-with-a-strong-secret

DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=rbac
DB_PASSWORD=rbac
DB_NAME=rbac_playground
DB_SSLMODE=disable
DB_DSN=postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}
```

- `GOOGLE_OAUTH_CLIENT_ID` is the Client ID from Google Cloud Console.
- `APP_JWT_SECRET` is the HMAC secret used to sign your application JWTs.
- `DB_*` variables configure the PostgreSQL connection that GORM uses. The `DB_DSN` helper keeps `gorm.Open` configuration in one string.

### Local PostgreSQL (Docker)

```bash
docker run --rm \
  --name rbac-db \
  -e POSTGRES_USER=rbac \
  -e POSTGRES_PASSWORD=rbac \
  -e POSTGRES_DB=rbac_playground \
  -p 5432:5432 \
  postgres:16
```

Run `psql -h localhost -U rbac -d rbac_playground` if you want to inspect the database manually.

## Running the Backend

```bash
cd backend
go mod tidy
go run ./cmd/server
```

By default, the server might listen on `http://localhost:8080` (configurable via `APP_PORT`).

## Setup Checklist

- [ ] Install Go 1.21+ and Docker Desktop (or equivalent)
- [ ] Copy `.env.example` to `.env` and fill out Google + JWT + Postgres values
- [ ] Start the PostgreSQL container (`docker run … postgres:16`)
- [ ] Run `go mod tidy` to pull dependencies (includes `gorm.io/gorm` + postgres driver)
- [ ] Run `go run ./cmd/server` and ensure the API starts without errors
- [ ] (Optional) Use `psql` or another client to verify tables were migrated

## Key Components

### 1. Google ID Token Verification

Located in `internal/auth/google.go` (suggested). Responsibilities:

- Use `go-oidc` to create a provider with issuer `https://accounts.google.com`
- Verify the Google ID Token (`idToken`) received from the frontend
- Extract claims such as `sub`, `email`, `name`, `picture`

Suggested interface:

```go
type GoogleUser struct {
    Sub     string `json:"sub"`
    Email   string `json:"email"`
    Name    string `json:"name"`
    Picture string `json:"picture"`
}

type GoogleVerifier interface {
    Verify(ctx context.Context, idToken string) (*GoogleUser, error)
}
```

### 2. Application JWT

Located in `internal/auth/jwt.go` (suggested). Responsibilities:

- Issue JWTs for your own app (not the Google ID Token)
- Embed user information and role into the claims
- Parse tokens for authentication middleware

Example claims:

```go
type AppClaims struct {
    UserID int64  `json:"uid"`
    Role   string `json:"role"`
    Email  string `json:"email"`
    jwt.RegisteredClaims
}
```

### 3. Database + Repository Layer (GORM)

Located in `internal/repository` (with optional helpers in `internal/database`). Responsibilities:

- Initialize a single `*gorm.DB` using the PostgreSQL DSN.
- Run auto-migrations (or structured migrations) for core models such as `User`, `Project`, and `Task`.
- Provide repository structs that wrap GORM queries and keep the rest of the codebase storage-agnostic.

Example bootstrap code:

```go
package database

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func Connect(cfg Config) (*gorm.DB, error) {
    db, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{})
    if err != nil {
        return nil, err
    }

    return db, db.AutoMigrate(&domain.User{}, &domain.Project{}, &domain.Task{})
}
```

Repositories in `internal/repository` should accept the `*gorm.DB` and expose methods such as `FindByGoogleSub`, `Create`, or `ListByOwner`. Services interact with repositories instead of calling GORM directly, which keeps the domain logic isolated.

### 4. RBAC Module

Located in `internal/rbac`. Responsibilities:

- Define `Role` and `Action` types
- Provide a `Can(role, action)` function to check static policies
- Optionally, provide context-aware checks like `CanAccessProject(...)`

Example:

```go
func Can(role Role, action Action) bool {
    // Example: admin can do everything
    // other roles have limited actions
    return false
}
```

You should write unit tests for `Can` to validate your role/action matrix.

### 5. HTTP Layer and Middleware

Located in `internal/http`. Responsibilities:

- Configure routes (e.g., `POST /auth/google`, `/projects`, `/tasks`)
- Provide handlers that call services
- Provide `AuthMiddleware` that:
  - Reads the `Authorization: Bearer <token>` header
  - Parses the application JWT
  - Stores user info in `context`
- Provide a helper like `RequirePermission(action, handler)` that wraps handlers with RBAC checks

Example flow for `POST /auth/google` handler:

1. Decode JSON body containing `{ "idToken": "..." }`
2. Verify Google ID Token
3. Find or create a user in the database (via `UserService`)
4. Issue an application JWT
5. Return `{ "accessToken": "<app-jwt>" }`

## Implementation Checklist

Track core feature work with this list:

- [x] Implement `config.Config` and environment loading
- [ ] Implement `GoogleVerifier` (using `go-oidc`)
- [ ] Implement `JWTSigner` (issue and parse application JWTs)
- [ ] Design `User` model and create `UserRepository` backed by GORM
- [x] Set up PostgreSQL locally (Docker) and ensure migrations run on startup
- [ ] Implement `UserService.FindOrCreateFromGoogle`
- [ ] Implement `POST /auth/google` handler
- [ ] Implement `AuthMiddleware` (JWT-based)
- [ ] Implement basic RBAC policy in `rbac.Can`
- [ ] Add unit tests for RBAC
- [ ] Add a sample protected route (e.g., `/projects`) using RBAC

### Auth API Checklist

- [ ] Implement `POST /auth/google` to exchange Google ID Token for app JWT
- [ ] Implement refresh token endpoint / logic (e.g., `POST /auth/refresh`)
- [ ] Implement logout-all endpoint that revokes/invalidates refresh tokens or sessions
- [ ] Document the auth endpoints and token lifetimes

### Email & Password Auth Checklist

- [ ] Implement `POST /auth/register` for email/password signups (hash passwords, validate input)
- [ ] Implement `POST /auth/login` that verifies email/password and issues access + refresh tokens
- [ ] Implement `POST /auth/refresh` for the email/password flow (rotate tokens, revoke on logout)

### Health API Checklist

- [x] Add `/healthz` handler in `internal/http` that returns app + DB status
- [x] Wire the handler into the router so load balancers can probe it
- [x] Expose database connectivity in the response (e.g., `{ "db":"ok" }`)
- [x] Cover the handler with a lightweight unit test
- [x] Document the endpoint in this README and/or API docs

This backend is a training ground. It is perfectly fine to refactor aggressively as your understanding improves.
