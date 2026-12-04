package texture

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

var ErrNotFound = errors.New("texture not found")

type Item struct {
	ID        string    `json:"id"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	TileURL   string    `json:"tile_url"`
	CreatedAt time.Time `json:"created_at"`
}

type Batch struct {
	Items         []Item `json:"items"`
	RecommendedID string `json:"recommended_id"`
}

// Service owns the local texture library. Expensive processing happens before
// the mutex is taken; only ID allocation and file/metadata changes are locked.
type Service struct {
	dir    string
	mu     sync.RWMutex
	items  []Item
	random io.Reader
	rename func(oldPath, newPath string) error
	remove func(string) error
}

func NewService(dir string) (*Service, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create texture directory: %w", err)
	}
	s := &Service{dir: dir, random: rand.Reader, rename: os.Rename, remove: os.Remove}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Service) Create(photoPaths []string) (Batch, error) {
	processed, err := processPhotos(photoPaths)
	if err != nil {
		return Batch{}, err
	}
	ranked := rankCandidates(processed)

	s.mu.Lock()
	defer s.mu.Unlock()
	createdAt := time.Now().UTC()
	items := make([]Item, 0, len(ranked))
	paths := make([]string, 0, len(ranked))
	for _, candidate := range ranked {
		id, err := s.newIDLocked(items)
		if err != nil {
			removeFiles(paths)
			return Batch{}, err
		}
		item := Item{
			ID: id, Width: candidateSize, Height: candidateSize,
			TileURL: "/api/v1/textures/" + id + "/tile", CreatedAt: createdAt,
		}
		path := filepath.Join(s.dir, id+".png")
		if err := os.WriteFile(path, candidate.PNG, 0o600); err != nil {
			removeFiles(paths)
			return Batch{}, fmt.Errorf("write texture PNG: %w", err)
		}
		paths = append(paths, path)
		items = append(items, item)
	}

	next := append([]Item(nil), items...)
	next = append(next, s.items...)
	if err := s.writeManifest(next); err != nil {
		removeFiles(paths)
		return Batch{}, err
	}
	s.items = next
	return Batch{Items: append([]Item(nil), items...), RecommendedID: items[0].ID}, nil
}

func (s *Service) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Item(nil), s.items...)
}

func (s *Service) Get(id string) (Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.items {
		if item.ID == id {
			return item, nil
		}
	}
	return Item{}, ErrNotFound
}

func (s *Service) TilePath(id string) (string, error) {
	if _, err := s.Get(id); err != nil {
		return "", err
	}
	path := filepath.Join(s.dir, id+".png")
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", ErrNotFound
	}
	return path, nil
}

func (s *Service) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	for i, item := range s.items {
		if item.ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return ErrNotFound
	}
	next := append([]Item(nil), s.items[:index]...)
	next = append(next, s.items[index+1:]...)
	if err := s.writeManifest(next); err != nil {
		return err
	}
	s.items = next
	if err := s.remove(filepath.Join(s.dir, id+".png")); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove texture PNG: %w", err)
	}
	return nil
}

func (s *Service) newIDLocked(added []Item) (string, error) {
	for attempts := 0; attempts < 100; attempts++ {
		bytes := make([]byte, 8)
		if _, err := io.ReadFull(s.random, bytes); err != nil {
			return "", fmt.Errorf("generate texture ID: %w", err)
		}
		id := hex.EncodeToString(bytes)
		unique := true
		for _, existing := range append(append([]Item(nil), s.items...), added...) {
			if existing.ID == id {
				unique = false
				break
			}
		}
		if unique {
			return id, nil
		}
	}
	return "", errors.New("generate texture ID: too many collisions")
}

func (s *Service) writeManifest(items []Item) error {
	file, err := os.CreateTemp(s.dir, ".textures-*.json")
	if err != nil {
		return fmt.Errorf("create texture metadata: %w", err)
	}
	temporary := file.Name()
	defer s.remove(temporary)
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(items); err != nil {
		_ = file.Close()
		return fmt.Errorf("encode texture metadata: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync texture metadata: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close texture metadata: %w", err)
	}
	if err := s.rename(temporary, filepath.Join(s.dir, "textures.json")); err != nil {
		return fmt.Errorf("replace texture metadata: %w", err)
	}
	return nil
}

func (s *Service) load() error {
	contents, err := os.ReadFile(filepath.Join(s.dir, "textures.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read texture metadata: %w", err)
	}
	var items []Item
	if err := json.Unmarshal(contents, &items); err != nil {
		return fmt.Errorf("parse texture metadata: %w", err)
	}
	for _, item := range items {
		id, err := hex.DecodeString(item.ID)
		if err != nil || len(id) != 8 || item.Width <= 0 || item.Height <= 0 || item.CreatedAt.IsZero() || item.TileURL != "/api/v1/textures/"+item.ID+"/tile" {
			return fmt.Errorf("parse texture metadata: invalid item %q", item.ID)
		}
		info, err := os.Stat(filepath.Join(s.dir, item.ID+".png"))
		if err != nil || !info.Mode().IsRegular() {
			log.Printf("skipping texture %s: PNG is missing", item.ID)
			continue
		}
		s.items = append(s.items, item)
	}
	return nil
}

func rankCandidates(items []candidate) []candidate {
	ranked := append([]candidate(nil), items...)
	minSharpness, maxSharpness := items[0].Sharpness, items[0].Sharpness
	for _, item := range items[1:] {
		minSharpness = min(minSharpness, item.Sharpness)
		maxSharpness = max(maxSharpness, item.Sharpness)
	}
	for i := range ranked {
		normalizedSharpness := 1.0
		if maxSharpness > minSharpness {
			normalizedSharpness = (ranked[i].Sharpness - minSharpness) / (maxSharpness - minSharpness)
		}
		ranked[i].score = 0.55*ranked[i].SeamMismatch + 0.30*ranked[i].GlareFraction + 0.15*(1-normalizedSharpness)
	}
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].score < ranked[j].score })
	return ranked
}

func removeFiles(paths []string) {
	for _, path := range paths {
		_ = os.Remove(path)
	}
}
