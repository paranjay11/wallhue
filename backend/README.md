# Wallhue Backend

A Crate & Barrel-style home decor commerce API in Go, stdlib only. It serves the
Wallhue app: a catalog of furniture, decor and paint textures, room scenes that
show products in real rooms, collections of saved items, carts and orders.

- Spec: `../docs/superpowers/specs/2026-12-04-wallhue-app-design.md`
- Plan: `../PLAN.md`, progress: `../PROGRESS.md`
- Living HTML: `../progress-report.html`

## Quickstart

```
go run ./cmd/server          # listens on :8080, Ctrl+C for graceful shutdown
go run ./cmd/server -addr :9000
```

The store is seeded in memory with categories, exactly ten demo products (including paint
texture products with placeholder `tile_url` values), and two room scenes. Image and model
URLs are placeholders; the Flutter feed currently uses variant color swatches.

## Endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/health` | Liveness |
| GET | `/api/v1/categories` | All categories |
| GET | `/api/v1/products` | List; filters: `category`, `kind`, `color`, `material`, `q`, `max_price`, `sort` (`name`/`price_asc`/`price_desc`), `limit`, `offset` |
| GET | `/api/v1/products/{id}` | Product detail with variants |
| GET | `/api/v1/products/{id}/similar` | Same-category products |
| GET | `/api/v1/rooms` | Room scene gallery |
| GET | `/api/v1/rooms/{id}` | One room scene |
| GET/POST | `/api/v1/collections` | List / create (`{"name"}`) |
| GET | `/api/v1/collections/{id}` | One collection |
| POST | `/api/v1/collections/{id}/items` | Add `{"product_id","variant_id"}` |
| POST | `/api/v1/carts` | Create a cart |
| GET | `/api/v1/carts/{id}` | Cart state |
| POST | `/api/v1/carts/{id}/items` | Add `{"product_id","variant_id","quantity"}` |
| PATCH | `/api/v1/carts/{id}/items/{variantId}` | Set `{"quantity"}` |
| DELETE | `/api/v1/carts/{id}/items/{variantId}` | Remove a line |
| POST | `/api/v1/carts/{id}/checkout` | Create the order, clear the cart |
| GET | `/api/v1/orders/{id}` | Order status |

Errors use `{"error":{"message":"..."}}` with 400 (bad input), 404 (missing
entity) and 422 (unknown or out-of-stock variant). Prices are integer cents.

## Test your phone against it

With the server running on this PC, the phone can reach it over Wi-Fi at
`http://<this-PC-IP>:8080` (allow the port through Windows Firewall).

## Tests

```
go test ./...        # unit and httptest suites
go vet ./...         # static analysis
gofmt -l .           # should print nothing
```

## Roadmap

The Flutter browse/feed shell exists. Next are real browser/API integration, texture capture,
and the native Android AR vertical slice. Postgres storage, auth, production asset pipelines,
and payments (gateway TBD) follow core AR validation. See `../PLAN.md`.
