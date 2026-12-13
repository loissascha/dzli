// Package tui provides interactive presentation without owning connection logic.
package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"charm.land/huh/v2"
	"github.com/loissascha/dzli"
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

type Console struct {
	Out    io.Writer
	Target dzli.Target
}

func (c Console) Status(message string) { fmt.Fprintln(c.Out, message) }

func (c Console) Progress(e dzli.Event) {
	items := e.Snapshot.Items
	switch e.Phase {
	case dzli.Querying:
		c.Status("Querying required mods at " + c.Target.QueryAddress() + "…")
	case dzli.Inspected:
		c.Status(fmt.Sprintf("Server requires %d Workshop item(s).", len(items)))
		for _, item := range items {
			if !item.Ready && !item.NeedsSubscriptionGuidance() {
				c.Status(fmt.Sprintf("%s (%d): %s", item.Mod.Name, item.Mod.ID, item.Reason))
			}
		}
	case dzli.Waiting:
		ready, reason := 0, ""
		for _, item := range items {
			if item.Ready {
				ready++
			} else if reason == "" {
				reason = fmt.Sprintf(" %s (%d): %s", item.Mod.Name, item.Mod.ID, item.Reason)
			}
		}
		c.Status(fmt.Sprintf("Waiting for Steam: %d/%d ready.%s", ready, len(items), reason))
	case dzli.Staging:
		c.Status("Preparing mod paths…")
	case dzli.Launching:
		c.Status("Launching DayZ through Steam…")
	case dzli.HandedOff:
		c.Status("Launch request handed to Steam.")
	}
}

func (c Console) Subscriptions(ctx context.Context, snapshot dzli.Snapshot, open func(context.Context, uint64) error, refresh func() dzli.Snapshot) error {
	c.Status("Items without local Steam records may need subscription. Accept any required dependencies and resume downloads.")
	c.Status("Already subscribed? Check Steam Downloads for paused updates or errors.")
	choice := ""
	selectedIndex := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !snapshot.NeedsSubscriptionGuidance() {
			return nil
		}
		var pending []dzli.Item
		var options []huh.Option[string]
		for _, item := range snapshot.Items {
			if item.Ready {
				continue
			}
			if !item.NeedsSubscriptionGuidance() {
				c.Status(fmt.Sprintf("  %s (%d): %s", item.Mod.Name, item.Mod.ID, item.Reason))
				continue
			}
			pending = append(pending, item)
			c.Status(fmt.Sprintf("  %s (%d): %s\n    steam://url/CommunityFilePage/%d", item.Mod.Name, item.Mod.ID, item.Reason, item.Mod.ID))
			options = append(options, huh.NewOption(fmt.Sprintf("Open %s (%d) in Steam", item.Mod.Name, item.Mod.ID), fmt.Sprint(item.Mod.ID)))
		}
		if !Interactive() {
			return fmt.Errorf("mods have no local Steam record; check subscriptions using the URLs above, then retry in a terminal")
		}
		options = append(options, huh.NewOption("Refresh local mod status", "refresh"), huh.NewOption("Wait for Steam downloads", "wait"), huh.NewOption("Cancel", "cancel"))
		if choice != "refresh" && len(pending) > 0 {
			// Keep the same item selected across refreshes. If it disappeared,
			// use its old position, or the last item when the list shrank.
			found := false
			for _, item := range pending {
				if choice == fmt.Sprint(item.Mod.ID) {
					found = true
					break
				}
			}
			if !found {
				selectedIndex = min(selectedIndex, len(pending)-1)
				choice = fmt.Sprint(pending[selectedIndex].Mod.ID)
			}
		}
		if err := Select(ctx, "Workshop items", options, &choice); err != nil {
			return err
		}
		switch choice {
		case "wait":
			return nil
		case "cancel":
			return context.Canceled
		case "refresh":
		default:
			for i, item := range pending {
				if choice == fmt.Sprint(item.Mod.ID) {
					selectedIndex = i
					if err := open(ctx, item.Mod.ID); err != nil {
						return err
					}
				}
			}
		}
		snapshot = refresh()
	}
}
