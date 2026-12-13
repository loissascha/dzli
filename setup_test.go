package dzli_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/loissascha/dzli"
)

func installGame(t *testing.T, library string) {
	t.Helper()
	apps := filepath.Join(library, "steamapps")
	if err := os.MkdirAll(filepath.Join(apps, "common", "DayZ"), 0700); err != nil {
		t.Fatal(err)
	}
	manifest := `"AppState" { "appid" "221100" "installdir" "DayZ" }`
	if err := os.WriteFile(filepath.Join(apps, "appmanifest_221100.acf"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestStandaloneSetup(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("native setup requires Linux")
	}
	a, b := clients(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("PATH", home)
	if ok, err := a.IsConfigured(); ok || err != nil {
		t.Fatalf("first run: %v %v", ok, err)
	}
	opts := dzli.SetupOptions{Profile: " Alex "}
	need := func(field string, count int) {
		t.Helper()
		var choice *dzli.SelectionError
		err := a.Setup(opts)
		if !errors.As(err, &choice) || choice.Field != field || len(choice.Candidates) != count {
			t.Fatalf("expected %s (%d choices), got %v", field, count, err)
		}
		if ok, err := b.IsConfigured(); ok || err != nil {
			t.Fatalf("partial setup saved: %v %v", ok, err)
		}
	}
	need("SteamRoot", 0)
	root := filepath.Join(home, "Steam")
	if err := os.MkdirAll(filepath.Join(root, "steamapps"), 0700); err != nil {
		t.Fatal(err)
	}
	need("SteamExe", 0)
	exe := filepath.Join(home, "steam")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	need("Library", 0)
	library := filepath.Join(home, "Games Drive")
	installGame(t, library)
	vdf := fmt.Sprintf(`"libraryfolders" { "1" { "path" %q } }`, library)
	if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(vdf), 0600); err != nil {
		t.Fatal(err)
	}
	paths, err := dzli.SteamLibraries("~/Steam")
	if err != nil || !slices.Contains(paths, root) || !slices.Contains(paths, library) {
		t.Fatalf("libraries: %v %v", paths, err)
	}
	if err := a.Setup(opts); err != nil {
		t.Fatal(err)
	}
	if ok, err := b.IsConfigured(); !ok || err != nil {
		t.Fatalf("shared setup: %v %v", ok, err)
	}
	want := dzli.Config{Version: 1, SteamRoot: root, SteamExe: exe, Library: library, Profile: "Alex"}
	if cfg, err := b.Config(); err != nil || cfg != want {
		t.Fatalf("discovered %+v %v", cfg, err)
	}

	installGame(t, root)
	if err := b.Setup(dzli.SetupOptions{Profile: "Sam"}); err != nil {
		t.Fatal(err)
	}
	want.Profile = "Sam"
	for _, bad := range []dzli.SetupOptions{{Profile: "\n"}, {Library: home}, {SteamExe: root}, {SteamRoot: home}} {
		if err := a.Setup(bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if cfg, err := a.Config(); err != nil || cfg != want {
		t.Fatalf("lost settings: %+v %v", cfg, err)
	}

	other := filepath.Join(home, "second-config")
	fresh, err := dzli.OpenWithOptions(dzli.Options{ConfigDir: other})
	if err != nil {
		t.Fatal(err)
	}
	var choice *dzli.SelectionError
	if err := fresh.Setup(opts); !errors.As(err, &choice) || choice.Field != "Library" || len(choice.Candidates) != 2 {
		t.Fatalf("ambiguous installation: %v", err)
	}
	if err := os.Symlink(library, filepath.Join(home, "games")); err != nil {
		t.Fatal(err)
	}
	opts.Library = "~/games"
	if err := fresh.Setup(opts); err != nil {
		t.Fatal(err)
	}
	if cfg, err := fresh.Config(); err != nil || cfg.Library != library {
		t.Fatalf("manual path: %+v %v", cfg, err)
	}
	if err := os.WriteFile(filepath.Join(other, "config.toml"), []byte("version = 99"), 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := fresh.IsConfigured(); ok || err == nil {
		t.Fatal("invalid configuration treated as first run")
	}
	if err := fresh.Setup(opts); err == nil {
		t.Fatal("discarded unsupported settings")
	}
	opts.ReplaceInvalid = true
	if err := fresh.Setup(opts); err != nil {
		t.Fatal(err)
	}
}
