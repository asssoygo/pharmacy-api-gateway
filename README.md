# pharmacy-api-gateway

REST → gRPC API Gateway for the pharmacy microservices platform. Translates HTTP requests to gRPC calls for the product, order, and payment services.

## Architecture

```
Client (HTTP/REST)
       │
       ▼
pharmacy-api-gateway
  ├── Rate limiting  (Redis, 10 req/min per IP)
  ├── Logger         (method, path, status, latency)
  ├── Metrics        (Prometheus /metrics endpoint)
  │
  ├── /api/v1/products → product-service  (gRPC :50051)
  ├── /api/v1/orders   → order-service    (gRPC :50052)
  └── /api/v1/payments → payment-service  (gRPC :50053)
```

## Prerequisites

- Go 1.24+
- Redis
- Running pharmacy microservices (`product-service`, `order-service`, `payment-service`)
- [`pharmacy-proto`](https://github.com/asssoygo/pharmacy-proto) v0.1.0

## Environment Variables

| Variable              | Default            | Description                    |
|-----------------------|--------------------|--------------------------------|
| `HTTP_PORT`           | `8080`             | Gateway listen port            |
| `PRODUCT_SERVICE_ADDR`| `localhost:50051`  | Product gRPC service address   |
| `ORDER_SERVICE_ADDR`  | `localhost:50052`  | Order gRPC service address     |
| `PAYMENT_SERVICE_ADDR`| `localhost:50053`  | Payment gRPC service address   |
| `REDIS_ADDR`          | `localhost:6379`   | Redis address for rate limiting|

Copy `.env.example` to `.env` and adjust values:

```
HTTP_PORT=8080
PRODUCT_SERVICE_ADDR=localhost:50051
ORDER_SERVICE_ADDR=localhost:50052
PAYMENT_SERVICE_ADDR=localhost:50053
REDIS_ADDR=localhost:6379
```

## Running

```bash
go mod tidy
go run ./cmd/server
```

## Docker

```bash
docker build -f docker/Dockerfile -t pharmacy-api-gateway .
docker run -p 8080:8080 --env-file .env pharmacy-api-gateway
```

## API Reference

All responses follow:
```json
{ "data": {...}, "success": true }
{ "error": "message", "success": false }
```

### Products `/api/v1/products`

| Method | Path                   | Action                  |
|--------|------------------------|-------------------------|
| POST   | `/`                    | CreateProduct           |
| GET    | `/`                    | GetProducts             |
| GET    | `/:id`                 | GetProduct              |
| PUT    | `/:id`                 | UpdateProduct           |
| DELETE | `/:id`                 | DeleteProduct           |
| GET    | `/search`              | SearchProducts          |
| GET    | `/low-stock`           | GetLowStockProducts     |
| GET    | `/expired`             | GetExpiredProducts      |
| PUT    | `/:id/stock`           | UpdateStock             |
| GET    | `/category/:id`        | GetProductsByCategory   |
| POST   | `/categories`          | CreateCategory          |
| GET    | `/categories`          | GetCategories           |

### Orders `/api/v1/orders`

| Method | Path                   | Action                  |
|--------|------------------------|-------------------------|
| POST   | `/`                    | CreateOrder             |
| GET    | `/`                    | GetOrders               |
| GET    | `/:id`                 | GetOrder                |
| PUT    | `/:id/status`          | UpdateOrderStatus       |
| POST   | `/:id/cancel`          | CancelOrder             |
| GET    | `/customer/:email`     | GetOrdersByCustomer     |
| GET    | `/status/:status`      | GetOrdersByStatus       |
| POST   | `/:id/items`           | AddOrderItem            |
| DELETE | `/:id/items/:item_id`  | RemoveOrderItem         |
| GET    | `/:id/items`           | GetOrderItems           |
| GET    | `/:id/total`           | GetOrderTotal           |
| GET    | `/history`             | GetOrderHistory         |

### Payments `/api/v1/payments`

| Method | Path                   | Action                  |
|--------|------------------------|-------------------------|
| POST   | `/`                    | ProcessPayment          |
| GET    | `/`                    | GetPayments             |
| GET    | `/:id`                 | GetPayment              |
| GET    | `/order/:order_id`     | GetPaymentByOrder       |
| POST   | `/:id/refund`          | RefundPayment           |
| GET    | `/stats`               | GetPaymentStats         |
| GET    | `/status/:status`      | GetPaymentsByStatus     |
| GET    | `/daily-revenue`       | GetDailyRevenue         |
| GET    | `/history`             | GetPaymentHistory       |
| PUT    | `/:id/status`          | UpdatePaymentStatus     |
| POST   | `/validate`            | ValidatePayment         |
| GET    | `/date-range`          | GetPaymentsByDateRange  |

### Observability

| Endpoint   | Description                         |
|------------|-------------------------------------|
| `GET /health`  | Health check                    |
| `GET /metrics` | Prometheus metrics              |

**Metrics exposed:**
- `http_requests_total` (counter) — labels: `method`, `path`, `status`
- `http_request_duration_seconds` (histogram) — labels: `method`, `path`

## Rate Limiting

10 requests per minute per IP. Exceeded requests return:
```json
HTTP 429
{ "error": "rate limit exceeded: max 10 requests/minute", "success": false }
```

## gRPC Error Mapping

| gRPC Code         | HTTP Status |
|-------------------|-------------|
| NotFound          | 404         |
| InvalidArgument   | 400         |
| AlreadyExists     | 409         |
| Unauthenticated   | 401         |
| PermissionDenied  | 403         |
| Unavailable       | 503         |
| DeadlineExceeded  | 504         |
| Internal / other  | 500         |

## Testing

```bash
go test ./...
```

## Proto Package

This gateway depends on `github.com/asssoygo/pharmacy-proto v0.1.0`.  
If the package is private, set `GONOSUMDB=github.com/asssoygo/*` and ensure your git credentials can access the repository before running `go mod tidy`.
