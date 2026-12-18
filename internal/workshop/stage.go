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
		_, err := os.Readlink(link)
		if err == nil {
			a, aErr := os.Stat(link)
			b, bErr := os.Stat(item.Path)
			if aErr != nil || bErr != nil || !os.SameFile(a, b) {
				return nil, fmt.Errorf("staging path %s points elsewhere; inspect and remove that link before retrying", link)
			}
		} else {
			if _, statErr := os.Lstat(link); !os.IsNotExist(statErr) {
				return nil, fmt.Errorf("staging path already exists or is inaccessible: %s", link)
			}
			if err := createLink(item.Path, link); err != nil {
				return nil, fmt.Errorf("stage mod %s: %w", name, err)
			}
		}
		names = append(names, name)
	}
	return names, nil
}
