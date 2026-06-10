package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// JSONStore is a file-backed Store. It holds the catalogue in memory and
// rewrites the entire file atomically on every mutation (tempfile + rename).
// Suitable for the POC scale (~100 APIs); not for concurrent writers across
// processes.
type JSONStore struct {
	path string
	mu   sync.RWMutex
	data map[string]API
}

// NewJSONStore opens (or creates) the file at path and loads its contents.
// A missing or empty file produces an empty in-memory map without error.
func NewJSONStore(path string) (*JSONStore, error) {
	s := &JSONStore{
		path: path,
		data: map[string]API{},
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *JSONStore) load() error {
	f, err := os.Open(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("open %s: %w", s.path, err)
	}
	defer f.Close()
	raw, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("read %s: %w", s.path, err)
	}
	if len(raw) == 0 {
		return nil
	}
	var list []API
	if err := json.Unmarshal(raw, &list); err != nil {
		return fmt.Errorf("parse %s: %w", s.path, err)
	}
	for _, a := range list {
		s.data[a.ID] = a
	}
	return nil
}

// writeLocked persists the current in-memory map. Caller must hold s.mu.
func (s *JSONStore) writeLocked() error {
	list := make([]API, 0, len(s.data))
	for _, a := range s.data {
		list = append(list, a)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt < list[j].CreatedAt
	})
	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal catalogue: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("mkdir parent: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".catalog-*.json")
	if err != nil {
		return fmt.Errorf("tempfile: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write tempfile: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close tempfile: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("rename into place: %w", err)
	}
	return nil
}

func (s *JSONStore) List(ctx context.Context) ([]API, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]API, 0, len(s.data))
	for _, a := range s.data {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt < out[j].CreatedAt
	})
	return out, nil
}

func (s *JSONStore) Get(ctx context.Context, id string) (*API, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.data[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := a
	return &cp, nil
}

func (s *JSONStore) Create(ctx context.Context, api API) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[api.ID]; ok {
		return ErrDuplicate
	}
	s.data[api.ID] = api
	return s.writeLocked()
}

func (s *JSONStore) Update(ctx context.Context, api API) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[api.ID]; !ok {
		return ErrNotFound
	}
	s.data[api.ID] = api
	return s.writeLocked()
}

func (s *JSONStore) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[id]; !ok {
		return ErrNotFound
	}
	delete(s.data, id)
	return s.writeLocked()
}
