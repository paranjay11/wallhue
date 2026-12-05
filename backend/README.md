# Wallhue Backend

A Crate & Barrel-style home decor commerce API in Go, stdlib only. It serves the
Wallhue app: a catalog of furniture, decor and paint textures, room scenes that
show products in real rooms, collections of saved items, carts and orders.

- Spec: `../docs/superpowers/specs/2026-12-04-wallhue-app-design.md`
- Plan: `../PLAN.md`, progress: `../PROGRESS.md`
- Living HTML: `../progress-report.html`

## Quickstart

Build the Flutter web app once from `mobile/`:

```
flutter build web
```

Then run the combined web/API server from `backend/`:

```
go run ./cmd/server          # serves the app and API on :8080
go run ./cmd/server -addr :9000
```

Open `http://localhost:8080`. The server looks for `../mobile/build/web` by default;
use `-web-dir <path>` to override it or `-web-dir ""` for an API-only server. If the
Flutter build is absent, the API still runs and the log explains how to build the UI.
The web client uses same-origin relative API URLs by default, so no CORS configuration
or IP-specific web rebuild is needed.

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
| POST | `/api/v1/textures` | Upload 3-4 JPEG/PNG photos as multipart `photos`; requires `X-WallHue-Client: 1` |
| GET | `/api/v1/textures` | Persistent local texture library, newest first |
| GET | `/api/v1/textures/{id}` | Texture metadata |
| GET | `/api/v1/textures/{id}/tile` | Generated 1024x1024 PNG |
| DELETE | `/api/v1/textures/{id}` | Delete a texture and its tile |

Errors use `{"error":{"message":"..."}}` with 400 (bad input), 403 (cross-site
write or non-local Host), 404 (missing entity), 413 (JSON over 64 KiB), 415
(non-JSON POST/PATCH), and 422 (unknown or out-of-stock variant). Prices are integer
cents. Cart lines allow 1-99 units; explicit zero on PATCH removes a line, while an
omitted/null quantity is rejected. POST/PATCH requires `Content-Type: application/json`.

The combined server accepts only `localhost`, loopback addresses, and direct private-LAN
IP hosts. Use the PC's actual private IP on a phone; public hostnames and secure tunnels
are rejected by this v1 guard rather than accidentally exposing the anonymous API.

## Local texture library

The server stores generated PNGs and metadata in `data/textures` by default (override with
`-texture-dir`). This directory is gitignored and stays on D: in local development. Source
photos are staged temporarily and removed after processing. The texture API uses a 50 MiB
request limit, 12 MiB/photo, 24M decoded pixels/photo, and a 1024x1024 output. The pipeline
uses the approved best-candidate approach; the repeated-tile preview is the visual quality gate.

## Test your phone against it

Build the web UI, then start the server on the LAN interface:

```
go run ./cmd/server -addr 0.0.0.0:8080
```

On the same private Wi-Fi, open `http://<this-PC-IP>:8080` on the phone. Allow TCP
port 8080 through Windows Firewall for private networks. This URL serves both Flutter
and the API. Test `/health` first if the phone cannot connect.

For a native Android run, pass the API explicitly because `localhost` on a phone is
the phone itself:

```
flutter run -d <android-device-id> --dart-define=WALLHUE_API_URL=http://<this-PC-IP>:8080
```

The native release network configuration is part of the Android setup; live camera
access in a browser requires HTTPS and is not provided by this LAN HTTP server.

## Tests

```
go test ./...        # unit and httptest suites
go vet ./...         # static analysis
gofmt -l .           # should print nothing
```

## Roadmap

The Flutter browse/feed shell and same-origin web/API integration are verified locally.
Next are texture capture and the native Android AR vertical slice. Postgres storage, auth,
production asset pipelines, and payments (gateway TBD) follow core AR validation.
See `../PLAN.md`.
