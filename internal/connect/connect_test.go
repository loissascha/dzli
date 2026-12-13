package connect

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/server"
	"github.com/loissascha/dzli/internal/workshop"
)

type fakeUI struct {
	prompted bool
	cancel   bool
}

func (*fakeUI) Progress(Event) {}
func (u *fakeUI) Subscriptions(context.Context, workshop.Snapshot, func(context.Context, uint64) error, func() workshop.Snapshot) error {
	u.prompted = true
	if u.cancel {
		return context.Canceled
	}
	return nil
}

func gameFixture(t *testing.T) config.Config {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "steamapps", "common", "DayZ"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "steamapps", "appmanifest_221100.acf"), []byte(`"AppState" { "appid" "221100" "installdir" "DayZ" }`), 0644); err != nil {
		t.Fatal(err)
	}
	return config.Config{Version: 1, SteamRoot: root, Library: root, Profile: "Test User"}
}

func TestConnectionWaitsThenLaunchesOnce(t *testing.T) {
	c := gameFixture(t)
	ui := &fakeUI{}
	inspections, launches, stages := 0, 0, 0
	r := Runner{
		UI: ui, Interval: time.Millisecond, WaitLimit: time.Second,
		Query: func(context.Context, string) ([]server.Mod, error) { return []server.Mod{{ID: 123}}, nil },
		Inspect: func(_ []string, mods []server.Mod) workshop.Snapshot {
			inspections++
			return workshop.Snapshot{Items: []workshop.Item{{Mod: mods[0], Ready: inspections >= 3, Path: "/mod"}}}
		},
		Stage: func(_ string, s workshop.Snapshot) ([]string, error) {
			if !s.Ready() || inspections < 4 {
				t.Fatal("staged before stable ready state")
			}
			stages++
			return []string{"@dzli-123"}, nil
		},
		RunSteam: func(_ context.Context, args ...string) error { launches++; return nil },
	}
	target, _ := server.NewTarget("127.0.0.1:2302", 27016)
	if err := r.Connect(context.Background(), c, target); err != nil {
		t.Fatal(err)
	}
	if !ui.prompted || launches != 1 || stages != 1 {
		t.Fatalf("prompt=%v launch=%d stage=%d", ui.prompted, launches, stages)
	}
}

func TestConnectionNeverLaunchesOnFailure(t *testing.T) {
	for _, scenario := range []string{"query", "timeout", "cancel", "stage"} {
		t.Run(scenario, func(t *testing.T) {
			c := gameFixture(t)
			r := Runner{
				UI: &fakeUI{cancel: scenario == "cancel"}, Interval: time.Millisecond, WaitLimit: 5 * time.Millisecond,
				Query: func(context.Context, string) ([]server.Mod, error) {
					if scenario == "query" {
						return nil, errors.New("bad query")
					}
					return []server.Mod{{ID: 1}}, nil
				},
				Inspect: func([]string, []server.Mod) workshop.Snapshot {
					return workshop.Snapshot{Items: []workshop.Item{{Ready: scenario == "stage"}}}
				},
				Stage:    func(string, workshop.Snapshot) ([]string, error) { return nil, errors.New("staging conflict") },
				RunSteam: func(context.Context, ...string) error { t.Fatal("launched after failure"); return nil },
			}
			target, _ := server.NewTarget("127.0.0.1:2302", 27016)
			if err := r.Connect(context.Background(), c, target); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestKnownModsWaitWithoutSubscriptionPrompt(t *testing.T) {
	for _, completes := range []bool{false, true} {
		t.Run(fmt.Sprint(completes), func(t *testing.T) {
			c := gameFixture(t)
			ui := &fakeUI{}
			inspections, launches := 0, 0
			r := Runner{
				UI: ui, Interval: time.Millisecond, WaitLimit: 20 * time.Millisecond,
				Query: func(context.Context, string) ([]server.Mod, error) {
					return []server.Mod{{ID: 123}}, nil
				},
				Inspect: func(_ []string, mods []server.Mod) workshop.Snapshot {
					inspections++
					return workshop.Snapshot{Items: []workshop.Item{{
						Mod: mods[0], Known: true, Ready: completes && inspections >= 3,
						Reason: "Steam reports pending Workshop updates",
					}}}
				},
				Stage: func(_ string, s workshop.Snapshot) ([]string, error) {
					if !s.Ready() || inspections < 4 {
						t.Fatal("staged before stable readiness")
					}
					return []string{"@dzli-123"}, nil
				},
				RunSteam: func(context.Context, ...string) error { launches++; return nil },
			}
			target, _ := server.NewTarget("127.0.0.1:2302", 27016)
			err := r.Connect(context.Background(), c, target)
			expectedLaunches := 0
			if completes {
				expectedLaunches = 1
			}
			if ui.prompted || (err == nil) != completes || launches != expectedLaunches {
				t.Fatalf("prompt=%v launches=%d err=%v", ui.prompted, launches, err)
			}
		})
	}
}
