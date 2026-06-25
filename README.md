# Food Delivery Server

A REST API for a food delivery platform built with Go. Users can register, authenticate with JWT, and manage food listings with image uploads to S3-compatible object storage.

## Features

- User registration and public profile endpoints
- JWT authentication with access and refresh tokens
- Token session management via Redis
- CRUD operations for food listings
- Multipart image uploads (max 500 KB per image, 8 MB request limit)
- CORS support for frontend clients
- Clean architecture with separated domain, application, infrastructure, and interface layers

## Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Go 1.26 |
| HTTP framework | [Gin](https://github.com/gin-gonic/gin) |
| Database | PostgreSQL via [GORM](https://gorm.io) |
| Cache / sessions | [Redis](https://redis.io) |
| Auth | JWT (access + refresh tokens) |
| File storage | [MinIO client](https://github.com/minio/minio-go) (DigitalOcean Spaces) |
| Password hashing | bcrypt |

## Architecture

```
food-server/
├── application/       # Use cases and business orchestration
├── domain/
│   ├── entity/        # Core models and validation
│   └── repository/    # Repository interfaces
├── infrastructure/
│   ├── auth/          # JWT + Redis token store
│   ├── persistence/   # GORM repositories
│   └── security/      # Password hashing
├── interfaces/
│   ├── fileupload/    # Object storage uploads
│   ├── middleware/    # Auth, CORS, request size limits
│   └── *_handler.go   # HTTP handlers
└── main.go
```

```mermaid
flowchart LR
  Client --> Gin
  Gin --> Handlers
  Handlers --> Application
  Application --> Repositories
  Repositories --> PostgreSQL
  Handlers --> Auth
  Auth --> Redis
  Handlers --> FileUpload
  FileUpload --> Spaces["DigitalOcean Spaces"]
```

## Prerequisites

- Go 1.26+
- PostgreSQL 14+
- Redis 6+
- DigitalOcean Spaces bucket (or any S3-compatible storage)

## Getting Started

### 1. Clone and install dependencies

```bash
git clone <repository-url>
cd food-delivery-server
go mod download
```

### 2. Configure environment

```bash
cp .env.example .env
```

Edit `.env` with your database, Redis, JWT secrets, and Spaces credentials. See [Environment Variables](#environment-variables) for details.

### 3. Create databases

```bash
createdb food-server
createdb food-server-test   # optional, for running tests
```

### 4. Run the server

```bash
go run main.go
```

The API listens on `http://localhost:8888` by default (configurable via `PORT`).

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `PORT` | No | HTTP server port (default: `8888`) |
| `DB_DRIVER` | Yes | Database driver (`postgres`) |
| `DB_HOST` | Yes | PostgreSQL host |
| `DB_PORT` | Yes | PostgreSQL port |
| `DB_USER` | Yes | PostgreSQL username |
| `DB_PASSWORD` | Yes | PostgreSQL password |
| `DB_NAME` | Yes | PostgreSQL database name |
| `ACCESS_SECRET` | Yes | Secret for signing access tokens |
| `REFRESH_SECRET` | Yes | Secret for signing refresh tokens |
| `REDIS_HOST` | Yes | Redis host |
| `REDIS_PORT` | Yes | Redis port |
| `REDIS_PASSWORD` | No | Redis password (empty if none) |
| `DO_SPACES_KEY` | Yes* | Spaces access key |
| `DO_SPACES_SECRET` | Yes* | Spaces secret key |
| `DO_SPACES_ENDPOINT` | Yes* | Spaces endpoint (e.g. `nyc3.digitaloceanspaces.com`) |
| `DO_SPACES_URL` | Yes* | Public URL prefix for uploaded images |
| `TEST_DB_*` | Tests | Same fields as `DB_*` for the test database |

\* Required for food image upload endpoints.

## API Reference

Base URL: `http://localhost:8888`

### Authentication

Protected routes require the header:

```
Authorization: Bearer <access_token>
```

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `POST` | `/login` | No | Login and receive tokens |
| `POST` | `/logout` | Yes | Invalidate current session |
| `POST` | `/refresh` | No | Refresh access token |

**Login** — `POST /login`

```json
{
  "email": "user@example.com",
  "password": "secret123"
}
```

Response `200`:

```json
{
  "access_token": "...",
  "refresh_token": "...",
  "id": 1,
  "first_name": "Jane",
  "last_name": "Doe"
}
```

**Refresh** — `POST /refresh`

```json
{
  "refresh_token": "..."
}
```

### Users

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `POST` | `/users` | No | Register a new user |
| `GET` | `/users` | No | List all users (public fields only) |
| `GET` | `/users/:user_id` | No | Get a user by ID |

**Register** — `POST /users`

```json
{
  "first_name": "Jane",
  "last_name": "Doe",
  "email": "jane@example.com",
  "password": "secret123"
}
```

### Food

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `GET` | `/food` | No | List all food items |
| `GET` | `/food/:food_id` | No | Get food item with creator info |
| `POST` | `/food` | Yes | Create a food listing |
| `PUT` | `/food/:food_id` | Yes | Update a food listing (owner only) |
| `DELETE` | `/food/:food_id` | Yes | Delete a food listing |

**Create / update** — `POST /food`, `PUT /food/:food_id`

`multipart/form-data` fields:

| Field | Type | Required |
|-------|------|----------|
| `title` | string | Yes |
| `description` | string | Yes |
| `food_image` | file | Yes on create; optional on update |

Image constraints: valid image MIME type, max 500 KB.

## Testing

Ensure PostgreSQL is running and `TEST_DB_*` variables are set in `.env`, then:

```bash
go test -v ./...
```

Tests drop and recreate tables in the test database on each run.

## CI

CircleCI runs on every push:

- Go 1.26
- PostgreSQL 16
- `go test -v ./...`

See [`.circleci/config.yml`](.circleci/config.yml).

## License

MIT
