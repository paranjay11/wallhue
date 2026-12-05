package texture

import (
	"bytes"
	"encoding/hex"
	"errors"
	"image/color"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLibraryCreateRankReloadAndDelete(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewService(dir)
	if err != nil {
		t.Fatal(err)
	}
	paths := validPhotoPaths(t, 3)

	batch, err := svc.Create(paths)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Items) != 3 || batch.RecommendedID != batch.Items[0].ID {
		t.Fatalf("unexpected batch: %+v", batch)
	}
	for _, item := range batch.Items {
		if item.Width != 1024 || item.Height != 1024 || len(item.ID) != 16 {
			t.Fatalf("invalid item: %+v", item)
		}
		if item.TileURL != "/api/v1/textures/"+item.ID+"/tile" {
			t.Fatalf("tile URL = %q", item.TileURL)
		}
		path, err := svc.TilePath(item.ID)
		if err != nil {
			t.Fatal(err)
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(contents, []byte("\x89PNG\r\n\x1a\n")) {
			t.Fatal("stored tile is not PNG")
		}
	}

	reopened, err := NewService(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopened.List(), svc.List()) {
		t.Fatalf("reload mismatch:\n%+v\n%+v", reopened.List(), svc.List())
	}

	id := batch.RecommendedID
	if err := reopened.Delete(id); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.Get(id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after delete = %v, want ErrNotFound", err)
	}
	if _, err := reopened.TilePath(id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("TilePath after delete = %v, want ErrNotFound", err)
	}
	if _, err := os.Stat(filepath.Join(dir, id+".png")); !os.IsNotExist(err) {
		t.Fatalf("deleted PNG still exists: %v", err)
	}
}

func TestLibraryListsNewestBatchFirst(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first, err := svc.Create(validPhotoPaths(t, 3))
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Create(validPhotoPaths(t, 3))
	if err != nil {
		t.Fatal(err)
	}
	listed := svc.List()
	for i := range second.Items {
		if listed[i].ID != second.Items[i].ID {
			t.Fatalf("item %d = %s, want newest batch ID %s", i, listed[i].ID, second.Items[i].ID)
		}
	}
	if listed[len(second.Items)].ID != first.Items[0].ID {
		t.Fatal("older batch did not follow the newest batch")
	}
}

func TestDeleteLastItemWritesEmptyJSONArray(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewService(dir)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := svc.Create(validPhotoPaths(t, 3))
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range batch.Items {
		if err := svc.Delete(item.ID); err != nil {
			t.Fatal(err)
		}
	}
	contents, err := os.ReadFile(filepath.Join(dir, "textures.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(contents)); got != "[]" {
		t.Fatalf("empty manifest = %q, want []", got)
	}
}

func TestLibraryValidatesPhotoCount(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{0, 2, 5} {
		if _, err := svc.Create(make([]string, count)); !errors.Is(err, ErrPhotoCount) {
			t.Fatalf("count %d: error = %v", count, err)
		}
	}
}

func TestLibrarySkipsIndividualQualityFailures(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	flat := writePNG(t, "flat.png", uniformImage(32, 32, colorNRGBA(70)))
	paths := append(validPhotoPaths(t, 3), flat)
	batch, err := svc.Create(paths)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Items) != 3 {
		t.Fatalf("accepted %d candidates, want 3", len(batch.Items))
	}
}

func TestLibraryRejectsAllPoorQualityWithoutPersisting(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{
		writePNG(t, "flat1.png", uniformImage(32, 32, colorNRGBA(70))),
		writePNG(t, "flat2.png", uniformImage(32, 32, colorNRGBA(71))),
		writePNG(t, "flat3.png", uniformImage(32, 32, colorNRGBA(72))),
	}
	if _, err := svc.Create(paths); !errors.Is(err, ErrQuality) {
		t.Fatalf("error = %v, want ErrQuality", err)
	}
	if len(svc.List()) != 0 {
		t.Fatal("quality failure persisted library items")
	}
}

func TestRankCandidatesUsesSpecWeightsAndStableTies(t *testing.T) {
	items := []candidate{
		{SeamMismatch: 0.1, Sharpness: 50},
		{SeamMismatch: 0.1, Sharpness: 100},
		{SeamMismatch: 0.5, Sharpness: 100},
	}
	ranked := rankCandidates(items)
	if ranked[0].Sharpness != 100 || ranked[1].Sharpness != 50 || ranked[2].SeamMismatch != 0.5 {
		t.Fatalf("unexpected ranking: %+v", ranked)
	}
	wantScore := 0.55*0.1 + 0.15*(1-1)
	if math.Abs(ranked[0].score-wantScore) > 1e-12 {
		t.Fatalf("best score = %v, want %v", ranked[0].score, wantScore)
	}

	tied := []candidate{{SeamMismatch: 0.2, Sharpness: 50}, {SeamMismatch: 0.2, Sharpness: 50}}
	ranked = rankCandidates(tied)
	if math.Abs(ranked[0].score-0.55*0.2) > 1e-12 || math.Abs(ranked[1].score-0.55*0.2) > 1e-12 {
		t.Fatalf("equal sharpness affected scores: %+v", ranked)
	}
}

func TestLibraryRandomFailureRollsBack(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc.random = failingReader{}
	if _, err := svc.Create(validPhotoPaths(t, 3)); err == nil {
		t.Fatal("expected random-source failure")
	}
	if len(svc.List()) != 0 {
		t.Fatal("random failure persisted metadata")
	}
	assertNoPNGs(t, svc.dir)
}

func TestLibraryRetriesDuplicateID(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first, err := svc.Create(validPhotoPaths(t, 3))
	if err != nil {
		t.Fatal(err)
	}
	existing, err := hex.DecodeString(first.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	fresh := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24}
	svc.random = io.MultiReader(bytes.NewReader(existing), bytes.NewReader(fresh))
	second, err := svc.Create(validPhotoPaths(t, 3))
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range second.Items {
		for _, old := range first.Items {
			if item.ID == old.ID {
				t.Fatalf("duplicate ID %q", item.ID)
			}
		}
	}
}

func TestStagingDirectoryIsInsideTextureDataDirectory(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	stage, err := svc.NewStagingDirectory()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(stage)
	if filepath.Dir(stage) != filepath.Join(svc.dir, "staging") {
		t.Fatalf("staging directory = %q, want beneath %q", stage, svc.dir)
	}
}

func TestLibraryManifestFailureRollsBackPNGs(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc.rename = func(_, _ string) error { return errors.New("injected rename failure") }
	if _, err := svc.Create(validPhotoPaths(t, 3)); err == nil {
		t.Fatal("expected manifest failure")
	}
	if len(svc.List()) != 0 {
		t.Fatal("manifest failure changed public metadata")
	}
	assertNoPNGs(t, svc.dir)
}

func TestLibraryPartialWriteFailureRemovesCurrentAndEarlierPNGs(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	svc.writeFile = func(path string, data []byte, perm os.FileMode) error {
		calls++
		if calls == 2 {
			if err := os.WriteFile(path, data[:32], perm); err != nil {
				t.Fatal(err)
			}
			return errors.New("injected partial write")
		}
		return os.WriteFile(path, data, perm)
	}
	if _, err := svc.Create(validPhotoPaths(t, 3)); err == nil {
		t.Fatal("expected partial write failure")
	}
	assertNoPNGs(t, svc.dir)
}

func TestNewServiceRejectsMalformedMetadata(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "textures.json"), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewService(dir); err == nil {
		t.Fatal("expected malformed metadata error")
	}
}

func TestTilePathReturnsStorageErrors(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	batch, err := svc.Create(validPhotoPaths(t, 3))
	if err != nil {
		t.Fatal(err)
	}
	svc.stat = func(string) (os.FileInfo, error) { return nil, os.ErrPermission }
	if _, err := svc.TilePath(batch.Items[0].ID); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("stat error = %v, want storage failure rather than 404", err)
	}
}

func TestNewServiceSkipsMetadataWithMissingPNG(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewService(dir)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := svc.Create(validPhotoPaths(t, 3))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, batch.Items[0].ID+".png")); err != nil {
		t.Fatal(err)
	}
	reopened, err := NewService(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.List()) != 2 {
		t.Fatalf("reloaded %d items, want 2", len(reopened.List()))
	}
}

func TestNewServiceReturnsNonMissingStatErrors(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewService(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(validPhotoPaths(t, 3)); err != nil {
		t.Fatal(err)
	}
	_, err = newServiceWithStat(dir, func(string) (os.FileInfo, error) { return nil, os.ErrPermission })
	if !errors.Is(err, os.ErrPermission) {
		t.Fatalf("reload error = %v, want permission failure", err)
	}
}

func TestDeleteFileFailureIsCommittedWithoutPublicMetadata(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	batch, err := svc.Create(validPhotoPaths(t, 3))
	if err != nil {
		t.Fatal(err)
	}
	svc.remove = func(string) error { return errors.New("injected remove failure") }
	if err := svc.Delete(batch.Items[0].ID); err != nil {
		t.Fatalf("committed metadata removal returned an error: %v", err)
	}
	if _, err := svc.Get(batch.Items[0].ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("failed delete left public metadata: %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("injected random failure") }

func validPhotoPaths(t *testing.T, count int) []string {
	t.Helper()
	paths := make([]string, count)
	for i := range paths {
		paths[i] = writePNG(t, "valid.png", patternedImage(80+i, 72))
	}
	return paths
}

func colorNRGBA(value uint8) color.NRGBA {
	return color.NRGBA{R: value, G: value, B: value, A: 255}
}

func assertNoPNGs(t *testing.T, dir string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "*.png"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("unexpected PNG files: %v", matches)
	}
}
