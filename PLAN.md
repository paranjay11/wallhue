# Wallhue Development Plan

**Repo:** https://github.com/paranjay11/wallhue.git
**Status:** Phase 0, awaiting design review. No feature code until the design doc and this plan are approved.
**Review copies:** `development-plan.html` (epic detail, for browser review) and `docs/superpowers/specs/2026-12-04-wallhue-app-design.md` (design spec).
**This file is the living plan. It is updated whenever scope or decisions change; progress lives in `PROGRESS.md`.**

---

## Assumptions (defaults until the owner decides otherwise)

1. Keep the existing backend prototype in `backend/`; it becomes EP-01 Task 1.
2. In-memory storage for v1; Postgres in Phase 2 behind the same Store interface.
3. Git history from day one, one commit per task.
4. Payments out of v1 (Phase 2, EP-09).
5. Client platform: **Flutter, decided 2026-12-04, web-first.** The same Flutter codebase compiles to web files served from the same Windows PC; any phone opens the app in its browser over Wi-Fi. No Apple account or Codemagic for v1; native builds are deferred until the App Store or live AR (Phase 4) requires them. Phone browsers allow live camera only over HTTPS, so v1 uses the photo library picker for wall photos. Full decision text in `decision.txt` (D1-D8).
6. Photo-based wall preview in v1; live AR in Phase 4.

## Pending owner inputs

7. **Payment gateway:** not chosen. The owner will provide gateway details later; EP-09 stays gateway-agnostic (session creation, webhooks, order state machine) until then.
8. **AI vs rendering (deferred, provisional recommendation recorded):** for wrapping the captured texture on catalog objects and lighting them in the AR/VR view, classical rendering is likely enough, because catalog products ship 3D models (`model_glb`, `model_usdz`): wrapping is a UV material swap in the renderer, and lighting is ARKit lighting estimation plus PBR materials and shadow casting. AI becomes necessary in two cases only: wrapping a texture on an **arbitrary object the user photographs** (no 3D model exists, so it needs reconstruction or learned material transfer), and photoreal relighting of the 2D wall-photo composite. Final call after Phase 3/4 learnings.

## Phases and epics

| Epic | Name | Phase | Depends on | Size | Status |
|---|---|---|---|---|---|
| EP-00 | Design approval and repo setup | Gate | Owner review | S | done: go-ahead given, defaults in effect |
| EP-01 | Catalog core (domain, store, service) | 1 | EP-00 | M | done: 13 tests green, deadlock fixed |
| EP-02 | HTTP API: catalog read endpoints | 1 | EP-01 | M | done: httptest green |
| EP-03 | HTTP API: collections, carts, orders | 1 | EP-02 | M | done: journey test green |
| EP-04 | Runnable server and docs | 1 | EP-03 | S | done: smoke test passed |
| EP-05 | Hardening, review, finish the branch | 1 | EP-04 | S | in progress: build/vet/gofmt/tests green; -race blocked (no C compiler on the dev machine); independent review pending |
| EP-06 | Postgres persistence | 2 | EP-05 | L | later |
| EP-07 | Auth (device tokens, then accounts) | 2 | EP-06 | M | later |
| EP-08 | Assets and texture pipeline | 2 | EP-06 | L | later |
| EP-09 | Payments (gateway TBD) | 2 | EP-07 | M | later, awaiting owner's gateway details |
| EP-10 | App shell and navigation | 3 | EP-04 | M | done: Flutter shell, 3 tabs, API client, feed grid |
| EP-11 | Feed and search | 3 | EP-10 | M | done: grid, search field, kind chips, detail sheet with variant picker |
| EP-12 | Detail sheet and variants | 3 | EP-10 | M | later |
| EP-13 | Wall preview, photo-based | 3 | EP-11 | L | later |
| EP-14 | Collections, cart and checkout UI | 3 | EP-12 | M | later |
| EP-15 | Polish: states, errors, transitions | 3 | EP-13, EP-14 | S | later |
| EP-16 | Live AR wall preview | 4 | EP-08, EP-13 | L | later |
| EP-17 | Discovery improvements | 4 | EP-15 | M | later |
| EP-18 | Texture wrapping on objects (render-first, AI gate) | 5 | EP-08, EP-16 | L | later, decision 8 pending |
| EP-19 | Light effects in the AR/VR view | 5 | EP-16 | M | later |

## Method (applies to every task)

Red-green-refactor: write the failing test, watch it fail, write the minimal code, watch it pass, clean up, commit. A task is done only when its verification command ran and its output was read. Skills in `skills/` govern the workflow: brainstorming, writing-plans, executing-plans, test-driven-development, systematic-debugging, verification-before-completion, the code review pair, finishing-a-development-branch.

## Phase 1 detail (v1 backend)

- **EP-01 Catalog core.** Fix the prototype compile error (`rec.ID` vs `rec.id` in `internal/catalog/memory.go`), confirm the 13 existing tests fail for the right reason, then implement the service: filters, search, sort, pagination, product reads, similar products, room scenes, collections, carts, checkout. Verify: `go test ./internal/catalog/...`.
- **EP-02 HTTP API reads.** `GET /health`, `/api/v1/categories`, `/api/v1/products` (query params: category, kind, color, material, q, max_price, sort, limit, offset), `/api/v1/products/{id}`, `/api/v1/products/{id}/similar`, `/api/v1/rooms`, `/api/v1/rooms/{id}`. Errors as `{"error":{"message":"..."}}`; ErrNotFound maps to 404; bad input to 400. Verify: `go test ./internal/api/...`.
- **EP-03 HTTP API writes.** Collections (create, list, get, add item), carts (create, add, update quantity, remove, get), checkout, order fetch. Out-of-stock adds return 422. One test walks the whole journey. Verify: `go test ./internal/api/...`.
- **EP-04 Server and docs.** `cmd/server` with `-addr` flag, timeouts, graceful shutdown; README with quickstart, endpoint table, curl examples; live smoke test over HTTP. Verify: `go build ./...`, run, curl.
- **EP-05 Hardening.** gofmt, `go vet ./...`, `go test -race ./...`, code review pass, merge or PR.

## Phase 2 detail (production backend)

Each epic gets its own spec-and-plan round before code, same as Phase 1.

- **EP-06 Postgres.** PostgresStore behind the Store interface, migrations, Docker Compose dev database, integration tests behind a build tag, config flag chooses the store.
- **EP-07 Auth.** Device tokens first (per-device carts and collections), accounts later; guest cart migration on sign-in.
- **EP-08 Texture pipeline.** Photo upload, background job (lighting flattening, seamless tiling), status endpoint, tile assets in S3-compatible storage, texture products reference the tile URL.
- **EP-09 Payments.** Gateway TBD (pending owner details). Scope is gateway-agnostic: checkout session creation, webhook handling, order state machine (placed, paid, failed, refunded).

## Phase 3 detail (Flutter, web-first shell, native AR core)

Per `decision.txt` (D1-D10): the core requirement (D9) is live-camera AR placement: capture 3-4 wallpaper texture photos, place one on the wall through the camera the way AR object-placement apps work, then place catalog items in front through the same AR view. Exactly 10 seeded products (D10). Manual wall masking (D4) applies to the photo-based fallback. Live AR cannot run in a phone browser (no ARKit/ARCore access from iPhone Safari), so the same Flutter codebase ships two targets: web for browse/shop, native for the AR screens. The native build path for AR testing is an open decision (decision.txt, blocking for EP-13).

- **EP-10 App shell.** Three tabs (Home, Saved, Cart) plus the capture entry, design tokens, API client. Runs on web and native.
- **EP-11 Feed and detail.** The 10-product grid, chips, search; detail sheet with variants. Web and native.
- **EP-12 Texture capture and tiling.** Camera/file capture of 3-4 wallpaper photos, crop, lighting flatten, seamless tiling, local texture library with swatches; backend texture endpoints pulled forward from EP-08. Web uses library upload; native uses live camera.
- **EP-13 AR wall placement (native, Android APK first per D11).** ARCore session, vertical plane detection, tap the wall, an anchored textured quad with adjustable tile scale, swatch bar to switch between the captured textures. The hardest epic; expect some native glue code. iPhone keeps the web experience until native iOS is taken via the paid path.
- **EP-14 AR catalog placement (native, Android).** The 10 products' 3D models (model_glb/model_usdz) anchored to the floor plane in front of the textured wall; drag, scale, rotate. Placeholder models in product colors for v1.
- **EP-15 Commerce and polish.** Collections, cart, checkout, states and transitions.

- **EP-10** App shell: three tabs (Home, Saved, Cart), design tokens, API client.
- **EP-11** Feed: full-bleed grid, category chips, search, paging. Pattern: Pinterest feed.
- **EP-12** Detail sheet: gallery, color swatches, add to collection/cart. Pattern: Canva variant menus; Crate & Barrel room photos.
- **EP-13** Wall preview: wall picker (camera, library, sample room), tap-to-select wall mask, texture fill with original shading kept, drag/pinch, floating toolbar. Pattern: Freeform toolbar, Sunlitt flow.
- **EP-14** Collections (Savee board pattern), cart, checkout, order confirmation.
- **EP-15** Empty states, error states, offline behavior, transitions.

## Phase 4 detail

- **EP-16** Live AR preview: ARKit vertical planes, lighting estimation. Pattern: Google Arts & Culture View artifact in AR, IKEA View in room.
- **EP-17** Feed personalization, saved-search alerts, sharing. Scoped by Phase 3 usage data.

## Phase 5 detail (advanced visualization, owner-requested)

Two workstreams added 2026-12-04. Both are gated on Decision 8 (AI vs rendering) and get their own spec-and-plan round before code, same as Phase 2.

- **EP-18 Texture wrapping on objects.** Wrap the captured texture around furniture and decor objects, not just flat walls, in the preview and AR views. Two tracks: classical rendering first (UV material swap on the catalog's .glb/.usdz models via RealityKit, no AI), then optionally AI wrapping for arbitrary objects the user photographs (no 3D model: reconstruction or learned material transfer). Which tracks ship, and in which order, is Decision 8.
- **EP-19 Light effects in the AR/VR view.** Light the textured object so it sits in the room: lighting estimation, soft shadows, reflections, and relighting of the textured surface. Classical: ARKit ambient estimation, PBR materials, shadow anchors (Sunlitt, from the research, is a working example of pure simulation in AR). Optional AI: relighting of the Phase 3 wall-photo composite for photoreal quality.

## Verification gates (run before any "done" claim)

```
gofmt -l .            (empty output)
go vet ./...
go test ./...
go test -race ./...   (Phase 1 exit gate)
```

Plus the live smoke test for EP-04, and the full cart-to-order journey test for EP-03.
