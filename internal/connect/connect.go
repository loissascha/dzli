// Package connect orchestrates preparation independently of the terminal UI.
package connect

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/launch"
	"github.com/loissascha/dzli/internal/server"
	"github.com/loissascha/dzli/internal/steam"
	"github.com/loissascha/dzli/internal/workshop"
)

type Phase string

const (
	Querying  Phase = "querying"
	Inspected Phase = "inspected"
	Waiting   Phase = "waiting"
	Staging   Phase = "staging"
	Launching Phase = "launching"
	HandedOff Phase = "handed_off"
)

type Event struct {
	Phase    Phase
	Snapshot workshop.Snapshot
}

type UI interface {
	Progress(Event)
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

// Libraries includes manually selected installations not in libraryfolders.vdf.
func Libraries(c config.Config) ([]string, error) {
	libraries, err := steam.Libraries(c.SteamRoot)
	if err != nil {
		return nil, err
	}
	if !steam.ContainsPath(libraries, c.Library) {
		libraries = append(libraries, c.Library)
	}
	return libraries, nil
}

func (r Runner) Connect(ctx context.Context, c config.Config, target server.Target) error {
	gameDir, err := steam.GameDir(c.Library)
	if err != nil {
		return err
	}
	libraries, err := Libraries(c)
	if err != nil {
		return err
	}
	r.UI.Progress(Event{Phase: Querying})
	mods, err := r.Query(ctx, target.QueryAddress())
	if err != nil {
		return fmt.Errorf("server mod query failed: %w", err)
	}
	snapshot := r.Inspect(libraries, mods)
	r.UI.Progress(Event{Phase: Inspected, Snapshot: workshop.Snapshot{Items: slices.Clone(snapshot.Items)}})
	if err := ctx.Err(); err != nil {
		return err
	}
	if snapshot.NeedsSubscriptionGuidance() {
		if err := r.UI.Subscriptions(ctx, snapshot, r.OpenWorkshop, func() workshop.Snapshot {
			return r.Inspect(libraries, mods)
		}); err != nil {
			return err
		}
	}
	snapshot, err = r.Wait(ctx, libraries, mods)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.UI.Progress(Event{Phase: Staging})
	if err := ctx.Err(); err != nil {
		return err
	}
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
	r.UI.Progress(Event{Phase: Launching})
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.RunSteam(ctx, args...); err != nil {
		return err
	}
	r.UI.Progress(Event{Phase: HandedOff})
	return nil
}

func (r Runner) Wait(ctx context.Context, libraries []string, mods []server.Mod) (workshop.Snapshot, error) {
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
	var previous []workshop.Item
	// Require two consecutive ready observations for modded launches. This
	// reduces, but cannot eliminate, races with Steam rewriting its manifest.
	readyBefore := false
	for waitCtx.Err() == nil {
		s := r.Inspect(libraries, mods)
		if waitCtx.Err() != nil {
			break
		}
		if s.Ready() && (readyBefore || len(mods) == 0) {
			return s, nil
		}
		readyBefore = s.Ready()
		if !slices.Equal(previous, s.Items) {
			previous = slices.Clone(s.Items)
			r.UI.Progress(Event{Phase: Waiting, Snapshot: s})
		}
		select {
		case <-waitCtx.Done():
		case <-ticker.C:
		}
	}
	if ctx.Err() != nil {
		return workshop.Snapshot{}, ctx.Err()
	}
	return workshop.Snapshot{}, fmt.Errorf("download wait timed out after %s; check Steam Downloads and retry: %w", limit, waitCtx.Err())
}
