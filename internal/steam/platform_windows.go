package steam

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func rootCandidates() []string {
	return windowsCandidates(func(hive registry.Key, view uint32, value string) string {
		k, err := registry.OpenKey(hive, `Software\Valve\Steam`, registry.QUERY_VALUE|view)
		if err != nil {
			return ""
		}
		defer k.Close()
		s, _, _ := k.GetStringValue(value)
		return s
	})
}

func windowsCandidates(read func(registry.Key, uint32, string) string) []string {
	paths := []string{read(registry.CURRENT_USER, 0, "SteamPath")}
	if exe := read(registry.CURRENT_USER, 0, "SteamExe"); filepath.IsAbs(exe) {
		paths = append(paths, filepath.Dir(exe))
	}
	for _, view := range []uint32{registry.WOW64_32KEY, registry.WOW64_64KEY} {
		paths = append(paths, read(registry.LOCAL_MACHINE, view, "InstallPath"))
	}
	for _, key := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if base := os.Getenv(key); filepath.IsAbs(base) {
			paths = append(paths, filepath.Join(base, "Steam"))
		}
	}
	return paths
}

func Executable(root string) string {
	if root == "" {
		return ""
	}
	path := filepath.Join(root, "steam.exe")
	if ValidateExecutable(path) != nil {
		return ""
	}
	return path
}

func ValidateExecutable(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return fmt.Errorf("expected a Steam .exe file: %s", path)
	}
	return nil
}
