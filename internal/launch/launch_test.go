package launch

import (
	"slices"
	"testing"

	"github.com/loissascha/dzli/internal/server"
)

func TestArguments(t *testing.T) {
	target, _ := server.NewTarget("example.org:2302", 27016)
	args, err := Arguments(target, "Two Words", []string{"@dzli-123", "@dzli-456"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"-connect=example.org:2302", "-name=Two Words", "-mod=@dzli-123;@dzli-456", "-nolauncher"} {
		if !slices.Contains(args, want) {
			t.Fatalf("missing single argument %q: %v", want, args)
		}
	}
	for _, bad := range []string{"@dzli-1;other", "../mod", "@dzli-1\""} {
		if _, err := Arguments(target, "Test", []string{bad}); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}
