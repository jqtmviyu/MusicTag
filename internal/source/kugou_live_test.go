package source

import "testing"

func TestKugouLyricsLive(t *testing.T) {
	if !live() {
		t.Skip("set MTAG_LIVE=1")
	}
	src := NewKugou()
	rs, err := src.Search("晴天 周杰伦", 3)
	if err != nil || len(rs) == 0 {
		t.Fatalf("search: %v n=%d", err, len(rs))
	}
	lyr, _, err := src.GetLyrics(&rs[0])
	if err != nil {
		t.Fatalf("lyrics: %v", err)
	}
	if lyr == "" {
		t.Fatal("空歌词")
	}
	t.Logf("歌词前 120 字:\n%.120s", lyr)
}
