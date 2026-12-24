package history

import (
	"path/filepath"
	"testing"
)

// 记录后能取回，Drop 后取不到；重启后从磁盘恢复。
func TestRecordAndReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hist.json")

	s := Open(path)
	s.Record("/a.mp3", map[string]string{"title": "旧标题"})
	if snap, ok := s.Last("/a.mp3"); !ok || snap.Tags["title"] != "旧标题" {
		t.Fatalf("Last = %+v ok=%v", snap, ok)
	}

	// 重新打开应该还能读到，模拟重启。
	s2 := Open(path)
	if snap, ok := s2.Last("/a.mp3"); !ok || snap.Tags["title"] != "旧标题" {
		t.Fatalf("reload lost: %+v ok=%v", snap, ok)
	}

	s2.Drop("/a.mp3")
	if _, ok := s2.Last("/a.mp3"); ok {
		t.Fatal("Drop 后仍能取到")
	}
	// Drop 也要落盘。
	s3 := Open(path)
	if _, ok := s3.Last("/a.mp3"); ok {
		t.Fatal("Drop 没落盘")
	}
}

// Clear 清空后内存和磁盘都取不到旧快照。
func TestClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hist.json")
	s := Open(path)
	s.Record("/a.mp3", map[string]string{"title": "旧标题"})
	s.Clear()
	if _, ok := s.Last("/a.mp3"); ok {
		t.Fatal("Clear 后内存仍有快照")
	}
	if _, ok := Open(path).Last("/a.mp3"); ok {
		t.Fatal("Clear 没落盘")
	}
}
