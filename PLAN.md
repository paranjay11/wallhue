# Wallhue Development Plan

**Repo:** https://github.com/paranjay11/wallhue.git
**Merged PRs:** [#1 — verified web runtime, CI, and backend hardening](https://github.com/paranjay11/wallhue/pull/1) and [#2 — EP-12 texture capture and tiling pipeline](https://github.com/paranjay11/wallhue/pull/2) are both merged into `main`; the three docs commits pushed after PR #2's merge window were brought in with merge `c950ba3`.
**Status:** Phase 1 complete. Phase 3 EP-12 is complete: all code and review fixes are in, the synthetic browser acceptance and the owner's real-photo acceptance both passed (verdict given 2026-12-06: quality acceptable for now, with a deeper image-quality pass deferred by the owner to later). EP-10/EP-11 and same-origin web integration are verified. Native Android/AR remains gated on the D: SDK installation and physical phone.
**Current sources of truth:** this plan, `PROGRESS.md`, and owner decisions D1-D11 in `decision.txt`.
**Review/history copies:** `development-plan.html` and `docs/superpowers/specs/2026-12-04-wallhue-app-design.md` are historical design material; this plan and the decision log win where they differ.
**This file is the living plan. It is updated whenever scope or decisions change; progress and evidence live in `PROGRESS.md`.**

---

## Product target and locked decisions

- **Core experience (D9):** capture 3-4 wallpaper/texture photos, produce a usable tile, place it on a wall in a live-camera AR view, then place catalog items in front of the wall in that view.
- **Platforms (D1, D9, D11):** one Flutter codebase. Web is the browse/shop target; a native Android APK carries ARCore placement. Native iOS is not scheduled and needs a later macOS/cloud-build decision.
- **Catalog (D10):** exactly 10 seeded demo products. Current image, tile, and model URLs are placeholders, not usable assets.
- **Backend (D6):** the Go API runs on the owner's Windows PC over the same Wi-Fi for v1.
- **Usage and commerce (D7, D8):** anonymous v1; orders can be placed without payment. Auth and a payment gateway come later.
- **Photo fallback (D4):** manual wall masking is the owner's choice for a non-AR/photo-based fallback. Its placement in the roadmap is EP-16, subject to the proposed re-scope below.
- **Name (D3):** WallHue for v1.

## Pending owner inputs

1. **Payment gateway:** not chosen. EP-09 remains gateway-agnostic.
2. **AI vs rendering:** deferred. Recommendation remains rendering-first: UV/material replacement for known GLB/USDZ models and ARCore lighting estimation/PBR/shadows for Android. AI is a possible later track for arbitrary photographed objects or photoreal relighting of a 2D composite.
3. **EP-12 detailed design:** Approved in written form and implementation authorized (D12-D14). Spec: `docs/superpowers/specs/2026-12-04-texture-pipeline-design.md`; plan: `docs/superpowers/plans/2026-12-04-texture-pipeline.md`. Only the EP-16 photo-fallback re-scope remains proposed.

## 2026-12-04 plan audit and recommended upgrades

The audit found two different Phase 3 epic lists in the old plan; they are consolidated below. It also found that the old EP-16 duplicated the re-scoped Android AR work in EP-13. The following upgrades are now part of the execution plan except where explicitly marked **proposed**.

1. **Put an AR risk gate before full EP-12/EP-13 implementation.** Install and verify the Android SDK, confirm the actual test phone supports ARCore, select a maintained Flutter/ARCore integration, configure camera/AR permissions, build an APK, and place one bundled sample texture on one detected vertical plane on that physical phone. Use a bundled texture so this spike does not depend on the capture pipeline. The spike is successful only on the device; unit tests and a web build do not prove AR feasibility. The first candidate is `arcore_flutter_plus` 1.0.2: its documentation explicitly covers Android API 24+, vertical planes, material `textureBytes`, and GLB models. This is not a dependency decision until the physical-device spike passes: source inspection shows legacy ARCore 1.40.0, Sceneform 1.17.1, AGP 7.3.1, and Kotlin 1.7.20, so current-toolchain compatibility is a real risk. `augen` 1.5.1 is the modern alternative (ARCore 1.54.0, AGP 8.12.1, Kotlin 2.2.0, JVM 17) but has no documented dynamic texture/material API for a custom wall quad. If neither passes, use a native ARCore module through Flutter platform channels. Keep the SDK installation minimal: command-line tools, platform-tools, and only the platform/build-tools versions requested by Flutter; no emulator or system images. Java 23.0.1 is already installed, so another JDK is not an initial prerequisite. Gradle 8.14, AGP 8.11.1, and Kotlin 2.2.20 are build downloads, not separate manual installations. Defer NDK/CMake until Flutter or the selected AR integration specifically requires them.
2. **Real web vertical slice — implemented locally.** The Go server now serves Flutter's `build/web` and the API from one origin, and the Flutter client defaults to relative same-origin URLs. Five Go web-hosting tests plus a headless-Chrome smoke test verify static assets, route fallback, API behavior, a live 10-product fetch, and product-detail interaction. Separately hosted Flutter web development would still need explicit LAN CORS; it is not required for the supported same-origin path. Native Android still needs release network permission and an explicit local-HTTP development policy before it can reach the PC API.
3. **Use a minimal local texture pipeline for the first AR demo.** Per D12, the Windows Go backend processes 3-4 photos received over private Wi-Fi. EP-12 proves normalization, crop/candidate generation, seamless tiling, and local texture selection without S3, accounts, Postgres, or a production background-job system. The detailed algorithm and API still need spec approval. Production asset infrastructure remains EP-08.
4. **Re-scope EP-16 to the manual-mask web/photo fallback (proposed).** Live Android AR already belongs to EP-13/EP-14, so the old EP-16 was duplicate work. Native iOS remains unscheduled under D11.
5. **Verification in CI and EP-05 — complete.** `.github/workflows/ci.yml` runs Go test/race/vet/gofmt/build and Flutter format/analyze/test/web-build. GitHub run `47390774487` passed both jobs at commit `46ecf9e`, including every step. The independent backend review found eight issues; regression tests and fixes for all eight are committed. Add an Android debug-build job after the AR integration is selected.
6. **Add an asset-readiness gate to EP-14.** Supply actual local placeholder or real GLB assets for every product offered in AR, plus real tile images. Record physical dimensions, pivot, up-axis, default scale, and texture scale. Add `model_glb`/`model_usdz` to the Flutter product model when needed. Do not treat `cdn.wallhue.local` strings as working assets.
7. **Defer production infrastructure until the core demo is validated.** Postgres, accounts, payments, S3, and production texture jobs must not displace the capture-to-AR-wall-to-AR-object journey. Minimal local endpoints needed by that journey can be implemented inside EP-12 without completing all of EP-08.
8. **Keep the workflow skills reproducible.** `skills/` contains the brainstorming, planning, TDD, debugging, verification, review, and branch-finishing workflow, but the directory is gitignored and therefore is not in GitHub. Document that local prerequisite or vendor only the small required set; do not accidentally commit the large vendored `skills/ruflo` trees.

### Next milestone

On one ARCore-capable Android phone: select or capture a texture, generate/select a tile, anchor it to a real wall, and place one catalog object in front of it. In parallel, the Flutter web feed must load the real Go API in a browser. A green mocked widget test alone does not satisfy either integration gate.

## Phases and epics

| Epic | Name | Phase | Depends on | Size | Status |
|---|---|---|---|---|---|
| EP-00 | Design approval and repo setup | Gate | Owner review | S | done |
| EP-01 | Catalog core (domain, store, service) | 1 | EP-00 | M | done: 13 tests green, deadlock fixed |
| EP-02 | HTTP API: catalog read endpoints | 1 | EP-01 | M | done: httptest green |
| EP-03 | HTTP API: collections, carts, orders | 1 | EP-02 | M | done: journey test green |
| EP-04 | Runnable server and docs | 1 | EP-03 | S | done: smoke test passed |
| EP-05 | Hardening, review, CI, finish Phase 1 | 1 | EP-04 | S | done: review complete, 8 findings fixed, local and GitHub race/CI gates green |
| EP-06 | Postgres persistence | 2 | EP-05 | L | later: after the core AR demo |
| EP-07 | Auth (device tokens, then accounts) | 2 | EP-06 | M | later |
| EP-08 | Production assets and texture pipeline | 2 | EP-06 | L | later; minimal local texture support belongs to EP-12 |
| EP-09 | Payments (gateway TBD) | 2 | EP-07 | M | later, awaiting owner's gateway details |
| EP-10 | App shell and navigation | 3 | EP-04 | M | code done: Flutter shell, 3 tabs, API client, feed grid |
| EP-11 | Feed, search, detail and variants | 3 | EP-10 | M | done locally: 10 Flutter tests, clean analysis/format, web build and real Chrome/API smoke green |
| EP-12 | Texture capture and tiling | 3 | EP-10 | L | done: review fixes in; synthetic and owner real-photo acceptances passed (deeper image-quality pass deferred by owner) |
| EP-13 | AR wall placement, native Android | 3 | EP-12; risk spike only needs EP-10 | L | planning: Android SDK and on-device ARCore spike first |
| EP-14 | AR catalog placement, native Android | 3 | EP-13, asset gate | L | later |
| EP-15 | Commerce and polish | 3 | EP-11, EP-14 | M | later |
| EP-16 | Manual-mask web/photo wall preview | 3 | EP-12 | L | proposed re-scope; replaces duplicate live-AR epic |
| EP-17 | Discovery improvements | 4 | EP-15 | M | later |
| EP-18 | Texture wrapping on objects (render-first, AI gate) | 5 | EP-08, EP-14 | L | later, AI/rendering decision pending |
| EP-19 | Light effects in the AR/VR view | 5 | EP-13, EP-14 | M | later, AI/rendering decision pending |

## Method (applies to every task)

Red-green-refactor: write the failing test, watch it fail, write the minimal code, watch it pass, clean up, commit. A task is done only when its verification command ran and its output was read. Skills in `skills/` govern the workflow: brainstorming, writing-plans, executing-plans, test-driven-development, systematic-debugging, verification-before-completion, the code review pair, and finishing-a-development-branch. Each substantial epic receives its own spec and implementation plan before feature code.

## Phase 1 detail (v1 backend)

- **EP-01 Catalog core — done.** Domain, store, filters, search, sort, pagination, reads, similar products, room scenes, collections, carts, checkout, and orders.
- **EP-02 HTTP API reads — done.** Health, categories, products and filters, product detail/similar, and rooms. Errors use `{"error":{"message":"..."}}`.
- **EP-03 HTTP API writes — done.** Collections, carts, checkout, and orders; out-of-stock adds return 422; the full journey is covered by httptest.
- **EP-04 Server and docs — done.** `cmd/server`, `-addr`, timeouts, graceful shutdown, README, and live HTTP smoke test.
- **EP-05 Hardening — done.** Independent review complete; eight findings fixed with regression coverage. GitHub Actions run `47390774487` passed the Linux race detector, backend build/vet/format/tests, and all Flutter web gates. Keep these checks required on future changes.

## Phase 2 detail (production backend, after core AR validation)

Each epic gets its own spec-and-plan round before code.

- **EP-06 Postgres.** PostgresStore behind the Store interface, migrations, Docker Compose dev database, integration tests behind a build tag, and config-based store selection.
- **EP-07 Auth.** Device tokens first, accounts later, and guest cart/collection migration on sign-in.
- **EP-08 Production texture/assets.** Durable uploads, processing jobs/status, S3-compatible assets, and texture/product references. This is the production version of the minimal EP-12 pipeline, not a prerequisite for the first local AR demo.
- **EP-09 Payments.** Gateway-agnostic checkout sessions, webhooks, and order states until the owner selects a gateway.

## Phase 3 detail (Flutter web + native Android AR core)

- **EP-10 App shell — code done.** Home/Saved/Cart tabs and API client. Saved and Cart remain placeholders until EP-15.
- **EP-11 Feed and detail — verified locally.** Ten-product grid, kind chips, search, detail sheet, and variant picker. Product visuals are currently color swatches. Same-origin Go hosting and the real Chrome/API journey are verified; separately hosted web development remains outside the supported path until CORS is deliberately configured.
- **EP-12 Texture capture and tiling.** Capture/select 3-4 wallpaper photos and upload them over private Wi-Fi to the Windows Go backend (D12). Use the approved best-candidate approach (D13), lighting normalization, deterministic wrap-edge crossfade, repeated-tile preview, and persistent local library. Web uses library upload; native Android uses camera/library after SDK setup. Detailed contract: `docs/superpowers/specs/2026-12-04-texture-pipeline-design.md`. Avoid production infrastructure in the first slice.
- **EP-13 AR wall placement (Android APK).** First pass the on-device risk spike with a bundled texture. Then implement ARCore vertical-plane detection, tap-to-place, an anchored textured quad, adjustable tile scale, and texture switching. Verify camera permission denial, unsupported-device handling, tracking loss, and recovery on the physical phone.
- **EP-14 AR catalog placement (Android).** Place actual local GLB assets on detected floor planes in front of the textured wall; drag, scale, and rotate. Placeholder geometry in product colors is acceptable only if it is a real bundled model with declared physical size and orientation.
- **EP-15 Commerce and polish.** Collections, cart, checkout, order confirmation, empty/error/offline states, and transitions. Payment remains excluded.
- **EP-16 Photo fallback (proposed).** Web/photo wall preview using the owner's manual masking choice (D4), texture positioning/scaling, and preservation of original wall shading. It must not delay the core Android AR path.

## Phase 4 detail (discovery and expansion)

- **EP-17 Discovery improvements.** Feed personalization, saved-search alerts, and sharing, scoped from actual Phase 3 usage.
- Native iOS/ARKit is a separate later spec if requested; D11 does not commit it to v1.

## Phase 5 detail (advanced visualization)

Both workstreams get their own spec-and-plan round. The domain has `model_glb`/`model_usdz` fields, but current seed URLs are placeholders and only some products carry model values; EP-14's asset gate must make the rendering assumptions real.

- **EP-18 Texture wrapping on objects.** Rendering first: UV/material replacement on known catalog models. Optional AI later for arbitrary user-photographed objects requiring reconstruction or learned material transfer.
- **EP-19 Light effects.** ARCore lighting estimation, PBR materials, soft shadows, and reflections first. Optional AI relighting can be judged later on fixed photo-composite examples.

## Verification gates (run before any "done" claim)

Backend, from `backend/`:

```
gofmt -l .            (empty output)
go vet ./...
go test ./... -count=1
go test -race ./...   (CI or a configured local C toolchain)
go build ./...
```

Flutter, from `mobile/`:

```
dart format --output=none --set-exit-if-changed lib test
flutter analyze
flutter test
flutter build web
flutter build apk --debug   (after Android SDK setup)
```

Also require:

- A real browser loading the Flutter app and fetching the real Go API, not only MockClient tests.
- The full cart-to-order HTTP journey for EP-03/EP-15.
- The EP-13/EP-14 acceptance flow on a physical ARCore-capable Android phone.
- A documented independent review for EP-05 and subsequent substantial epics.
