package app

import (
	"os"
	"path/filepath"
	"testing"

	"go.senan.xyz/taglib"

	"music-tag/internal/lyrics"
	"music-tag/internal/tag"
)

// 可见顺序在状态没变时复用缓存，过滤或排序变化后重算。
func TestVisibleCacheReuse(t *testing.T) {
	l := newLibrary()
	l.entries = []*tag.FileEntry{
		{Path: "/m/b.mp3", Filename: "b.mp3", Tags: &tag.CommonTags{Title: "Beta"}},
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Alpha"}},
	}
	first := l.visible()
	second := l.visible()
	if &first[0] != &second[0] {
		t.Fatal("unchanged visible() should reuse cached slice")
	}
	l.filter = "Alpha"
	if got := l.visible(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("filtered visible = %v, want [1]", got)
	}
}

// 批量歌词操作只改有歌词的条目，并记下待保存标记。
func TestBatchLyricOp(t *testing.T) {
	a := newApp()
	a.lib.entries = []*tag.FileEntry{
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "A", Lyrics: "[00:01.00]第一行\n\n\n[00:02.00]第二行\n"}},
		{Path: "/m/b.mp3", Filename: "b.mp3", Tags: &tag.CommonTags{Title: "B", Lyrics: ""}},
	}
	a.lib.selected = 0
	a.batchLyricOp("删空行", lyrics.RemoveBlankLines)
	got := a.lib.entries[0]
	if got.Tags.Lyrics != "[00:01.00]第一行\n[00:02.00]第二行" {
		t.Fatalf("lyrics = %q", got.Tags.Lyrics)
	}
	if !got.Dirty || !got.Edited[taglib.Lyrics] {
		t.Fatal("batch lyric edit should mark entry dirty and edited")
	}
	if a.lib.entries[1].Dirty {
		t.Fatal("empty lyrics should be left alone")
	}
}

// 文件名简繁转换会改磁盘上的文件名并同步条目路径。
func TestConvertFilenameChinese(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "周杰伦 - 晴天.mp3")
	if err := os.WriteFile(oldPath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newApp()
	a.lib.dir = dir
	a.lib.entries = []*tag.FileEntry{{Path: oldPath, Filename: filepath.Base(oldPath), Tags: &tag.CommonTags{Title: "晴天"}}}
	a.lib.selected = 0
	a.convertFilenameChinese(true)
	want := filepath.Join(dir, "周傑倫 - 晴天.mp3")
	if a.lib.entries[0].Path != want || a.lib.entries[0].Filename != filepath.Base(want) {
		t.Fatalf("path = %q, want %q", a.lib.entries[0].Path, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("renamed file missing: %v", err)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("old file still exists: %v", err)
	}
}
