// Package lyrics 处理 LRC 歌词：清洗、时间轴、翻译合并、简繁转换。
package lyrics

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 时间轴：[mm:ss]、[mm:ss.xx]、[mm:ss.xxx]，也可能是 [mm:ss:xxx]。
var timeTag = regexp.MustCompile(`\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)

// 头部元信息标签：ti/ar/al/by/offset/re/ve/length/ly/mu/ma/total/au/pu 等。
var headerTag = regexp.MustCompile(`^\[(ti|ar|al|by|offset|re|ve|length|ly|mu|ma|total|au|pu|x-trans):`)

// TranslationFormat 是原版下拉里的四种歌词格式。
// 取值和 MusicTag.config 的 LyricDownload_DownloadTrans_LyricFormat 一致。
type TranslationFormat int

const (
	// FormatTwoLines 原词一行，同时间轴的翻译下一行。
	FormatTwoLines TranslationFormat = 1
	// FormatInline 原词和翻译在同一行，用连接符隔开。
	FormatInline TranslationFormat = 2
	// FormatTranslatedOnly 只要译文。
	FormatTranslatedOnly TranslationFormat = 3
	// FormatInterleave 原词、翻译按时间轴交替排列。
	FormatInterleave TranslationFormat = 4
)

// Options 控制整套歌词处理。零值等于什么都不做。
type Options struct {
	RemoveBlankLines  bool // 删空行
	RemoveHeaderTags  bool // 删 [ti:] 等头部标签
	ReformatTimetag   bool // 时间轴毫秒三位转两位
	RemoveTimetag     bool // 去掉时间轴
	DontDownloadOrig  bool // 有翻译时不要原词
	MergeTranslation  bool // 把翻译并进原文
	TranslationFormat TranslationFormat
	Connector         string // 同行格式的连接符，默认 "|"
	// KeepInstrumental 为真时纯音乐也保留歌词；默认跳过。
	KeepInstrumental bool
}

// DefaultOptions 对应原版默认配置：删空行、删头标签、格式化、下翻译。
func DefaultOptions() Options {
	return Options{
		RemoveBlankLines:  true,
		RemoveHeaderTags:  true,
		ReformatTimetag:   true,
		MergeTranslation:  true,
		TranslationFormat: FormatTwoLines,
		Connector:         "|",
	}
}

// instrumentalKeywords 标题或歌词里出现这些词时视为纯音乐。
var instrumentalKeywords = []string{
	"伴奏", "纯音乐", "instrumental", "inst.", "off vocal", "offvocal",
	"karaoke", "backing track", "カラオケ",
}

// IsInstrumental 判断标题或歌词是不是纯音乐。
func IsInstrumental(s string) bool {
	lower := strings.ToLower(s)
	for _, kw := range instrumentalKeywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

// Process 按选项处理歌词；title 用来判断纯音乐（可为空）。
// 返回空串表示这首没有可用歌词。
func Process(raw, trans string, opts Options) string {
	return ProcessTitle(raw, trans, "", opts)
}

// ProcessTitle 同 Process，额外用标题判断纯音乐。
func ProcessTitle(raw, trans, title string, opts Options) string {
	if strings.TrimSpace(raw) == "" && strings.TrimSpace(trans) == "" {
		return ""
	}
	if !opts.KeepInstrumental && IsInstrumental(title) {
		return ""
	}

	if opts.RemoveHeaderTags {
		raw = RemoveHeaderTags(raw)
		trans = RemoveHeaderTags(trans)
	}
	if opts.ReformatTimetag {
		raw = ReformatTimetag(raw)
		trans = ReformatTimetag(trans)
	}

	if opts.MergeTranslation && strings.TrimSpace(trans) != "" {
		raw = MergeTranslation(raw, trans, opts)
	} else if opts.DontDownloadOrig && strings.TrimSpace(trans) != "" {
		raw = trans
	}

	if opts.RemoveTimetag {
		raw = RemoveTimetag(raw)
	}
	if opts.RemoveBlankLines {
		raw = RemoveBlankLines(raw)
	}
	return strings.TrimSpace(raw)
}

// RemoveHeaderTags 删掉 [ti:] [ar:] 这类头部元信息行。
func RemoveHeaderTags(lrc string) string {
	lines := strings.Split(lrc, "\n")
	out := lines[:0]
	for _, line := range lines {
		if headerTag.MatchString(strings.TrimSpace(line)) {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// RemoveBlankLines 删掉只含空白的行。
func RemoveBlankLines(lrc string) string {
	lines := strings.Split(lrc, "\n")
	out := lines[:0]
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// RemoveTimetag 去掉所有时间轴，只留文字。
func RemoveTimetag(lrc string) string {
	lines := strings.Split(lrc, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		text := strings.TrimSpace(timeTag.ReplaceAllString(line, ""))
		if text != "" {
			out = append(out, text)
		}
	}
	return strings.Join(out, "\n")
}

// ReformatTimetag 把毫秒统一成两位（三位时截断），与 [mm:ss.xx] 一致。
func ReformatTimetag(lrc string) string {
	return timeTag.ReplaceAllStringFunc(lrc, func(tag string) string {
		m := timeTag.FindStringSubmatch(tag)
		if m == nil {
			return tag
		}
		ms := m[3]
		if len(ms) >= 2 {
			ms = ms[:2]
		} else if len(ms) == 1 {
			ms += "0"
		} else {
			ms = "00"
		}
		min, _ := strconv.Atoi(m[1])
		sec, _ := strconv.Atoi(m[2])
		return "[" + pad2(min) + ":" + pad2(sec) + "." + ms + "]"
	})
}

// AdjustTimetag 把所有时间轴平移 offsetMS 毫秒，越界归零。
func AdjustTimetag(lrc string, offsetMS int) string {
	return timeTag.ReplaceAllStringFunc(lrc, func(tag string) string {
		m := timeTag.FindStringSubmatch(tag)
		if m == nil {
			return tag
		}
		min, _ := strconv.Atoi(m[1])
		sec, _ := strconv.Atoi(m[2])
		ms := 0
		if m[3] != "" {
			frac := m[3]
			for len(frac) < 3 {
				frac += "0"
			}
			ms, _ = strconv.Atoi(frac[:3])
		}
		total := int64(min)*60000 + int64(sec)*1000 + int64(ms) + int64(offsetMS)
		if total < 0 {
			total = 0
		}
		return formatTag(total)
	})
}

// ResetTimetag 按行顺序重新均匀排时间轴（原版"重置歌词"的简化版：
// 保留原文，把已有时间轴丢弃后按每秒一行重排）。
func ResetTimetag(lrc string) string {
	lines := strings.Split(lrc, "\n")
	var texts []string
	for _, line := range lines {
		if t := strings.TrimSpace(timeTag.ReplaceAllString(line, "")); t != "" {
			texts = append(texts, t)
		}
	}
	var b strings.Builder
	for i, t := range texts {
		b.WriteString(formatTag(int64(i) * 1000))
		b.WriteString(t)
		if i != len(texts)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// MergeTranslation 按 target 选项把翻译合并进原文。
func MergeTranslation(orig, trans string, opts Options) string {
	origLines := parseLines(orig)
	transByTime := map[int64]string{}
	for _, l := range parseLines(trans) {
		if l.text != "" {
			transByTime[l.ms] = l.text
		}
	}
	if len(transByTime) == 0 {
		return orig
	}
	conn := opts.Connector
	if conn == "" {
		conn = "|"
	}

	switch opts.TranslationFormat {
	case FormatTranslatedOnly:
		return plainFromMap(transByTime)
	case FormatInline:
		var out []string
		for _, l := range origLines {
			line := formatTag(l.ms) + l.text
			if tr, ok := transByTime[l.ms]; ok && tr != l.text {
				line += conn + tr
			}
			out = append(out, line)
		}
		return strings.Join(out, "\n")
	case FormatInterleave:
		type item struct {
			ms    int64
			text  string
			trans bool
		}
		var items []item
		for _, l := range origLines {
			items = append(items, item{l.ms, l.text, false})
			if tr, ok := transByTime[l.ms]; ok && tr != l.text {
				items = append(items, item{l.ms, tr, true})
			}
		}
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].ms != items[j].ms {
				return items[i].ms < items[j].ms
			}
			return !items[i].trans && items[j].trans
		})
		var out []string
		for _, it := range items {
			out = append(out, formatTag(it.ms)+it.text)
		}
		return strings.Join(out, "\n")
	default: // FormatTwoLines
		var out []string
		for _, l := range origLines {
			out = append(out, formatTag(l.ms)+l.text)
			if tr, ok := transByTime[l.ms]; ok && tr != l.text {
				out = append(out, formatTag(l.ms)+tr)
			}
		}
		return strings.Join(out, "\n")
	}
}

type lrcLine struct {
	ms   int64
	text string
}

// parseLines 把每行拆成时间戳（毫秒）和文字，多时间轴行拆成多条。
func parseLines(lrc string) []lrcLine {
	var out []lrcLine
	for _, raw := range strings.Split(lrc, "\n") {
		matches := timeTag.FindAllStringIndex(raw, -1)
		if len(matches) == 0 {
			continue
		}
		text := strings.TrimSpace(timeTag.ReplaceAllString(raw, ""))
		for _, m := range matches {
			if ms, ok := parseTag(raw[m[0]:m[1]]); ok {
				out = append(out, lrcLine{ms: ms, text: text})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ms < out[j].ms })
	return out
}

func parseTag(tag string) (int64, bool) {
	m := timeTag.FindStringSubmatch(tag)
	if m == nil {
		return 0, false
	}
	min, _ := strconv.Atoi(m[1])
	sec, _ := strconv.Atoi(m[2])
	ms := 0
	if m[3] != "" {
		frac := m[3]
		for len(frac) < 3 {
			frac += "0"
		}
		ms, _ = strconv.Atoi(frac[:3])
	}
	return int64(min)*60000 + int64(sec)*1000 + int64(ms), true
}

func plainFromMap(m map[int64]string) string {
	keys := make([]int64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, formatTag(k)+m[k])
	}
	return strings.Join(out, "\n")
}

// formatTag 输出统一格式 [mm:ss.xx]；毫秒只留两位。
func formatTag(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	total := ms / 10 // 十毫秒
	cs := total % 100
	total /= 100
	sec := total % 60
	min := total / 60
	return "[" + pad2(int(min)) + ":" + pad2(int(sec)) + "." + pad2(int(cs)) + "]"
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
