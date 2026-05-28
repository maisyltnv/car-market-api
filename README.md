# Car Market API (Go + Gin + GORM)

## Architecture

```
cmd/api/main.go          # Entry point
internal/
  config/                # Environment configuration
  domain/                # Entities & constants
  repository/            # Data access (GORM)
  usecase/               # Business logic
  delivery/http/
    handler/             # HTTP handlers
    middleware/          # JWT auth, RBAC
    router/              # Route registration
pkg/
  response/              # Standardized JSON envelope
  jwt/                   # Token management
migrations/              # SQL schema reference
```

## Run

```bash
docker compose up -d
cp .env.example .env
go mod tidy
go run cmd/api/main.go
```

## Auth Flow (OTP Simulation)

1. `POST /api/v1/auth/otp/send` — `{ "phone": "+85620..." }` → returns `dev_otp` in dev
2. `POST /api/v1/auth/register` — include `otp_code`
3. `POST /api/v1/auth/login` — password or OTP

## Core Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/cars` | List with filters: `brand`, `min_price`, `max_price`, `min_year`, `max_year`, `max_mileage`, `gearbox`, `fuel`, `verified_status`, `page`, `per_page` |
| POST | `/api/v1/cars` | Create listing (multipart `images[]`) — requires JWT |
| GET | `/api/v1/cars/:id` | Car detail |
| GET | `/api/v1/cars/:id/inspection` | Expert report |
| POST | `/api/v1/cars/:id/inspection` | Submit inspection (inspector/admin) |

## Response Envelope

```json
{
  "success": true,
  "message": "cars retrieved",
  "data": [],
  "meta": { "page": 1, "per_page": 12, "total": 0, "total_pages": 0 }
}
```
# car-market-api
