// Package steam discovers native Steam installations and reads their manifests.
package steam

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/loissascha/dzli/internal/vdf"
)

const AppID = "221100"

func ExpandPath(path string) (string, error) {
	if path == "~" || len(path) >= 2 && path[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			path = home
		} else {
			path = filepath.Join(home, path[2:])
		}
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(path)
}

func Roots() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(home, ".local", "share")
	}
	candidates := []string{
		filepath.Join(home, ".steam", "root"),
		filepath.Join(home, ".steam", "steam"),
		filepath.Join(data, "Steam"),
	}
	var roots []string
	seen := map[string]bool{}
	for _, path := range candidates {
		root, err := ExpandPath(path)
		if err == nil && !seen[root] && IsRoot(root) {
			roots = append(roots, root)
			seen[root] = true
		}
	}
	return roots
}

func IsRoot(root string) bool {
	info, err := os.Stat(filepath.Join(root, "steamapps"))
	return err == nil && info.IsDir()
}

func Libraries(root string) ([]string, error) {
	libraries := []string{root}
	path := filepath.Join(root, "steamapps", "libraryfolders.vdf")
	doc, err := vdf.Read(path)
	if os.IsNotExist(err) {
		return libraries, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read Steam libraries: %w", err)
	}
	seen := map[string]bool{root: true}
	for key, value := range doc.Child("libraryfolders") {
		if _, err := strconv.Atoi(key); err != nil {
			continue
		}
		path := value.Text // older Steam format
		if value.Object != nil {
			path = value.Object.Get("path")
		}
		if path == "" {
			continue
		}
		path, err := ExpandPath(path)
		if err != nil {
			continue
		} // Unmounted libraries are not usable.
		if !seen[path] {
			libraries = append(libraries, path)
			seen[path] = true
		}
	}
	sort.Strings(libraries)
	return libraries, nil
}

func GameDir(library string) (string, error) {
	doc, err := vdf.Read(filepath.Join(library, "steamapps", "appmanifest_"+AppID+".acf"))
	if err != nil {
		return "", fmt.Errorf("read DayZ installation: %w", err)
	}
	app := doc.Child("appstate")
	if app.Get("appid") != AppID {
		return "", fmt.Errorf("manifest is not for DayZ")
	}
	dir := app.Get("installdir")
	if dir == "" || filepath.Base(dir) != dir || dir == "." || dir == ".." {
		return "", fmt.Errorf("invalid DayZ installation directory in Steam manifest")
	}
	path := filepath.Join(library, "steamapps", "common", dir)
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("DayZ directory is missing: %s", path)
	}
	return path, nil
}

func DayZLibraries(root string) ([]string, error) {
	libraries, err := Libraries(root)
	if err != nil {
		return nil, err
	}
	var result []string
	for _, library := range libraries {
		if _, err := GameDir(library); err == nil {
			result = append(result, library)
		}
	}
	return result, nil
}
