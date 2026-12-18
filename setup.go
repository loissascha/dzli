package dzli

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/steam"
)

// IsConfigured checks the saved settings, not the current availability of Steam.
// Only missing settings return false, nil. Use Doctor to check the installation.
func (c *Client) IsConfigured() (bool, error) {
	_, err := c.Config()
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// SetupOptions overrides saved settings. On first use Profile is required and
// omitted paths are discovered. A changed root triggers fresh library discovery
// unless Library is supplied explicitly.
type SetupOptions struct {
	SteamRoot string
	SteamExe  string
	Library   string
	Profile   string
	// ReplaceInvalid permits replacing unreadable or invalid settings after
	// the user explicitly agrees to discard them.
	ReplaceInvalid bool
}

// SelectionError identifies a path Setup could not determine automatically.
// Field is "SteamRoot", "SteamExe", or "Library". An empty Candidates list
// means the application should request a path manually.
type SelectionError struct {
	Field      string
	Candidates []string
}

func (e *SelectionError) Error() string {
	return fmt.Sprintf("select %s: found %d candidates", e.Field, len(e.Candidates))
}

func selectPath(field string, candidates []string) (string, error) {
	if len(candidates) != 1 {
		return "", &SelectionError{Field: field, Candidates: candidates}
	}
	return candidates[0], nil
}

// Setup discovers, normalizes and validates a native Steam installation and
// saves the profile atomically. It never prompts or starts Steam. If a choice
// is needed, use errors.As to retrieve *SelectionError and retry with that path.
func (c *Client) Setup(opts SetupOptions) error {
	if err := RequireSupportedPlatform(); err != nil {
		return err
	}
	release, err := config.Lock(c.dir)
	if err != nil {
		return err
	}
	defer release()
	cfg, err := c.Config()
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) && !opts.ReplaceInvalid {
			return err
		}
		cfg = Config{Version: 1}
	}
	cfg.Profile = cmp.Or(opts.Profile, cfg.Profile)
	if err := ValidateProfile(cfg.Profile); err != nil {
		return err
	}
	cfg.Profile = strings.TrimSpace(cfg.Profile)

	root := cmp.Or(opts.SteamRoot, cfg.SteamRoot)
	if root == "" {
		root, err = selectPath("SteamRoot", c.Discover().Roots)
		if err != nil {
			return err
		}
	}
	root, err = resolveRoot(root)
	if err != nil {
		return err
	}
	if !steam.SamePath(root, cfg.SteamRoot) {
		cfg.Library = ""
		if runtime.GOOS == "windows" {
			cfg.SteamExe = ""
		}
	}
	cfg.SteamRoot = root
	cfg.SteamExe = cmp.Or(opts.SteamExe, cfg.SteamExe)
	if cfg.SteamExe == "" {
		cfg.SteamExe = steam.Executable(root)
	}
	if cfg.SteamExe == "" {
		return &SelectionError{Field: "SteamExe"}
	}
	cfg.SteamExe, err = ExpandPath(cfg.SteamExe)
	if err != nil {
		return fmt.Errorf("Steam executable: %w", err)
	}
	if err := ValidateSteamExecutable(cfg.SteamExe); err != nil {
		return err
	}
	cfg.Library = cmp.Or(opts.Library, cfg.Library)
	if cfg.Library == "" {
		libraries, err := DayZLibraries(root)
		if err != nil {
			return err
		}
		cfg.Library, err = selectPath("Library", libraries)
		if err != nil {
			return err
		}
	}
	cfg.Library, err = ExpandPath(cfg.Library)
	if err != nil {
		return fmt.Errorf("DayZ library: %w", err)
	}
	if _, err := GameDir(cfg.Library); err != nil {
		return err
	}
	return config.Save(c.dir, cfg)
}

// ValidateProfile checks the player name independently of installation paths.
func ValidateProfile(name string) error { return config.ValidateProfile(name) }
