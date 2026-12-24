package scanner

import (
	"testing"

	"music-tag/internal/tag"
)

// 扩展名列表决定哪些文件被处理；空列表退回内置支持集合。
func TestAllowedExts(t *testing.T) {
	all := AllowedExts("")
	if !all[".mp3"] || !all[".flac"] {
		t.Fatalf("empty list should allow built-ins: %v", all)
	}
	only := AllowedExts(".mp3;flac;.xyz")
	if !only[".mp3"] || !only[".flac"] {
		t.Fatalf("custom list missing entries: %v", only)
	}
	if only[".m4a"] || only[".xyz"] {
		t.Fatalf("custom list allowed unwanted ext: %v", only)
	}
}

// 时长过滤只跳过短于阈值的文件，零阈值全部放行。
func TestFilterAllowEntry(t *testing.T) {
	short := &tag.FileEntry{Props: &tag.AudioProperties{LengthMS: 5000}}
	long := &tag.FileEntry{Props: &tag.AudioProperties{LengthMS: 60000}}
	if !(Filter{}).AllowEntry(short) {
		t.Fatal("zero filter should allow all")
	}
	f := Filter{MinDurationMS: 10000}
	if f.AllowEntry(short) {
		t.Fatal("short file should be filtered")
	}
	if !f.AllowEntry(long) {
		t.Fatal("long file should pass")
	}
}
