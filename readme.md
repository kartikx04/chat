# Chat App

Real-time chat application built with Go and PostgreSQL

---

## Stack

- **Backend** — Go, Gorilla WebSocket, PostgreSQL + GORM
- **Auth** — Google OAuth 2.0

---

## Environment Variables

Create a `.env` file in the project root:

```env
# Google OAuth
CLIENT_ID=        # from Google API Console
CLIENT_SECRET=
REDIRECT_URL=http://localhost:8080/auth/google/callback
TOKEN_SECRET=     # any random alphanumeric string
JWT_SECRET=       # any random string, min 32 chars

# Database
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=chat
DB_SSLMODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# Server
SERVER_PORT=8080
ENV=development

# Frontend
FRONTEND_URL=http://localhost:3000
```

---

## Database Migrations

Migrations live in `internal/database/migrations/` and run automatically on startup.

**Create a new migration**
```bash
migrate create -ext sql -dir internal/database/migrations -seq <name>
# example
migrate create -ext sql -dir internal/database/migrations -seq add_read_receipts
```

**Run manually**
```bash
migrate -path internal/database/migrations \
  -database "postgres://postgres:password@localhost:5432/chat?sslmode=disable" up
```

**Rollback**
```bash
# One step
migrate -path internal/database/migrations \
  -database "postgres://postgres:password@localhost:5432/chat?sslmode=disable" down 1

# All
migrate -path internal/database/migrations \
  -database "postgres://postgres:password@localhost:5432/chat?sslmode=disable" down
```

**Check version**
```bash
migrate -path internal/database/migrations \
  -database "postgres://postgres:password@localhost:5432/chat?sslmode=disable" version
```

**Force version** (emergency only — use if migration state is dirty)
```bash
migrate -path internal/database/migrations \
  -database "postgres://postgres:password@localhost:5432/chat?sslmode=disable" force 1
```

---
### Delete Database

```bash
# allow script to be executable
chmod +x scripts/reset-db-dev.sh
```

```bash
# run the script
./scripts/reset-db-dev.sh
```