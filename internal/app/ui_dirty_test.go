package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"go.senan.xyz/taglib"

	"music-tag/internal/tag"
)

// 只改标题时，表格中只有标题列那一格有警示底色，同一行其他列保持原样。
func TestDirtyCellTint(t *testing.T) {
	a := newApp()
	a.lib.entries = []*tag.FileEntry{
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Clean", Artist: "CleanArtist"}},
		{Path: "/m/b.mp3", Filename: "b.mp3", Tags: &tag.CommonTags{Title: "Dirty", Artist: "DirtyArtist"},
			Dirty: true, Edited: map[string]bool{taglib.Title: true}},
	}
	tt := ui.NewTester(a.view, 1200, 800)
	img := tt.Image()
	dirtyTitle, ok := tt.Find("Dirty")
	if !ok {
		t.Fatal("dirty title cell not found")
	}
	cleanTitle, ok := tt.Find("Clean")
	if !ok {
		t.Fatal("clean title cell not found")
	}
	// 采样点放在文字左侧的空白里，避开字形笔画。
	dirtyPx := img.RGBAAt(int(dirtyTitle.X)-8, int(dirtyTitle.Y+dirtyTitle.H/2))
	cleanPx := img.RGBAAt(int(cleanTitle.X)-8, int(cleanTitle.Y+cleanTitle.H/2))
	if dirtyPx == cleanPx {
		t.Fatalf("dirty title cell and clean title cell look the same: %v", dirtyPx)
	}
	if dirtyPx.R <= dirtyPx.B {
		t.Fatalf("dirty cell should lean warm, got %v", dirtyPx)
	}
	// 同一行的艺术家列没有改过，底色应与干净行的艺术家列一致。
	dirtyArtist, ok := tt.Find("DirtyArtist")
	if !ok {
		t.Fatal("dirty artist cell not found")
	}
	cleanArtist, ok := tt.Find("CleanArtist")
	if !ok {
		t.Fatal("clean artist cell not found")
	}
	sameRowPx := img.RGBAAt(int(dirtyArtist.X)-8, int(dirtyArtist.Y+dirtyArtist.H/2))
	cleanArtistPx := img.RGBAAt(int(cleanArtist.X)-8, int(cleanArtist.Y+cleanArtist.H/2))
	if sameRowPx != cleanArtistPx {
		t.Fatalf("unmodified artist cell should not be tinted: %v vs %v", sameRowPx, cleanArtistPx)
	}
}

// 左栏里改过的字段输入框有淡底色和警示色标签，未改的字段保持原样。
func TestDirtyPanelInput(t *testing.T) {
	mk := func(edited bool) *app {
		a := newApp()
		e := &tag.FileEntry{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Same", Artist: "SameArtist"}}
		if edited {
			e.Dirty = true
			e.Edited = map[string]bool{taglib.Title: true}
		}
		a.lib.entries = []*tag.FileEntry{e}
		a.lib.selected = 0
		return a
	}
	clean := ui.NewTester(mk(false).view, 1200, 800)
	dirty := ui.NewTester(mk(true).view, 1200, 800)
	cleanLabel, ok := clean.Find("标题")
	if !ok {
		t.Fatal("title label not found")
	}
	dirtyLabel, ok := dirty.Find("标题")
	if !ok {
		t.Fatal("dirty title label not found")
	}
	// 标题输入框紧贴在标签下方，取标签右下方空白处采样，避开文字笔画。
	sample := func(tt *ui.Tester, label ui.Rect) (uint8, uint8, uint8) {
		px := tt.Image().RGBAAt(int(label.X)+120, int(label.Y+label.H)+12)
		return px.R, px.G, px.B
	}
	cr, cg, cb := sample(clean, cleanLabel)
	dr, dg, db := sample(dirty, dirtyLabel)
	if cr == dr && cg == dg && cb == db {
		t.Fatalf("dirty input and clean input look the same: %v,%v,%v", dr, dg, db)
	}
	if dr <= db {
		t.Fatalf("dirty input should lean warm, got %v,%v,%v", dr, dg, db)
	}
}

// Revert 把标签还原成原始值并清掉修改标记；没改过时什么也不做。
func TestEntryRevert(t *testing.T) {
	orig := &tag.CommonTags{Title: "Old", Artist: "A"}
	e := &tag.FileEntry{Path: "/m/a.mp3", Tags: &tag.CommonTags{Title: "New", Artist: "A"}, Orig: orig, Dirty: true, Edited: map[string]bool{taglib.Title: true}}
	if !e.Revert() {
		t.Fatal("Revert should report a change")
	}
	if e.Tags.Title != "Old" || e.Dirty || e.Edited != nil {
		t.Fatalf("after revert: %+v dirty=%v edited=%v", e.Tags, e.Dirty, e.Edited)
	}
	if e.Revert() {
		t.Fatal("second revert should be a no-op")
	}
}

// 还原所选文件的内存修改，同时把歌词编辑器草稿更新回去。
func TestRevertDirtySyncsLyricDraft(t *testing.T) {
	a := newApp()
	orig := &tag.CommonTags{Title: "Old", Lyrics: "old lyric"}
	e := &tag.FileEntry{
		Path: "/m/a.mp3", Filename: "a.mp3",
		Tags:   &tag.CommonTags{Title: "New", Lyrics: "new lyric"},
		Orig:   orig,
		Dirty:  true,
		Edited: map[string]bool{taglib.Title: true, taglib.Lyrics: true},
	}
	clean := &tag.FileEntry{Path: "/m/b.mp3", Filename: "b.mp3", Tags: &tag.CommonTags{Title: "B"}}
	a.lib.entries = []*tag.FileEntry{e, clean}
	a.lib.selected = 0
	a.lyricPath = e.Path
	a.lyricDraft = e.Tags.Lyrics

	a.revertDirty()
	if e.Tags.Title != "Old" || e.Tags.Lyrics != "old lyric" || e.Dirty || len(e.Edited) != 0 {
		t.Fatalf("revert result: %+v dirty=%v edited=%v", e.Tags, e.Dirty, e.Edited)
	}
	if a.lyricDraft != "old lyric" {
		t.Fatalf("lyric draft = %q", a.lyricDraft)
	}
	if clean.Dirty {
		t.Fatal("clean entry should be untouched")
	}
	// 再按一次没有可还原的修改，给出提示。
	a.revertDirty()
	if a.note != tr("没有未保存的修改") {
		t.Fatalf("note = %q", a.note)
	}
}

// 有勾选时只还原勾选的条目，未勾选的保持原样。
func TestRevertTargets(t *testing.T) {
	a := newApp()
	mk := func(name, title string, dirty bool) *tag.FileEntry {
		orig := &tag.CommonTags{Title: "old-" + name}
		e := &tag.FileEntry{Path: "/m/" + name, Filename: name, Tags: &tag.CommonTags{Title: title}, Orig: orig}
		if dirty {
			e.MarkEdited(taglib.Title)
		}
		return e
	}
	e1 := mk("a.mp3", "new-a", true)
	e2 := mk("b.mp3", "new-b", true)
	e3 := mk("c.mp3", "new-c", true)
	a.lib.entries = []*tag.FileEntry{e1, e2, e3}
	a.lib.selected = 0
	a.lib.marked.Add(1)
	a.revertDirty()
	if e2.Dirty || e2.Tags.Title != "old-b.mp3" {
		t.Fatalf("revert marked: %+v dirty=%v", e2.Tags, e2.Dirty)
	}
	if !e1.Dirty || !e3.Dirty {
		t.Fatalf("unmarked entries should be untouched: e1=%v e3=%v", e1.Dirty, e3.Dirty)
	}
}

// 快捷键 Cmd+Shift+Z 还原未保存修改。
func TestRevertShortcut(t *testing.T) {
	a := newApp()
	orig := &tag.CommonTags{Title: "Old"}
	e := &tag.FileEntry{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "New"}, Orig: orig}
	e.MarkEdited(taglib.Title)
	a.lib.entries = []*tag.FileEntry{e}
	a.lib.selected = 0
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Frame()
	if e.Dirty || e.Tags.Title != "Old" {
		t.Fatalf("Cmd+Shift+Z did not revert: %+v dirty=%v", e.Tags, e.Dirty)
	}
}

// 左栏不再显示「已修改未保存」徽标和「还原」按钮，脏状态只靠警示样式表达。
func TestPanelHasNoDirtyBadgeOrRevertButton(t *testing.T) {
	a := newApp()
	e := &tag.FileEntry{
		Path: "/m/a.mp3", Filename: "a.mp3",
		Tags:   &tag.CommonTags{Title: "New", Artist: "A"},
		Orig:   &tag.CommonTags{Title: "Old", Artist: "A"},
		Dirty:  true,
		Edited: map[string]bool{taglib.Title: true},
	}
	a.lib.entries = []*tag.FileEntry{e}
	a.lib.selected = 0
	tt := ui.NewTester(a.view, 1200, 800)
	if tt.HasText("已修改未保存") {
		t.Fatalf("dirty badge should be gone: %q", tt.Texts())
	}
	if err := tt.Click("还原"); err == nil {
		t.Fatal("revert button should be gone from panel")
	}
	if e.Tags.Title != "New" || !e.Dirty {
		t.Fatalf("entry changed unexpectedly: %+v dirty=%v", e.Tags, e.Dirty)
	}
}

// 把字段改回原值后，该字段不再算已修改，整条记录也不再是脏的。
func TestEditBackToOriginalClearsDirty(t *testing.T) {
	e := &tag.FileEntry{
		Path: "/m/a.mp3", Filename: "a.mp3",
		Tags: &tag.CommonTags{Title: "Old", Artist: "A"},
		Orig: &tag.CommonTags{Title: "Old", Artist: "A"},
	}
	e.Tags.Title = "New"
	e.MarkEdited(taglib.Title)
	if !e.Dirty || !e.Edited[taglib.Title] {
		t.Fatalf("edit should mark dirty: dirty=%v edited=%v", e.Dirty, e.Edited)
	}
	e.Tags.Title = "Old"
	e.MarkEdited(taglib.Title)
	if e.Dirty || len(e.Edited) != 0 {
		t.Fatalf("editing back should clear dirty: dirty=%v edited=%v", e.Dirty, e.Edited)
	}
}

// 在左栏输入框里把标题改成原值后，表格里的脏标记和面板的脏样式都会消失。
func TestTypingBackClearsDirtyUI(t *testing.T) {
	a := newApp()
	e := &tag.FileEntry{
		Path: "/m/a.mp3", Filename: "a.mp3",
		Tags:   &tag.CommonTags{Title: "Old", Artist: "A"},
		Orig:   &tag.CommonTags{Title: "Old", Artist: "A"},
		Dirty:  true,
		Edited: map[string]bool{taglib.Title: true},
	}
	e.Tags.Title = "New"
	a.lib.entries = []*tag.FileEntry{e}
	a.lib.selected = 0
	tt := ui.NewTester(a.view, 1200, 800)
	label, ok := tt.Find("标题")
	if !ok {
		t.Fatal("title label not found")
	}
	// 点标签下方的输入框空白处拿到键盘焦点，再全选输入原值。
	tt.ClickAt(label.X+20, label.Y+label.H+16)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Old")
	tt.Frame()
	if e.Dirty || len(e.Edited) != 0 {
		t.Fatalf("typing back should clear dirty: dirty=%v edited=%v title=%q", e.Dirty, e.Edited, e.Tags.Title)
	}
}
