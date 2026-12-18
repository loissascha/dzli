package steam

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestWindowsDiscovery(t *testing.T) {
	base := t.TempDir()
	t.Setenv("ProgramFiles", base)
	t.Setenv("ProgramFiles(x86)", base)
	user, machine, fallback := filepath.Join(base, "My Steam"), filepath.Join(base, "Machine"), filepath.Join(base, "Steam")
	for _, root := range []string{user, machine, fallback} {
		if err := os.MkdirAll(filepath.Join(root, "steamapps"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	exe := filepath.Join(user, "steam.exe")
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}
	candidates := windowsCandidates(func(hive registry.Key, view uint32, key string) string {
		switch {
		case hive == registry.CURRENT_USER && key == "SteamExe":
			return filepath.ToSlash(exe)
		case hive == registry.LOCAL_MACHINE && view == registry.WOW64_32KEY && key == "InstallPath":
			return machine
		}
		return ""
	})
	roots := validRoots(candidates)
	if len(roots) != 3 || !SamePath(roots[0], user) || !SamePath(roots[1], machine) || !SamePath(roots[2], fallback) || Executable(user) != exe {
		t.Fatalf("discovered %v", roots)
	}
	if Executable("") != "" || ValidateExecutable(user) == nil {
		t.Fatal("invalid Steam executable accepted")
	}
}
