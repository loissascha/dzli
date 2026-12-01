// Package favorites persists user-named servers, including both ports.
package favorites

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/server"
)

type Entry struct {
	Name string `json:"name"`
	server.Target
}

type document struct {
	Version int     `json:"version"`
	Servers []Entry `json:"servers"`
}

func Load(dir string) ([]Entry, error) {
	data, err := os.ReadFile(filepath.Join(dir, "favorites.json"))
	if errors.Is(err, os.ErrNotExist) {
		return []Entry{}, nil
	}
	if err != nil {
		return nil, err
	}
	var d document
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("read favorites: %w", err)
	}
	if d.Version != 1 {
		return nil, fmt.Errorf("unsupported favorites version %d", d.Version)
	}
	seen := map[string]bool{}
	for _, e := range d.Servers {
		t, err := server.NewTarget(e.Address, int(e.QueryPort))
		if err != nil {
			return nil, fmt.Errorf("invalid favorite %q: %w", e.Name, err)
		}
		if t.Address != e.Address || seen[e.Address] {
			return nil, fmt.Errorf("duplicate or noncanonical favorite %q", e.Address)
		}
		if err := ValidateName(e.Name); err != nil {
			return nil, err
		}
		seen[e.Address] = true
	}
	return d.Servers, nil
}

func ValidateName(name string) error {
	if strings.TrimSpace(name) == "" || len(name) > 160 || server.CleanText(name) != name {
		return fmt.Errorf("server name must be 1–160 bytes and contain no control characters")
	}
	return nil
}

// Save requires the caller to hold config.Lock.
func Save(dir string, entries []Entry) error {
	data, err := json.MarshalIndent(document{1, entries}, "", "  ")
	if err != nil {
		return err
	}
	return config.AtomicWrite(filepath.Join(dir, "favorites.json"), append(data, '\n'))
}

func Upsert(entries []Entry, e Entry) []Entry {
	for i := range entries {
		if entries[i].Address == e.Address {
			entries[i] = e
			return entries
		}
	}
	return append(entries, e)
}
