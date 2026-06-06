package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"upsolve/internal/model"
)

// DataPath returns the location of the on-disk JSON store.
// Override with the UPSOLVE_DATA environment variable.
func DataPath() (string, error) {
	if p := os.Getenv("UPSOLVE_DATA"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".upsolve", "data.json"), nil
}

// Load reads the database from disk, returning an empty DB if the
// file does not yet exist. The data-file path is returned alongside
// so callers can write back to the same location.
func Load() (*model.DB, string, error) {
	path, err := DataPath()
	if err != nil {
		return nil, "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &model.DB{NextID: 1, Questions: []*model.Question{}}, path, nil
	}
	if err != nil {
		return nil, "", err
	}
	db := &model.DB{}
	if err := json.Unmarshal(data, db); err != nil {
		return nil, "", fmt.Errorf("parsing %s: %w", path, err)
	}
	if db.NextID == 0 {
		db.NextID = 1
		for _, q := range db.Questions {
			if q.ID >= db.NextID {
				db.NextID = q.ID + 1
			}
		}
	}
	return db, path, nil
}

// Save writes db to path atomically (write-temp + rename).
func Save(db *model.DB, path string) error {
	tmp := path + ".tmp"
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
