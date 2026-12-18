package dzli_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/loissascha/dzli"
)

// Use this test binary in place of Steam to capture the actual argv received
// by a Windows process, including the profile argument with spaces.
func TestMain(m *testing.M) {
	if output := os.Getenv("DZLI_TEST_STEAM_ARGS"); output != "" && filepath.Base(os.Args[0]) == "steam.exe" {
		if err := os.WriteFile(output, []byte(strings.Join(os.Args[1:], "\n")), 0600); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestWindowsSteamHandoff(t *testing.T) {
	client, _ := clients(t)
	root := filepath.Join(t.TempDir(), "Steam Games")
	installGame(t, root)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "steam.exe"), binary, 0700); err != nil {
		t.Fatal(err)
	}
	if err := client.Setup(dzli.SetupOptions{SteamRoot: root, Profile: "Two Words"}); err != nil {
		t.Fatal(err)
	}
	workshop := filepath.Join(root, "steamapps", "workshop")
	mod := filepath.Join(workshop, "content", "221100", "42")
	if err := os.MkdirAll(filepath.Join(mod, "addons"), 0700); err != nil {
		t.Fatal(err)
	}
	manifest := `"AppWorkshop" { "appid" "221100" "WorkshopItemsInstalled" { "42" { "manifest" "900" } } }`
	if err := os.WriteFile(filepath.Join(workshop, "appworkshop_221100.acf"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mod, "meta.cpp"), []byte(`name = "Test";`), 0600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "args")
	t.Setenv("DZLI_TEST_STEAM_ARGS", output)
	check := func(want string) {
		t.Helper()
		got, err := os.ReadFile(output)
		if err != nil || string(got) != want {
			t.Fatalf("received %q, want %q (%v)", got, want, err)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if err := client.OpenWorkshop(ctx, 42); err != nil {
		t.Fatal(err)
	}
	check("steam://url/CommunityFilePage/42")
	if err := client.Connect(ctx, oneModServer(t), dzli.ConnectOptions{}); err != nil {
		t.Fatal(err)
	}
	check("-applaunch\n221100\n-nolauncher\n-world=empty\n-connect=127.0.0.1:2302\n-name=Two Words\n-mod=@dzli-42")
}

func TestWindowsSetup(t *testing.T) {
	if dzli.RequireLinux() == nil || dzli.RequireSupportedPlatform() != nil {
		t.Fatal("unexpected runtime check")
	}
	client, other := clients(t)
	for _, name := range []string{"Steam Games", "Juegos Ñ"} {
		root := filepath.Join(t.TempDir(), name)
		installGame(t, root)
		root, err := filepath.EvalSymlinks(root)
		if err != nil {
			t.Fatal(err)
		}
		opts := dzli.SetupOptions{SteamRoot: root, Profile: "Two Words"}
		var selection *dzli.SelectionError
		if err := client.Setup(opts); !errors.As(err, &selection) || selection.Field != "SteamExe" {
			t.Fatalf("missing executable: %v", err)
		}
		exe := filepath.Join(root, "steam.exe")
		if err := os.WriteFile(exe, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := client.Setup(opts); err != nil {
			t.Fatal(err)
		}
		cfg, err := other.Config()
		if err != nil || cfg.Library != root || cfg.SteamExe != exe || cfg.Profile != opts.Profile {
			t.Fatalf("saved configuration: %+v %v", cfg, err)
		}
		if d := other.Doctor(); d.Runtime != nil || d.SteamExe != nil || d.Library != nil || d.SteamRoot != nil || d.Metadata != nil {
			t.Fatalf("diagnostics: %+v", d)
		}
	}
}
