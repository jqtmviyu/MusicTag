package source

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// 咪咕搜索解析字段：歌手多人用 / 连接，封面取最大尺寸并转 jpg，歌词去掉 BOM。
func TestMiguSearchAndLyrics(t *testing.T) {
	var base string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/MIGUM2.0/v1.0/content/search_all.do":
			if r.URL.Query().Get("text") != "晴天 周杰伦" {
				t.Errorf("text = %q", r.URL.Query().Get("text"))
			}
			if !strings.Contains(r.URL.Query().Get("searchSwitch"), `"song":1`) {
				t.Errorf("searchSwitch = %q", r.URL.Query().Get("searchSwitch"))
			}
			fmt.Fprintf(w, `{"code":"000000","songResultData":{"result":[
				{"id":"3790007","copyrightId":"60054701923","name":"晴天",
				 "singers":[{"name":"周杰伦"}],"albums":[{"name":"叶惠美"}],
				 "lyricUrl":"%s/lyric",
				 "trcUrl":"%s/trc",
				 "imgItems":[{"imgSizeType":"01","img":"%s/s.webp"},{"imgSizeType":"03","img":"%s/l.webp"}]}
			]}}`, base, base, base, base)
		case "/lyric":
			w.Write([]byte("\uFEFF[00:01.00]晴天 - 周杰伦\n[00:05.00]故事的小黄花\n"))
		case "/trc":
			w.Write([]byte("\uFEFF[00:05.00]The story's little yellow flower\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	base = srv.URL

	src := NewMigu()
	src.client = srv.Client()
	src.baseURL = srv.URL

	results, err := src.Search("晴天 周杰伦", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %d, want 1", len(results))
	}
	r := results[0]
	if r.Source != "migu" || r.Title != "晴天" || r.Artist != "周杰伦" || r.Album != "叶惠美" || r.SourceID != "60054701923" {
		t.Fatalf("unexpected result: %+v", r)
	}
	if r.CoverURL != srv.URL+"/l.jpg" {
		t.Fatalf("cover = %q, want largest jpg", r.CoverURL)
	}
	if src.GetCoverURL(&r) != r.CoverURL {
		t.Fatal("GetCoverURL should return cover url")
	}

	lyrics, trans, err := src.GetLyrics(&r)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(lyrics, "\uFEFF") || !strings.HasPrefix(lyrics, "[00:01.00]晴天 - 周杰伦") {
		t.Fatalf("lyrics = %q", lyrics)
	}
	if trans != "[00:05.00]The story's little yellow flower\n" {
		t.Fatalf("trans = %q", trans)
	}
}

// 联网冒烟测试：设置 MIGU_LIVE=1 时真实请求咪咕搜索并取歌词。
func TestMiguLive(t *testing.T) {
	if os.Getenv("MIGU_LIVE") == "" {
		t.Skip("set MIGU_LIVE=1 for live Migu test")
	}
	src := NewMigu()
	results, err := src.Search("晴天 周杰伦", 5)
	if err != nil || len(results) == 0 {
		t.Fatalf("search: results=%d err=%v", len(results), err)
	}
	r := results[0]
	if r.CoverURL == "" || r.LyricsURL == "" {
		t.Fatalf("missing cover or lyrics url: %+v", r)
	}
	t.Logf("first result: %s - %s (%s) cover=%s", r.Title, r.Artist, r.Album, r.CoverURL)
	lyrics, _, err := src.GetLyrics(&r)
	if err != nil || !strings.Contains(lyrics, "故事的小黄花") {
		t.Fatalf("lyrics=%q err=%v", lyrics, err)
	}
}
