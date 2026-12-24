package app

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"music-tag/internal/filename"
	"music-tag/internal/tag"
)

// 代码里每个 tr("…") 的中文原文都在英文词典里，避免英文界面漏译成中文。
func TestEnglishCoversEveryUIString(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	call := regexp.MustCompile("\\btr\\(`([^`]*)`\\)|\\btr\\(\"((?:[^\"\\\\]|\\\\.)*)\"\\)")
	var missing []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || name == "i18n_text.go" {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range call.FindAllStringSubmatch(string(src), -1) {
			key := m[1]
			if key == "" {
				key = m[2]
			}
			if en, ok := enText[key]; !ok || en == "" {
				missing = append(missing, name+": "+key)
			}
		}
	}
	if len(missing) > 0 {
		t.Fatalf("missing English translations:\n%s", strings.Join(missing, "\n"))
	}
}

// 英文界面下主窗口和设置页显示英文，字段与源的名字也都有翻译。
func TestEnglishUIAndSettings(t *testing.T) {
	defer func() { curLang = langZh }()
	curLang = langEn

	for _, f := range filename.AllFields {
		if label := fieldLabel(f); label == "" || label == f.Label() {
			t.Fatalf("field %v label not translated: %q", f, label)
		}
	}
	for src, zh := range sourceLabelBySrc {
		label := sourceLabel(src)
		// MusicBrainz、iTunes 这类名字两种语言写法相同，不必翻译。
		if label == "" || (label == zh && strings.IndexFunc(zh, func(r rune) bool { return r >= 0x4e00 && r <= 0x9fff }) >= 0) {
			t.Fatalf("source %d label not translated: %q", src, label)
		}
	}

	a := newApp()
	a.lib.entries = []*tag.FileEntry{
		{Path: "/m/a.mp3", Filename: "a.mp3", Tags: &tag.CommonTags{Title: "Alpha", Artist: "X"}},
	}
	a.lib.selected = 0
	tt := ui.NewTester(a.view, 1280, 820)
	if !tt.HasText("File") || !tt.HasText("Edit") || !tt.HasText("Title") {
		t.Fatalf("main view not English: %q", tt.Texts())
	}
	if tt.HasText("文件") || tt.HasText("标题") {
		t.Fatalf("main view still has Chinese: %q", tt.Texts())
	}

	a.openSettings()
	a.settingsPage = "misc"
	tt.Frame()
	for _, want := range []string{"Settings", "Appearance", "Theme", "System", "Light", "Dark", "Language", "Interface language", "English"} {
		if !tt.HasText(want) {
			t.Fatalf("settings missing %q: %q", want, tt.Texts())
		}
	}
}

// 外观三模式映射到 mygo 主题来源，appTheme 在强制浅色/深色时覆盖系统外观。
func TestAppearanceModes(t *testing.T) {
	defer func() { curAppearance = "system" }()
	if got := appearanceSource("system"); got != "system" {
		t.Fatalf("system -> %v", got)
	}
	if got := appearanceSource("light"); got != "light" {
		t.Fatalf("light -> %v", got)
	}
	if got := appearanceSource("dark"); got != "dark" {
		t.Fatalf("dark -> %v", got)
	}
	if got := appearanceSource("bogus"); got != "system" {
		t.Fatalf("bogus -> %v", got)
	}

	curAppearance = "dark"
	if th := appTheme(ui.LightTheme()); !th.Dark {
		t.Fatal("dark mode should give a dark theme even when base is light")
	}
	curAppearance = "light"
	if th := appTheme(ui.DarkTheme()); th.Dark {
		t.Fatal("light mode should give a light theme even when base is dark")
	}
	curAppearance = "system"
	if th := appTheme(ui.DarkTheme()); !th.Dark {
		t.Fatal("system mode should follow the base theme")
	}
	if th := appTheme(ui.LightTheme()); th.Dark {
		t.Fatal("system mode should follow the base theme")
	}
	// 浅色和深色各自的卡片底色应与页面底色不同，层次才分得开。
	for _, mode := range []string{"light", "dark"} {
		curAppearance = mode
		th := appTheme(ui.LightTheme())
		if pageColor(th) == cardColor(th) {
			t.Fatalf("%s: page and card colors are equal", mode)
		}
	}
}

// 设置里的语言名在两处之间往返，未知值退回简体中文。
func TestLanguageSettingsRoundTrip(t *testing.T) {
	for _, l := range []lang{langZh, langEn} {
		if got := parseLang(langName(l)); got != l {
			t.Fatalf("round trip %v -> %q -> %v", l, langName(l), got)
		}
	}
	if parseLang("") != langZh || parseLang("fr") != langZh {
		t.Fatal("unknown language should fall back to Chinese")
	}
	if parseLang("EN") != langEn {
		t.Fatal("language name comparison should ignore case")
	}
	if langTag(langEn) != "en" || langTag(langZh) != "zh-Hans" {
		t.Fatal("unexpected BCP 47 tags")
	}
	if tr("标题") != "标题" {
		t.Fatal("Chinese should be the default language")
	}
}
