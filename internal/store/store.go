package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gsolski/postie/internal/model"
)

const (
	collectionsDir = "collections"
	envsFile       = "environments.json"
	historyFile    = "history.json"
	maxHistory     = 200
)

// Store is a handle to postie's on-disk data directory.
type Store struct {
	dir string
}

// ResolveDir determines the data directory using, in order of precedence:
// an explicit override, the POSTIE_DIR environment variable, then the user's
// OS config directory (~/.config/postie on Linux/macOS).
func ResolveDir(override string) (string, error) {
	if override != "" {
		return override, nil
	}
	if env := os.Getenv("POSTIE_DIR"); env != "" {
		return env, nil
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve config dir: %w", err)
	}
	return filepath.Join(cfg, "postie"), nil
}

// Open prepares the store directory structure, creating it if necessary.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, collectionsDir), 0o755); err != nil {
		return nil, fmt.Errorf("create store dir: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Dir returns the resolved data directory.
func (s *Store) Dir() string { return s.dir }

// ListCollections loads every collection from disk, sorted by name.
func (s *Store) ListCollections() ([]*model.Collection, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, collectionsDir))
	if err != nil {
		return nil, fmt.Errorf("read collections: %w", err)
	}
	var cols []*model.Collection
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		c, err := s.loadCollection(e.Name())
		if err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	sort.Slice(cols, func(i, j int) bool { return cols[i].Name < cols[j].Name })
	return cols, nil
}

func (s *Store) loadCollection(file string) (*model.Collection, error) {
	var c model.Collection
	if err := readJSON(filepath.Join(s.dir, collectionsDir, file), &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// SaveCollection writes a collection, deriving its filename from the name.
func (s *Store) SaveCollection(c *model.Collection) error {
	path := filepath.Join(s.dir, collectionsDir, slug(c.Name)+".json")
	return writeJSON(path, c)
}

// DeleteCollection removes a collection file by name.
func (s *Store) DeleteCollection(name string) error {
	path := filepath.Join(s.dir, collectionsDir, slug(name)+".json")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete collection: %w", err)
	}
	return nil
}

// LoadEnvironments returns all saved environments (empty slice if none).
func (s *Store) LoadEnvironments() ([]*model.Environment, error) {
	path := filepath.Join(s.dir, envsFile)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return []*model.Environment{}, nil
	}
	var envs []*model.Environment
	if err := readJSON(path, &envs); err != nil {
		return nil, err
	}
	return envs, nil
}

// SaveEnvironments persists the full set of environments.
func (s *Store) SaveEnvironments(envs []*model.Environment) error {
	return writeJSON(filepath.Join(s.dir, envsFile), envs)
}

// LoadHistory returns the request history, newest first.
func (s *Store) LoadHistory() ([]*model.HistoryEntry, error) {
	path := filepath.Join(s.dir, historyFile)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return []*model.HistoryEntry{}, nil
	}
	var h []*model.HistoryEntry
	if err := readJSON(path, &h); err != nil {
		return nil, err
	}
	return h, nil
}

// AppendHistory prepends an entry and trims the log to a fixed maximum.
func (s *Store) AppendHistory(entry *model.HistoryEntry) error {
	h, err := s.LoadHistory()
	if err != nil {
		return err
	}
	h = append([]*model.HistoryEntry{entry}, h...)
	if len(h) > maxHistory {
		h = h[:maxHistory]
	}
	return writeJSON(filepath.Join(s.dir, historyFile), h)
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	return nil
}

// writeJSON marshals v and writes it atomically: a temp file in the same
// directory is synced and renamed over the destination.
func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename temp: %w", err)
	}
	return nil
}

func slug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteRune('-')
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "collection"
	}
	return s
}
