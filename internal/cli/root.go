// Package cli wires commands to application services.
package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/loissascha/dzli"
	"github.com/loissascha/dzli/internal/tui"
	"github.com/spf13/cobra"
)

type app struct {
	dir    string
	client *dzli.Client
}

func New(version string) *cobra.Command {
	a := &app{}
	root := &cobra.Command{
		Use: "dzli", Short: "Prepare mods and connect to DayZ servers on Linux and Windows",
		Version: version, SilenceUsage: true, SilenceErrors: true,
	}
	root.SetOut(os.Stdout)
	root.SetErr(os.Stderr)
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().StringVar(&a.dir, "config-dir", "", `Configuration directory (default: $XDG_CONFIG_HOME/dzli or ~/.config/dzli; Windows: %APPDATA%\dzli)`)
	root.AddCommand(
		&cobra.Command{
			Use: "setup", Aliases: []string{"init"}, Short: "Discover native Steam and configure DayZ",
			Args: cobra.NoArgs, RunE: a.withClient(func(cmd *cobra.Command, _ []string) error {
				return a.setup(cmd.Context())
			}),
		},
		a.connectCommand(), a.favoritesCommand(), a.doctorCommand(),
	)
	return root
}

func (a *app) withClient(run func(*cobra.Command, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		client, err := dzli.OpenWithOptions(dzli.Options{ConfigDir: a.dir})
		if err != nil {
			return err
		}
		a.client = client
		return run(cmd, args)
	}
}

func (a *app) ensureConfig(ctx context.Context) error {
	configured, err := a.client.IsConfigured()
	if err != nil {
		return fmt.Errorf("%w; inspect %s or run dzli setup", err, filepath.Join(a.client.ConfigDir(), "config.toml"))
	}
	if !configured {
		if !tui.Interactive() {
			return fmt.Errorf("configuration missing; run dzli setup in an interactive terminal")
		}
		fmt.Println("First run: let's configure dzli before connecting.")
		return a.setup(ctx)
	}
	return nil
}

func (a *app) connectCommand() *cobra.Command {
	var queryPort int
	var favorite bool
	var wait time.Duration
	cmd := &cobra.Command{
		Use: "connect <host:game-port>", Short: "Prepare required mods and launch DayZ",
		Args: cobra.ExactArgs(1),
		RunE: a.withClient(func(cmd *cobra.Command, args []string) error {
			target, err := dzli.NewTarget(args[0], queryPort)
			if err != nil {
				return err
			}
			if wait <= 0 {
				return fmt.Errorf("--wait-timeout must be positive")
			}
			if err := dzli.RequireSupportedPlatform(); err != nil {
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

func (a *app) connect(ctx context.Context, target dzli.Target, wait time.Duration) error {
	if err := dzli.RequireSupportedPlatform(); err != nil {
		return err
	}
	if err := a.ensureConfig(ctx); err != nil {
		return err
	}
	ui := tui.Console{Out: os.Stdout, Target: target}
	ui.Status("Keep native Steam running and online, with Workshop downloads enabled.")
	return a.client.Connect(ctx, target, dzli.ConnectOptions{WaitTimeout: wait, SteamOutput: os.Stderr, OnProgress: ui.Progress, OnSubscriptions: ui.Subscriptions})
}
