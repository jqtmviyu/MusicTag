package tag

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.senan.xyz/taglib"
)

// CommonTags 是所有音频格式共有的标签字段。
// 它从 go-taglib 的 map[string][]string 归一化而来，
// 也能反向映射回 taglib 的格式进行写入。
type CommonTags struct {
	Title       string
	Artist      string
	Album       string
	AlbumArtist string
	Date        string // 年份或日期
	Genre       string
	TrackNumber string
	DiscNumber  string
	Comment     string
	Composer    string
	Lyricist    string
	Lyrics      string
}

// AudioProperties 是音频文件的技术属性。
type AudioProperties struct {
	Length     string // 格式化后的时长 "3:45"
	LengthMS   int64  // 毫秒
	BitRate    int
	SampleRate int
	Channels   int
	BitDepth   int
	Format     string
}

// CoverArt 表示嵌入的封面图片元信息；图片字节按需从文件读取，不常驻条目。
type CoverArt struct {
	MimeType string
	HasCover bool
	// Type 是原版 ID3 的图片类型名（Front Cover 等），Count 是文件里嵌了几张图。
	Type  string
	Count int
}

// FileEntry 表示列表中的一个文件及其标签数据。
type FileEntry struct {
	Path     string
	Filename string
	Tags     *CommonTags
	Props    *AudioProperties
	Cover    *CoverArt
	Size     int64     // 文件大小，状态栏统计用
	ModTime  time.Time // 文件修改时间，列表列显示用
	Dirty    bool      // 标签被修改但尚未保存
	// Edited 记录用户改过的字段键（taglib 键名）。保存时只写这些字段，
	// 才能区分"没动"与"清空"：清空的字段也要写回空值。
	Edited map[string]bool
	// Orig 是读入时磁盘上的原始标签，保存前拿它写进历史供撤销。
	Orig  *CommonTags
	Error string
}

// MarkEdited 记下某个字段被用户改过，保存时按它决定写哪些。
// 有原始值时按字段当前值是否偏离原始值来判定，改回原值就自动不再算改过。
func (e *FileEntry) MarkEdited(key string) {
	if e.Orig != nil && e.Tags != nil {
		if e.Edited == nil {
			e.Edited = map[string]bool{}
		}
		if e.Tags.Value(key) == e.Orig.Value(key) {
			delete(e.Edited, key)
		} else {
			e.Edited[key] = true
		}
		e.Dirty = len(e.Edited) > 0
		return
	}
	if e.Edited == nil {
		e.Edited = map[string]bool{}
	}
	e.Edited[key] = true
	e.Dirty = true
}

// Value 按 taglib 字段键取出当前值，未知键返回空串。
func (t *CommonTags) Value(key string) string {
	if t == nil {
		return ""
	}
	switch key {
	case taglib.Title:
		return t.Title
	case taglib.Artist:
		return t.Artist
	case taglib.Album:
		return t.Album
	case taglib.AlbumArtist:
		return t.AlbumArtist
	case taglib.Date:
		return t.Date
	case taglib.Genre:
		return t.Genre
	case taglib.TrackNumber:
		return t.TrackNumber
	case taglib.DiscNumber:
		return t.DiscNumber
	case taglib.Comment:
		return t.Comment
	case taglib.Composer:
		return t.Composer
	case taglib.Lyricist:
		return t.Lyricist
	case taglib.Lyrics:
		return t.Lyrics
	}
	return ""
}

// Revert 把内存里的标签还原成读入时的原始值，丢弃未保存的修改。
func (e *FileEntry) Revert() bool {
	if e == nil || !e.Dirty || e.Orig == nil || e.Tags == nil {
		return false
	}
	*e.Tags = *e.Orig
	e.Edited = nil
	e.Dirty = false
	return true
}

// FromTaglibMap 将 taglib 的 map[string][]string 转换为 CommonTags。
// 取每个字段的第一个值（多值字段用 `\\` 连接显示，存储时取首值或合并）。
func FromTaglibMap(m map[string][]string) *CommonTags {
	get := func(key string) string {
		if vals, ok := m[key]; ok && len(vals) > 0 {
			return strings.Join(vals, " \\ ")
		}
		return ""
	}
	return &CommonTags{
		Title:       get(taglib.Title),
		Artist:      get(taglib.Artist),
		Album:       get(taglib.Album),
		AlbumArtist: get(taglib.AlbumArtist),
		Date:        get(taglib.Date),
		Genre:       get(taglib.Genre),
		TrackNumber: get(taglib.TrackNumber),
		DiscNumber:  get(taglib.DiscNumber),
		Comment:     get(taglib.Comment),
		Composer:    get(taglib.Composer),
		Lyricist:    get(taglib.Lyricist),
		Lyrics:      get(taglib.Lyrics),
	}
}

// ToTaglibMap 将 CommonTags 转换为 taglib 的 map[string][]string。
// 空字段跳过，保留文件里原有的值：用户没动过的字段不该被保存抹掉。
// 要清空整个标签，用 ClearTags。
func (t *CommonTags) ToTaglibMap() map[string][]string {
	m := map[string][]string{}
	set := func(key, val string) {
		if val != "" {
			m[key] = []string{val}
		}
	}
	set(taglib.Title, t.Title)
	set(taglib.Artist, t.Artist)
	set(taglib.Album, t.Album)
	set(taglib.AlbumArtist, t.AlbumArtist)
	set(taglib.Date, t.Date)
	set(taglib.Genre, t.Genre)
	set(taglib.TrackNumber, t.TrackNumber)
	set(taglib.DiscNumber, t.DiscNumber)
	set(taglib.Comment, t.Comment)
	set(taglib.Composer, t.Composer)
	set(taglib.Lyricist, t.Lyricist)
	if t.Lyrics != "" {
		m[taglib.Lyrics] = []string{t.Lyrics}
	}
	return m
}

// EditedMap 只返回用户改过的字段，清空的字段写成空值。
// 保存用它：既不会抹掉没动的字段，也能让"清空"真正落盘。
func (t *CommonTags) EditedMap(edited map[string]bool) map[string][]string {
	m := map[string][]string{}
	add := func(key, val string) {
		if edited[key] {
			m[key] = []string{val}
		}
	}
	add(taglib.Title, t.Title)
	add(taglib.Artist, t.Artist)
	add(taglib.Album, t.Album)
	add(taglib.AlbumArtist, t.AlbumArtist)
	add(taglib.Date, t.Date)
	add(taglib.Genre, t.Genre)
	add(taglib.TrackNumber, t.TrackNumber)
	add(taglib.DiscNumber, t.DiscNumber)
	add(taglib.Comment, t.Comment)
	add(taglib.Composer, t.Composer)
	add(taglib.Lyricist, t.Lyricist)
	add(taglib.Lyrics, t.Lyrics)
	return m
}

// WriteEdited 只写用户改过的字段。没有任何改动时返回 nil。
func WriteEdited(path string, tags *CommonTags, edited map[string]bool) error {
	m := tags.EditedMap(edited)
	if len(m) == 0 {
		return nil
	}
	return taglib.WriteTags(path, m, 0)
}

// FlatMap 展开成 taglib 键到字符串的映射，供历史快照用。
func (t *CommonTags) FlatMap() map[string]string {
	m := map[string]string{}
	put := func(k, v string) {
		if v != "" {
			m[k] = v
		}
	}
	put(taglib.Title, t.Title)
	put(taglib.Artist, t.Artist)
	put(taglib.Album, t.Album)
	put(taglib.AlbumArtist, t.AlbumArtist)
	put(taglib.Date, t.Date)
	put(taglib.Genre, t.Genre)
	put(taglib.TrackNumber, t.TrackNumber)
	put(taglib.DiscNumber, t.DiscNumber)
	put(taglib.Comment, t.Comment)
	put(taglib.Composer, t.Composer)
	put(taglib.Lyricist, t.Lyricist)
	put(taglib.Lyrics, t.Lyrics)
	return m
}

// FromFlatMap 从历史快照还原成 CommonTags。
func FromFlatMap(m map[string]string) *CommonTags {
	return &CommonTags{
		Title:       m[taglib.Title],
		Artist:      m[taglib.Artist],
		Album:       m[taglib.Album],
		AlbumArtist: m[taglib.AlbumArtist],
		Date:        m[taglib.Date],
		Genre:       m[taglib.Genre],
		TrackNumber: m[taglib.TrackNumber],
		DiscNumber:  m[taglib.DiscNumber],
		Comment:     m[taglib.Comment],
		Composer:    m[taglib.Composer],
		Lyricist:    m[taglib.Lyricist],
		Lyrics:      m[taglib.Lyrics],
	}
}

// ReplaceTags 用快照整体替换文件标签，没出现在快照里的字段一并删掉。
func ReplaceTags(path string, tags *CommonTags) error {
	m := tags.ToTaglibMap()
	return taglib.WriteTags(path, m, taglib.Clear)
}

// ReadFile 读取一个音频文件的标签、属性和封面信息。
// 封面图片本身不在这里读：列表只需要知道有没有封面，
// 大图留着等文件被选中后再按需加载，避免扫描时把上千张图全放进内存。
func ReadFile(path string) (*FileEntry, error) {
	entry := &FileEntry{
		Path:     path,
		Filename: filepath.Base(path),
	}
	if fi, err := os.Stat(path); err == nil {
		entry.Size = fi.Size()
		entry.ModTime = fi.ModTime()
	}

	tags, err := taglib.ReadTags(path)
	if err != nil {
		return nil, fmt.Errorf("读取标签失败: %w", err)
	}
	entry.Tags = FromTaglibMap(tags)
	// 留一份原始值，保存前写进历史，撤销时用它还原磁盘内容。
	orig := *entry.Tags
	entry.Orig = &orig

	entry.Cover = nil
	props, err := taglib.ReadProperties(path)
	if err != nil {
		entry.Error = fmt.Sprintf("读取属性失败: %v", err)
	} else {
		entry.Props = &AudioProperties{
			LengthMS:   props.Length.Milliseconds(),
			Length:     formatDuration(props.Length.Milliseconds()),
			BitRate:    int(props.BitRate),
			SampleRate: int(props.SampleRate),
			Channels:   int(props.Channels),
			BitDepth:   int(props.BitDepth),
			Format:     props.Format,
		}
		// Properties.Images 是 TagLib 给出的封面元数据，不包含图片字节。
		if len(props.Images) > 0 {
			entry.Cover = &CoverArt{
				HasCover: true,
				MimeType: props.Images[0].MIMEType,
				Type:     props.Images[0].Type,
				Count:    len(props.Images),
			}
		}
	}
	return entry, nil
}

// ReadCoverData 从文件读入嵌入的封面图片字节，没有封面时返回 nil。
func ReadCoverData(path string) ([]byte, error) {
	imgBytes, err := taglib.ReadImage(path)
	if err != nil {
		return nil, err
	}
	if len(imgBytes) == 0 {
		return nil, nil
	}
	return imgBytes, nil
}

// WriteTags 将标签写入音频文件。
func WriteTags(path string, tags *CommonTags) error {
	m := tags.ToTaglibMap()
	return taglib.WriteTags(path, m, 0)
}

// WriteCover 将封面图片写入音频文件（替换第一张，类型保持 Front Cover）。
// nil 清除第一张封面。
func WriteCover(path string, imgBytes []byte) error {
	return taglib.WriteImage(path, imgBytes)
}

// WriteCoverTyped 把封面写入指定的图片槽位，类型用原版 ID3 APIC 的类型名。
// index 越界时追加；imageType 为空表示沿用 Front Cover。
func WriteCoverTyped(path string, imgBytes []byte, index int, imageType string) error {
	if imageType == "" {
		imageType = "Front Cover"
	}
	if len(imgBytes) == 0 {
		return taglib.WriteImageOptions(path, nil, index, "", "", "")
	}
	mime := http.DetectContentType(imgBytes)
	desc := ""
	if props, err := taglib.ReadProperties(path); err == nil && index >= 0 && index < len(props.Images) {
		desc = props.Images[index].Description
	}
	return taglib.WriteImageOptions(path, imgBytes, index, imageType, desc, mime)
}

// CoverCount 返回文件里嵌入的封面张数。
func CoverCount(path string) int {
	props, err := taglib.ReadProperties(path)
	if err != nil {
		return 0
	}
	return len(props.Images)
}

// ClearTags 清除文件里除封面外的全部标签。
func ClearTags(path string) error {
	return taglib.WriteTags(path, map[string][]string{}, taglib.Clear)
}

// formatDuration 将毫秒格式化为 "m:ss" 或 "h:mm:ss"。
func formatDuration(ms int64) string {
	if ms <= 0 {
		return "0:00"
	}
	totalSec := ms / 1000
	hours := totalSec / 3600
	minutes := (totalSec % 3600) / 60
	seconds := totalSec % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%d:%02d", minutes, seconds)
}
