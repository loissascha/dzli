// Package config owns versioned user settings and atomic persistence.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Version   int    `toml:"version"`
	SteamRoot string `toml:"steam_root"`
	SteamExe  string `toml:"steam_executable"`
	Library   string `toml:"dayz_library"`
	Profile   string `toml:"profile_name"`
}

func Directory() (string, error) {
	if runtime.GOOS == "windows" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		if !filepath.IsAbs(base) {
			return "", fmt.Errorf("APPDATA must be absolute")
		}
		return filepath.Join(base, "dzli"), nil
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	if !filepath.IsAbs(base) {
		return "", fmt.Errorf("XDG_CONFIG_HOME must be absolute")
	}
	return filepath.Join(base, "dzli"), nil
}

func Load(dir string) (Config, error) {
	var c Config
	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		return c, err
	}
	if err = toml.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("read config.toml: %w", err)
	}
	return c, c.Validate()
}

func (c Config) Validate() error {
	if c.Version != 1 {
		return fmt.Errorf("unsupported config version %d (expected 1)", c.Version)
	}
	for _, p := range []string{c.SteamRoot, c.SteamExe, c.Library} {
		if !filepath.IsAbs(p) {
			return fmt.Errorf("Steam and library paths must be absolute")
		}
	}
	return ValidateProfile(c.Profile)
}

func ValidateProfile(name string) error {
	if strings.TrimSpace(name) == "" || strings.ContainsAny(name, "\"\r\n\x00") {
		return fmt.Errorf("profile_name must be nonempty and contain no quotes or line breaks")
	}
	return nil
}

func Save(dir string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	data, err := toml.Marshal(c)
	if err != nil {
		return err
	}
	return AtomicWrite(filepath.Join(dir, "config.toml"), data)
}

func AtomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".dzli-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return replaceFile(f.Name(), path)
}

var ErrBusy = errors.New("another dzli session is active")

// Lock serializes dzli sessions, including read-modify-write favorites updates
// and mod staging. The OS releases the advisory lock after a crash.
func Lock(dir string) (func(), error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(f); err != nil {
		f.Close()
		if errors.Is(err, ErrBusy) {
			return nil, ErrBusy
		}
		return nil, fmt.Errorf("lock dzli directory: %w", err)
	}
	return func() {
		unlockFile(f)
		_ = f.Close()
	}, nil
}
