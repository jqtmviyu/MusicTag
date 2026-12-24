package source

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// lrclib 搜索解析记录，歌词优先取带时间轴的版本。
func TestLrclibSearchAndLyrics(t *testing.T) {
	var sawUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawUA = r.Header.Get("User-Agent")
		switch {
		case r.URL.Path == "/api/search":
			if r.URL.Query().Get("q") == "" {
				t.Errorf("search query missing: %s", r.URL.RawQuery)
			}
			w.Write([]byte(`[
				{"id":1,"trackName":"晴天","artistName":"周杰伦","albumName":"叶惠美","duration":270,"instrumental":false,"syncedLyrics":"[00:01.00]第一行","plainLyrics":"第一行"},
				{"id":2,"trackName":"纯音乐","artistName":"X","duration":100,"instrumental":true,"syncedLyrics":"","plainLyrics":""}
			]`))
		case r.URL.Path == "/api/get/1":
			w.Write([]byte(`{"id":1,"trackName":"晴天","syncedLyrics":"[00:01.00]第一行\n[00:02.00]第二行","plainLyrics":"第一行\n第二行"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	src := NewLrclib()
	src.client = srv.Client()
	src.baseURL = srv.URL
	src.minGap = 0

	results, err := src.Search("晴天 周杰伦", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %d, want 1 (instrumental without lyrics filtered)", len(results))
	}
	r := results[0]
	if r.Source != "lrclib" || r.Title != "晴天" || r.DurationMS != 270000 || r.LyricsURL != srv.URL+"/api/get/1" {
		t.Fatalf("unexpected result: %+v", r)
	}
	if !strings.Contains(sawUA, "Music-Tag") {
		t.Fatalf("User-Agent = %q, want identifiable client", sawUA)
	}

	lyrics, trans, err := src.GetLyrics(&r)
	if err != nil {
		t.Fatal(err)
	}
	if lyrics != "[00:01.00]第一行\n[00:02.00]第二行" || trans != "" {
		t.Fatalf("lyrics = %q, trans = %q", lyrics, trans)
	}
	if src.GetCoverURL(&r) != "" {
		t.Fatal("lrclib should not return a cover URL")
	}
}

// 只有纯文本歌词时回退到 plainLyrics；404 返回可读错误。
func TestLrclibPlainLyricsAndNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/get/2" {
			w.Write([]byte(`{"id":2,"trackName":"X","syncedLyrics":"","plainLyrics":"只有一行词"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	src := NewLrclib()
	src.client = srv.Client()
	src.baseURL = srv.URL
	src.minGap = 0

	lyrics, _, err := src.GetLyrics(&SearchResult{LyricsURL: srv.URL + "/api/get/2"})
	if err != nil || lyrics != "只有一行词" {
		t.Fatalf("plain fallback: lyrics=%q err=%v", lyrics, err)
	}
	if _, _, err := src.GetLyrics(&SearchResult{LyricsURL: srv.URL + "/api/get/404"}); err == nil {
		t.Fatal("404 should return error")
	}
}
