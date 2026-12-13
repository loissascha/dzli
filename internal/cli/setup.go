package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/huh/v2"
	"github.com/loissascha/dzli"
	"github.com/loissascha/dzli/internal/tui"
)

func (a *app) setup(ctx context.Context) (dzli.Config, error) {
	var c dzli.Config
	if err := dzli.RequireLinux(); err != nil {
		return c, err
	}
	if err := tui.RequireTerminal(); err != nil {
		return c, err
	}
	save := a.client.SaveConfig
	old, err := a.client.Config()
	if err == nil {
		c = old
	} else if !errors.Is(err, os.ErrNotExist) {
		ok, promptErr := tui.Confirm(ctx, fmt.Sprintf("Existing configuration could not be loaded (%s). Replace it?", err))
		if promptErr != nil {
			return c, promptErr
		}
		save = a.client.ReplaceConfig
		if !ok {
			return c, context.Canceled
		}
	}
	c.Version = 1
	discovery := a.client.Discover()
	c.SteamRoot, err = choosePath(ctx, "Native Steam installation", discovery.Roots, c.SteamRoot, func(s string) error {
		path, err := dzli.ExpandPath(s)
		if err != nil {
			return err
		}
		return dzli.ValidateSteamRoot(path)
	})
	if err != nil {
		return c, err
	}
	if c.SteamExe == "" {
		c.SteamExe = discovery.SteamExe
	}
	if err := tui.Input(ctx, "Native Steam executable", &c.SteamExe, func(s string) error {
		path, err := dzli.ExpandPath(s)
		if err != nil {
			return err
		}
		return dzli.ValidateSteamExecutable(path)
	}); err != nil {
		return c, err
	}
	c.SteamExe, err = dzli.ExpandPath(c.SteamExe)
	if err != nil {
		return c, err
	}
	libraries, err := dzli.DayZLibraries(c.SteamRoot)
	if err != nil {
		return c, err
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
	if err := save(c); err != nil {
		return c, err
	}
	fmt.Printf("Saved %s\n", filepath.Join(a.client.ConfigDir(), "config.toml"))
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
	return dzli.ExpandPath(value)
}
