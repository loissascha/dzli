package server

import "testing"

func TestTarget(t *testing.T) {
	for _, input := range []string{"example.org", ":2302", "host:0", "host:65536", "bad host:2302", "bad\nhost:2302", "host:abc"} {
		if _, err := NewTarget(input, 27016); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	if _, err := NewTarget("host:2302", 0); err == nil {
		t.Fatal("accepted missing query port")
	}
	target, err := NewTarget("[::1]:2302", 27016)
	if err != nil || target.QueryAddress() != "[::1]:27016" {
		t.Fatalf("%+v %v", target, err)
	}
}
