package dzli_test

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/loissascha/dzli"
)

func clients(t *testing.T) (*dzli.Client, *dzli.Client) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	first, err := dzli.Open()
	if err != nil {
		t.Fatal(err)
	}
	second, err := dzli.OpenWithOptions(dzli.Options{ConfigDir: filepath.Join(base, "dzli")})
	if err != nil {
		t.Fatal(err)
	}
	return first, second
}

func TestSharedState(t *testing.T) {
	a, b := clients(t)
	if _, err := a.Config(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("first run: %v", err)
	}
	f := dzli.Favorite{Name: "First", Target: dzli.Target{Address: "ONE.example:2302", QueryPort: 27016}}
	if err := a.AddFavorite(f); err != nil {
		t.Fatal(err)
	}
	list, err := b.Favorites()
	if err != nil || len(list) != 1 || list[0].Address != "one.example:2302" {
		t.Fatalf("first read: %+v %v", list, err)
	}
	f.Address = "two.example:2302"
	f.Name = "Second"
	if err := a.AddFavorite(f); err != nil {
		t.Fatal(err)
	}
	if err := b.RemoveFavorite(list[0].Address); err != nil {
		t.Fatal(err)
	}
	list, err = a.Favorites()
	if err != nil || len(list) != 1 || list[0] != f {
		t.Fatalf("stale removal lost another client's edit: %+v %v", list, err)
	}
	cfg := dzli.Config{SteamRoot: "/steam", SteamExe: "/bin/steam", Library: "/games", Profile: "Player"}
	if err := b.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	cfg.Version = 1
	if got, err := a.Config(); err != nil || got != cfg {
		t.Fatalf("settings: %+v %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(a.ConfigDir(), "config.toml"), []byte("version = 99"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := b.SaveConfig(cfg); err == nil {
		t.Fatal("overwrote unsupported settings")
	}
	if err := b.ReplaceConfig(cfg); err != nil {
		t.Fatal(err)
	}
}

func TestConnectSubscriptionAndLock(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Connect requires Linux")
	}
	a, b := clients(t)
	root := t.TempDir()
	apps := filepath.Join(root, "steamapps")
	if err := os.MkdirAll(filepath.Join(apps, "common", "DayZ"), 0700); err != nil {
		t.Fatal(err)
	}
	manifest := `"AppState" { "appid" "221100" "installdir" "DayZ" }`
	if err := os.WriteFile(filepath.Join(apps, "appmanifest_221100.acf"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(root, "steam")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	cfg := dzli.Config{SteamRoot: root, Library: root, SteamExe: exe, Profile: "Test"}
	if err := a.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}

	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	target, err := dzli.NewTarget("127.0.0.1:2302", conn.LocalAddr().(*net.UDPAddr).Port)
	if err != nil {
		t.Fatal(err)
	}
	// Synthetic A2S_RULES response: one protocol-v2 mod, ID 42, name Test.
	packet := []byte{255, 255, 255, 255, 0x45, 1, 0, 1, 1, 0,
		2, 1, 2, 1, 2, 1, 2, 1, 1, 123, 1, 2, 1, 2, 1, 2, 8,
		42, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 4, 'T', 'e', 's', 't', 1, 2, 0}
	go func() {
		var buf [64]byte
		_, addr, err := conn.ReadFrom(buf[:])
		if err == nil {
			_, _ = conn.WriteTo(packet, addr)
		}
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	var inspected bool
	err = a.Connect(ctx, target, dzli.ConnectOptions{OnProgress: func(e dzli.Event) {
		if e.Phase != dzli.Inspected {
			return
		}
		inspected = true
		if !e.Snapshot.NeedsSubscriptionGuidance() || e.Snapshot.Items[0].Mod.ID != 42 {
			t.Fatalf("unexpected snapshot: %+v", e.Snapshot)
		}
		if _, err := b.Config(); err != nil {
			t.Fatal(err)
		}
		if err := b.SaveConfig(cfg); !errors.Is(err, dzli.ErrBusy) {
			t.Fatalf("write during connection: %v", err)
		}
		e.Snapshot.Items[0].Ready = true // consumers cannot bypass subscription handling
	}})
	if !inspected || !errors.Is(err, dzli.ErrSubscriptionRequired) {
		t.Fatalf("inspection=%v, error=%v", inspected, err)
	}
	if err := b.SaveConfig(cfg); err != nil {
		t.Fatalf("lock leaked: %v", err)
	}
}
