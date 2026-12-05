# WallHue EP-12 Texture Pipeline Design

**Status:** Approved in conversation on 2026-12-04; written-spec review requested before implementation planning.
**Decisions:** D12 selects the Windows Go backend; the owner selected approach 1, best candidate from 3-4 photos.
**Implementation constraint:** all project, SDK, cache, temporary, generated-asset, and build data stays on D:. Existing tools may execute from C:.

---

## 1. Goal and scope

Build the SDK-independent texture path for the first WallHue AR version:

```text
3-4 wallpaper photos -> Windows Go processing -> ranked seamless candidates
                     -> repeated-tile preview -> persistent local texture library
```

The output is a real PNG asset and stable local URL that the later Android ARCore integration can consume. EP-12 does not implement ARCore placement, automatic wall masking, AI texture generation, cloud sync, accounts, Postgres, S3, or a production background-job system.

The first version uses a center-square crop, not a manual crop editor. All candidates are persisted. The recommended candidate is returned first; the user can preview, use, or delete any candidate. Choosing a candidate for an AR session is client state and does not mutate the library.

## 2. Alternatives and selected approach

1. **Best candidate, selected:** process each photo independently and rank the results. This avoids alignment artifacts and keeps failures isolated to individual photos.
2. **Blend photos, rejected for v1:** requires precise alignment and perspective correction; small movement can blur or ghost a wallpaper pattern.
3. **AI synthesis, deferred:** adds model/inference complexity and can change the source pattern. The first pipeline must preserve the photographed design rather than invent detail.

## 3. Architecture and components

### `backend/internal/texture`

A focused package owns:

- Multipart-independent image decoding and validation.
- EXIF orientation normalization before cropping.
- Lighting normalization, candidate generation, and scoring.
- PNG encoding.
- A mutex-protected local library persisted under a configurable data directory.
- Atomic metadata writes using a temporary file plus rename in the same directory.

Source photos are not retained after processing. Only generated PNGs and `textures.json` metadata are stored.

### HTTP integration

`backend/internal/api` adapts the texture service to `/api/v1/textures` routes. Existing API errors remain `{"error":{"message":"..."}}`. The runnable server receives a `-texture-dir` flag defaulting to `data/textures` relative to `backend/`; local Windows tests use D:-located temporary directories, while CI uses the Linux runner's temporary directory.

### Flutter client

New focused components own:

- `TextureCandidate`/`TextureItem` JSON models.
- Multipart upload and library methods in `ApiClient`.
- A capture/select screen reached from a Home app-bar camera action.
- Selection review, upload progress, ranked candidate preview, and library screens.
- A reusable repeated-tile preview widget.

`image_picker` is the intended single picker dependency. Web uses library selection; native Android camera/gallery capture is wired after SDK setup. The selection and processing flow remains fully testable on Flutter web and VM tests.

## 4. Image-processing contract

### Input limits

- Exactly 3 or 4 files under the multipart field `photos`.
- JPEG or PNG only. HEIC, animated images, and other formats are rejected with a clear message.
- Maximum 12 MiB compressed data per photo and 50 MiB for the complete request.
- Maximum 24 million decoded pixels per image; dimensions must be positive and neither side may exceed 12,000 pixels.
- Decode one source at a time and downscale before expensive processing. A candidate is 1024×1024 pixels.

These limits are enforced before allocation where headers permit and again during decoding. They protect the Windows demo host from oversized uploads and decompression bombs. Any malformed, unsupported, oversized, or undecodable input fails the entire POST without persisting candidates. Quality rejection is different: an over-glared or blurred photo is skipped while acceptable remaining photos proceed; if every photo fails quality checks, the POST returns 422 and persists nothing.

### Per-photo processing

1. Decode and normalize EXIF orientation.
2. Reject an image whose decoded limits exceed the contract.
3. Take the largest centered square crop.
4. Downscale the crop to 1024×1024 using a quality resampling filter.
5. Compute 8-bit luminance and a large-box-blurred luminance field with radius 85 pixels (approximately one twelfth of the tile).
6. Divide each pixel's RGB values by the blurred luminance normalized to the crop's mean luminance. Clamp correction to 0.5–2.0 and output channels to 0–255. Very dark blurred regions (luminance below 8) receive no local correction. This reduces broad lighting gradients without intentionally changing the pattern.
7. Apply the deterministic wrap-edge crossfade below.

### Wrap-edge crossfade

Use a 128-pixel band. For each row and each band offset `i` from 0 through 127:

- Let `L` be the current pixel at `x=i` and `R` the current pixel at `x=1023-i`.
- Let `B=(L+R)/2` per color channel.
- Let `t=i/127`.
- Write `B*(1-t)+L*t` at `x=i` and `B*(1-t)+R*t` at `x=1023-i`.

This gives paired moving edges identical values while feathering back to the source at the inner band. Repeat the same operation vertically after the horizontal pass. The order is fixed so corner behavior is deterministic. Opposite outer edges match exactly; the repeated preview remains the visual quality gate.

### Candidate quality and rejection

For each photo, calculate:

- `glareFraction`: after crop/downscale but before lighting correction, the fraction of pixels with luminance at least 250, in 0–1.
- `sharpness`: after crop/downscale but before lighting correction, the variance of the four-neighbor luminance Laplacian.
- `seamMismatch`: after lighting correction but before crossfade, the mean absolute RGB difference between opposite outer edges, normalized to 0–1.

Reject a photo before candidate creation if `glareFraction > 0.25` or its Laplacian variance is below 5 on the 8-bit scale. If every photo is rejected, return 422 with a retake explanation and do not persist a partial library entry.

Across accepted candidates, min-max normalize sharpness to 0–1. If all accepted sharpness values are equal, assign normalized sharpness 1 to every candidate so sharpness does not affect the tie. Rank ascending by:

```text
0.55 * seamMismatch + 0.30 * glareFraction + 0.15 * (1 - normalizedSharpness)
```

The lowest score becomes `recommended_id`. Ties preserve multipart upload order. Scores are internal implementation details; clients receive ordering and `recommended_id`, not unstable numeric quality values.

## 5. Local library and API

### Stored model

```json
{
  "id": "random-16-hex-character-id",
  "width": 1024,
  "height": 1024,
  "tile_url": "/api/v1/textures/<id>/tile",
  "created_at": "RFC3339 UTC timestamp"
}
```

`textures.json` contains the complete library. IDs come from `crypto/rand`; random-source failures return an error rather than producing a predictable/zero ID. A server restart reloads valid metadata. A metadata row whose PNG is missing is skipped and logged. Malformed metadata prevents server startup with an actionable error; it is not silently discarded. PNGs from one upload are staged in the target directory and any processing/write failure removes that upload's staged files before the manifest changes. The manifest is replaced only after every candidate PNG has been written successfully.

### Routes

```text
POST   /api/v1/textures             multipart photos; 201 with library candidates
GET    /api/v1/textures             200 with newest-first metadata array
GET    /api/v1/textures/{id}        200 with one item or 404
GET    /api/v1/textures/{id}/tile   200 image/png or 404
DELETE /api/v1/textures/{id}        204 or 404
```

Successful POST response:

```json
{
  "items": ["Texture", "Texture", "Texture"],
  "recommended_id": "best-texture-id"
}
```

The returned `items` are complete objects, ordered by candidate rank. `GET /api/v1/textures` is newest-first, not rank-first. DELETE updates the manifest first and then removes the PNG; a file-removal failure leaves an invisible orphan file that a later maintenance task may clean, never a public metadata row pointing to a missing tile.

### Browser/native request protection

Existing Host and Origin/Fetch-Metadata rules apply. The general JSON rule remains unchanged except for `POST /api/v1/textures`, which requires `multipart/form-data` with a boundary and the explicit header:

```text
X-WallHue-Client: 1
```

The custom header makes a cross-origin browser request non-simple. The endpoint also uses `http.MaxBytesReader` with the 50 MiB request limit and returns 413 when exceeded. Native clients without Origin remain supported when they send the same client header.

### Status mapping

- 400: malformed multipart, wrong photo count, or invalid field shape.
- 403: disallowed Host or cross-site write.
- 404: unknown texture ID.
- 413: compressed request/photo limit exceeded.
- 415: unsupported image or multipart media type.
- 422: undecodable image, decoded-pixel violation, or all photos fail quality checks.
- 500: storage, random-ID, or unexpected processing failure; internal paths/errors are not exposed.

## 6. Flutter flow and states

```text
Home camera action
  -> select 3-4 photos
  -> review thumbnails and count
  -> upload to Windows
  -> ranked repeated-tile candidate preview
  -> Use this texture (sets client selection) OR Delete/retake
  -> local texture library
```

Required UI states: fewer/more than 3-4 selections, unsupported type, upload progress, server unavailable, timeout, API error with retry, empty library, candidate switching, delete confirmation, and delete failure. Existing selections remain available after a failed upload. Refreshing the app reloads the persisted library from Go.

The selected texture is held in a small Flutter controller with an interface that the future AR adapter can read. A fake controller is used in widget/unit tests; no AR package is required for EP-12.

## 7. Testing and acceptance

### Go tests

Use temporary directories and deterministic generated fixtures for gradients, blur, glare, asymmetry, orientation, and corruption. Cover the exact crop/normalization/crossfade behavior, score ordering, rejection, random-source failure, persistence/reload, malformed metadata, and missing assets. API tests cover all routes, multipart boundaries, limits, client/Origin/Host checks, error shapes, and restart persistence.

Each production behavior follows red-green-refactor: the regression/feature test must be observed failing for the intended reason before implementation.

### Flutter tests

Mock HTTP for multipart shape, headers, parsing, errors, and retries. Widget tests cover count validation, selection review, progress, ranked preview, candidate switching, deletion, empty/error states, and library reload. Run formatting, analysis, all tests, and web build.

### Real non-Android acceptance

1. Build Flutter web and start Go entirely with D: data/caches.
2. In Chrome, select 3-4 actual wallpaper JPEG/PNG photos.
3. Upload them through the real multipart endpoint.
4. Inspect every candidate as a repeated pattern, switch candidates, and use one.
5. Refresh and verify persistence; delete a rejected candidate and verify its tile returns 404.
6. Process four representative photos within the server's existing 10-second write timeout on the Windows PC. If representative inputs cannot meet that bound, return to design review before adding asynchronous jobs or changing server timeouts.

Synthetic fixtures prove correctness, not wallpaper quality. EP-12 is not complete until the actual-photo Chrome acceptance flow has been inspected.

## 8. Implementation boundaries

The implementation plan should split independent, testable tasks:

1. Texture domain, image validation, and processing primitives.
2. Candidate ranking and PNG output.
3. Persistent local library.
4. Multipart/read/delete API and security integration.
5. Flutter API models/client and selection controller.
6. Picker, upload, candidate preview, and library UI.
7. Real-photo Chrome acceptance and documentation.

No Android SDK or physical phone is required for tasks 1-7. The later EP-13 spike consumes `tile_url` but remains a separate, device-gated epic.
