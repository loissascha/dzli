package dzli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/connect"
	"github.com/loissascha/dzli/internal/steam"
	"github.com/loissascha/dzli/internal/workshop"
)

// Item describes local Steam records and readiness for one required mod.
type Item = workshop.Item

// Snapshot is an ordered local inspection, not proof of remote freshness.
type Snapshot = workshop.Snapshot

// Phase identifies a step without requiring consumers to parse messages.
type Phase = connect.Phase

const (
	Querying  = connect.Querying
	Inspected = connect.Inspected
	Waiting   = connect.Waiting
	Staging   = connect.Staging
	Launching = connect.Launching
	HandedOff = connect.HandedOff
)

// Event carries a Snapshot during Inspected and Waiting.
type Event = connect.Event

// ErrSubscriptionRequired means the last Inspected snapshot contains items
// without local records and no subscription handler was supplied.
var ErrSubscriptionRequired = errors.New("check Workshop subscriptions in Steam")

// ConnectOptions callbacks run synchronously on the calling goroutine.
type ConnectOptions struct {
	WaitTimeout time.Duration // Zero uses 30 minutes, starting after subscriptions.
	OnProgress  func(Event)
	// OnSubscriptions may open items in Steam and refresh their state.
	// Return nil to start waiting, or an error to stop. Subscription is manual.
	OnSubscriptions func(ctx context.Context, snapshot Snapshot, open func(context.Context, uint64) error, refresh func() Snapshot) error
	SteamOutput     *os.File // Optional destination for Steam stdout and stderr.
}

type callbacks struct{ ConnectOptions }

func (cb callbacks) Progress(e Event) {
	if cb.OnProgress != nil {
		cb.OnProgress(e)
	}
}

func (cb callbacks) Subscriptions(ctx context.Context, s Snapshot, open func(context.Context, uint64) error, refresh func() Snapshot) error {
	if cb.OnSubscriptions == nil {
		return ErrSubscriptionRequired
	}
	return cb.OnSubscriptions(ctx, s, open, refresh)
}

func (c *Client) modLibraries(ctx context.Context, mods []Mod) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, mod := range mods {
		if mod.ID == 0 {
			return nil, fmt.Errorf("invalid Workshop ID")
		}
	}
	cfg, err := c.Config()
	if err != nil {
		return nil, err
	}
	return connect.Libraries(cfg)
}

// InspectMods checks local manifests and content without staging or launching.
func (c *Client) InspectMods(ctx context.Context, mods []Mod) (Snapshot, error) {
	libraries, err := c.modLibraries(ctx, mods)
	if err != nil {
		return Snapshot{}, err
	}
	s := workshop.Inspect(libraries, mods)
	return s, ctx.Err()
}

// WaitForMods waits for stable local readiness without launching. The default
// limit is 30 minutes; use a context deadline to stop sooner. Progress is optional.
func (c *Client) WaitForMods(ctx context.Context, mods []Mod, progress func(Event)) (Snapshot, error) {
	libraries, err := c.modLibraries(ctx, mods)
	if err != nil {
		return Snapshot{}, err
	}
	r := connect.Runner{Inspect: workshop.Inspect, UI: callbacks{ConnectOptions{OnProgress: progress}}}
	return r.Wait(ctx, libraries, mods)
}

// OpenWorkshop opens an item's page in the configured native Steam client.
func (c *Client) OpenWorkshop(ctx context.Context, id uint64) error {
	cfg, err := c.Config()
	if err != nil {
		return err
	}
	return (steam.Client{Executable: cfg.SteamExe}).OpenWorkshop(ctx, id)
}

// Connect queries the loadout, waits, stages links and requests a Steam launch.
// The directory lock is held through handoff, including callbacks. A nil error
// means Steam received the request, not that the game joined the server.
func (c *Client) Connect(ctx context.Context, target Target, opts ConnectOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	target, err := NewTarget(target.Address, int(target.QueryPort))
	if err != nil {
		return err
	}
	if opts.WaitTimeout < 0 {
		return fmt.Errorf("negative wait timeout")
	}
	if err := RequireSupportedPlatform(); err != nil {
		return err
	}
	release, err := config.Lock(c.dir)
	if err != nil {
		return err
	}
	defer release()
	cfg, err := c.Config()
	if err != nil {
		return err
	}
	if err := ValidateSteamRoot(cfg.SteamRoot); err != nil {
		return err
	}
	if err := ValidateSteamExecutable(cfg.SteamExe); err != nil {
		return err
	}
	client := steam.Client{Executable: cfg.SteamExe}
	if opts.SteamOutput != nil {
		client.Output = opts.SteamOutput
	}
	r := connect.New(client, callbacks{opts})
	r.WaitLimit = opts.WaitTimeout
	return r.Connect(ctx, cfg, target)
}
