package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"charm.land/huh/v2"
	"github.com/loissascha/dzli"
	"github.com/loissascha/dzli/internal/steam"
	"github.com/loissascha/dzli/internal/tui"
)

func (a *app) setup(ctx context.Context) error {
	var c dzli.SetupOptions
	if err := dzli.RequireSupportedPlatform(); err != nil {
		return err
	}
	if err := tui.RequireTerminal(); err != nil {
		return err
	}
	old, err := a.client.Config()
	if err == nil {
		c = dzli.SetupOptions{SteamRoot: old.SteamRoot, SteamExe: old.SteamExe, Library: old.Library, Profile: old.Profile}
	} else if !errors.Is(err, os.ErrNotExist) {
		ok, promptErr := tui.Confirm(ctx, fmt.Sprintf("Existing configuration could not be loaded (%s). Replace it?", err))
		if promptErr != nil {
			return promptErr
		}
		c.ReplaceInvalid = true
		if !ok {
			return context.Canceled
		}
	}
	discovery := a.client.Discover()
	c.SteamRoot, err = choosePath(ctx, "Native Steam installation", discovery.Roots, c.SteamRoot, func(s string) error {
		path, err := dzli.ExpandPath(s)
		if err != nil {
			return err
		}
		return dzli.ValidateSteamRoot(path)
	})
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" && !steam.SamePath(old.SteamRoot, c.SteamRoot) {
		c.SteamExe, c.Library = "", ""
	}
	if c.SteamExe == "" {
		c.SteamExe = steam.Executable(c.SteamRoot)
	}
	if err := tui.Input(ctx, "Native Steam executable", &c.SteamExe, func(s string) error {
		path, err := dzli.ExpandPath(s)
		if err != nil {
			return err
		}
		return dzli.ValidateSteamExecutable(path)
	}); err != nil {
		return err
	}
	libraries, err := dzli.DayZLibraries(c.SteamRoot)
	if err != nil {
		return err
	}
	c.Library, err = choosePath(ctx, "Steam library containing DayZ", libraries, c.Library, func(s string) error {
		path, err := dzli.ExpandPath(s)
		if err != nil {
			return err
		}
		_, err = dzli.GameDir(path)
		return err
	})
	if err != nil {
		return err
	}
	if err := tui.Input(ctx, "DayZ player/profile name", &c.Profile, dzli.ValidateProfile); err != nil {
		return err
	}
	if err := a.client.Setup(c); err != nil {
		return err
	}
	fmt.Printf("Saved %s\n", filepath.Join(a.client.ConfigDir(), "config.toml"))
	if runtime.GOOS == "linux" {
		fmt.Println("In Steam, enable Proton for DayZ and install the Proton BattlEye Runtime.")
	}
	fmt.Println("Launch DayZ once through Steam; choose the DayZ client rather than the launcher.")
	fmt.Println("Then keep Steam running and online when using dzli.")
	return nil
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
	return dzli.ExpandPath(value)
}
