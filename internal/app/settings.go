package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"

	"music-tag/internal/filename"
	"music-tag/internal/scanner"
	"music-tag/internal/tag"
)

// SourceSetting 是一个音乐源的启用状态与顺序，对应原版 *_SourceItemList 里的一项。
type SourceSetting struct {
	Src     int  `json:"src"`     // 原版枚举：0 网易云、1 QQ、3 酷狗、5 iTunes、9 酷我…
	Enabled bool `json:"enabled"` // 是否参与搜索
	Seq     int  `json:"seq"`     // 搜索顺序，越小越靠前
	Limit   int  `json:"limit"`   // 这个源最多取多少条
}

// ColumnSetting 是一列的显示配置，对应原版 ListviewColumnHeader 里的一项。
type ColumnSetting struct {
	Name    string  `json:"name"`    // 列的稳定标识，如 title、trackstr
	Width   float32 `json:"width"`   // 列宽
	Show    bool    `json:"show"`    // 是否显示
	Display int     `json:"display"` // 显示顺序
}

// FieldPolicy 是组合匹配时某个字段的写入策略，对应 AutoMatchTagsCondition 的一项。
type FieldPolicy struct {
	Mode   string `json:"mode"`   // "SaveToTag" 存标签 / "Skip" 不覆盖
	ToFile bool   `json:"toFile"` // 是否同时写进文件（原版 Item2）
}

// LyricSettings 收集所有歌词相关的开关，对应 LyricDownload_* 与 SaveLrc*。
type LyricSettings struct {
	DeleteBlankLines bool   `json:"deleteBlankLines"` // 删空行
	DeleteHeadTags   bool   `json:"deleteHeadTags"`   // 删 [ti:] 等头部标签
	ReformatTimetag  bool   `json:"reformatTimetag"`  // 时间轴三位毫秒转两位
	RemoveTimetag    bool   `json:"removeTimetag"`    // 去掉时间轴
	DownloadTrans    bool   `json:"downloadTrans"`    // 下载翻译
	TransNoOrig      bool   `json:"transNoOrig"`      // 有翻译时不要原词
	TransFormat      int    `json:"transFormat"`      // 1 两行 / 2 同行 / 3 仅译文 / 4 交替
	TransConvMode    int    `json:"transConvMode"`    // 0 不转 / 1 简转繁 / 2 繁转简
	SkipInstrumental bool   `json:"skipInstrumental"` // 纯音乐不下载
	SaveWhileSave    bool   `json:"saveWhileSave"`    // 保存标签时同时导出 lrc
	SaveEncoding     string `json:"saveEncoding"`     // 默认 UTF-8
	SaveDir          string `json:"saveDir"`          // 空表示和歌曲同目录
	SaveNameFormat   string `json:"saveNameFormat"`   // SameAsSongFileName
	Connector        string `json:"connector"`        // 原词与译文的连接符
}

// settings 是用户的偏好，存在用户数据目录的 settings.json 里。
// 字段覆盖原版 MusicTag.config 的 53 项，默认值照抄原版出厂配置。
type settings struct {
	// --- 标签写入 ---
	ID3v2Version           int    `json:"id3v2Version"`           // 默认 3
	CommentTagWrite163Key  bool   `json:"commentTagWrite163Key"`  // 注释写 "163 key"
	SaveTagsKeepUpdateTime bool   `json:"saveTagsKeepUpdateTime"` // 保存不改文件修改时间
	ConnectorsArtists      string `json:"connectorsArtists"`      // 多艺术家连接符，默认 "/"

	// --- 扫描与筛选 ---
	Recursive             bool   `json:"recursive"`             // 扫描含子目录
	RestrictFileExts      string `json:"restrictFileExts"`      // 只处理这些扩展名，分号分隔
	FileFilterIgnoreVideo bool   `json:"fileFilterIgnoreVideo"` // 忽略 MP4 视频
	FileFilterByDuration  int    `json:"fileFilterByDuration"`  // 秒，0 不限；达到该时长就算长音频
	FilterKeyword         string `json:"filterKeyword"`
	// Dirs 是添加过的目录，下次启动可快速重扫。
	Dirs []string `json:"dirs"`

	// --- 界面 ---
	PanelWidth     float32         `json:"panelWidth"`     // 左侧列表宽度
	Columns        []ColumnSetting `json:"columns"`        // 显示的列与宽度
	Language       string          `json:"language"`       // zh-CHS / en
	Appearance     string          `json:"appearance"`     // system 跟随系统 / light / dark
	AlwaysShowIcon bool            `json:"alwaysShowIcon"` // 总在菜单栏显示图标
	MinimizeToTray bool            `json:"minimizeToTray"` // 最小化到菜单栏

	// --- 网络与源 ---
	WebSearchItemsLimit   int             `json:"webSearchItemsLimit"` // 结果列表一次显示几条，默认 10
	AutoMatchThreads      int             `json:"autoMatchThreads"`    // 批量匹配并发，默认 4
	CombSources           []SourceSetting `json:"combSources"`         // 组合标签源
	PictureSources        []SourceSetting `json:"pictureSources"`      // 图片源
	LyricSources          []SourceSetting `json:"lyricSources"`        // 歌词源
	SearchUseOnlyFilename bool            `json:"searchUseOnlyFilename"`
	SearchUseArtist       bool            `json:"searchUseArtist"`
	SearchUseAlbum        bool            `json:"searchUseAlbum"`
	ItunesCountry         string          `json:"itunesCountry"`

	// --- 覆盖策略 ---
	Overwrite map[string]FieldPolicy `json:"overwrite"`

	// --- 封面 ---
	PictureSizeLimitsKB  int    `json:"pictureSizeLimitsKB"`  // 默认 1000
	PictureResolutionMin int    `json:"pictureResolutionMin"` // 0 不限
	PictureFormatLimits  string `json:"pictureFormatLimits"`  // AUTO/jpg/png
	OverwritePicture     bool   `json:"overwritePicture"`     // 添加后覆盖已有封面

	// --- 歌词 ---
	Lyric LyricSettings `json:"lyric"`

	// --- 文件名改名 / 回填 ---
	FilenamePattern       string   `json:"filenamePattern"`       // 当前生效的模板
	FilenameCustomPattern string   `json:"filenameCustomPattern"` // 自定义模板输入框内容
	FilenamePreset        int      `json:"filenamePreset"`        // 选中的预设，-1 表示自定义
	FilenameRelMode       bool     `json:"filenameRelMode"`       // true 回填标签，false 改文件名
	FilenameRelRenExtra   bool     `json:"filenameRelRenExtra"`   // 连同 lrc/封面一起改名
	FilenameRelRegex      string   `json:"filenameRelRegex"`      // 正则模板
	FilenameRegexGroups   []string `json:"filenameRegexGroups"`   // 捕获组 1..8 对应字段名，空为不使用
	FilenameRelTab        string   `json:"filenameRelTab"`        // 上次选中的页签：template / regex

	path string
}

// sourceDefaults 是按原版 MusicTag.config 排序的源初始状态。
func sourceDefaults(srcs ...int) []SourceSetting {
	out := make([]SourceSetting, 0, len(srcs))
	for i, s := range srcs {
		out = append(out, SourceSetting{Src: s, Enabled: true, Seq: i, Limit: 100})
	}
	return out
}

func defaultColumns() []ColumnSetting {
	// 原版默认显示这 12 列，其余隐藏；顺序按 displayIndex。
	defs := []ColumnSetting{
		{Name: "title", Width: 336, Show: true, Display: 0},
		{Name: "artist", Width: 248, Show: true, Display: 1},
		{Name: "filename", Width: 400, Show: true, Display: 2},
		{Name: "filedir", Width: 100, Show: true, Display: 3},
		{Name: "tagtypes", Width: 107, Show: true, Display: 4},
		{Name: "album", Width: 100, Show: true, Display: 5},
		{Name: "year", Width: 46, Show: true, Display: 6},
		{Name: "comment", Width: 51, Show: true, Display: 7},
		{Name: "haspicture", Width: 70, Show: true, Display: 8},
		{Name: "lyrics", Width: 100, Show: true, Display: 9},
		{Name: "bitrate", Width: 80, Show: true, Display: 10},
		{Name: "durationinms", Width: 80, Show: true, Display: 11},
		{Name: "updatetime", Width: 135, Show: true, Display: 12},
		{Name: "albumartist", Width: 100, Show: false, Display: 13},
		{Name: "trackstr", Width: 53, Show: false, Display: 14},
		{Name: "discstr", Width: 100, Show: false, Display: 15},
		{Name: "genre", Width: 100, Show: false, Display: 16},
		{Name: "composer", Width: 100, Show: false, Display: 17},
		{Name: "lyricist", Width: 100, Show: false, Display: 18},
		{Name: "bitpersample", Width: 80, Show: false, Display: 19},
		{Name: "channels", Width: 80, Show: false, Display: 20},
		{Name: "samplerate", Width: 90, Show: false, Display: 21},
	}
	return defs
}

// defaultRegexGroups 是捕获组 1..8 的初始字段映射，沿用原版按占位符顺序的约定。
func defaultRegexGroups() []string {
	out := make([]string, 0, len(filename.AllFields))
	for _, f := range filename.AllFields {
		out = append(out, f.Name())
	}
	return out
}

// normalizeRegexGroups 补齐到 8 个槽；老配置没有这组映射时用默认映射。
func normalizeRegexGroups(groups []string) []string {
	if len(groups) == 0 {
		return defaultRegexGroups()
	}
	out := make([]string, 8)
	for i := 0; i < 8; i++ {
		if i < len(groups) {
			out[i] = filename.FieldByName(groups[i]).Name()
		}
	}
	return out
}

func defaultOverwrite() map[string]FieldPolicy {
	m := map[string]FieldPolicy{}
	for _, k := range []string{"cover", "lyrics", "title", "artist", "album", "year", "trackstr", "discstr", "genre"} {
		m[k] = FieldPolicy{Mode: "SaveToTag"}
	}
	return m
}

func defaultSettings() settings {
	return settings{
		ID3v2Version:          3,
		ConnectorsArtists:     "/",
		Recursive:             true,
		RestrictFileExts:      scanner.DefaultExtList,
		FileFilterIgnoreVideo: true,
		PanelWidth:            320,
		Columns:               defaultColumns(),
		Language:              "zh-CHS",
		Appearance:            "system",
		WebSearchItemsLimit:   10,
		AutoMatchThreads:      4,
		CombSources:           append(sourceDefaults(0, 1, 9), SourceSetting{Src: SrcITunes, Seq: 3, Limit: 100}, SourceSetting{Src: SrcMigu, Seq: 4, Limit: 100}),
		PictureSources:        append(sourceDefaults(0, 1, 5, 9), SourceSetting{Src: SrcMigu, Seq: 4, Limit: 100}),
		LyricSources:          sourceDefaults(0, 1, 3, 11, 10, 9),
		SearchUseArtist:       true,
		SearchUseAlbum:        true,
		ItunesCountry:         "US",
		Overwrite:             defaultOverwrite(),
		PictureSizeLimitsKB:   1000,
		PictureFormatLimits:   "AUTO",
		OverwritePicture:      true,
		Lyric: LyricSettings{
			DeleteBlankLines: true,
			DeleteHeadTags:   true,
			ReformatTimetag:  true,
			DownloadTrans:    true,
			TransFormat:      1,
			TransConvMode:    1,
			SkipInstrumental: true,
			SaveWhileSave:    true,
			SaveEncoding:     "UTF-8",
			SaveNameFormat:   "SameAsSongFileName",
			Connector:        "|",
		},
		FilenamePattern:       "@5－@1",
		FilenameCustomPattern: "@5－@1",
		FilenamePreset:        -1,
		FilenameRelMode:       true,
		FilenameRelRenExtra:   true,
		FilenameRegexGroups:   defaultRegexGroups(),
		FilenameRelTab:        "template",
	}
}

// lyricEncodingNames 是 Lrc 文件编码下拉框的选项，与 x/text 的编码名对应。
var lyricEncodingNames = []string{"UTF-8", "UTF-16", "GBK", "GB18030", "GB2312", "BIG5"}

// lyricFilenameFormats 是 Lrc 文件名格式下拉框的选项，取值与原版一致。
var lyricFilenameFormats = []string{"SameAsSongFileName", "Artist_Title", "Title_Artist"}

// lyricSaveDir 返回当前设置的 Lrc 保存目录；空表示和歌曲同目录。
func (s settings) lyricSaveDir() string {
	return strings.TrimSpace(s.Lyric.SaveDir)
}

// lyricOutPath 按当前设置算出某个音频对应的 .lrc 落盘路径。
// 目录由 SaveDir 决定；文件名由 SaveNameFormat 决定，标签缺项时退回和歌曲同名。
func (s settings) lyricOutPath(audioPath string, tags *tag.CommonTags) string {
	base := strings.TrimSuffix(filepath.Base(audioPath), filepath.Ext(audioPath))
	if tags != nil {
		switch s.Lyric.SaveNameFormat {
		case "Artist_Title":
			if tags.Artist != "" && tags.Title != "" {
				base = tags.Artist + " - " + tags.Title
			}
		case "Title_Artist":
			if tags.Title != "" && tags.Artist != "" {
				base = tags.Title + " - " + tags.Artist
			}
		}
	}
	dir := s.lyricSaveDir()
	if dir == "" {
		dir = filepath.Dir(audioPath)
	}
	return filepath.Join(dir, base+".lrc")
}

// lyricEncoding 把设置里的编码名转成 x/text 编码；不认识的一律按 UTF-8。
func lyricEncoding(name string) encoding.Encoding {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "UTF-16", "UTF-16LE", "UTF-16BE":
		return unicode.UTF16(unicode.LittleEndian, unicode.UseBOM)
	case "GBK":
		return simplifiedchinese.GBK
	case "GB18030":
		return simplifiedchinese.GB18030
	case "GB2312":
		return simplifiedchinese.GBK
	case "BIG5":
		return traditionalchinese.Big5
	}
	return unicode.UTF8
}

// encodeLyric 按设置里的编码把歌词转成字节。UTF-8 直接返回原字节，避免 BOM。
func (s settings) encodeLyric(text string) ([]byte, error) {
	if strings.EqualFold(strings.TrimSpace(s.Lyric.SaveEncoding), "UTF-8") || strings.TrimSpace(s.Lyric.SaveEncoding) == "" {
		return []byte(text), nil
	}
	return lyricEncoding(s.Lyric.SaveEncoding).NewEncoder().Bytes([]byte(text))
}

func settingsPath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// loadSettings 读取设置，没有文件时返回默认值。
// 老版本存档缺的字段保持默认，所以先铺默认值再反序列化覆盖。
func loadSettings() settings {
	s := defaultSettings()
	if path, err := settingsPath(); err == nil {
		if b, err := os.ReadFile(path); err == nil {
			json.Unmarshal(b, &s)
		}
		s.path = path
	}
	// 空切片和空 map 会被反序列化成 nil，补回默认，避免界面空列。
	if len(s.Columns) == 0 {
		s.Columns = defaultColumns()
	}
	// 文件名模板：预设编号越界就回到自定义；老配置没存自定义模板时沿用当前模板。
	if s.FilenamePreset < -1 || s.FilenamePreset >= len(filenamePresets) {
		s.FilenamePreset = -1
	}
	if s.FilenameCustomPattern == "" {
		s.FilenameCustomPattern = s.FilenamePattern
	}
	if s.FilenameCustomPattern == "" {
		s.FilenameCustomPattern = "@5－@1"
	}
	if s.FilenamePreset >= 0 {
		s.FilenamePattern = filenamePresets[s.FilenamePreset]
	} else if s.FilenamePattern == "" {
		s.FilenamePattern = s.FilenameCustomPattern
	}
	s.FilenameRegexGroups = normalizeRegexGroups(s.FilenameRegexGroups)
	if len(s.CombSources) == 0 {
		s.CombSources = append(sourceDefaults(0, 1, 9), SourceSetting{Src: SrcITunes, Seq: 3, Limit: 100}, SourceSetting{Src: SrcMigu, Seq: 4, Limit: 100})
	}
	if len(s.PictureSources) == 0 {
		s.PictureSources = append(sourceDefaults(0, 1, 5, 9), SourceSetting{Src: SrcMigu, Seq: 4, Limit: 100})
	}
	// iTunes 既能补元数据也能出高清封面；老设置里没有就补上，默认关闭等用户打开。
	if !hasSource(s.CombSources, SrcITunes) {
		s.CombSources = append(s.CombSources, SourceSetting{Src: SrcITunes, Enabled: false, Seq: nextSourceSeq(s.CombSources), Limit: 100})
	}
	if !hasSource(s.PictureSources, SrcITunes) {
		s.PictureSources = append(s.PictureSources, SourceSetting{Src: SrcITunes, Enabled: true, Seq: nextSourceSeq(s.PictureSources), Limit: 100})
	}
	if len(s.LyricSources) == 0 {
		s.LyricSources = sourceDefaults(0, 1, 3, 11, 10, 9)
	}
	// 咪咕音乐能补标签、封面和歌词；老设置里没有就补上，歌词源默认启用。
	if !hasSource(s.CombSources, SrcMigu) {
		s.CombSources = append(s.CombSources, SourceSetting{Src: SrcMigu, Enabled: false, Seq: nextSourceSeq(s.CombSources), Limit: 100})
	}
	if !hasSource(s.PictureSources, SrcMigu) {
		s.PictureSources = append(s.PictureSources, SourceSetting{Src: SrcMigu, Enabled: false, Seq: nextSourceSeq(s.PictureSources), Limit: 100})
	}
	if !hasSource(s.LyricSources, SrcMigu) {
		s.LyricSources = append(s.LyricSources, SourceSetting{Src: SrcMigu, Enabled: true, Seq: nextSourceSeq(s.LyricSources), Limit: 100})
	}
	// 老版本设置里没有 LRCLIB，补进歌词源末尾；用户以后关掉也不会被重新加回。
	if !hasSource(s.LyricSources, SrcLrclib) {
		s.LyricSources = append(s.LyricSources, SourceSetting{Src: SrcLrclib, Enabled: true, Seq: nextSourceSeq(s.LyricSources), Limit: 100})
	}
	if s.Overwrite == nil {
		s.Overwrite = defaultOverwrite()
	}
	if s.AutoMatchThreads < 1 {
		s.AutoMatchThreads = 4
	}
	if s.WebSearchItemsLimit < 1 {
		s.WebSearchItemsLimit = 10
	}
	// 老设置里可能有原版存下的空值或未知值，补回默认，避免界面显示空白。
	if strings.TrimSpace(s.Lyric.SaveEncoding) == "" {
		s.Lyric.SaveEncoding = "UTF-8"
	}
	validFormat := false
	for _, f := range lyricFilenameFormats {
		if s.Lyric.SaveNameFormat == f {
			validFormat = true
		}
	}
	if !validFormat {
		s.Lyric.SaveNameFormat = "SameAsSongFileName"
	}
	if s.Lyric.Connector == "" {
		s.Lyric.Connector = "|"
	}
	if s.Appearance != "light" && s.Appearance != "dark" {
		s.Appearance = "system"
	}
	if s.Language != "en" {
		s.Language = "zh-CHS"
	}
	return s
}

// save 把设置写回去。测试里没有加载过路径的默认设置不写盘。
func (s settings) save() error {
	if s.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o600)
}

// hasSource 报告源列表里是否已有某个编号。
func hasSource(list []SourceSetting, src int) bool {
	for _, s := range list {
		if s.Src == src {
			return true
		}
	}
	return false
}

// nextSourceSeq 返回比列表里现有 Seq 都大的值，用于把新源排在最后。
func nextSourceSeq(list []SourceSetting) int {
	next := 0
	for _, s := range list {
		if s.Seq >= next {
			next = s.Seq + 1
		}
	}
	return next
}

// enabledSources 返回某组源里启用项，按 Seq 排序。
func enabledSources(list []SourceSetting) []SourceSetting {
	var out []SourceSetting
	for _, s := range list {
		if s.Enabled {
			out = append(out, s)
		}
	}
	sortSourceSettings(out)
	return out
}

func sortSourceSettings(l []SourceSetting) {
	for i := 1; i < len(l); i++ {
		for j := i; j > 0 && l[j].Seq < l[j-1].Seq; j-- {
			l[j], l[j-1] = l[j-1], l[j]
		}
	}
}
