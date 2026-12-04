# Wallhue App Design

**Status: APPROVED TO PROCEED on 2026-12-04; retained as historical design context.** Owner decisions D1-D11 in `decision.txt` and the living `PLAN.md` supersede conflicts. In particular, D9-D11 make native Android live AR the Phase 3 core and fix the catalog at 10 products.
**Date: 2026-12-04**
**Inputs: the Design Selection Report (`design-selection-report.html`, sections A-F) and the skills folder (`D:\wallhue\skills`).**

---

## 1. What we are building

Wallhue is an app where a user captures a photo of a paint texture and presents it on a wall, inside a home decor shopping experience modeled on Crate & Barrel: browse designs, see them in room photos, save them, and buy them.

Two deliverables:

1. **A Go backend** ("similar to Crate & Barrel"): the commerce and content API that serves the app.
2. **A mobile app**: the client, built on the Feed-first concept from the Design Selection Report, with the Snap-first camera as its place step.

This document covers both, with the backend in more depth since it is the piece that was started.

---

## 2. What already exists in this project

| Path | What it is | State |
|---|---|---|
| `design-selection-report.html` | Mobbin UI research, shortlist, 4 concepts, paint use case, similar apps | Done, reviewed by you |
| `skills/` | The superpowers development workflow (brainstorming, writing-plans, TDD, debugging, verification, code review, git worktrees) | Scanned; mapped in section 7 |
| `backend/` | A started Go prototype: catalog models, seeded in-memory store, stub service, tests | **Stopped per your instruction.** Tests are in the red phase; one compile error is present. Treat as disposable |

---

## 3. Mobile app design

### 3.1 Foundation

From the Design Selection Report, my recommendation stands: **Concept 1, Feed first, with Concept 4's camera as its place step.** The feed is the home; placing is an action on an image; AR is a destination, not a requirement. This ranked first on intuitiveness, visual appeal and implementation cost.

### 3.2 Screens (v1)

| # | Screen | Purpose | Reference pattern |
|---|---|---|---|
| 1 | **Feed** | Full-bleed grid of designs, textures and room photos; category chips above; search at top | Pinterest home feed; Target room inspiration |
| 2 | **Detail sheet** | Opens on tap: large images, variants (color swatches, price), Add to collection, Place on a wall | Canva's per-object edit menus for the variant picker |
| 3 | **Wall picker** | Choose the destination: take a photo, pick one from the library, or pick a sample room | Target / Best Buy camera scan screens |
| 4 | **Wall preview** | The surface becomes the canvas: the texture fills the wall region; drag to position, pinch to scale, swap variants | Freeform floating toolbar; Sunlitt Placing an object |
| 5 | **Collections** | Saved items grouped in boards, the landing surface for later placement | Savee Saving to board flow |
| 6 | **Cart & checkout** | Lines from the cart, totals, place order | Standard retail pattern from Crate & Barrel / Target |
| 7 | **Orders** | Order list and detail with status | Standard retail pattern |

### 3.3 Navigation

Three tabs: **Home** (feed), **Saved** (collections), **Cart**. The camera opens from the Place action and from the Home tab's camera button. No fourth tab in v1.

### 3.4 Core journey

```
Feed -> tap texture -> detail sheet -> Place on a wall
     -> wall picker (camera / library / sample room)
     -> wall preview (position, scale, swap variant)
     -> Save to collection OR Add to cart -> checkout
```

### 3.5 v1 vs later

- **v1:** photo-based wall preview only (segmentation fills the wall region in a photo). Fast to ship, works on every device.
- **v2:** live AR preview through the camera (ARKit vertical plane detection), Google Arts & Culture's View artifact in AR pattern.
- **Later:** discovery feed personalization, sharing, room library.

---

## 4. Backend design (Go)

### 4.1 Scope of "similar to Crate & Barrel"

A product and content API for home decor commerce: catalog browsing with filters, room scenes (products shown in room photos, the pattern that started this), variants with colors and prices, collections, carts and orders. Plus the Wallhue-specific part: **texture products with tileable assets** that feed the wall preview pipeline.

Explicitly out of scope for v1: payments, real inventory, user accounts, image processing.

### 4.2 Architecture

```
mobile app
   |
   | HTTPS / JSON
   v
api package (net/http, Go 1.26 stdlib routing)
   |
   v
catalog.Service  (business logic: filtering, search, totals, validation)
   |
   v
catalog.Store    (interface)
   |                \
   v                 v
MemoryStore        PostgresStore (v2, same interface)
(seed data)
```

- **Go 1.26, stdlib only.** No third-party router or ORM; `net/http` ServeMux patterns suffice. Zero dependencies means the build and tests run offline with `go test ./...`.
- **Store interface** so the in-memory implementation (v1) and Postgres (v2) are interchangeable.
- **Concurrency-safe** store (`sync.RWMutex`), since carts and collections are written while requests read.

### 4.3 Domain

- `Category` (Living Room Furniture, Decor, Paint & Textures)
- `Product`, kind = furniture | decor | **texture**. Textures carry `tile_url`; furniture and decor carry 3D/AR model URLs (`usdz`/`glb`) for the v2 AR step.
- `Variant` (color hex, color name, SKU, price in cents, stock flag)
- `RoomScene` (room photo + the product IDs that appear in it)
- `Collection` + `CollectionItem` (saved items, the Savee pattern)
- `Cart` + `CartItem` (resolved product/variant names and line totals)
- `Order` (snapshot of cart lines, status)

### 4.4 Endpoints (v1)

```
GET    /health
GET    /api/v1/categories
GET    /api/v1/products            ?category=&kind=&color=&material=&q=&max_price=&sort=&limit=&offset=
GET    /api/v1/products/{id}
GET    /api/v1/products/{id}/similar
GET    /api/v1/rooms
GET    /api/v1/rooms/{id}
GET    /api/v1/collections
POST   /api/v1/collections         {"name": "..."}
GET    /api/v1/collections/{id}
POST   /api/v1/collections/{id}/items   {"product_id": "...", "variant_id": "..."}
POST   /api/v1/carts
GET    /api/v1/carts/{id}
POST   /api/v1/carts/{id}/items    {"product_id": "...", "variant_id": "...", "quantity": 1}
PATCH  /api/v1/carts/{id}/items/{variantId}   {"quantity": 2}
DELETE /api/v1/carts/{id}/items/{variantId}
POST   /api/v1/carts/{id}/checkout
GET    /api/v1/orders/{id}
```

Error convention: `{"error": {"message": "..."}}` with 400 (bad input), 404 (missing entity), 409/422 (stock problems). `ErrNotFound` in the service maps to 404 at the API layer.

### 4.5 Pricing and money

All prices are integer cents. No floats anywhere near money.

### 4.6 v2 and later (each gets its own spec before building)

- Postgres storage (`pgx`), migrations, Docker Compose dev database
- Auth (device tokens in v1.5, accounts later)
- Payments (Stripe)
- Image and asset storage (S3-compatible; the seed data's `cdn.wallhue.local` URLs become real)
- Texture pipeline service: photo in, tileable texture out (lighting flattening, seamless tiling), as a background job with a status endpoint
- Admin API for catalog editing

---

## 5. Development steps

Each phase lists its verification command. Nothing is claimed done until the command runs and its output is read (verification-before-completion).

**Phase 0. Review gate (you are here).** You read this document and decide the open questions in section 6.

**Phase 1. Spec lock.** Fold your decisions into this document, self-review it (placeholders, contradictions, scope), and you approve it. (brainstorming skill)

**Phase 2. Implementation plan.** A task-by-task plan with exact files, failing test first, code, run command, commit step, per the writing-plans skill. Saved to `docs/superpowers/plans/`. You pick the execution mode: subagent-driven (fresh subagent per task, review between tasks) or inline (executing-plans). (writing-plans skill)

**Phase 3. Backend implementation, TDD.** Per task: write the failing test, run it and watch it fail, write the minimal implementation, run and watch it pass, refactor, commit. The existing prototype's tests (13 of them, covering filters, search, pagination, cart merge/update/remove, checkout clearing the cart, collections) become the plan's first tasks; its known compile error (`rec.ID` vs `rec.id` in `memory.go`) is fixed inside the first green step. Every bug found later gets a failing test reproducing it before any fix. (test-driven-development, systematic-debugging)

**Phase 4. Verification gates.** `go build ./...`, `go vet ./...`, `go test ./...` all green in one run, plus a live smoke test: start the server, hit `/health`, list products, run one cart-to-order flow over HTTP. Evidence pasted to you, not summarized. (verification-before-completion)

**Phase 5. Code review.** A review pass over the full diff against the plan, findings ranked and fixed. (requesting-code-review, receiving-code-review)

**Phase 6. Finish the branch.** `git init` (the project has no repo yet), commit history per task, merge or PR, your call. (finishing-a-development-branch, using-git-worktrees)

**Phase 7. Mobile app spec.** A separate brainstorm-to-plan cycle for the client: screens from section 3.2, API contracts from 4.4, offline states, error states. No client code before that spec is approved either.

**Phase 8. Beyond v1.** Each item in section 4.6 gets its own spec-plan-build cycle.

---

## 6. Open decisions for your review

1. **The existing prototype in `backend/`:** keep it as the starting point (it becomes Task 1 of the plan), or delete it and rebuild clean after approval?
2. **Storage:** in-memory for v1 with Postgres in v2 (recommended: the app is testable and runnable immediately), or Postgres from day one?
3. **Git:** initialize a repository at `D:\wallhue` now and commit per task (recommended), or stay unversioned?
4. **Backend scope check:** is v1 (catalog, rooms, collections, cart, orders, no payments) the right size, or do you want payments in v1?
5. **Mobile platform:** iOS native first (matches all the Mobbin references), or cross-platform from the start?
6. **Wall preview in v1:** photo-based only (recommended), with live AR in v2, or is AR the v1 headline?

---

## 7. Skills mapping (from `D:\wallhue\skills`)

| Skill | How it is used in this project |
|---|---|
| `using-superpowers` | Governs the workflow: invoke relevant skills before acting |
| `brainstorming` | This document is its output; Phase 1 completes it with your approval |
| `writing-plans` | Phase 2 produces the task-by-task implementation plan |
| `executing-plans` / `subagent-driven-development` | Phase 3, whichever execution mode you pick |
| `test-driven-development` | Phase 3 discipline: red, green, refactor, no code without a failing test |
| `systematic-debugging` | When a test fails unexpectedly: root cause before fix, plus a regression test |
| `verification-before-completion` | Phase 4: run the command, read the output, then claim the result |
| `requesting-code-review` / `receiving-code-review` | Phase 5 |
| `finishing-a-development-branch` / `using-git-worktrees` | Phase 6 |
