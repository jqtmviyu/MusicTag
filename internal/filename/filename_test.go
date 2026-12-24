package filename

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"music-tag/internal/tag"
)

func sample() *tag.CommonTags {
	return &tag.CommonTags{
		Title: "晴天", Artist: "周杰伦", Album: "叶惠美",
		AlbumArtist: "周杰伦", Date: "2003", TrackNumber: "3",
		DiscNumber: "1", Comment: "备注",
	}
}

// 默认模板 @5－@1 应拼成「音轨－标题」。
func TestRenderDefaultPattern(t *testing.T) {
	got := Render("@5－@1", sample())
	if got != "3－晴天" {
		t.Fatalf("Render = %q", got)
	}
}

// 缺字段时整次改名作废。
func TestRenderMissingField(t *testing.T) {
	tags := sample()
	tags.Comment = ""
	if got := Render("@1 - @7", tags); got != "" {
		t.Fatalf("缺字段仍生成 %q", got)
	}
}

// 路径非法字符要替换掉。
func TestRenderSanitizes(t *testing.T) {
	tags := sample()
	tags.Title = "a/b:c*d"
	got := Render("@1", tags)
	if strings.ContainsAny(got, `/\:*?<>|"`) {
		t.Fatalf("未清理非法字符: %q", got)
	}
}

// 同名文件要加 (n) 避让，且不覆盖已有文件。
func TestTargetAvoidsCollision(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "old.mp3")
	if err := os.WriteFile(src, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "3－晴天.mp3"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := RenderTarget(src, "@5－@1", sample())
	want := filepath.Join(dir, "3－晴天 (1).mp3")
	if got != want {
		t.Fatalf("Target = %q, want %q", got, want)
	}
}

// 模板正则每个 @n 一个捕获组，并带回字段顺序。
func TestTemplateRegexFields(t *testing.T) {
	re, fields := TemplateRegex("@2 - @1")
	if re == nil {
		t.Fatal("模板无效")
	}
	m := re.FindStringSubmatch("周杰伦 - 晴天")
	if m == nil {
		t.Fatal("没匹配上")
	}
	if len(fields) != 2 || fields[0] != FieldArtist || fields[1] != FieldTitle {
		t.Fatalf("字段顺序错: %v", fields)
	}
}

// 从文件名回填标签。
func TestApplyTemplate(t *testing.T) {
	tags := &tag.CommonTags{}
	if _, err := ApplyTemplate("@2 - @1", "周杰伦 - 晴天.mp3", tags); err != nil {
		t.Fatal(err)
	}
	if tags.Artist != "周杰伦" || tags.Title != "晴天" {
		t.Fatalf("回填错: %+v", tags)
	}
}

// 正则规则按组号写进指定字段，非数字不写音轨。
func TestApplyRegex(t *testing.T) {
	tags := &tag.CommonTags{}
	rule := RegexRule{
		Pattern:  `^(\d+)\.(.+)$`,
		GroupMap: map[int]Field{1: FieldTrack, 2: FieldTitle},
	}
	if _, err := ApplyRegex(rule, "07.晴天.mp3", tags); err != nil {
		t.Fatal(err)
	}
	if tags.TrackNumber != "07" || tags.Title != "晴天" {
		t.Fatalf("回填错: %+v", tags)
	}
	tags2 := &tag.CommonTags{}
	bad := RegexRule{Pattern: `^(\w+)$`, GroupMap: map[int]Field{1: FieldTrack}}
	if _, err := ApplyRegex(bad, "abc.mp3", tags2); err != nil {
		t.Fatal(err)
	}
	if tags2.TrackNumber != "" {
		t.Fatalf("非数字写进音轨: %q", tags2.TrackNumber)
	}
}
