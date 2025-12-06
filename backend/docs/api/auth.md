## Auth API

Document the authentication endpoints exposed by the backend. Payload shapes may evolve, but this is the current contract tested via `internal/http/auth_handler.go`.

### POST /auth/register

Registers a new account using email + password credentials.

**cURL**

```bash
curl -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "user@example.com",
    "password": "super-secret",
    "name": "Jane Doe"
  }'
```

**Request body**

```json
{
  "email": "user@example.com",
  "password": "super-secret",
  "name": "Jane Doe"
}
```

**Responses**

- `201 Created` – Returns access + refresh tokens when registration succeeds.
- `409 Conflict` – Email already exists.
- `400 Bad Request` – Payload is missing required fields.

```json
{
  "accessToken": "<jwt>",
  "refreshToken": "<jwt>"
}
```

### POST /auth/login

Exchanges email + password for application tokens. Uses the same response shape as `register`.

**cURL**

```bash
curl -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "user@example.com",
    "password": "super-secret"
  }'
```

**Request body**

```json
{
  "email": "user@example.com",
  "password": "super-secret"
}
```

**Responses**

- `201 Created` – Returns `accessToken` and `refreshToken`.
- `401 Unauthorized` – Invalid credentials.
- `400 Bad Request` – Invalid JSON payload.

### POST /auth/refresh

Rotates tokens using a valid refresh token. Endpoint TBD in code, but the API contract is planned as:

**cURL**

```bash
curl -X POST http://localhost:8080/auth/refresh \
  -H 'Content-Type: application/json' \
  -d '{
    "refreshToken": "<jwt>"
  }'
```

```json
{
  "refreshToken": "<jwt>"
}
```

**Responses**

- `200 OK` – Returns a newly issued access token (and optionally a rotated refresh token).
- `401 Unauthorized` – Refresh token expired or revoked.

### POST /auth/google

Accepts a Google ID token coming from the frontend, verifies it, then issues app tokens. Handler implementation lives in `AuthHandler.GoogleLogin`.

**cURL**

```bash
curl -X POST http://localhost:8080/auth/google \
  -H 'Content-Type: application/json' \
  -d '{
    "idToken": "<google-id-token>"
  }'
```

**Request body**

```json
{
  "idToken": "<google-id-token>"
}
```

**Responses**

- `200 OK` – Returns `{ "accessToken": "<jwt>" }`.
- `400 Bad Request` – Payload missing the ID token.
- `401 Unauthorized` – Token verification failed.
