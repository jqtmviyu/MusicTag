package source

import "testing"

func TestBrainzLive(t *testing.T) {
	if !live() {
		t.Skip("set MTAG_LIVE=1 for network tests")
	}
	r, err := NewBrainz().Search(`recording:"Qing Tian" AND artist:"Jay Chou"`, 3)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	t.Logf("got %d results", len(r))
	for _, s := range r {
		t.Logf("%+v", s)
	}
}
