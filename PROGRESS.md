# Wallhue Progress Report

**Repo:** https://github.com/paranjay11/wallhue.git
**Updated:** 2026-12-04
**Current phase:** Phase 3 in progress. Backend EP-01 to EP-04 are complete; EP-05 hardening remains open. Flutter EP-10/EP-11 code is present, with live web integration still open; native Android/AR has not started.
**Plan shape:** 5 phases, 19 epics; consolidated and audited on 2026-12-04.
**Living document: updated whenever there is a finding or a change.**

---

## Current state

| Item | State |
|---|---|
| Mobbin UI research | Done. `design-selection-report.html`, sections A-F. |
| Design spec and plan | Approved to proceed ("start building"); recorded defaults in effect. |
| Backend v1 (EP-01 to EP-04) | **Done and verified.** Full suite green, build/vet/gofmt clean, live smoke test passed. |
| EP-05 hardening | In progress: local build/vet/gofmt/tests green; `-race` blocked by missing cgo; independent code review and CI pending. |
| Progress HTML | `progress-report.html` added; updated with the living documents. |
| Flutter app | EP-10/EP-11 code present: shell, API client, feed with search/chips, detail sheet with variant picker. Fresh audit: 9 tests pass and web build succeeds. |
| Flutter quality gates | `flutter analyze` exits 1 with 7 info-level findings; Dart format check reports 10 files needing formatting. |
| Web/API integration | **Open blocker:** separate-origin browser requests receive no `Access-Control-Allow-Origin`; the Go server also does not serve `build/web`. Mocked tests do not cover this path. |
| Android and AR | Not started: no capture/AR dependencies or screens. `flutter doctor` cannot locate an Android SDK; release network/camera/AR configuration is also pending. |
| CI | No `.github/workflows` exists. Recommended first CI gates are Go race/tests/vet/gofmt and Flutter format/analyze/test/web-build. |
| Telegram updates | Script ready (`tools/notify-telegram.ps1`); awaiting the owner's bot token and chat id in `.telegram.json`. |
| Git repo | Local and remote `main` were both at `d1fa003` when this audit began. |

## Backend v1 state (EP-01 to EP-04, complete)

Built test-first and verified:

- `backend/internal/catalog/`: domain models, Store interface, seeded concurrency-safe MemoryStore, Service with filters, search, sort, pagination, reads, collections, carts, checkout, orders. 13 tests green.
- `backend/internal/api/`: all 19 planned endpoints over the service with the error convention (400 bad input, 404 missing entity, 422 stock problems). Read-side and write-side httptest suites green, including a full cart-to-order journey.
- `backend/cmd/server/main.go`: `-addr` flag, timeouts, graceful shutdown. `backend/README.md`: quickstart, endpoint table, phone-over-Wi-Fi instructions.
- Verification evidence (2026-12-04 audit): `go test ./... -count=1` both packages ok; `go build ./...`, `go vet ./...`, `gofmt -l .` clean. The earlier full HTTP smoke test passed: health ok, cart 2x limewash = 17800 cents, checkout order placed at 17800. A fresh header check also confirmed the web CORS gap recorded below.

## Owner decisions

All owner decisions are captured verbatim in `decision.txt` at the repo root (D1-D11, 2026-12-04). Headlines: Flutter web-first for browse/shop (phone browser served from the Windows PC), live-camera AR placement as the core requirement (D9), exactly 10 products (D10), **native AR on Android APK built free from Windows (D11)**, name "WallHue" for v1, manual wall masking for the photo fallback, anonymous usage, payments deferred, backend on the PC over Wi-Fi. Still open: payment gateway details, AI vs rendering (decision 8), the name after v1, and the secure URL for browser camera capture.


## Findings log

- **2026-12-04 (minimal Android setup):** Flutter and Java 23.0.1 are already installed. The Android project declares Gradle wrapper 8.14, AGP 8.11.1, Kotlin 2.2.20, and Java 17 source/target compatibility; Gradle/Maven dependencies download during the first build. The minimal manual SDK setup is command-line tools plus platform-tools and the matching platform/build-tools requested by Flutter. Emulator/system images are unnecessary for physical-phone development; NDK/CMake stay deferred until the build or chosen AR integration requests them.

- **2026-12-04 (repository/plan audit):** Local and GitHub `main` matched at `d1fa003`. The implementation contains a Go API with 13 catalog tests plus API suites, exactly 10 demo products, and a Flutter shell/feed/detail flow with 9 tests. Fresh commands: Go tests/vet/build/gofmt passed; Flutter's 9 tests and web build passed. `flutter analyze` returned 7 info-level findings and exit 1; `dart format --output=none --set-exit-if-changed lib test` reported 10 files needing formatting; `go test -race ./...` still fails because cgo is unavailable. No Android SDK is installed, so the D11 APK/ARCore path cannot yet build locally. No capture or AR implementation exists.
- **2026-12-04 (web integration):** A live request to the Go API with `Origin: http://localhost:5000` returned 200 but no `Access-Control-Allow-Origin`. The server has no CORS handling and does not serve the Flutter web build. Therefore the documented separate-port web launch is not an end-to-end working feed despite green mocked tests. PLAN.md now requires either same-origin Flutter hosting (recommended) or explicit LAN CORS, plus a real browser/API smoke test.
- **2026-12-04 (plan coherence):** PLAN.md previously said Phase 0/Phase 1 was current, carried two contradictory Phase 3 lists, and duplicated live AR in EP-13 and EP-16. The plan is now consolidated around D9-D11. Recommended upgrades recorded there: an on-device AR risk spike before the full capture pipeline, a minimal local texture pipeline instead of production infrastructure, CI and independent review, an actual GLB/tile asset gate, and re-scoping EP-16 to the D4 manual-mask photo fallback. The local-first EP-12 scope and EP-16 re-scope remain proposals awaiting owner approval.
- **2026-12-04 (documentation drift):** The original design spec and `development-plan.html` still describe their pre-approval state; `backend/README.md` still said six products and described Flutter as future work. Those entry points now identify the living plan/decision log as authoritative and the README reflects 10 products.

- **2026-12-04 (backend build):** Deadlock found by the cart lifecycle test: `AddToCart` held the store's write lock and then called `Product()`, which takes the read lock; Go's RWMutex is not reentrant, so the suite hung 10 minutes instead of passing. Fixed with `productLocked`, a lock-free lookup whose caller holds the lock. First real catch of the test-first workflow.
- **2026-12-04 (backend build):** The race-detector gate (`go test -race ./...`) cannot run on this machine: it needs cgo and a C compiler, and Windows here has no gcc. Options recorded: install a local toolchain (mingw) or run the race gate in CI. All other gates are green; the store is mutex-protected and the deadlock fix removed the only known lock-ordering hazard.
- **2026-12-04 (backend build):** Staged red-green on the API kept the tests honest: with read endpoints implemented first, the write-side tests failed 404 exactly as staged, proving the journey tests exercise real routes.

- **2026-12-04 (research):** Mobbin has no Android and does not carry Morpholio Board, the dedicated paint visualizers (Dulux, ColorSnap, Behr, Benjamin Moore), or Wayfair, West Elm, Pottery Barn, HomeGoods. Closest paint-on-wall AR references: Google Arts & Culture "View artifact in AR" flow, IKEA "View in room", Best Buy "View product in AR mode" (8 screens), Apple Store AR flow, Sunlitt "Placing an object". Full links in `design-selection-report.html` sections E and F.
- **2026-12-04 (design):** Recommended UI foundation is the Feed-first concept with the Snap-first camera as its place step; ranked first on intuitiveness, visual appeal and implementation cost. Wall preview pipeline: flatten lighting on the captured paint photo, make the crop tileable, segment the wall, tile the texture, keep the original wall shading (the step that keeps the result from looking like a sticker).
- **2026-12-04 (toolchain):** Go 1.26.3 and git 2.45.2 installed and working on this machine.
- **2026-12-04 (platform/testing constraint):** The dev machine is Windows 11; Xcode is macOS-only, so a native iOS client cannot be built or tested from this machine. Revised recommendation for decision 5: React Native with Expo. Testing path: Expo Go on the iPhone 13 scans a QR code from the Windows machine and runs the app live over Wi-Fi; native-module builds go through EAS cloud builds (Apple hardware in the cloud). Free Apple ID covers personal installs with 7-day expiry; the Apple Developer Program (99 USD/yr) is needed for TestFlight and the App Store. The Go backend runs on the Windows PC and the phone reaches it at the PC's local IP during development. The iPhone 13 (A15) is fully ARKit-capable, so no device limitation exists. Final platform call still with the owner.
- **2026-12-04 (owner request, advanced visualization):** Phase 5 added: EP-18 texture wrapping on objects and EP-19 light effects in the AR/VR view. AI-vs-rendering analysis: catalog products already carry 3D models (`model_glb`, `model_usdz`), so wrapping a texture on them is a UV material swap and lighting them is ARKit lighting estimation plus PBR materials and shadow casting; both are solved rendering problems, and Sunlitt (from the research) shows pure simulation AR shipping today. AI becomes necessary only when the target object is an arbitrary user photograph (no 3D model, so it needs reconstruction or learned material transfer) or for photoreal relighting of the 2D wall-photo composite. Recommendation: render-first for both epics, AI as the follow-on track for unknown objects; final call deferred (Decision 8).

## Next up

1. **Make the current web app genuinely usable:** choose same-origin Flutter hosting (recommended) or explicit LAN CORS, then run a real browser-to-Go-API smoke test. Clean the 7 analyzer infos and 10 formatting findings.
2. **De-risk the core requirement before more feature breadth:** install the Android SDK, confirm the physical phone's ARCore support, select the maintained AR integration, configure Android network/camera/AR settings, and place one bundled texture on a wall in a debug APK.
3. **Close EP-05:** add CI (including Linux Go race detection and Flutter gates), then perform the pending independent backend review and address findings.
4. **Write the EP-12 spec:** use 3-4 photos to produce an accepted seamless tile and local texture library. Owner approval is requested for the minimal local-first scope and for re-scoping EP-16 to the manual-mask web/photo fallback; production Postgres/auth/payments/S3 stay after the core AR demo.

## Changelog

- **2026-12-04 (Android download scope):** Recorded the minimal APK toolchain and existing Java installation; excluded emulator/system images and deferred NDK/CMake unless requested by the actual build. No code changed.
- **2026-12-04 (repository and plan audit):** Verified local/remote alignment and reran backend/Flutter gates. Recorded the web CORS/integration blocker, missing Android SDK, analyzer/format debt, absent CI, and lack of AR/assets implementation. Consolidated PLAN.md around the D9-D11 Android AR core, added an AR risk gate and asset gate, prioritized a real web/API slice, and marked the local-first EP-12 and EP-16 photo-fallback changes as proposals. Updated the progress HTML and stale documentation entry points. No feature code was changed.
- **2026-12-04 (EP-11):** Feed finished: search field submits to the API query, All/Furniture/Decor/Textures chips, empty state, and a detail sheet (swatch header, selected-variant price, material/kind tags, description, variant picker dots, placement note on textures). The widget tests caught a real bug: `_reload` passed a Future-returning closure into setState (first as an async call, then as an arrow assignment); fixed with a block body. 9 tests green, web build succeeds. Next: EP-12 texture capture and tiling.
- **2026-12-04 (Phase 3 start):** EP-10 complete: Flutter app in `mobile/` (web + Android targets), Feed-first shell with Home/Saved/Cart tabs, ApiClient over package:http with `--dart-define=WALLHUE_API_URL` override, models mirroring the Go JSON, product tiles as variant-color swatches. 6 Flutter tests green, `flutter build web` succeeds. Catalog seed grown to exactly 10 products, test-first (count assertions updated first, watched red, then 4 products added). Next: EP-11 detail sheet and search, then EP-12 texture capture.
- **2026-12-04 (re-scope):** Owner re-stated the core requirement (decision.txt D9): capture 3-4 wallpaper texture photos, place one on the live wall through the camera AR-style, then place catalog items in front through the same AR view. Catalog fixed at 10 products (D10, amends D5). Phase 3 re-scoped in PLAN.md: EP-12 texture capture, EP-13 AR wall placement and EP-14 AR catalog placement are the center. Live AR needs a native build; the AR device path is the open blocking question.
- **2026-12-04 (decisions):** Phase 3 clarification round answered and captured in `decision.txt` (D1-D8): Flutter web-first served from the Windows PC to any phone browser (no Apple account or Codemagic for v1), name "WallHue", manual wall masking, catalog seed to ~40 demo products, backend on the PC over Wi-Fi, anonymous v1, payments deferred. PLAN.md Phase 3 header updated.
- **2026-12-04 (decision):** Client platform decided: Flutter. One Dart codebase; iOS installs from the Windows machine via Codemagic cloud builds; the owner accepted the slower on-device loop versus Expo Go. PLAN.md assumption 5 and the Phase 3 header updated.
- **2026-12-04 (build session):** Phase 1 built test-first: EP-01 to EP-04 complete (commits 452f45e, 2decba1, ebc4cb7, 6be15ec, 318cba4, a975e6b). Full suite green, build/vet/gofmt clean, live smoke test passed. `progress-report.html` added as the HTML progress view, updated at every push. `tools/notify-telegram.ps1` added for one-line Telegram updates once the owner adds `.telegram.json`. Race-detector gate blocked on the missing C compiler, recorded in the findings log.

- **2026-12-04:** Windows dev-machine constraint recorded: native iOS cannot build or test from this machine. Decision 5 revised to recommend React Native with Expo (Expo Go live testing on the iPhone 13, EAS cloud builds). Testing path and Apple ID/Developer Program costs documented in the findings log.
- **2026-12-04:** Owner will provide payment gateway details later; EP-09 marked gateway-TBD. Phase 5 added (EP-18 texture wrapping on objects, EP-19 AR/VR light effects) with the AI-vs-rendering decision recorded as deferred and a rendering-first provisional recommendation.
- **2026-12-04:** Repo connected to GitHub. `PLAN.md` and `PROGRESS.md` created as living documents. Design spec, development plan (HTML), research report and backend prototype committed in their current state.
