package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"music-tag/internal/tag"
)

// 视图能在无窗口的 Tester 里构建出来，表格显示扫描到的条目。
func TestViewBuildsTable(t *testing.T) {
	a := newApp()
	a.lib.entries = []*tag.FileEntry{
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Alpha", Artist: "X"}},
		{Path: "/m/b.mp3", Filename: "b.mp3", Tags: &tag.CommonTags{Title: "Beta", Artist: "Y"}},
	}
	a.lib.selected = 0

	tt := ui.NewTester(a.view, 1200, 800)
	if !tt.HasText("Alpha") || !tt.HasText("Beta") {
		t.Fatalf("table rows missing: %q", tt.Texts())
	}
	if !tt.HasText("a.mp3") {
		t.Fatalf("filename column missing: %q", tt.Texts())
	}
}

// 改筛选词后表格只剩匹配的行。
func TestFilterUpdatesTable(t *testing.T) {
	a := newApp()
	a.lib.entries = []*tag.FileEntry{
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Alpha"}},
		{Path: "/m/b.mp3", Filename: "b.mp3", Tags: &tag.CommonTags{Title: "Beta"}},
	}
	tt := ui.NewTester(a.view, 1200, 800)
	a.lib.filter = "Alpha"
	tt.Frame()
	if !tt.HasText("Alpha") || tt.HasText("Beta") {
		t.Fatalf("filter not applied: %q", tt.Texts())
	}
}

// 表头右键列出所有列，勾选后立即隐藏该列并写回设置。
func TestHeaderMenuTogglesColumns(t *testing.T) {
	a := newApp()
	a.lib.entries = []*tag.FileEntry{
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Alpha"}},
	}
	tt := ui.NewTester(a.view, 2400, 800)
	if err := tt.RightClick("标签格式"); err != nil {
		t.Fatalf("right click header: %v", err)
	}
	menu := tt.Menu()
	if len(menu) != len(a.set.Columns) {
		t.Fatalf("menu has %d items, want %d: %q", len(menu), len(a.set.Columns), menu)
	}
	if err := tt.ChooseMenuItem("标签格式"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, c := range a.set.Columns {
		if c.Name == "tagtypes" && c.Show {
			t.Fatal("tagtypes should be hidden")
		}
	}
	if err := tt.RightClick("文件名"); err != nil {
		t.Fatalf("right click header after hiding: %v", err)
	}
	if err := tt.ChooseMenuItem("标签格式"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, c := range a.set.Columns {
		if c.Name == "tagtypes" && !c.Show {
			t.Fatal("tagtypes should be shown again")
		}
	}
}

// 拖动表头把列移到别的列后面，顺序写回设置并持久化。
func TestHeaderDragReordersColumns(t *testing.T) {
	a := newApp()
	a.lib.entries = []*tag.FileEntry{
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Alpha", Album: "Alb"}},
	}
	tt := ui.NewTester(a.view, 2400, 800)
	r, ok := tt.Find("标签格式")
	if !ok {
		t.Fatal("tagtypes header not found")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	for d := float32(10); d <= 320; d += 20 {
		tt.Move(x+d, y)
	}
	tt.Release(x+320, y)
	tt.Frame()
	pos := map[string]int{}
	for _, c := range a.visibleColumns() {
		pos[c.Name] = c.Display
	}
	if pos["tagtypes"] <= pos["album"] || pos["tagtypes"] <= pos["year"] {
		t.Fatalf("tagtypes did not move past album/year: %v", pos)
	}
}

// 递归扫描时「文件名」列只显示文件名，「目录」列才显示相对目录。
func TestFilenameColumnExcludesDirectory(t *testing.T) {
	a := newApp()
	a.lib.dir = "/music"
	e := &tag.FileEntry{Path: "/music/周杰伦/叶惠美/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{}}
	if got := a.cellText("filename", e); got != "a.mp3" {
		t.Fatalf("filename = %q, want a.mp3", got)
	}
	if got := a.cellText("filedir", e); got != filepath.Join("周杰伦", "叶惠美") {
		t.Fatalf("filedir = %q, want 周杰伦/叶惠美", got)
	}
	if got := a.lib.sortKey(e, "filename"); got != "a.mp3" {
		t.Fatalf("filename sort key = %q, want a.mp3", got)
	}
}

// 歌词、注释列只显示开头一小段预览，换行压成空格，超长加省略号。
func TestLyricsAndCommentPreview(t *testing.T) {
	a := newApp()
	e := &tag.FileEntry{Tags: &tag.CommonTags{
		Lyrics:  "[00:01.00] 故事的小黃花\n[00:02.00] 從出生那年就飄著\n",
		Comment: "第一行\n第二行 " + strings.Repeat("注", 200),
	}}
	if got := a.cellText("lyrics", e); got != "[00:01.00] 故事的小黃花 [00:02.00] 從出生那年就飄著" {
		t.Fatalf("lyrics cell = %q", got)
	}
	if got := a.cellText("comment", e); !strings.HasPrefix(got, "第一行 第二行 ") || !strings.HasSuffix(got, "…") {
		t.Fatalf("comment cell = %q", got)
	}
	nonSpace := strings.Join(strings.Fields(a.cellText("comment", e)), "")
	if r := []rune(nonSpace); len(r) != previewLimit+1 {
		t.Fatalf("comment preview len = %d (%q)", len(r), nonSpace)
	}
	if a.cellText("lyrics", &tag.FileEntry{Tags: &tag.CommonTags{}}) != "" {
		t.Fatal("empty lyrics should be empty")
	}
}

// 模板页签：选预设、点确定后按模板回填标签，并记住选择。
func TestFilenameDialogTemplateBackfill(t *testing.T) {
	a := newApp()
	dir := t.TempDir()
	p := filepath.Join(dir, "周杰伦 - 晴天.mp3")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.lib.entries = []*tag.FileEntry{{Path: p, Filename: filepath.Base(p), Tags: &tag.CommonTags{}}}
	a.lib.selected = 0
	a.openFilename()
	tt := ui.NewTester(a.view, 1280, 820)
	if err := tt.Click("@2 - @1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	e := a.lib.entries[0]
	if e.Tags.Artist != "周杰伦" || e.Tags.Title != "晴天" {
		t.Fatalf("backfill = %+v", e.Tags)
	}
	if a.filenameOpen || a.set.FilenamePreset != 0 || a.set.FilenamePattern != "@2 - @1" {
		t.Fatalf("dialog state: open=%v preset=%d pattern=%q", a.filenameOpen, a.set.FilenamePreset, a.set.FilenamePattern)
	}
}

// 设置窗口按左侧分页切换内容，且不再有检查新版选项。
func TestSettingsDialogSidebarPaging(t *testing.T) {
	a := newApp()
	a.openSettings()
	tt := ui.NewTester(a.view, 1280, 820)
	if !tt.HasText("iTunes 商店地区") {
		t.Fatalf("sources page missing: %q", tt.Texts())
	}
	if tt.HasText("删除空白文字的行") {
		t.Fatal("lyric page should not show on sources page")
	}
	if err := tt.Click("歌词"); err != nil {
		t.Fatalf("click lyric tab: %v", err)
	}
	tt.Frame()
	if !tt.HasText("删除空白文字的行") || tt.HasText("iTunes 商店地区") {
		t.Fatalf("lyric page not switched: %q", tt.Texts())
	}
	if err := tt.Click("界面"); err != nil {
		t.Fatalf("click misc tab: %v", err)
	}
	tt.Frame()
	if !tt.HasText("最小化到菜单栏") {
		t.Fatalf("misc page missing: %q", tt.Texts())
	}
	if tt.HasText("检查新版本") {
		t.Fatal("update check option should be removed")
	}
}

// 正则页签：按映射的捕获组回填标签，例子实时给出结果。
func TestFilenameDialogRegexBackfill(t *testing.T) {
	a := newApp()
	dir := t.TempDir()
	p := filepath.Join(dir, "03. xxartist - xxtitle.mp3")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.lib.entries = []*tag.FileEntry{{Path: p, Filename: filepath.Base(p), Tags: &tag.CommonTags{}}}
	a.lib.selected = 0
	a.openFilename()
	a.fnTab = 1
	a.fnRegex = `^(\d*)\. (.*) - (.*)$`
	a.fnGroups = []string{"trackstr", "artist", "title", "", "", "", "", ""}
	tt := ui.NewTester(a.view, 1280, 820)
	if !tt.HasText("结果: 音轨 - 03, 艺术家 - xxartist, 标题 - xxtitle") {
		t.Fatalf("preview missing: %q", tt.Texts())
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	e := a.lib.entries[0]
	if e.Tags.TrackNumber != "03" || e.Tags.Artist != "xxartist" || e.Tags.Title != "xxtitle" {
		t.Fatalf("regex backfill = %+v", e.Tags)
	}
	if a.filenameOpen || a.set.FilenameRelTab != "regex" || a.set.FilenameRegexGroups[0] != "trackstr" {
		t.Fatalf("dialog state: open=%v tab=%q groups=%v", a.filenameOpen, a.set.FilenameRelTab, a.set.FilenameRegexGroups)
	}
}

// 窗口顶部有菜单栏，菜单项分组到子菜单，重复入口只保留一处。
func TestInWindowMenuBar(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1200, 800)
	texts := tt.Texts()
	has := func(s string) bool {
		for _, x := range texts {
			if x == s {
				return true
			}
		}
		return false
	}
	for _, name := range []string{"文件", "编辑", "标签源", "批量"} {
		if !has(name) {
			t.Fatalf("菜单栏缺少 %q: %q", name, texts)
		}
	}
	if has("视图") || has("工具") {
		t.Fatalf("菜单栏不应再有视图/工具: %q", texts)
	}

	if err := tt.Click("文件"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	for _, it := range menu {
		if it == "设置…" || it == "文件名相关批量处理…" {
			t.Fatalf("文件菜单出现重复入口 %q: %q", it, menu)
		}
	}
	if err := tt.ChooseMenuItem("管理目录…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.dirsOpen {
		t.Fatal("选择管理目录…后对话框没打开")
	}
	a.dirsOpen = false
	tt.Frame()

	if err := tt.Click("标签源"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("封面", "删除封面"); err != nil {
		t.Fatalf("封面子菜单不可用: %v", err)
	}
	if !strings.Contains(a.note, "先选文件") {
		t.Fatalf("删除封面后提示 = %q", a.note)
	}
	tt.CloseMenu()

	if err := tt.Click("批量"); err != nil {
		t.Fatal(err)
	}
	for _, it := range tt.Menu() {
		if it == "按模板改名" || it == "保存全部" {
			t.Fatalf("批量菜单出现重复入口 %q: %q", it, tt.Menu())
		}
	}
	tt.CloseMenu()
	tt.Frame()
}

// 菜单标出的快捷键在没有原生菜单加速键时也能触发。
func TestWindowShortcuts(t *testing.T) {
	a := newApp()
	a.lib.entries = []*tag.FileEntry{
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Alpha"}},
		{Path: "/m/b.mp3", Filename: "b.mp3", Tags: &tag.CommonTags{Title: "Beta"}},
	}
	a.lib.marked.Add(0)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Key(ui.Cmd, ui.KeyI)
	tt.Frame()
	if a.lib.marked.Has(0) || !a.lib.marked.Has(1) {
		t.Fatalf("Cmd+I 反选未生效: marked=%v", a.lib.marked.Len())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	if a.lib.marked.Len() != 2 {
		t.Fatalf("Cmd+A 全选未生效: marked=%v", a.lib.marked.Len())
	}
	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Frame()
	if !a.settingsOpen {
		t.Fatal("Cmd+, 没有打开设置")
	}
}

// 封面缩略图右键弹出封面菜单，「封面类型」带全部 ID3 类型子菜单；
// 选中类型后写入封面会按该类型落盘。
func TestCoverContextMenuAndType(t *testing.T) {
	a := newApp()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.mp3")
	if err := os.WriteFile(p, minimalMP3Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	a.lib.entries = []*tag.FileEntry{{Path: p, Filename: filepath.Base(p), Tags: &tag.CommonTags{Title: "Alpha"}, Cover: &tag.CoverArt{}}}
	a.lib.selected = 0
	tt := ui.NewTester(a.view, 1400, 900)
	if err := tt.RightClick("无封面"); err != nil {
		t.Fatalf("right click cover: %v", err)
	}
	menu := tt.Menu()
	want := []string{"添加封面", "更改分辨率", "删除封面", "打开封面", "提取封面", "封面类型"}
	if len(menu) != len(want) {
		t.Fatalf("cover menu = %q, want %q", menu, want)
	}
	for i := range want {
		if menu[i] != want[i] {
			t.Fatalf("cover menu = %q, want %q", menu, want)
		}
	}
	if err := tt.ChooseMenuItem("封面类型", "Back Cover"); err != nil {
		t.Fatalf("choose cover type: %v", err)
	}
	if a.coverType != "Back Cover" {
		t.Fatalf("coverType = %q", a.coverType)
	}
	// 把一张 1x1 PNG 按选中的类型写入，确认文件里读回的图片类型是 Back Cover。
	pngData := []byte{
		0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13, 'I', 'H', 'D', 'R',
		0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 0x1f, 0x15, 0xc4, 0x89, 0, 0, 0,
		13, 'I', 'D', 'A', 'T', 0x78, 0x9c, 0x62, 0, 0, 0, 2, 0, 1, 0x49, 0x50, 0x41,
		0x49, 0, 0, 0, 0, 'I', 'E', 'N', 'D', 0xae, 0x42, 0x60, 0x82,
	}
	if err := tag.WriteCoverTyped(p, pngData, 0, a.coverType); err != nil {
		t.Fatalf("write typed cover: %v", err)
	}
	got, err := tag.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Cover.HasCover || got.Cover.Type != "Back Cover" {
		t.Fatalf("cover after write = %+v", got.Cover)
	}
}

// 一个最小的可写 MP3：ID3v2.3 头加一帧静音头，够 TagLib 认出格式。
func minimalMP3Bytes() []byte {
	data := []byte{
		'I', 'D', '3', 0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0a,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xFF, 0xFB, 0x90, 0x00,
	}
	for i := 0; i < 200; i++ {
		data = append(data, 0)
	}
	return data
}
