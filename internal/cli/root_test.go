package cli

import (
	"context"
	"io"
	"testing"

	"github.com/loissascha/dzli"
)

func TestFavoriteAddAndUpdateWithoutSteam(t *testing.T) {
	dir := t.TempDir()
	client, err := dzli.OpenWithOptions(dzli.Options{ConfigDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.AddFavorite(dzli.Favorite{Name: "Original", Target: dzli.Target{Address: "example.org:2302", QueryPort: 27015}}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"First", "Renamed"} {
		cmd := New("test")
		cmd.SetOut(io.Discard)
		cmd.SetArgs([]string{"--config-dir", dir, "favorites", "add", "EXAMPLE.org:2302", "--query-port", "27016", "--name", name})
		if err := cmd.ExecuteContext(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := client.Favorites()
	if err != nil || len(entries) != 1 || entries[0].Name != "Renamed" || entries[0].Address != "example.org:2302" || entries[0].QueryPort != 27016 {
		t.Fatalf("%+v %v", entries, err)
	}
}

func TestQueryPortRequired(t *testing.T) {
	for _, args := range [][]string{{"connect", "host:2302"}, {"favorites", "add", "host:2302", "--name", "Test"}} {
		cmd := New("test")
		cmd.SetArgs(args)
		if err := cmd.Execute(); err == nil {
			t.Fatalf("accepted missing query port: %v", args)
		}
	}
}
