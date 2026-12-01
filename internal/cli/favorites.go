package cli

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/loissascha/dzli/internal/favorites"
	"github.com/loissascha/dzli/internal/server"
	"github.com/loissascha/dzli/internal/tui"
	"github.com/spf13/cobra"
)

func (a *app) favoritesCommand() *cobra.Command {
	var wait time.Duration
	cmd := &cobra.Command{
		Use: "favorites", Short: "Select a saved server, or manage favorites", Args: cobra.NoArgs,
		RunE: a.locked(func(cmd *cobra.Command, _ []string) error {
			if wait <= 0 {
				return fmt.Errorf("--wait-timeout must be positive")
			}
			entries, err := favorites.Load(a.dir)
			if err != nil {
				return err
			}
			selected, err := tui.Favorites(cmd.Context(), entries, func(entries []favorites.Entry) error { return favorites.Save(a.dir, entries) }, server.QueryInfo)
			if err != nil || selected == nil {
				return err
			}
			return a.connect(cmd.Context(), selected.Target, wait)
		}),
	}
	cmd.Flags().DurationVar(&wait, "wait-timeout", 30*time.Minute, "Maximum time to wait for Steam downloads")
	var queryPort int
	var name string
	add := &cobra.Command{
		Use: "add <host:game-port>", Short: "Save a server with a user-defined name", Args: cobra.ExactArgs(1),
		RunE: a.locked(func(cmd *cobra.Command, args []string) error {
			target, err := server.NewTarget(args[0], queryPort)
			if err != nil {
				return err
			}
			return a.addFavorite(cmd.Context(), target, name)
		}),
	}
	add.Flags().IntVar(&queryPort, "query-port", 0, "Server's UDP query port (required)")
	add.Flags().StringVar(&name, "name", "", "Favorite name (asks when omitted)")
	_ = add.MarkFlagRequired("query-port")
	remove := &cobra.Command{
		Use: "remove <host:game-port>", Short: "Remove a favorite after confirmation", Args: cobra.ExactArgs(1),
		RunE: a.locked(func(cmd *cobra.Command, args []string) error {
			// Removing a favorite does not query/connect, so a query port is unnecessary.
			target, err := server.NewTarget(args[0], 1)
			if err != nil {
				return err
			}
			entries, err := favorites.Load(a.dir)
			if err != nil {
				return err
			}
			for i, entry := range entries {
				if entry.Address != target.Address {
					continue
				}
				ok, err := tui.Confirm(cmd.Context(), fmt.Sprintf("Remove %q?", entry.Name))
				if err != nil || !ok {
					return err
				}
				return favorites.Save(a.dir, append(entries[:i], entries[i+1:]...))
			}
			return fmt.Errorf("favorite not found: %s", target.Address)
		}),
	}
	cmd.AddCommand(add, remove)
	return cmd
}

func (a *app) addFavorite(ctx context.Context, target server.Target, name string) error {
	entries, err := favorites.Load(a.dir)
	if err != nil {
		return err
	}
	if name == "" {
		for _, entry := range entries {
			if entry.Address == target.Address {
				name = entry.Name
			}
		}
		if err := tui.Input(ctx, "Name this server", &name, favorites.ValidateName); err != nil {
			return err
		}
	}
	name = strings.TrimSpace(name)
	if err := favorites.ValidateName(name); err != nil {
		return err
	}
	entries = favorites.Upsert(entries, favorites.Entry{Name: name, Target: target})
	if err := favorites.Save(a.dir, entries); err != nil {
		return err
	}
	host, port, _ := net.SplitHostPort(target.Address)
	fmt.Printf("Saved favorite %q (%s).\n", name, net.JoinHostPort(host, port))
	return nil
}
