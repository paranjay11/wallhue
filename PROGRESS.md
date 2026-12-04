# Wallhue Progress Report

**Repo:** https://github.com/paranjay11/wallhue.git
**Updated:** 2026-12-04
**Current phase:** Phase 1, in progress. EP-01 to EP-04 complete and verified; EP-05 gates mostly green.
**Plan shape:** 5 phases, 19 epics.
**Living document: updated whenever there is a finding or a change.**

---

## Current state

| Item | State |
|---|---|
| Mobbin UI research | Done. `design-selection-report.html`, sections A-F. |
| Design spec and plan | Approved to proceed ("start building"); recorded defaults in effect. |
| Backend v1 (EP-01 to EP-04) | **Done and verified.** Full suite green, build/vet/gofmt clean, live smoke test passed. |
| EP-05 hardening | In progress: gates green except `-race` (blocked, no C compiler on this machine); independent code review pending. |
| Progress HTML | `progress-report.html` added; updated at every push. |
| Flutter app | EP-10 and EP-11 done: shell, API client, feed with search/chips, detail sheet with variant picker. 9 tests green, web build succeeds. |
| Telegram updates | Script ready (`tools/notify-telegram.ps1`); awaiting the owner's bot token and chat id in `.telegram.json`. |
| Git repo | Connected and pushing to GitHub. |

## Backend v1 state (EP-01 to EP-04, complete)

Built test-first and verified:

- `backend/internal/catalog/`: domain models, Store interface, seeded concurrency-safe MemoryStore, Service with filters, search, sort, pagination, reads, collections, carts, checkout, orders. 13 tests green.
- `backend/internal/api/`: all 19 planned endpoints over the service with the error convention (400 bad input, 404 missing entity, 422 stock problems). Read-side and write-side httptest suites green, including a full cart-to-order journey.
- `backend/cmd/server/main.go`: `-addr` flag, timeouts, graceful shutdown. `backend/README.md`: quickstart, endpoint table, phone-over-Wi-Fi instructions.
- Verification evidence (fresh run): `go test ./... -count=1` both packages ok; `go build ./...`, `go vet ./...`, `gofmt -l .` clean; live smoke test over HTTP: health ok, 2 textures listed, cart 2x limewash = 17800 cents, checkout order placed at 17800.

## Owner decisions

All owner decisions are captured verbatim in `decision.txt` at the repo root (D1-D11, 2026-12-04). Headlines: Flutter web-first for browse/shop (phone browser served from the Windows PC), live-camera AR placement as the core requirement (D9), exactly 10 products (D10), **native AR on Android APK built free from Windows (D11)**, name "WallHue" for v1, manual wall masking for the photo fallback, anonymous usage, payments deferred, backend on the PC over Wi-Fi. Still open: payment gateway details, AI vs rendering (decision 8), the name after v1, and the secure URL for browser camera capture.


## Findings log

- **2026-12-04 (backend build):** Deadlock found by the cart lifecycle test: `AddToCart` held the store's write lock and then called `Product()`, which takes the read lock; Go's RWMutex is not reentrant, so the suite hung 10 minutes instead of passing. Fixed with `productLocked`, a lock-free lookup whose caller holds the lock. First real catch of the test-first workflow.
- **2026-12-04 (backend build):** The race-detector gate (`go test -race ./...`) cannot run on this machine: it needs cgo and a C compiler, and Windows here has no gcc. Options recorded: install a local toolchain (mingw) or run the race gate in CI. All other gates are green; the store is mutex-protected and the deadlock fix removed the only known lock-ordering hazard.
- **2026-12-04 (backend build):** Staged red-green on the API kept the tests honest: with read endpoints implemented first, the write-side tests failed 404 exactly as staged, proving the journey tests exercise real routes.

- **2026-12-04 (research):** Mobbin has no Android and does not carry Morpholio Board, the dedicated paint visualizers (Dulux, ColorSnap, Behr, Benjamin Moore), or Wayfair, West Elm, Pottery Barn, HomeGoods. Closest paint-on-wall AR references: Google Arts & Culture "View artifact in AR" flow, IKEA "View in room", Best Buy "View product in AR mode" (8 screens), Apple Store AR flow, Sunlitt "Placing an object". Full links in `design-selection-report.html` sections E and F.
- **2026-12-04 (design):** Recommended UI foundation is the Feed-first concept with the Snap-first camera as its place step; ranked first on intuitiveness, visual appeal and implementation cost. Wall preview pipeline: flatten lighting on the captured paint photo, make the crop tileable, segment the wall, tile the texture, keep the original wall shading (the step that keeps the result from looking like a sticker).
- **2026-12-04 (toolchain):** Go 1.26.3 and git 2.45.2 installed and working on this machine.
- **2026-12-04 (platform/testing constraint):** The dev machine is Windows 11; Xcode is macOS-only, so a native iOS client cannot be built or tested from this machine. Revised recommendation for decision 5: React Native with Expo. Testing path: Expo Go on the iPhone 13 scans a QR code from the Windows machine and runs the app live over Wi-Fi; native-module builds go through EAS cloud builds (Apple hardware in the cloud). Free Apple ID covers personal installs with 7-day expiry; the Apple Developer Program (99 USD/yr) is needed for TestFlight and the App Store. The Go backend runs on the Windows PC and the phone reaches it at the PC's local IP during development. The iPhone 13 (A15) is fully ARKit-capable, so no device limitation exists. Final platform call still with the owner.
- **2026-12-04 (owner request, advanced visualization):** Phase 5 added: EP-18 texture wrapping on objects and EP-19 light effects in the AR/VR view. AI-vs-rendering analysis: catalog products already carry 3D models (`model_glb`, `model_usdz`), so wrapping a texture on them is a UV material swap and lighting them is ARKit lighting estimation plus PBR materials and shadow casting; both are solved rendering problems, and Sunlitt (from the research) shows pure simulation AR shipping today. AI becomes necessary only when the target object is an arbitrary user photograph (no 3D model, so it needs reconstruction or learned material transfer) or for photoreal relighting of the 2D wall-photo composite. Recommendation: render-first for both epics, AI as the follow-on track for unknown objects; final call deferred (Decision 8).

## Next up

1. EP-05 finish: independent code review over the Phase 1 diff; race gate in CI or after installing a local C toolchain.
2. Phase 2 spec round: EP-06 (Postgres behind the Store interface) and EP-08 (texture pipeline) each get their own spec-and-plan cycle.
3. Phase 3 can start early if the owner wants the app in hand sooner: EP-10 app shell against the running API.

## Changelog

- **2026-12-04 (EP-11):** Feed finished: search field submits to the API query, All/Furniture/Decor/Textures chips, empty state, and a detail sheet (swatch header, selected-variant price, material/kind tags, description, variant picker dots, placement note on textures). The widget tests caught a real bug: `_reload` passed a Future-returning closure into setState (first as an async call, then as an arrow assignment); fixed with a block body. 9 tests green, web build succeeds. Next: EP-12 texture capture and tiling.
- **2026-12-04 (Phase 3 start):** EP-10 complete: Flutter app in `mobile/` (web + Android targets), Feed-first shell with Home/Saved/Cart tabs, ApiClient over package:http with `--dart-define=WALLHUE_API_URL` override, models mirroring the Go JSON, product tiles as variant-color swatches. 6 Flutter tests green, `flutter build web` succeeds. Catalog seed grown to exactly 10 products, test-first (count assertions updated first, watched red, then 4 products added). Next: EP-11 detail sheet and search, then EP-12 texture capture.
- **2026-12-04 (re-scope):** Owner re-stated the core requirement (decision.txt D9): capture 3-4 wallpaper texture photos, place one on the live wall through the camera AR-style, then place catalog items in front through the same AR view. Catalog fixed at 10 products (D10, amends D5). Phase 3 re-scoped in PLAN.md: EP-12 texture capture, EP-13 AR wall placement and EP-14 AR catalog placement are the center. Live AR needs a native build; the AR device path is the open blocking question.
- **2026-12-04 (decisions):** Phase 3 clarification round answered and captured in `decision.txt` (D1-D8): Flutter web-first served from the Windows PC to any phone browser (no Apple account or Codemagic for v1), name "WallHue", manual wall masking, catalog seed to ~40 demo products, backend on the PC over Wi-Fi, anonymous v1, payments deferred. PLAN.md Phase 3 header updated.
- **2026-12-04 (decision):** Client platform decided: Flutter. One Dart codebase; iOS installs from the Windows machine via Codemagic cloud builds; the owner accepted the slower on-device loop versus Expo Go. PLAN.md assumption 5 and the Phase 3 header updated.
- **2026-12-04 (build session):** Phase 1 built test-first: EP-01 to EP-04 complete (commits 452f45e, 2decba1, ebc4cb7, 6be15ec, 318cba4, a975e6b). Full suite green, build/vet/gofmt clean, live smoke test passed. `progress-report.html` added as the HTML progress view, updated at every push. `tools/notify-telegram.ps1` added for one-line Telegram updates once the owner adds `.telegram.json`. Race-detector gate blocked on the missing C compiler, recorded in the findings log.

- **2026-12-04:** Windows dev-machine constraint recorded: native iOS cannot build or test from this machine. Decision 5 revised to recommend React Native with Expo (Expo Go live testing on the iPhone 13, EAS cloud builds). Testing path and Apple ID/Developer Program costs documented in the findings log.
- **2026-12-04:** Owner will provide payment gateway details later; EP-09 marked gateway-TBD. Phase 5 added (EP-18 texture wrapping on objects, EP-19 AR/VR light effects) with the AI-vs-rendering decision recorded as deferred and a rendering-first provisional recommendation.
- **2026-12-04:** Repo connected to GitHub. `PLAN.md` and `PROGRESS.md` created as living documents. Design spec, development plan (HTML), research report and backend prototype committed in their current state.
