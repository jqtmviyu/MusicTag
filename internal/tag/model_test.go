package tag

import (
	"os"
	"path/filepath"
	"testing"

	"go.senan.xyz/taglib"
)

// 一个最小的 MP3：ID3v2.3 头 + 一帧静音头，够 TagLib 认出格式。
func minimalMP3(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.mp3")
	data := []byte{
		'I', 'D', '3', 0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0a,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xFF, 0xFB, 0x90, 0x00,
	}
	for i := 0; i < 200; i++ {
		data = append(data, 0)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// 保存时不该把用户没改的字段抹掉：空字段跳过，而不是写成空串。
func TestWriteKeepsUntouchedFields(t *testing.T) {
	path := minimalMP3(t)
	base := &CommonTags{Title: "T", Artist: "A", Album: "Al", Date: "2020"}
	if err := WriteTags(path, base); err != nil {
		t.Fatalf("first write: %v", err)
	}

	// 只改标题，其余留空。
	if err := WriteTags(path, &CommonTags{Title: "T2"}); err != nil {
		t.Fatalf("second write: %v", err)
	}

	got, err := taglib.ReadTags(path)
	if err != nil {
		t.Fatal(err)
	}
	tags := FromTaglibMap(got)
	if tags.Title != "T2" {
		t.Errorf("title = %q", tags.Title)
	}
	if tags.Artist != "A" || tags.Album != "Al" || tags.Date != "2020" {
		t.Errorf("untouched fields lost: %+v", tags)
	}
}

// 清空单个字段要真落盘：写空值，而不是被"跳过空值"吃掉。
func TestWriteEditedClearsSingleField(t *testing.T) {
	path := minimalMP3(t)
	if err := WriteTags(path, &CommonTags{Title: "T", Artist: "A", Album: "Al"}); err != nil {
		t.Fatal(err)
	}

	// 用户清空了 artist，只把这一项标为已改。
	if err := WriteEdited(path, &CommonTags{Title: "T", Album: "Al"}, map[string]bool{
		taglib.Artist: true,
	}); err != nil {
		t.Fatalf("WriteEdited: %v", err)
	}

	got, err := taglib.ReadTags(path)
	if err != nil {
		t.Fatal(err)
	}
	tags := FromTaglibMap(got)
	if tags.Artist != "" {
		t.Errorf("artist should be cleared, got %q", tags.Artist)
	}
	if tags.Title != "T" || tags.Album != "Al" {
		t.Errorf("other fields lost: %+v", tags)
	}
}

// 清空标签要把所有字段都去掉。
func TestClearTags(t *testing.T) {
	path := minimalMP3(t)
	if err := WriteTags(path, &CommonTags{Title: "T", Artist: "A"}); err != nil {
		t.Fatal(err)
	}
	if err := ClearTags(path); err != nil {
		t.Fatal(err)
	}
	got, err := taglib.ReadTags(path)
	if err != nil {
		t.Fatal(err)
	}
	if tags := FromTaglibMap(got); tags.Title != "" || tags.Artist != "" {
		t.Errorf("tags survived clear: %+v", tags)
	}
}
