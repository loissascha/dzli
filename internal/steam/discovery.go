// Package steam discovers native Steam installations and reads their manifests.
package steam

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"

	"github.com/loissascha/dzli/internal/vdf"
)

const AppID = "221100"

func ExpandPath(path string) (string, error) {
	if path == "~" || len(path) >= 2 && path[0] == '~' && os.IsPathSeparator(path[1]) {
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
	return validRoots(rootCandidates())
}

func validRoots(candidates []string) []string {
	var roots []string
	for _, path := range candidates {
		if runtime.GOOS == "windows" && !filepath.IsAbs(path) {
			continue
		}
		root, err := ExpandPath(path)
		if err == nil && !ContainsPath(roots, root) && IsRoot(root) {
			roots = append(roots, root)
		}
	}
	return roots
}

func SamePath(a, b string) bool {
	if a == b {
		return true
	}
	if runtime.GOOS != "windows" || a == "" || b == "" {
		return false
	}
	left, err := os.Stat(a)
	right, otherErr := os.Stat(b)
	return err == nil && otherErr == nil && os.SameFile(left, right)
}

func ContainsPath(paths []string, path string) bool {
	for _, p := range paths {
		if SamePath(p, path) {
			return true
		}
	}
	return false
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
		if !ContainsPath(libraries, path) {
			libraries = append(libraries, path)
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
