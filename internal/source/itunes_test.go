package source

import "testing"

// iTunes 封面把 100×100 缩略图换成 800×800 高清图。
func TestITunesCoverUpscale(t *testing.T) {
	src := NewITunes("US")
	got := src.GetCoverURL(&SearchResult{CoverURL: "https://is1-ssl.mzstatic.com/image/thumb/x/100x100bb.jpg"})
	want := "https://is1-ssl.mzstatic.com/image/thumb/x/800x800bb.jpg"
	if got != want {
		t.Fatalf("cover url = %q, want %q", got, want)
	}
	if src.GetCoverURL(&SearchResult{}) != "" {
		t.Fatal("empty result should have no cover")
	}
}
