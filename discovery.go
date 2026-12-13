package dzli

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/loissascha/dzli/internal/connect"
	"github.com/loissascha/dzli/internal/steam"
)

// Discovery lists native Steam candidates. Paths may also be entered manually.
type Discovery struct {
	Roots    []string
	SteamExe string
}

// Discover finds native Steam roots and the steam executable on PATH without
// requiring a saved configuration.
func (c *Client) Discover() Discovery {
	exe, err := exec.LookPath("steam")
	if err != nil {
		exe = ""
	}
	roots := slices.DeleteFunc(steam.Roots(), func(root string) bool { return ValidateSteamRoot(root) != nil })
	return Discovery{Roots: roots, SteamExe: exe}
}

func resolveRoot(root string) (string, error) {
	if root == "" {
		return "", fmt.Errorf("Steam root is required")
	}
	path, err := ExpandPath(root)
	if err != nil {
		return "", fmt.Errorf("Steam root: %w", err)
	}
	return path, ValidateSteamRoot(path)
}

// SteamLibraries lists the selected root and mounted libraries known to Steam.
func SteamLibraries(root string) ([]string, error) {
	path, err := resolveRoot(root)
	if err != nil {
		return nil, err
	}
	return steam.Libraries(path)
}

// DayZLibraries returns usable DayZ installations for a selected Steam root.
func DayZLibraries(root string) ([]string, error) {
	path, err := resolveRoot(root)
	if err != nil {
		return nil, err
	}
	return steam.DayZLibraries(path)
}

func RequireLinux() error { return steam.RequireLinux() }

// ExpandPath resolves ~, relative paths and symlinks for setup.
func ExpandPath(path string) (string, error) { return steam.ExpandPath(path) }

func ValidateSteamRoot(path string) error {
	if strings.Contains(path, "/.var/app/com.valvesoftware.Steam/") {
		return fmt.Errorf("Flatpak Steam is not supported in this release")
	}
	if !steam.IsRoot(path) {
		return fmt.Errorf("missing steamapps directory at %s", path)
	}
	return nil
}

func ValidateSteamExecutable(path string) error { return steam.ValidateExecutable(path) }

// GameDir resolves a library to the installed game directory.
func GameDir(library string) (string, error) { return steam.GameDir(library) }

// Diagnostics contains independent local checks. If Config fails, the
// installation checks are skipped.
type Diagnostics struct {
	Runtime, Config, SteamRoot, SteamExe, Library, Metadata error
	GameDir                                                 string
	WorkshopManifests                                       []string
}

func (c *Client) Doctor() Diagnostics {
	cfg, err := c.Config()
	d := Diagnostics{Runtime: RequireLinux(), Config: err}
	if err != nil {
		return d
	}
	d.SteamRoot = ValidateSteamRoot(cfg.SteamRoot)
	d.SteamExe = ValidateSteamExecutable(cfg.SteamExe)
	d.GameDir, d.Library = GameDir(cfg.Library)
	libraries, err := connect.Libraries(cfg)
	d.Metadata = err
	for _, library := range libraries {
		d.WorkshopManifests = append(d.WorkshopManifests, filepath.Join(library, "steamapps", "workshop", "appworkshop_"+steam.AppID+".acf"))
	}
	return d
}
