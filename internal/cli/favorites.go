package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/loissascha/dzli"
	"github.com/loissascha/dzli/internal/tui"
	"github.com/spf13/cobra"
)

func (a *app) favoritesCommand() *cobra.Command {
	var wait time.Duration
	cmd := &cobra.Command{
		Use: "favorites", Short: "Select a saved server, or manage favorites", Args: cobra.NoArgs,
		RunE: a.withClient(func(cmd *cobra.Command, _ []string) error {
			if wait <= 0 {
				return fmt.Errorf("--wait-timeout must be positive")
			}
			entries, err := a.client.Favorites()
			if err != nil {
				return err
			}
			selected, err := tui.Favorites(cmd.Context(), entries, a.client)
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
		RunE: a.withClient(func(cmd *cobra.Command, args []string) error {
			target, err := dzli.NewTarget(args[0], queryPort)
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
		RunE: a.withClient(func(cmd *cobra.Command, args []string) error {
			// Removing a favorite does not query/connect, so a query port is unnecessary.
			address, err := dzli.NormalizeAddress(args[0])
			if err != nil {
				return err
			}
			entries, err := a.client.Favorites()
			if err != nil {
				return err
			}
			for _, entry := range entries {
				if entry.Address != address {
					continue
				}
				ok, err := tui.Confirm(cmd.Context(), fmt.Sprintf("Remove %q?", entry.Name))
				if err != nil || !ok {
					return err
				}
				return a.client.RemoveFavorite(address)
			}
			return fmt.Errorf("%w: %s", dzli.ErrFavoriteNotFound, address)
		}),
	}
	cmd.AddCommand(add, remove)
	return cmd
}

func (a *app) addFavorite(ctx context.Context, target dzli.Target, name string) error {
	if name == "" {
		entries, err := a.client.Favorites()
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.Address == target.Address {
				name = entry.Name
			}
		}
		if err := tui.Input(ctx, "Name this server", &name, dzli.ValidateFavoriteName); err != nil {
			return err
		}
	}
	name = strings.TrimSpace(name)
	if err := a.client.AddFavorite(dzli.Favorite{Name: name, Target: target}); err != nil {
		return err
	}
	fmt.Printf("Saved favorite %q (%s).\n", name, target.Address)
	return nil
}
