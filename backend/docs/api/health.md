# Health API

## API Endpoints

| Method | Path     | Auth | Description           |
|--------|----------|------|-----------------------|
| GET    | /healthz | No   | Health check endpoint |

### `/healthz`

**Method:** `GET`  
**Auth:** Not required

**Response 200 OK**

```json
{
  "status": "ok",
  "checks": {
    "db": "ok"
  }
}
```

- `status` can be `ok` or `degraded`.
- `checks.db` reports `ok`, `error: ...`, or `not_configured` depending on database connectivity.

In failure scenarios the endpoint still returns HTTP `200 OK` with `status: "degraded"`. Adjust the behavior to your infra needs if required.
