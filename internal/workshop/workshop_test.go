package workshop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/loissascha/dzli/internal/server"
)

func fixture(t *testing.T, manifest string) string {
	t.Helper()
	library := t.TempDir()
	workshop := filepath.Join(library, "steamapps", "workshop")
	path := filepath.Join(workshop, "content", "221100", "123")
	if err := os.MkdirAll(filepath.Join(path, "addons"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "meta.cpp"), []byte(`name = "Test";`), 0644); err != nil {
		t.Fatal(err)
	}
	if manifest != "" {
		if err := os.WriteFile(filepath.Join(workshop, "appworkshop_221100.acf"), []byte(manifest), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return library
}

const readyManifest = `"AppWorkshop" {
"appid" "221100"
"NeedsUpdate" "0"
"NeedsDownload" "0"
"WorkshopItemsInstalled" { "123" { "manifest" "900" "timeupdated" "100" } }
"WorkshopItemDetails" { "123" { "manifest" "900" "timeupdated" "100" } }
}`

func TestReadiness(t *testing.T) {
	for _, tc := range []struct {
		name, manifest string
		ready          bool
	}{
		{"complete", readyManifest, true},
		{"folder without manifest", "", false},
		{"pending update", strings.Replace(readyManifest, `"NeedsUpdate" "0"`, `"NeedsUpdate" "1"`, 1), false},
		{"pending download", strings.Replace(readyManifest, `"NeedsDownload" "0"`, `"NeedsDownload" "1"`, 1), false},
		{"version mismatch", strings.Replace(readyManifest, `"manifest" "900"`, `"manifest" "899"`, 1), false},
		{"newer item", strings.Replace(readyManifest, `"timeupdated" "100"`, `"timeupdated" "99"`, 1), false},
		{"incomplete manifest", `"AppWorkshop" {`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			library := fixture(t, tc.manifest)
			s := Inspect([]string{library}, []server.Mod{{ID: 123, Name: "Test"}})
			if s.Ready() != tc.ready {
				t.Fatalf("readiness %v: %+v", s.Ready(), s.Items)
			}
		})
	}
}

func TestStagePreservesUserFiles(t *testing.T) {
	library := fixture(t, readyManifest)
	s := Inspect([]string{library}, []server.Mod{{ID: 123}})
	game := t.TempDir()
	names, err := Stage(game, s)
	if err != nil || len(names) != 1 {
		t.Fatalf("%v %v", names, err)
	}
	if _, err := Stage(game, s); err != nil {
		t.Fatalf("not idempotent: %v", err)
	}
	link := filepath.Join(game, names[0])
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(link, []byte("user data"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Stage(game, s); err == nil {
		t.Fatal("overwrote user file")
	}
	data, _ := os.ReadFile(link)
	if string(data) != "user data" {
		t.Fatal("user file changed")
	}
}
