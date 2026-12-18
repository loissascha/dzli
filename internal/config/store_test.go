package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAtomicConfigAndLock(t *testing.T) {
	dir := t.TempDir()
	release, err := Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := Lock(dir); err == nil {
		other()
		t.Fatal("second writer acquired lock")
	}
	c := Config{Version: 1, SteamRoot: dir, SteamExe: filepath.Join(dir, "steam.exe"), Library: filepath.Join(dir, "Games"), Profile: "Test User"}
	if err := Save(dir, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil || got != c {
		t.Fatalf("%+v %v", got, err)
	}
	info, err := os.Stat(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatalf("unexpected permissions %o", info.Mode().Perm())
	}
	c.Version = 99
	if err := Save(dir, c); err == nil {
		t.Fatal("accepted future schema")
	}
	got, err = Load(dir)
	if err != nil || got.Version != 1 {
		t.Fatal("invalid save damaged existing config")
	}
	release()
	release, err = Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	release()
}

func TestDirectory(t *testing.T) {
	base := t.TempDir()
	key := "XDG_CONFIG_HOME"
	if runtime.GOOS == "windows" {
		key = "APPDATA"
	}
	t.Setenv(key, base)
	got, err := Directory()
	if err != nil || got != filepath.Join(base, "dzli") {
		t.Fatalf("%q %v", got, err)
	}
	t.Setenv(key, "relative")
	if _, err := Directory(); err == nil {
		t.Fatal("accepted relative configuration path")
	}
}
