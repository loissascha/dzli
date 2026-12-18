//go:build unix

package steam

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func rootCandidates() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(home, ".local", "share")
	}
	return []string{
		filepath.Join(home, ".steam", "root"),
		filepath.Join(home, ".steam", "steam"),
		filepath.Join(data, "Steam"),
	}
}

func Executable(_ string) string {
	path, err := exec.LookPath("steam")
	if err != nil {
		return ""
	}
	return path
}

func ValidateExecutable(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
		return fmt.Errorf("not an executable file: %s", path)
	}
	return nil
}
