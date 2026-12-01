package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"charm.land/huh/v2"
	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/steam"
	"github.com/loissascha/dzli/internal/tui"
)

func (a *app) setup(ctx context.Context) (config.Config, error) {
	var c config.Config
	if err := steam.RequireLinux(); err != nil {
		return c, err
	}
	if err := tui.RequireTerminal(); err != nil {
		return c, err
	}
	old, err := config.Load(a.dir)
	if err == nil {
		c = old
	} else if !errors.Is(err, os.ErrNotExist) {
		ok, promptErr := tui.Confirm(ctx, fmt.Sprintf("Existing configuration could not be loaded (%s). Replace it?", err))
		if promptErr != nil {
			return c, promptErr
		}
		if !ok {
			return c, context.Canceled
		}
	}
	c.Version = 1
	roots := steam.Roots()
	c.SteamRoot, err = choosePath(ctx, "Native Steam installation", roots, c.SteamRoot, func(s string) error {
		path, err := steam.ExpandPath(s)
		if err != nil {
			return err
		}
		if strings.Contains(path, "/.var/app/com.valvesoftware.Steam/") {
			return fmt.Errorf("Flatpak Steam is not supported in this release")
		}
		if !steam.IsRoot(path) {
			return fmt.Errorf("select the Steam root containing steamapps")
		}
		return nil
	})
	if err != nil {
		return c, err
	}
	if c.SteamExe == "" {
		if executable, err := exec.LookPath("steam"); err == nil {
			c.SteamExe = executable
		}
	}
	if err := tui.Input(ctx, "Native Steam executable", &c.SteamExe, func(s string) error {
		path, err := steam.ExpandPath(s)
		if err != nil {
			return err
		}
		return steam.ValidateExecutable(path)
	}); err != nil {
		return c, err
	}
	c.SteamExe, err = steam.ExpandPath(c.SteamExe)
	if err != nil {
		return c, err
	}
	libraries, err := steam.DayZLibraries(c.SteamRoot)
	if err != nil {
		return c, err
	}
	c.Library, err = choosePath(ctx, "Steam library containing DayZ", libraries, c.Library, func(s string) error {
		path, err := steam.ExpandPath(s)
		if err != nil {
			return err
		}
		_, err = steam.GameDir(path)
		return err
	})
	if err != nil {
		return c, err
	}
	if err := tui.Input(ctx, "DayZ player/profile name", &c.Profile, func(s string) error {
		test := c
		test.Profile = s
		return test.Validate()
	}); err != nil {
		return c, err
	}
	c.Profile = strings.TrimSpace(c.Profile)
	if err := config.Save(a.dir, c); err != nil {
		return c, err
	}
	fmt.Printf("Saved %s\n", filepath.Join(a.dir, "config.toml"))
	fmt.Println("In Steam, enable Proton for DayZ and install the Proton BattlEye Runtime.")
	fmt.Println("Launch DayZ once through Steam; choose the DayZ client rather than the launcher.")
	fmt.Println("Then keep Steam running and online when using dzli.")
	return c, nil
}

func choosePath(ctx context.Context, title string, candidates []string, current string, validate func(string) error) (string, error) {
	var options []huh.Option[string]
	seen := map[string]bool{}
	for _, path := range append([]string{current}, candidates...) {
		if path == "" || seen[path] {
			continue
		}
		if validate(path) != nil {
			continue
		}
		options = append(options, huh.NewOption(path, path))
		seen[path] = true
	}
	value := current
	if len(options) > 0 {
		options = append(options, huh.NewOption("Enter a different path…", "manual"))
		if err := tui.Select(ctx, title, options, &value); err != nil {
			return "", err
		}
	} else {
		value = "manual"
	}
	if value == "manual" {
		value = current
		if err := tui.Input(ctx, title+" path", &value, validate); err != nil {
			return "", err
		}
	}
	if err := validate(value); err != nil {
		return "", err
	}
	return steam.ExpandPath(value)
}
