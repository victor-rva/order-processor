# Order Processor

A Go microservice for processing orders, calculating final prices (price + tax), persisting them to SQLite, and exposing an HTTP API with Echo alongside a RabbitMQ consumer worker.

## Project Structure

- `cmd/api`: HTTP API server (Echo) exposing `GET /order` on port `8888`.
- `cmd/order`: RabbitMQ worker that consumes order messages from the `order` queue, calculates the final price, and saves orders to SQLite (`db.sqlite3`).
- `internal/entity`: Core `Order` entity, validation, price calculation, repository interface, and unit tests.
- `internal/usecase`: `CalculateFinalPrice` use case following Dependency Inversion.
- `internal/infra/database`: SQLite implementation of `OrderRepositoryInterface`.
- `pkg/rabbitmq`: RabbitMQ connection and consumer helpers.
- `k8s`: Kubernetes `Deployment` and `Service` manifests for the API.
- `Dockerfile` & `docker-compose.yaml`: Containerization and local RabbitMQ setup.

## Prerequisites

- Go 1.21+
- GCC / CGO enabled (required by `github.com/mattn/go-sqlite3` when running `cmd/order`)
- Docker & Docker Compose (for running RabbitMQ locally)

## Getting Started

### 1. Start RabbitMQ

```bash
docker compose up -d
```

The RabbitMQ management UI will be available at `http://localhost:15672` (default credentials: `guest` / `guest`). Create a queue named `order` before publishing messages.

You can override the RabbitMQ connection string using the `RABBITMQ_URL` environment variable (defaults to `amqp://guest:guest@localhost:5672/`).

### 2. Run the HTTP API

```bash
go run ./cmd/api/main.go
```

Test the endpoint:

```bash
curl http://localhost:8888/order
```

### 3. Run the Order Consumer Worker

```bash
go run ./cmd/order/main.go
```

Publish a JSON message to the `order` queue:

```json
{"id": "1", "price": 10.0, "tax": 1.0}
```

## Running Tests & Building

```bash
go test ./...
go build ./...
```

## Docker

```bash
docker build -t order-processor-api .
docker run -p 8888:8888 order-processor-api
```
