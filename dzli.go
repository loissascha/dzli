// Package dzli provides the DayZ server queries, shared settings, favorites
// and Steam launch workflow used by the dzli command.
package dzli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/favorites"
	"github.com/loissascha/dzli/internal/server"
)

// Client reads current state on each call. It may be shared by goroutines
// and holds no resources between calls. Construct one with Open.
type Client struct{ dir string }

type Options struct {
	ConfigDir string // Empty uses the CLI's platform default.
}

// Open resolves the default directory without requiring setup or Steam.
func Open() (*Client, error) { return OpenWithOptions(Options{}) }

// OpenWithOptions accepts the same directory override as --config-dir.
func OpenWithOptions(opts Options) (*Client, error) {
	dir := opts.ConfigDir
	var err error
	if dir == "" {
		dir, err = config.Directory()
	} else {
		dir, err = filepath.Abs(dir)
	}
	if err != nil {
		return nil, err
	}
	return &Client{dir: dir}, nil
}

func (c *Client) ConfigDir() string { return c.dir }

// ErrBusy indicates another mutation or connection holds the directory lock.
var ErrBusy = config.ErrBusy

// Config contains the Steam paths and player profile shared with the CLI.
type Config = config.Config

// Config returns an error matching os.ErrNotExist before first setup.
func (c *Client) Config() (Config, error) { return config.Load(c.dir) }

// SaveConfig writes the complete configuration. A zero version defaults to 1.
// Invalid existing settings must be explicitly replaced with ReplaceConfig.
func (c *Client) SaveConfig(cfg Config) error {
	return c.saveConfig(cfg, false)
}

// ReplaceConfig allows recovery after the user agrees to discard invalid settings.
func (c *Client) ReplaceConfig(cfg Config) error {
	return c.saveConfig(cfg, true)
}

func (c *Client) saveConfig(cfg Config, replace bool) error {
	release, err := config.Lock(c.dir)
	if err != nil {
		return err
	}
	defer release()
	if !replace {
		if _, err := c.Config(); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	return config.Save(c.dir, cfg)
}

// Target pairs a game address with its explicit UDP query port.
type Target = server.Target

// NewTarget validates and normalizes a host:game-port and query port.
func NewTarget(address string, queryPort int) (Target, error) {
	return server.NewTarget(address, queryPort)
}

// Favorite is a user-named target, identified by its game address.
type Favorite = favorites.Entry

func ValidateFavoriteName(name string) error { return favorites.ValidateName(name) }

// Favorites returns a fresh, ordered list, empty before the first save.
func (c *Client) Favorites() ([]Favorite, error) { return favorites.Load(c.dir) }

func (c *Client) editFavorites(edit func([]Favorite) ([]Favorite, error)) error {
	release, err := config.Lock(c.dir)
	if err != nil {
		return err
	}
	defer release()
	entries, err := c.Favorites()
	if err != nil {
		return err
	}
	entries, err = edit(entries)
	if err != nil {
		return err
	}
	return favorites.Save(c.dir, entries)
}

// AddFavorite updates the name and query port in place for an existing address.
func (c *Client) AddFavorite(f Favorite) error {
	target, err := NewTarget(f.Address, int(f.QueryPort))
	if err != nil {
		return err
	}
	f.Target = target
	f.Name = strings.TrimSpace(f.Name)
	if err := ValidateFavoriteName(f.Name); err != nil {
		return err
	}
	return c.editFavorites(func(entries []Favorite) ([]Favorite, error) {
		return favorites.Upsert(entries, f), nil
	})
}

var ErrFavoriteNotFound = errors.New("favorite not found")

// RemoveFavorite removes only the given host:game-port.
func (c *Client) RemoveFavorite(address string) error {
	address, err := NormalizeAddress(address)
	if err != nil {
		return err
	}
	return c.editFavorites(func(entries []Favorite) ([]Favorite, error) {
		for i, entry := range entries {
			if entry.Address == address {
				return append(entries[:i], entries[i+1:]...), nil
			}
		}
		return nil, fmt.Errorf("%w: %s", ErrFavoriteNotFound, address)
	})
}

// NormalizeAddress validates a game address for favorite lookup.
func NormalizeAddress(address string) (string, error) {
	return server.NormalizeAddress(address)
}

// ServerInfo contains server-reported player counts.
type ServerInfo = server.Info

// Mod contains a Workshop ID and the server's display name.
type Mod = server.Mod

// QueryInfo requests player counts directly, without local setup.
func (c *Client) QueryInfo(ctx context.Context, target Target) (ServerInfo, error) {
	t, err := NewTarget(target.Address, int(target.QueryPort))
	if err != nil {
		return ServerInfo{}, err
	}
	return server.QueryInfo(ctx, t.QueryAddress())
}

// QueryMods returns the ordered loadout. Missing metadata is an error.
func (c *Client) QueryMods(ctx context.Context, target Target) ([]Mod, error) {
	t, err := NewTarget(target.Address, int(target.QueryPort))
	if err != nil {
		return nil, err
	}
	return server.QueryMods(ctx, t.QueryAddress())
}
