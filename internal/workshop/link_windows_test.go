package workshop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJunctionRefusesInvalidTargets(t *testing.T) {
	for _, path := range []string{`\\server\share\mod`, `C:relative`, `C:\` + strings.Repeat("x", 5000)} {
		if _, err := junctionData(path); err == nil {
			t.Errorf("accepted invalid junction target of length %d", len(path))
		}
	}
}

func TestJunctionPublicationPreservesExistingDirectory(t *testing.T) {
	game := t.TempDir()
	link := filepath.Join(game, "@dzli-42")
	if err := os.Mkdir(link, 0700); err != nil {
		t.Fatal(err)
	}
	if err := createLink(t.TempDir(), link); err == nil {
		t.Fatal("replaced existing directory")
	}
	if _, err := os.Readlink(link); err == nil {
		t.Fatal("changed user directory into a junction")
	}
	if entries, err := os.ReadDir(game); err != nil || len(entries) != 1 || entries[0].Name() != "@dzli-42" {
		t.Fatalf("unexpected staging leftovers: %v %v", entries, err)
	}
}
