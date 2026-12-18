package steam

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDiscoveryDeduplicatesAndFindsSecondaryLibrary(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	root := filepath.Join(home, ".local", "share", "Steam")
	library := filepath.Join(home, "Games With Spaces")
	for _, path := range []string{filepath.Join(root, "steamapps"), filepath.Join(home, ".steam"), filepath.Join(library, "steamapps", "common", "DayZ")} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	var roots []string
	if runtime.GOOS == "windows" {
		roots = validRoots([]string{root, filepath.Join(home, ".local", "share", "STEAM")})
	} else {
		for _, name := range []string{"root", "steam"} {
			if err := os.Symlink(root, filepath.Join(home, ".steam", name)); err != nil {
				t.Fatal(err)
			}
		}
		roots = Roots()
	}
	if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(fmt.Sprintf(`"libraryfolders" { "0" { "path" %q } "1" { "path" %q } }`, root, library)), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(library, "steamapps", "appmanifest_221100.acf"), []byte(`"AppState" { "appid" "221100" "installdir" "DayZ" }`), 0644); err != nil {
		t.Fatal(err)
	}
	canonical, _ := filepath.EvalSymlinks(root)
	if len(roots) != 1 || roots[0] != canonical {
		t.Fatalf("roots: %v", roots)
	}
	libraries, err := DayZLibraries(roots[0])
	canonical, _ = filepath.EvalSymlinks(library)
	if err != nil || len(libraries) != 1 || libraries[0] != canonical {
		t.Fatalf("libraries: %v %v", libraries, err)
	}
}
