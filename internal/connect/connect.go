// Package connect orchestrates preparation independently of the terminal UI.
package connect

import (
	"context"
	"fmt"
	"time"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/launch"
	"github.com/loissascha/dzli/internal/server"
	"github.com/loissascha/dzli/internal/steam"
	"github.com/loissascha/dzli/internal/workshop"
)

// UI owns interaction; network/filesystem work stays outside the TUI event loop.
type UI interface {
	Status(string)
	Subscriptions(context.Context, workshop.Snapshot, func(context.Context, uint64) error, func() workshop.Snapshot) error
}

type Runner struct {
	Query        func(context.Context, string) ([]server.Mod, error)
	Inspect      func([]string, []server.Mod) workshop.Snapshot
	Stage        func(string, workshop.Snapshot) ([]string, error)
	RunSteam     func(context.Context, ...string) error
	OpenWorkshop func(context.Context, uint64) error
	UI           UI
	Interval     time.Duration
	WaitLimit    time.Duration
}

func New(client steam.Client, ui UI) Runner {
	return Runner{
		Query: server.QueryMods, Inspect: workshop.Inspect, Stage: workshop.Stage,
		RunSteam: client.Run, OpenWorkshop: client.OpenWorkshop, UI: ui,
		Interval: 2 * time.Second, WaitLimit: 30 * time.Minute,
	}
}

func (r Runner) Connect(ctx context.Context, c config.Config, target server.Target) error {
	gameDir, err := steam.GameDir(c.Library)
	if err != nil {
		return err
	}
	libraries, err := steam.Libraries(c.SteamRoot)
	if err != nil {
		return err
	}
	// A manually selected library need not yet appear in libraryfolders.vdf.
	found := false
	for _, library := range libraries {
		if library == c.Library {
			found = true
		}
	}
	if !found {
		libraries = append(libraries, c.Library)
	}
	r.UI.Status("Querying required mods at " + target.QueryAddress() + "…")
	mods, err := r.Query(ctx, target.QueryAddress())
	if err != nil {
		return fmt.Errorf("server mod query failed: %w", err)
	}
	r.UI.Status(fmt.Sprintf("Server requires %d Workshop item(s).", len(mods)))
	snapshot := r.Inspect(libraries, mods)
	for _, item := range snapshot.Items {
		if !item.Ready && !item.NeedsSubscriptionGuidance() {
			r.UI.Status(fmt.Sprintf("%s (%d): %s", item.Mod.Name, item.Mod.ID, item.Reason))
		}
	}
	if snapshot.NeedsSubscriptionGuidance() {
		if err := r.UI.Subscriptions(ctx, snapshot, r.OpenWorkshop, func() workshop.Snapshot {
			return r.Inspect(libraries, mods)
		}); err != nil {
			return err
		}
	}
	snapshot, err = r.wait(ctx, libraries, mods)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.UI.Status("Preparing mod paths…")
	names, err := r.Stage(gameDir, snapshot)
	if err != nil {
		return err
	}
	args, err := launch.Arguments(target, c.Profile, names)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.UI.Status("Launching DayZ through Steam…")
	if err := r.RunSteam(ctx, args...); err != nil {
		return err
	}
	r.UI.Status("Launch request handed to Steam.")
	return nil
}

func (r Runner) wait(ctx context.Context, libraries []string, mods []server.Mod) (workshop.Snapshot, error) {
	interval := r.Interval
	if interval <= 0 {
		interval = 2 * time.Second
	}
	limit := r.WaitLimit
	if limit <= 0 {
		limit = 30 * time.Minute
	}
	waitCtx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var previous string
	// Require two consecutive ready observations for modded launches. This
	// reduces, but cannot eliminate, races with Steam rewriting its manifest.
	readyBefore := false
	for {
		if err := ctx.Err(); err != nil {
			return workshop.Snapshot{}, err
		}
		s := r.Inspect(libraries, mods)
		if s.Ready() && (readyBefore || len(mods) == 0) {
			return s, nil
		}
		readyBefore = s.Ready()
		ready := 0
		reason := ""
		for _, item := range s.Items {
			if item.Ready {
				ready++
			} else if reason == "" {
				reason = fmt.Sprintf(" %s (%d): %s", item.Mod.Name, item.Mod.ID, item.Reason)
			}
		}
		message := fmt.Sprintf("Waiting for Steam: %d/%d ready.%s", ready, len(mods), reason)
		if message != previous {
			r.UI.Status(message)
			previous = message
		}
		select {
		case <-waitCtx.Done():
			if ctx.Err() != nil {
				return workshop.Snapshot{}, ctx.Err()
			}
			return workshop.Snapshot{}, fmt.Errorf("download wait timed out after %s; check Steam Downloads and retry (or increase --wait-timeout)", limit)
		case <-ticker.C:
		}
	}
}
