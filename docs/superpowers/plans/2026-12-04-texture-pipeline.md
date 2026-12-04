# WallHue EP-12 Texture Pipeline Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. This implementation is tightly coupled and executes inline.

**Goal:** Implement the approved Windows-Go, best-candidate texture pipeline and Flutter upload/preview/library flow without requiring the Android SDK.

**Architecture:** A new Go `internal/texture` package processes staged image files and owns persistent local assets. `internal/api` exposes the service through bounded, protected multipart/read/delete routes. Flutter uses byte-based multipart uploads so identical client code supports web and later native Android. The selected texture controller has no AR dependency and is consumed by EP-13 later.

**Tech Stack:** Go 1.26, `image`/JPEG/PNG, `github.com/disintegration/imaging` for EXIF-aware open/crop/resize, Flutter 3.41.9, `package:http` multipart, `image_picker` for photo selection. All local data/caches/temp/build output use D:; CI uses its Linux runner.

**Spec:** `docs/superpowers/specs/2026-12-04-texture-pipeline-design.md` (D12/D13).

---

## Task 1: Image validation, normalization, and candidate generation

**Files:**
- Create: `backend/internal/texture/processor.go`
- Create: `backend/internal/texture/processor_test.go`
- Modify: `backend/go.mod` (add imaging after tests establish the need)

**Public/internal contract:**

```go
type QualityError struct{ Reasons []string }
func (e *QualityError) Error() string

type candidate struct {
    PNG []byte
    SeamMismatch float64
    GlareFraction float64
    Sharpness float64
    score float64
}

func processPhotos(paths []string) ([]candidate, error)
func processPhoto(path string) (candidate, error)
func crossfadeEdges(img *image.NRGBA) *image.NRGBA
func luminanceMetrics(img *image.NRGBA) (glare float64, sharpness float64)
func seamMismatch(img *image.NRGBA) float64
```

Rules are exactly spec §4: 12 MiB compressed/photo, JPEG/PNG, 12,000 maximum side, 24M pixels, EXIF orientation, largest center crop, 1024×1024 Lanczos resize, radius-85 luminance normalization, clamp correction 0.5–2.0, no correction below blurred luminance 8, then 128-pixel horizontal-then-vertical crossfade.

- [ ] **Step 1: Write failing processor tests.** Generate PNG/JPEG fixtures in `t.TempDir()` for wide/tall images, 90-degree EXIF orientation, linear lighting gradients, flat/blurred and over-glared images, asymmetric edges, corrupt input, unsupported GIF, excessive compressed/decoded size. Assert dimensions, crop orientation, finite/clamped channels, exact opposite-edge equality, quality errors, and deterministic output.
- [ ] **Step 2: Run red.** From `backend`, with `GOTMPDIR` and `GOCACHE` on D:, run `go test ./internal/texture -run TestProcess -count=1`; expect undefined processing functions/types.
- [ ] **Step 3: Implement the minimal processor.** Add imaging, decode config before full decode, use `imaging.Open(path, imaging.AutoOrientation(true))`, and implement the exact formulas from the spec. Reject malformed/unsupported/oversized input without producing a candidate.
- [ ] **Step 4: Run green.** `go test ./internal/texture -count=1`; expect every processor test to pass.
- [ ] **Step 5: Commit.** `git add backend/internal/texture backend/go.mod && git commit -m "feat(texture): process and normalize photo candidates"`.

## Task 2: Candidate ranking and persistent local library

**Files:**
- Create: `backend/internal/texture/library.go`
- Create: `backend/internal/texture/library_test.go`
- Modify: `backend/internal/texture/processor.go`

**Contract:**

```go
var ErrNotFound = errors.New("texture not found")
var ErrQuality = errors.New("no usable texture photos")

type Item struct {
    ID string `json:"id"`
    Width int `json:"width"`
    Height int `json:"height"`
    TileURL string `json:"tile_url"`
    CreatedAt time.Time `json:"created_at"`
}

type Batch struct {
    Items []Item `json:"items"`
    RecommendedID string `json:"recommended_id"`
}

type Service struct { /* directory, mutex, metadata, crypto/rand reader */ }
func NewService(dir string) (*Service, error)
func (s *Service) Create(photoPaths []string) (Batch, error)
func (s *Service) List() []Item
func (s *Service) Get(id string) (Item, error)
func (s *Service) TilePath(id string) (string, error)
func (s *Service) Delete(id string) error
```

- [ ] **Step 1: Write failing ranking/library tests.** Cover 3/4 accepted files, wrong count, individual quality rejection, all-quality rejection, lowest-score recommendation, deterministic ties, equal sharpness, newest-first list, tile reads, 16-hex IDs, duplicate-ID retry with a deterministic reader, restart reload, malformed metadata failure, missing-PNG skip, atomic manifest replacement, rollback of staged PNGs after metadata failure, delete-then-404, and delete-file failure leaving no public metadata row.
- [ ] **Step 2: Run red.** `go test ./internal/texture -run 'TestRank|TestLibrary|TestDelete' -count=1`; expect undefined service/API behavior.
- [ ] **Step 3: Implement ranking and storage.** Process outside the library mutex. Generate IDs and write/stage PNGs under the lock; if any write or manifest replacement fails, remove that batch's new files. Store `textures.json` using temp-file-plus-rename. Reload metadata at startup. Delete metadata atomically before removing the PNG. Never allow an ID to escape the known-item lookup.
- [ ] **Step 4: Run green.** `go test ./internal/texture -count=1`; expect all processor/library tests green.
- [ ] **Step 5: Commit.** `git add backend/internal/texture && git commit -m "feat(texture): rank and persist seamless candidates"`.

## Task 3: Multipart/read/delete API and server integration

**Files:**
- Create: `backend/internal/api/texture.go`
- Create: `backend/internal/api/texture_test.go`
- Modify: `backend/internal/api/server.go`
- Modify: `backend/cmd/server/main.go`
- Modify: root `.gitignore` for `backend/data/`
- Modify: `backend/README.md`

**Contract:**

```go
func NewServer(svc *catalog.Service) http.Handler // existing behavior
func NewServerWithTextures(svc *catalog.Service, textures *texture.Service) http.Handler
```

Register the five approved routes only when a texture service is supplied. POST streams `photos` parts to a temporary directory, enforcing 50 MiB total and 12 MiB each, and deletes staged sources afterward. Require `X-WallHue-Client: 1` and multipart/form-data with boundary for this route. Existing JSON routes retain their existing guard. Map service/decode errors exactly to spec §5 and never expose filesystem paths.

- [ ] **Step 1: Write failing API tests.** Build real multipart bodies for three tiny PNGs. Cover 201/order/recommended ID, persisted list/get/tile, wrong count 400, malformed multipart 400, hostile/missing client header 403, non-multipart 415, oversized request 413, corrupt/unsupported/quality failures 422, unknown IDs 404, PNG content type, DELETE 204 followed by tile 404, cross-site Origin 403, native no-Origin success, and no source files left after success/failure.
- [ ] **Step 2: Run red.** `go test ./internal/api -run TestTexture -count=1`; expect missing routes or undefined constructor.
- [ ] **Step 3: Implement handlers and integration.** Add `-texture-dir data/textures` to `cmd/server`, fail startup on invalid metadata, preserve existing web/Host middleware order, and ignore generated `backend/data/` in git.
- [ ] **Step 4: Run green.** `go test ./internal/api ./internal/texture -count=1`; then `go test ./... -count=1`, `go vet ./...`, `go build ./...`, and require empty `gofmt -l .`.
- [ ] **Step 5: Commit.** `git add backend && git commit -m "feat(api): add protected local texture endpoints"`.

## Task 4: Flutter texture models, API, and selection controller

**Files:**
- Create: `mobile/lib/models/texture_item.dart`
- Create: `mobile/lib/services/texture_selection_controller.dart`
- Create: `mobile/test/texture_api_test.dart`
- Create: `mobile/test/texture_selection_controller_test.dart`
- Modify: `mobile/lib/api/api_client.dart`

**Contract:**

```dart
class TextureItem {
  final String id;
  final int width;
  final int height;
  final String tileUrl;
  final DateTime createdAt;
}

class TextureBatch {
  final List<TextureItem> items;
  final String recommendedId;
}

class TextureSelectionController extends ChangeNotifier {
  TextureItem? get selected;
  void select(TextureItem item);
  void clear();
}

Future<TextureBatch> ApiClient.createTextures(List<Uint8List> photos);
Future<List<TextureItem>> ApiClient.listTextures();
Future<void> ApiClient.deleteTexture(String id);
Uri ApiClient.resolveUri(String path);
```

`createTextures` uses a `MultipartRequest`, byte files named `photo-<index>`, and `X-WallHue-Client: 1`. `resolveUri` resolves relative tile URLs against the configured base or remains relative for same-origin web.

- [ ] **Step 1: Write failing Dart tests.** Use `MockClient` to inspect multipart files/headers and parse batch/list responses. Cover non-2xx `ApiException`, delete 204/404, empty library, relative/absolute tile resolution, and controller select/clear notifications.
- [ ] **Step 2: Run red.** From `mobile`, with `PUB_CACHE` on D:, run `flutter test test/texture_api_test.dart test/texture_selection_controller_test.dart`; expect missing models/methods.
- [ ] **Step 3: Implement minimal models/client/controller.** Keep all network behavior in `ApiClient`; widgets never construct multipart requests.
- [ ] **Step 4: Run green.** Re-run both test files and the existing API tests.
- [ ] **Step 5: Commit.** `git add mobile && git commit -m "feat(app): add texture API and selection state"`.

## Task 5: Flutter picker, ranked preview, and texture library UI

**Files:**
- Create: `mobile/lib/screens/texture_capture_screen.dart`
- Create: `mobile/lib/screens/texture_candidates_screen.dart`
- Create: `mobile/lib/screens/texture_library_screen.dart`
- Create: `mobile/lib/widgets/repeated_texture.dart`
- Create: `mobile/test/texture_flow_test.dart`
- Modify: `mobile/lib/screens/home_screen.dart`
- Modify: `mobile/lib/screens/home_shell.dart`
- Modify: `mobile/pubspec.yaml`

Use `image_picker` in production and an injected `Future<List<Uint8List>> Function()` picker in tests. Use an injectable image builder for candidate/library widget tests so they use in-memory images instead of real network image loads. Upload progress is an indeterminate indicator because `package:http` does not expose multipart byte progress.

- [ ] **Step 1: Write failing widget tests.** Cover picker counts below 3/above 4, retained selections after failure, review thumbnails, indeterminate uploading, API error/retry, recommended candidate first, candidate switching, repeated preview, Use selecting the controller, delete confirmation/failure/success, empty/error/loaded library, refresh/reload, and Home camera navigation.
- [ ] **Step 2: Run red.** `flutter test test/texture_flow_test.dart`; expect missing screens/navigation.
- [ ] **Step 3: Implement the screens.** HomeShell owns the selection controller and opens capture without adding a fourth tab. The library route is reachable from capture. Use `RepeatedTexture` with `ImageRepeat.repeat` and a fixed tile scale. Delete clears controller selection if the selected item is removed.
- [ ] **Step 4: Run green.** `flutter test`, `flutter analyze`, `dart format --output=none --set-exit-if-changed lib test`, and `flutter build web`, all with D: caches/temp.
- [ ] **Step 5: Commit.** `git add mobile && git commit -m "feat(app): add texture capture preview and library"`.

## Task 6: Browser acceptance, documentation, and review

**Files:**
- Modify: `README.md` files and `PROGRESS.md`/`progress-report.html`
- Test evidence under ignored `.cache/` only; no generated photos or APKs are committed.

- [ ] **Step 1: Run a synthetic end-to-end smoke.** Generate three patterned PNG fixtures on D:, start Go with D: data, drive Chrome to select them, verify real 201, ranked repeat preview, selection, refresh persistence, deletion and tile 404. Capture and inspect screenshots and console errors. Stop every process started.
- [ ] **Step 2: Request actual wallpaper photos.** Synthetic acceptance does not complete the visual-quality gate. The owner supplies 3-4 representative JPEG/PNG photos or confirms where on D: they already exist; inspect the real repeated-tile output and the 10-second processing bound.
- [ ] **Step 3: Independent review.** Review the complete EP-12 diff against the approved spec, fix confirmed findings test-first, and rerun all local gates.
- [ ] **Step 4: Update documents and commit.** Record exact test evidence and any remaining real-photo gate in `PLAN.md` and `PROGRESS.md`; update `progress-report.html`. Commit documentation separately.
- [ ] **Step 5: Finish the branch.** After owner review, push the feature branch and create a PR when explicitly requested. Do not merge automatically. Native ARCore remains EP-13 and waits for the completed D: SDK plus a physical phone.
