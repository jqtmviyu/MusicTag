package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"music-tag/internal/tag"
)

func entry(name, title, artist, album string) *tag.FileEntry {
	return &tag.FileEntry{
		Path:     "/music/" + name,
		Filename: name,
		Tags:     &tag.CommonTags{Title: title, Artist: artist, Album: album},
	}
}

func TestVisibleFilterAndSort(t *testing.T) {
	lib := &library{
		entries: []*tag.FileEntry{
			entry("b.mp3", "Beta", "X", ""),
			entry("a.mp3", "Alpha", "Y", ""),
			entry("c.mp3", "Gamma", "X", ""),
		},
		selected: -1,
	}

	// 不筛选不排序时按扫描顺序。
	if got := lib.visible(); len(got) != 3 || got[0] != 0 {
		t.Fatalf("visible order %v", got)
	}

	// 按艺术家筛选：X 有两条。
	lib.filter = "X"
	got := lib.visible()
	if len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatalf("filter X -> %v", got)
	}

	// 按标题排序后，选中行 0 应该是 Alpha 那条。
	lib.filter = ""
	lib.sort = ui.SortOrder{Column: "标题"}
	got = lib.visible()
	if lib.entries[got[0]].Tags.Title != "Alpha" {
		t.Fatalf("sorted first = %q", lib.entries[got[0]].Tags.Title)
	}
	lib.selected = 0
	if i := lib.current(); i != got[0] {
		t.Fatalf("current %d, want %d", i, got[0])
	}
}

func TestSelectedCountAndTargets(t *testing.T) {
	lib := &library{
		entries:  []*tag.FileEntry{entry("a.mp3", "A", "", ""), entry("b.mp3", "B", "", "")},
		selected: 1,
	}
	if n := lib.selectedCount(); n != 1 {
		t.Fatalf("selectedCount %d", n)
	}
	if tg := lib.targets(); len(tg) != 1 || tg[0] != 1 {
		t.Fatalf("targets %v", tg)
	}
	lib.marked.Add(0)
	if n := lib.selectedCount(); n != 1 {
		t.Fatalf("count with marks %d", n)
	}
	if tg := lib.targets(); len(tg) != 1 || tg[0] != 0 {
		t.Fatalf("targets with marks %v", tg)
	}
}
