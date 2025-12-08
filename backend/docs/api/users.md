# Users API

### API Endpoints

| Method | Path             | Auth          | Description                     |
|--------|------------------|---------------|---------------------------------|
| GET    | /api/v1/users/me | Access Token  | Returns the current user profile |

### GET /api/v1/users/me

Returns the profile that belongs to the caller. Requires a valid access token produced by the auth endpoints (`Authorization: Bearer <token>`). Tokens are validated by the `auth.AuthMiddleware`.

**cURL**

```bash
curl -X GET http://localhost:8080/api/v1/users/me \
  -H 'Authorization: Bearer <access-token>'
```

**Responses**

- `200 OK` – Returns the authenticated user's profile.
- `401 Unauthorized` – Missing or invalid access token.
- `500 Internal Server Error` – User lookup failed.

**Response body (200)**

```json
{
  "id": 1,
  "email": "user@example.com",
  "name": "Example User",
  "role": "member"
}
```
