package app

import (
	"os"
	"path/filepath"
	"testing"

	"music-tag/internal/tag"
)

// 写盘后重读会拿到文件里的最新标签，供主线程替换条目。
func TestWriteFileSyncReadsBackUpdatedEntry(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.mp3")
	if err := os.WriteFile(p, minimalMP3Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	updated, err := writeFileSync(p, func() error {
		return tag.WriteTags(p, &tag.CommonTags{Title: "New", Artist: "A"})
	})
	if err != nil {
		t.Fatalf("writeFileSync: %v", err)
	}
	if updated == nil || updated.Tags.Title != "New" || updated.Tags.Artist != "A" {
		t.Fatalf("updated = %+v", updated)
	}
}
