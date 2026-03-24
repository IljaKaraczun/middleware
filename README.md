# middleware

A lightweight HTTP server built with [Echo](https://echo.labstack.com/) and [zerolog](https://github.com/rs/zerolog) that exposes a `/status` endpoint and demonstrates role-based middleware.

## Project structure

```
.
├── cmd/
│   └── main.go                     # Entry point
├── internal/
│   ├── app/
│   │   ├── endpoint/endpoint.go    # HTTP handlers
│   │   ├── mw/mw.go                # Role-check middleware
│   │   └── service/service.go      # Business logic
│   └── pkg/
│       └── app/
│           ├── app.go              # Application wiring
│           └── config/config.go    # Configuration loader
├── .env                            # Environment variables
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

## Configuration

Environment variables (see `.env`):

| Variable | Default  | Description          |
|----------|----------|----------------------|
| `PORT`   | `:8080`  | TCP address to listen on |

## Endpoints

| Method | Path      | Description                                      |
|--------|-----------|--------------------------------------------------|
| `GET`  | `/status` | Returns `"test"` and logs days left until 2027   |

### Middleware

Every request passes through `RoleCheck`. If the `User-Role` header equals `admin` (case-insensitive), a warning is logged.

## Running locally

**Prerequisites:** Go 1.24+

```bash
go run ./cmd/main.go
```

The server starts on the port defined in `.env` (default `:8080`).

## Running with Docker Compose

```bash
docker compose up --build
```

The service will be available at `http://localhost:8080`.

To run in detached mode:

```bash
docker compose up --build -d
```

To stop:

```bash
docker compose down
```

## Example request

```bash
# Basic request
curl http://localhost:8080/status

# Request with admin role header
curl -H "User-Role: admin" http://localhost:8080/status
```
