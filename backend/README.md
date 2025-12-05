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

DB_DSN=sqlserver://user:pass@localhost:1433?database=rbac
```

- `GOOGLE_OAUTH_CLIENT_ID` is the Client ID from Google Cloud Console.
- `APP_JWT_SECRET` is the HMAC secret used to sign your application JWTs.
- `DB_DSN` can be changed or omitted if you are not using a database yet.

## Running the Backend

```bash
cd backend
go mod tidy
go run ./cmd/server
```

By default, the server might listen on `http://localhost:8080` (configurable via `APP_PORT`).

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

### 3. RBAC Module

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

### 4. HTTP Layer and Middleware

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

## Learning / TODO Checklist

You can track your progress with this list:

- [ ] Implement `config.Config` and environment loading
- [ ] Implement `GoogleVerifier` (using `go-oidc`)
- [ ] Implement `JWTSigner` (issue and parse application JWTs)
- [ ] Design `User` model and create `UserRepository`
- [ ] Implement `UserService.FindOrCreateFromGoogle`
- [ ] Implement `POST /auth/google` handler
- [ ] Implement `AuthMiddleware` (JWT-based)
- [ ] Implement basic RBAC policy in `rbac.Can`
- [ ] Add unit tests for RBAC
- [ ] Add a sample protected route (e.g., `/projects`) using RBAC

This backend is a training ground. It is perfectly fine to refactor aggressively as your understanding improves.
