package source

import "testing"

func TestITunesLive(t *testing.T) {
	if !live() {
		t.Skip("set MTAG_LIVE=1 for network tests")
	}
	r, err := NewITunes("US").Search("jay chou sunny day", 3)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	t.Logf("got %d results", len(r))
	for _, s := range r {
		t.Logf("%+v", s)
	}
}
