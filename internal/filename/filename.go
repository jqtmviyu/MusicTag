// Package filename 按模板或正则给音频文件改名，也能从文件名反推标签。
// 占位符与原版一致：@1 标题、@2 艺术家、@3 专辑、@4 碟号、@5 音轨、
// @6 年份、@7 注释、@8 专辑艺术家。
package filename

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"music-tag/internal/tag"

	"go.senan.xyz/taglib"
)

// Field 是占位符能代表的一个标签字段。
type Field int

const (
	FieldNone Field = iota
	FieldTitle
	FieldArtist
	FieldAlbum
	FieldDisc
	FieldTrack
	FieldYear
	FieldComment
	FieldAlbumArtist
)

// placeholderField 给出 @1..@8 各代表什么（原版 Resources 顺序）。
var placeholderField = [...]Field{
	FieldNone, // 0 未用
	FieldTitle,
	FieldArtist,
	FieldAlbum,
	FieldDisc,
	FieldTrack,
	FieldYear,
	FieldComment,
	FieldAlbumArtist,
}

// FieldName 返回字段在设置里用的名字。
func (f Field) Name() string {
	switch f {
	case FieldTitle:
		return "title"
	case FieldArtist:
		return "artist"
	case FieldAlbum:
		return "album"
	case FieldDisc:
		return "discstr"
	case FieldTrack:
		return "trackstr"
	case FieldYear:
		return "year"
	case FieldComment:
		return "comment"
	case FieldAlbumArtist:
		return "albumartist"
	}
	return ""
}

// FieldLabel 返回字段的中文名，给界面下拉用。
func (f Field) Label() string {
	switch f {
	case FieldTitle:
		return "标题"
	case FieldArtist:
		return "艺术家"
	case FieldAlbum:
		return "专辑"
	case FieldDisc:
		return "碟号"
	case FieldTrack:
		return "音轨"
	case FieldYear:
		return "年份"
	case FieldComment:
		return "注释"
	case FieldAlbumArtist:
		return "专辑艺术家"
	}
	return "（空）"
}

// AllFields 是回填时可选的字段，顺序给下拉框用。
var AllFields = []Field{
	FieldTitle, FieldArtist, FieldAlbum, FieldDisc,
	FieldTrack, FieldYear, FieldComment, FieldAlbumArtist,
}

// FieldByName 按设置里存的字段名找回 Field，未知名字返回 FieldNone。
func FieldByName(name string) Field {
	for _, f := range AllFields {
		if f.Name() == name {
			return f
		}
	}
	return FieldNone
}

// Get 取条目里这个字段的值。
func (f Field) Get(t *tag.CommonTags) string {
	if t == nil {
		return ""
	}
	switch f {
	case FieldTitle:
		return t.Title
	case FieldArtist:
		return t.Artist
	case FieldAlbum:
		return t.Album
	case FieldDisc:
		return t.DiscNumber
	case FieldTrack:
		return t.TrackNumber
	case FieldYear:
		return t.Date
	case FieldComment:
		return t.Comment
	case FieldAlbumArtist:
		return t.AlbumArtist
	}
	return ""
}

// Key 返回字段对应的 taglib 键，调用方用它记录哪些字段被回填过。
func (f Field) Key() string {
	switch f {
	case FieldTitle:
		return taglib.Title
	case FieldArtist:
		return taglib.Artist
	case FieldAlbum:
		return taglib.Album
	case FieldDisc:
		return taglib.DiscNumber
	case FieldTrack:
		return taglib.TrackNumber
	case FieldYear:
		return taglib.Date
	case FieldComment:
		return taglib.Comment
	case FieldAlbumArtist:
		return taglib.AlbumArtist
	}
	return ""
}

// Set 把值写进条目，空值不动原字段。数字字段只认数字。
func (f Field) Set(t *tag.CommonTags, v string) {
	if t == nil || v == "" {
		return
	}
	if f == FieldDisc || f == FieldTrack {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err != nil || n <= 0 {
			return
		}
		v = strings.TrimSpace(v)
	}
	switch f {
	case FieldTitle:
		t.Title = v
	case FieldArtist:
		t.Artist = v
	case FieldAlbum:
		t.Album = v
	case FieldDisc:
		t.DiscNumber = v
	case FieldTrack:
		t.TrackNumber = v
	case FieldYear:
		t.Date = v
	case FieldComment:
		t.Comment = v
	case FieldAlbumArtist:
		t.AlbumArtist = v
	}
}

// Render 用模板把标签拼成文件名（不含扩展名）。
// 模板里引用了但没有值的字段会让整次改名作废，返回空串交给调用方跳过。
func Render(pattern string, t *tag.CommonTags) string {
	if strings.TrimSpace(pattern) == "" {
		return ""
	}
	out := pattern
	for i := 1; i <= 8; i++ {
		if !strings.Contains(out, "@"+strconv.Itoa(i)) {
			continue
		}
		v := placeholderField[i].Get(t)
		if strings.TrimSpace(v) == "" {
			return ""
		}
		out = strings.ReplaceAll(out, "@"+strconv.Itoa(i), v)
	}
	out = sanitize(out)
	if strings.TrimSpace(out) == "" {
		return ""
	}
	return out
}

// 路径里 \ / 换成 ;，其余空白和非法字符换成空格，和原版一致。
var (
	slashRe = regexp.MustCompile(`[\\/]`)
	badRe   = regexp.MustCompile(`[\s":*?<>|]`)
)

func sanitize(s string) string {
	s = slashRe.ReplaceAllString(s, ";")
	s = badRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// Target 算出改名后的完整路径。已存在同名文件时加 " (n)" 递增避让。
func Target(srcPath, name string) string {
	dir := filepath.Dir(srcPath)
	ext := filepath.Ext(srcPath)
	dst := filepath.Join(dir, name+ext)
	for n := 1; ; n++ {
		if !exists(dst) {
			return dst
		}
		dst = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", name, n, ext))
	}
}

// RenderTarget 是 Render 加 Target 的组合，名字为空时返回空串。
func RenderTarget(srcPath, pattern string, t *tag.CommonTags) string {
	name := Render(pattern, t)
	if name == "" {
		return ""
	}
	return Target(srcPath, name)
}

// exists 判断路径是否已被占用；同名避让和测试都走它。
var exists = func(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// TemplateRegex 把模板翻译成用于回填标签的正则，@n 变成捕获组。
// 返回正则和捕获组的字段顺序。
func TemplateRegex(pattern string) (*regexp.Regexp, []Field) {
	if strings.TrimSpace(pattern) == "" {
		return nil, nil
	}
	var fields []Field
	// 先把字面字符转义，再把 @n 换成 (.*)。
	var lit strings.Builder
	for i := 0; i < len(pattern); {
		if pattern[i] == '@' && i+1 < len(pattern) && pattern[i+1] >= '1' && pattern[i+1] <= '8' {
			lit.WriteString(`(.*)`)
			fields = append(fields, placeholderField[pattern[i+1]-'0'])
			i += 2
			continue
		}
		lit.WriteString(regexp.QuoteMeta(string(pattern[i])))
		i++
	}
	re, err := regexp.Compile("^" + lit.String() + "$")
	if err != nil {
		return nil, nil
	}
	return re, fields
}

// RegexRule 是用户配的正则回填规则：正则本身，以及第几组写进哪个字段。
type RegexRule struct {
	Pattern  string        `json:"pattern"`
	GroupMap map[int]Field `json:"groupMap"`
}

// ApplyRegex 用正则从文件名填标签。文件名里空白先压成单空格。
func ApplyRegex(rule RegexRule, fileName string, t *tag.CommonTags) ([]string, error) {
	if strings.TrimSpace(rule.Pattern) == "" || t == nil {
		return nil, errors.New("正则为空")
	}
	re, err := regexp.Compile(rule.Pattern)
	if err != nil {
		return nil, fmt.Errorf("正则无效: %w", err)
	}
	name := regexp.MustCompile(`\s+`).ReplaceAllString(stem(fileName), " ")
	m := re.FindStringSubmatch(name)
	if m == nil {
		return nil, errors.New("文件名不匹配")
	}
	var keys []string
	for i, f := range rule.GroupMap {
		if i < 0 || i >= len(m) || f == FieldNone {
			continue
		}
		f.Set(t, strings.TrimSpace(m[i]))
		if k := f.Key(); k != "" && strings.TrimSpace(m[i]) != "" {
			keys = append(keys, k)
		}
	}
	return keys, nil
}

// ApplyTemplate 用模板从文件名反填标签，返回被改动的 taglib 键。
func ApplyTemplate(pattern, fileName string, t *tag.CommonTags) ([]string, error) {
	re, fields := TemplateRegex(pattern)
	if re == nil {
		return nil, errors.New("模板无效")
	}
	name := regexp.MustCompile(`\s+`).ReplaceAllString(stem(fileName), " ")
	m := re.FindStringSubmatch(name)
	if m == nil {
		return nil, errors.New("文件名不匹配")
	}
	var keys []string
	for i, f := range fields {
		if i+1 < len(m) {
			f.Set(t, strings.TrimSpace(m[i+1]))
			if k := f.Key(); k != "" && strings.TrimSpace(m[i+1]) != "" {
				keys = append(keys, k)
			}
		}
	}
	return keys, nil
}

func stem(fileName string) string {
	return strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
}
