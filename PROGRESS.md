# Wallhue Progress Report

**Repo:** https://github.com/paranjay11/wallhue.git
**Updated:** 2026-12-04
**Current phase:** Phase 0, awaiting design review.
**Plan shape:** 5 phases, 19 epics (Phase 5 added 2026-12-04 for advanced visualization).
**Living document: updated whenever there is a finding or a change.**

---

## Current state

| Item | State |
|---|---|
| Mobbin UI research | Done. `design-selection-report.html`, sections A-F: shortlist of 6 apps, 4 concepts, paint use case, similar apps. |
| Design spec | Draft, awaiting owner review. `docs/superpowers/specs/2026-12-04-wallhue-app-design.md`. |
| Development plan | Draft, awaiting owner review. `PLAN.md` here + `development-plan.html` for browser review. |
| Backend prototype | Exists, stopped by owner request. Not building until approval. |
| Git repo | Initialized and connected to GitHub (this commit). |

## Backend prototype state (pre-approval, stopped)

Created before the owner paused implementation. Treat as EP-01 Task 1 material:

- `backend/go.mod` (module `wallhue/backend`, Go 1.26, stdlib only)
- `backend/internal/catalog/models.go` (domain: Product, Variant, RoomScene, Collection, Cart, Order; texture products carry `tile_url`)
- `backend/internal/catalog/store.go` (Store interface, ErrNotFound, ErrOutOfStock)
- `backend/internal/catalog/memory.go` (seeded, concurrency-safe MemoryStore; **known compile error: `rec.ID` vs `rec.id`, to be fixed as EP-01 Task 1.1**)
- `backend/internal/catalog/service.go` (stub service, red phase)
- `backend/internal/catalog/service_test.go` (13 tests: filters, search, sort, pagination, cart merge/update/remove, checkout clears cart, collections)

Latest test run: `go test ./...` fails to build with the `rec.ID` compile error. No further runs until EP-01 starts.

## Awaiting owner decisions (blocking Phase 1)

The six defaults in `PLAN.md` stand unless changed:

1. Keep or delete the backend prototype.
2. In-memory v1 vs Postgres from day one.
3. Git workflow confirmed (repo provided, history starts with this commit).
4. Payments in v1 or Phase 2.
5. Client platform: iOS native (needs a Mac or cloud Mac for any build; not possible from the Windows dev machine) vs React Native + Expo (works entirely from Windows; live testing on the iPhone via Expo Go) vs Flutter. Revised provisional recommendation: React Native with Expo.
6. Photo wall preview in v1 vs AR-first.
7. Payment gateway details, to be provided by the owner; EP-09 stays gateway-agnostic until then.
8. AI vs rendering for texture wrapping on objects and AR/VR light effects. Deferred to the owner; provisional recommendation recorded in the findings log below (rendering-first for catalog models, AI for arbitrary user-photographed objects).

## Findings log

- **2026-12-04 (research):** Mobbin has no Android and does not carry Morpholio Board, the dedicated paint visualizers (Dulux, ColorSnap, Behr, Benjamin Moore), or Wayfair, West Elm, Pottery Barn, HomeGoods. Closest paint-on-wall AR references: Google Arts & Culture "View artifact in AR" flow, IKEA "View in room", Best Buy "View product in AR mode" (8 screens), Apple Store AR flow, Sunlitt "Placing an object". Full links in `design-selection-report.html` sections E and F.
- **2026-12-04 (design):** Recommended UI foundation is the Feed-first concept with the Snap-first camera as its place step; ranked first on intuitiveness, visual appeal and implementation cost. Wall preview pipeline: flatten lighting on the captured paint photo, make the crop tileable, segment the wall, tile the texture, keep the original wall shading (the step that keeps the result from looking like a sticker).
- **2026-12-04 (toolchain):** Go 1.26.3 and git 2.45.2 installed and working on this machine.
- **2026-12-04 (platform/testing constraint):** The dev machine is Windows 11; Xcode is macOS-only, so a native iOS client cannot be built or tested from this machine. Revised recommendation for decision 5: React Native with Expo. Testing path: Expo Go on the iPhone 13 scans a QR code from the Windows machine and runs the app live over Wi-Fi; native-module builds go through EAS cloud builds (Apple hardware in the cloud). Free Apple ID covers personal installs with 7-day expiry; the Apple Developer Program (99 USD/yr) is needed for TestFlight and the App Store. The Go backend runs on the Windows PC and the phone reaches it at the PC's local IP during development. The iPhone 13 (A15) is fully ARKit-capable, so no device limitation exists. Final platform call still with the owner.
- **2026-12-04 (owner request, advanced visualization):** Phase 5 added: EP-18 texture wrapping on objects and EP-19 light effects in the AR/VR view. AI-vs-rendering analysis: catalog products already carry 3D models (`model_glb`, `model_usdz`), so wrapping a texture on them is a UV material swap and lighting them is ARKit lighting estimation plus PBR materials and shadow casting; both are solved rendering problems, and Sunlitt (from the research) shows pure simulation AR shipping today. AI becomes necessary only when the target object is an arbitrary user photograph (no 3D model, so it needs reconstruction or learned material transfer) or for photoreal relighting of the 2D wall-photo composite. Recommendation: render-first for both epics, AI as the follow-on track for unknown objects; final call deferred (Decision 8).

## Next up

1. Owner reviews design spec + plan and answers the six decisions.
2. EP-00 completes: spec locked, decisions folded in, branch `feat/v1-backend` created.
3. EP-01 starts: fix the compile error, then red-green through the 13 tests.

## Changelog

- **2026-12-04:** Windows dev-machine constraint recorded: native iOS cannot build or test from this machine. Decision 5 revised to recommend React Native with Expo (Expo Go live testing on the iPhone 13, EAS cloud builds). Testing path and Apple ID/Developer Program costs documented in the findings log.
- **2026-12-04:** Owner will provide payment gateway details later; EP-09 marked gateway-TBD. Phase 5 added (EP-18 texture wrapping on objects, EP-19 AR/VR light effects) with the AI-vs-rendering decision recorded as deferred and a rendering-first provisional recommendation.
- **2026-12-04:** Repo connected to GitHub. `PLAN.md` and `PROGRESS.md` created as living documents. Design spec, development plan (HTML), research report and backend prototype committed in their current state.
