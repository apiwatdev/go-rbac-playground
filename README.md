# go-rbac-playground

This repository is a playground for practicing **RBAC (Role-Based Access Control)**, **JWT-based authentication**, and **Google Login**, using **Go** for the backend and **Next.js** for the frontend.

The goal is to learn and experiment, not to build a production-ready system. Feel free to break things, refactor, and redesign as you go.

## Overview

- **Backend (Go)**  
  - Verifies Google ID Tokens (Google Login).
  - Issues an application JWT containing `userID`, `role`, and `email`.
  - Provides RBAC checks based on roles and actions.
- **Frontend (Next.js)**  
  - Provides a Google Login UI using Google Identity Services.
  - Exchanges the Google ID Token for the backend application JWT.
  - Calls protected backend APIs with the JWT.

## Project Structure

```text
.
├── backend/           # Go API: auth + RBAC
│   ├── cmd/server/
│   ├── internal/
│   └── README.md
├── frontend/          # Next.js app: UI + Google Login
│   ├── app/
│   └── README.md
└── README.md          # Root documentation (this file)
```

## Tech Stack

### Backend

- Go (1.x)
- [`go-oidc`](https://github.com/coreos/go-oidc) for verifying Google ID Tokens
- [`golang-jwt/jwt`](https://github.com/golang-jwt/jwt) for issuing and parsing JWTs
- A lightweight HTTP framework (e.g., `net/http`, `chi`, or `gin`)

### Frontend

- Next.js 13+ (App Router)
- React
- Google Identity Services (JavaScript client)

## High-Level Auth Flow

1. The user clicks **"Sign in with Google"** on the frontend.
2. Google Identity Services returns a **Google ID Token (JWT)** to the frontend.
3. The frontend sends the `idToken` to the backend endpoint `POST /auth/google`.
4. The backend:
   - Verifies the Google ID Token using `go-oidc`.
   - Finds or creates a local user record.
   - Issues an **application JWT** for this user (with `uid`, `role`, `email`).
5. The frontend stores this application JWT and sends it in:
   - `Authorization: Bearer <token>` when calling protected backend APIs.

## RBAC Overview

- Users have a **role**, such as `admin`, `member`, or `guest`.
- The system defines **actions**, such as:
  - `project:read`
  - `project:write`
  - `task:read`
  - `task:write`
- A simple policy function determines if a role can perform an action, e.g.:

```go
func Can(role Role, action Action) bool
```

This logic lives in the backend `internal/rbac` package. HTTP handlers or middleware consult this package before allowing access.

## Getting Started

This is just a high-level summary. For detailed setup instructions, see:

- Backend: [`backend/README.md`](backend/README.md)
- Frontend: [`frontend/README.md`](frontend/README.md)

### Quick Start (local)

Backend (example):

```bash
cd backend
cp .env.example .env   # Fill in GOOGLE_OAUTH_CLIENT_ID, APP_JWT_SECRET, etc.
go mod tidy
go run ./cmd/server
```

Frontend (example):

```bash
cd frontend
cp .env.example .env.local   # Fill in NEXT_PUBLIC_GOOGLE_CLIENT_ID, NEXT_PUBLIC_BACKEND_URL
npm install
npm run dev
```

## Status / Learning Checklist

- [ ] Set up backend project structure
- [ ] Implement Google ID Token verification
- [ ] Implement application JWT issuing and parsing
- [ ] Implement basic RBAC policy and tests
- [ ] Implement `POST /auth/google` endpoint
- [ ] Implement authentication middleware
- [ ] Build a simple Next.js login page with Google Sign-In
- [ ] Connect frontend login flow to backend `/auth/google`
- [ ] Add a protected page and sample API using RBAC

> This repository is for learning and experimentation. It is totally fine to change folder structures, rename things, and rewrite parts as your understanding improves.
