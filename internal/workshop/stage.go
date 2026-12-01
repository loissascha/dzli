package workshop

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// Stage uses deterministic relative mod names inside the game directory.
// Existing files and links pointing elsewhere are never overwritten.
func Stage(gameDir string, snapshot Snapshot) ([]string, error) {
	if !snapshot.Ready() {
		return nil, fmt.Errorf("cannot stage incomplete Workshop items")
	}
	names := make([]string, 0, len(snapshot.Items))
	for _, item := range snapshot.Items {
		if item.Mod.ID == 0 || !filepath.IsAbs(item.Path) {
			return nil, fmt.Errorf("invalid Workshop staging input")
		}
		name := "@dzli-" + strconv.FormatUint(item.Mod.ID, 10)
		link := filepath.Join(gameDir, name)
		existing, err := os.Readlink(link)
		if err == nil {
			if !filepath.IsAbs(existing) {
				existing = filepath.Join(gameDir, existing)
			}
			a, aErr := filepath.EvalSymlinks(existing)
			b, bErr := filepath.EvalSymlinks(item.Path)
			if aErr != nil || bErr != nil || a != b {
				return nil, fmt.Errorf("staging path %s points elsewhere; inspect and remove that link before retrying", link)
			}
		} else {
			if _, statErr := os.Lstat(link); !os.IsNotExist(statErr) {
				return nil, fmt.Errorf("staging path already exists or is inaccessible: %s", link)
			}
			if err := os.Symlink(item.Path, link); err != nil {
				return nil, fmt.Errorf("stage mod: %w", err)
			}
		}
		names = append(names, name)
	}
	return names, nil
}
