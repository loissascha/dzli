// Package tui provides interactive presentation without owning connection logic.
package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"charm.land/huh/v2"
	"github.com/loissascha/dzli/internal/workshop"
	"golang.org/x/term"
)

func Interactive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func RequireTerminal() error {
	if !Interactive() {
		return fmt.Errorf("this action needs an interactive terminal")
	}
	return nil
}

func run(ctx context.Context, fields ...huh.Field) error {
	if err := RequireTerminal(); err != nil {
		return err
	}
	err := huh.NewForm(huh.NewGroup(fields...)).
		WithAccessible(os.Getenv("DZLI_ACCESSIBLE") == "1").
		RunWithContext(ctx)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, huh.ErrUserAborted) {
		return context.Canceled
	}
	return err
}

func Input(ctx context.Context, title string, value *string, validate func(string) error) error {
	return run(ctx, huh.NewInput().Title(title).Value(value).Validate(validate))
}

func Select(ctx context.Context, title string, options []huh.Option[string], value *string) error {
	return run(ctx, huh.NewSelect[string]().Title(title).Options(options...).Value(value))
}

func Confirm(ctx context.Context, title string) (bool, error) {
	value := false
	err := run(ctx, huh.NewConfirm().Title(title).Affirmative("Yes").Negative("No").Value(&value))
	return value, err
}

type Console struct{ Out io.Writer }

func (c Console) Status(message string) { fmt.Fprintln(c.Out, message) }

func (c Console) Subscriptions(ctx context.Context, snapshot workshop.Snapshot, open func(context.Context, uint64) error) error {
	c.Status("Subscribe to missing items in Steam, accept any required dependencies, and resume downloads.")
	c.Status("Already subscribed? Check Steam Downloads for paused updates or errors.")
	var pending []workshop.Item
	var options []huh.Option[string]
	for _, item := range snapshot.Items {
		if item.Ready {
			continue
		}
		pending = append(pending, item)
		c.Status(fmt.Sprintf("  %s (%d): %s\n    steam://url/CommunityFilePage/%d", item.Mod.Name, item.Mod.ID, item.Reason, item.Mod.ID))
		options = append(options, huh.NewOption(fmt.Sprintf("Open %s (%d) in Steam", item.Mod.Name, item.Mod.ID), fmt.Sprint(len(pending)-1)))
	}
	if !Interactive() {
		return fmt.Errorf("mods need attention in Steam; subscribe using the URLs above, then retry in a terminal")
	}
	options = append(options, huh.NewOption("I have subscribed — wait for Steam downloads", "wait"), huh.NewOption("Cancel", "cancel"))
	for {
		choice := ""
		if err := Select(ctx, "Workshop items", options, &choice); err != nil {
			return err
		}
		switch choice {
		case "wait":
			return nil
		case "cancel":
			return context.Canceled
		default:
			for i, item := range pending {
				if choice == fmt.Sprint(i) {
					if err := open(ctx, item.Mod.ID); err != nil {
						return err
					}
				}
			}
		}
	}
}
