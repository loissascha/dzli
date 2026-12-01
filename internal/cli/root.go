// Package cli wires commands to application services.
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/connect"
	"github.com/loissascha/dzli/internal/server"
	"github.com/loissascha/dzli/internal/steam"
	"github.com/loissascha/dzli/internal/tui"
	"github.com/spf13/cobra"
)

type app struct{ dir string }

func New(version string) *cobra.Command {
	a := &app{}
	root := &cobra.Command{
		Use: "dzli", Short: "Prepare mods and connect to DayZ servers on Linux",
		Version: version, SilenceUsage: true, SilenceErrors: true,
	}
	root.SetOut(os.Stdout)
	root.SetErr(os.Stderr)
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().StringVar(&a.dir, "config-dir", "", "Configuration directory (default: $XDG_CONFIG_HOME/dzli or ~/.config/dzli)")
	root.AddCommand(
		&cobra.Command{
			Use: "setup", Aliases: []string{"init"}, Short: "Discover native Steam and configure DayZ",
			Args: cobra.NoArgs, RunE: a.locked(func(cmd *cobra.Command, _ []string) error {
				_, err := a.setup(cmd.Context())
				return err
			}),
		},
		a.connectCommand(), a.favoritesCommand(), a.doctorCommand(),
	)
	return root
}

func (a *app) locked(run func(*cobra.Command, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		var err error
		if a.dir == "" {
			a.dir, err = config.Directory()
		} else {
			a.dir, err = filepath.Abs(a.dir)
		}
		if err != nil {
			return err
		}
		release, err := config.Lock(a.dir)
		if err != nil {
			return err
		}
		defer release()
		return run(cmd, args)
	}
}

func (a *app) ensureConfig(ctx context.Context) (config.Config, error) {
	c, err := config.Load(a.dir)
	if errors.Is(err, os.ErrNotExist) {
		if !tui.Interactive() {
			return c, fmt.Errorf("configuration missing; run dzli setup in an interactive terminal")
		}
		fmt.Println("First run: let's configure dzli before connecting.")
		return a.setup(ctx)
	}
	if err != nil {
		return c, fmt.Errorf("%w; inspect %s or run dzli setup", err, filepath.Join(a.dir, "config.toml"))
	}
	return c, nil
}

func (a *app) connectCommand() *cobra.Command {
	var queryPort int
	var favorite bool
	var wait time.Duration
	cmd := &cobra.Command{
		Use: "connect <host:game-port>", Short: "Prepare required mods and launch DayZ",
		Args: cobra.ExactArgs(1),
		RunE: a.locked(func(cmd *cobra.Command, args []string) error {
			target, err := server.NewTarget(args[0], queryPort)
			if err != nil {
				return err
			}
			if wait <= 0 {
				return fmt.Errorf("--wait-timeout must be positive")
			}
			if err := steam.RequireLinux(); err != nil {
				return err
			}
			// Capture and save the user's name before setup or any network work.
			if favorite {
				if err := a.addFavorite(cmd.Context(), target, ""); err != nil {
					return err
				}
			}
			return a.connect(cmd.Context(), target, wait)
		}),
	}
	cmd.Flags().IntVar(&queryPort, "query-port", 0, "Server's UDP query port (required)")
	cmd.Flags().BoolVar(&favorite, "favorite", false, "Ask for a name and save this server before connecting")
	cmd.Flags().DurationVar(&wait, "wait-timeout", 30*time.Minute, "Maximum time to wait for Steam downloads")
	_ = cmd.MarkFlagRequired("query-port")
	return cmd
}

func (a *app) connect(ctx context.Context, target server.Target, wait time.Duration) error {
	if err := steam.RequireLinux(); err != nil {
		return err
	}
	c, err := a.ensureConfig(ctx)
	if err != nil {
		return err
	}
	if !steam.IsRoot(c.SteamRoot) {
		return fmt.Errorf("Steam root is unavailable; run dzli setup")
	}
	if err := steam.ValidateExecutable(c.SteamExe); err != nil {
		return err
	}
	client := steam.Client{Executable: c.SteamExe, Output: os.Stderr}
	ui := tui.Console{Out: os.Stdout}
	ui.Status("Keep native Steam running and online, with Workshop downloads enabled.")
	runner := connect.New(client, ui)
	runner.WaitLimit = wait
	return runner.Connect(ctx, c, target)
}
