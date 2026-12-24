package app

import (
	"path/filepath"
	"testing"

	"music-tag/internal/tag"
)

// 搜索条件：勾了艺术家/专辑就拼进搜索词，选文件名时只用文件名。
func TestQueryForSearchConditions(t *testing.T) {
	a := newApp()
	e := &tag.FileEntry{
		Path:     "/m/a.mp3",
		Filename: "file name.mp3",
		Tags:     &tag.CommonTags{Title: "Title", Artist: "Artist", Album: "Album"},
	}
	a.set.SearchUseArtist = true
	a.set.SearchUseAlbum = true
	if got := a.queryFor(e); got != "Title Artist Album" {
		t.Fatalf("query = %q", got)
	}
	a.set.SearchUseArtist = false
	if got := a.queryFor(e); got != "Title Album" {
		t.Fatalf("query without artist = %q", got)
	}
	a.set.SearchUseOnlyFilename = true
	if got := a.queryFor(e); got != "file name" {
		t.Fatalf("filename query = %q", got)
	}
}

// Lrc 落盘路径跟随目录和文件名格式，编码按设置转换。
func TestLyricOutPathAndEncoding(t *testing.T) {
	s := defaultSettings()
	tags := &tag.CommonTags{Title: "晴天", Artist: "周杰伦"}
	audio := "/music/01.mp3"
	if got := s.lyricOutPath(audio, tags); got != "/music/01.lrc" {
		t.Fatalf("default path = %q", got)
	}
	s.Lyric.SaveDir = "/lrcout"
	s.Lyric.SaveNameFormat = "Artist_Title"
	if got := s.lyricOutPath(audio, tags); got != filepath.Join("/lrcout", "周杰伦 - 晴天.lrc") {
		t.Fatalf("custom path = %q", got)
	}
	s.Lyric.SaveNameFormat = "Title_Artist"
	if got := s.lyricOutPath(audio, tags); got != filepath.Join("/lrcout", "晴天 - 周杰伦.lrc") {
		t.Fatalf("title-artist path = %q", got)
	}
	// 缺标签时退回和歌曲同名。
	if got := s.lyricOutPath(audio, &tag.CommonTags{}); got != filepath.Join("/lrcout", "01.lrc") {
		t.Fatalf("fallback path = %q", got)
	}

	s.Lyric.SaveEncoding = "UTF-8"
	b, err := s.encodeLyric("晴天")
	if err != nil || string(b) != "晴天" {
		t.Fatalf("utf8 encode = %q %v", b, err)
	}
	s.Lyric.SaveEncoding = "GBK"
	b, err = s.encodeLyric("晴天")
	if err != nil || len(b) != 4 || string(b) == "晴天" {
		t.Fatalf("gbk encode = %v %v", b, err)
	}
}
