package dzli

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/loissascha/dzli/internal/connect"
	"github.com/loissascha/dzli/internal/steam"
)

// Discovery lists native Steam candidates. Paths may also be entered manually.
type Discovery struct {
	Roots    []string
	SteamExe string
}

func (c *Client) Discover() Discovery {
	exe, err := exec.LookPath("steam")
	if err != nil {
		exe = ""
	}
	return Discovery{Roots: steam.Roots(), SteamExe: exe}
}

// DayZLibraries returns usable DayZ installations for a selected Steam root.
func DayZLibraries(root string) ([]string, error) { return steam.DayZLibraries(root) }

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
