package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"music-tag/internal/tag"
)

// library 是一次扫描后的文件集合，以及用户的选择与改动。
// 所有字段只在主线程读写；后台结果通过 win.Update 回到主线程。
type library struct {
	entries []*tag.FileEntry
	// selected 是用户当前选中的行，-1 表示没有。
	selected int
	// marked 是多选状态下勾选的条目，按 entries 下标存。
	marked ui.Selection[int]
	// filter 是底部过滤框的关键词，filterField 是过滤范围（任意/标题/…）。
	filter      string
	filterField string
	// sort 是表格当前的排序，可见顺序按它算。
	sort ui.SortOrder
	// dir 是最后一次扫描的目录，用于刷新。
	dir string
	// scanning 表示后台扫描还没结束，scanDone/scanTotal 用于状态栏进度。
	scanning  bool
	scanDone  int
	scanTotal int

	// 下面是缓存。visible() 的结果只依赖过滤、排序和条目集合，
	// 每次状态变化由调用方 invalidate，避免每帧重排上千条数据。
	vis            []int
	visValid       bool
	visFilter      string
	visFilterField string
	visDir         string
	visSort        ui.SortOrder
	visLen         int
	visHead        *tag.FileEntry

	entriesGen int
	suggCache  map[string][]string

	// rev 在内容或结构变化时递增，视图缓存（如行文本）据此失效。
	rev uint64

	// pathIdx 缓存路径到下标的映射；条目结构或路径变化后由 invalidateEntries 失效。
	pathIdx  map[string]int
	idxLen   int
	idxHead  *tag.FileEntry
	idxValid bool

	// relRoot/relCache 缓存条目到扫描根目录的相对路径，表格每帧每格都要用。
	relRoot  string
	relCache map[string]string

	totalsValid bool
	totalCount  int
	totalMS     int64
	totalSize   int64
}

func newLibrary() *library {
	return &library{selected: -1, filterField: "any"}
}

// invalidate 让可见顺序在下一帧重算，标签被编辑或条目被替换后调用。
func (l *library) invalidate() {
	l.visValid = false
	l.rev++
}

// touch 标记某个标签字段被编辑：过滤或排序不依赖它时保留可见顺序，只刷新行文本。
func (l *library) touch(field string) {
	l.rev++
	if strings.TrimSpace(l.filter) != "" || (l.sort.Column != "" && columnField(l.sort.Column) == field) {
		l.visValid = false
	}
}

// invalidateEntries 在条目增删、重排或整批重读后调用，同时清掉下拉候选和合计缓存。
func (l *library) invalidateEntries() {
	l.visValid = false
	l.rev++
	l.entriesGen++
	l.idxValid = false
	l.suggCache = nil
	l.totalsValid = false
}

// visible 返回过滤并排序后要显示的条目索引。
// 表格的行号、筛选、排序都基于这一个顺序，选中行才和面板对得上。
func (l *library) visible() []int {
	var head *tag.FileEntry
	if len(l.entries) > 0 {
		head = l.entries[0]
	}
	if l.visValid &&
		l.visFilter == l.filter && l.visFilterField == l.filterField &&
		l.visDir == l.dir && l.visSort == l.sort &&
		l.visLen == len(l.entries) && l.visHead == head {
		return l.vis
	}
	kw := strings.ToLower(strings.TrimSpace(l.filter))
	all := make([]int, 0, len(l.entries))
	for i, e := range l.entries {
		if kw == "" || matchesField(e, kw, l.filterField) {
			all = append(all, i)
		}
	}
	if l.sort.Column != "" {
		l.sortBy(all)
	}
	l.vis = all
	l.visValid = true
	l.visFilter = l.filter
	l.visFilterField = l.filterField
	l.visDir = l.dir
	l.visSort = l.sort
	l.visLen = len(l.entries)
	l.visHead = head
	return all
}

// sortBy 按 l.sort 对下标排序：先把比较键各算一次，避免比较函数里反复解析标签和转小写。
func (l *library) sortBy(vis []int) {
	items := make([]struct {
		key string
		idx int
	}, len(vis))
	for n, i := range vis {
		items[n].key = l.sortKey(l.entries[i], l.sort.Column)
		items[n].idx = i
	}
	sort.SliceStable(items, func(a, b int) bool {
		if l.sort.Descending {
			return items[a].key > items[b].key
		}
		return items[a].key < items[b].key
	})
	for n, it := range items {
		vis[n] = it.idx
	}
}

// sortKey 返回某列的比较键：文本列转小写，数值列左补零以便按字符串大小比较。
func (l *library) sortKey(e *tag.FileEntry, col string) string {
	if e == nil {
		return ""
	}
	col = columnField(col)
	tagStr := func(f func(*tag.CommonTags) string) string {
		if e.Tags == nil {
			return ""
		}
		return strings.ToLower(f(e.Tags))
	}
	switch col {
	case "filename":
		return strings.ToLower(e.Filename)
	case "filedir":
		return strings.ToLower(filepath.Dir(l.rel(e.Path)))
	case "tagtypes":
		return strings.ToLower(tagTypeOf(e))
	case "title":
		return tagStr(func(t *tag.CommonTags) string { return t.Title })
	case "artist":
		return tagStr(func(t *tag.CommonTags) string { return t.Artist })
	case "album":
		return tagStr(func(t *tag.CommonTags) string { return t.Album })
	case "albumartist":
		return tagStr(func(t *tag.CommonTags) string { return t.AlbumArtist })
	case "year":
		return tagStr(func(t *tag.CommonTags) string { return t.Date })
	case "trackstr":
		return padNum(tagStr(func(t *tag.CommonTags) string { return t.TrackNumber }))
	case "discstr":
		return padNum(tagStr(func(t *tag.CommonTags) string { return t.DiscNumber }))
	case "genre":
		return tagStr(func(t *tag.CommonTags) string { return t.Genre })
	case "composer":
		return tagStr(func(t *tag.CommonTags) string { return t.Composer })
	case "lyricist":
		return tagStr(func(t *tag.CommonTags) string { return t.Lyricist })
	case "comment":
		return strings.ToLower(previewText(tagStr(func(t *tag.CommonTags) string { return t.Comment })))
	case "haspicture":
		if hasCover(e) {
			return "1"
		}
		return "0"
	case "lyrics":
		if e.Tags == nil {
			return ""
		}
		return strings.ToLower(previewText(e.Tags.Lyrics))
	case "bitrate":
		if e.Props != nil {
			return fmt.Sprintf("%08d", e.Props.BitRate)
		}
	case "durationinms":
		if e.Props != nil {
			return fmt.Sprintf("%012d", e.Props.LengthMS)
		}
	case "samplerate":
		if e.Props != nil {
			return fmt.Sprintf("%08d", e.Props.SampleRate)
		}
	case "channels":
		if e.Props != nil {
			return fmt.Sprintf("%04d", e.Props.Channels)
		}
	case "bitpersample":
		if e.Props != nil {
			return fmt.Sprintf("%04d", e.Props.BitDepth)
		}
	case "updatetime":
		return fmt.Sprintf("%020d", e.ModTime.Unix())
	}
	return strings.ToLower(l.rel(e.Path))
}

func padNum(s string) string {
	return fmt.Sprintf("%012s", s)
}

// current 返回选中条目的下标（在 entries 里），没有时 -1。
func (l *library) current() int {
	vis := l.visible()
	if l.selected < 0 || l.selected >= len(vis) {
		return -1
	}
	return vis[l.selected]
}

// currentPath 返回当前选中条目的路径，没有选中时为空。
func (l *library) currentPath() string {
	if i := l.current(); i >= 0 && i < len(l.entries) && l.entries[i] != nil {
		return l.entries[i].Path
	}
	return ""
}

// targets 返回批量操作要处理的条目下标：有勾选时用勾选的，否则用当前行。
func (l *library) targets() []int {
	if l.marked.Len() > 0 {
		out := make([]int, 0, l.marked.Len())
		for i := range l.marked.All() {
			out = append(out, i)
		}
		sort.Ints(out)
		return out
	}
	if i := l.current(); i >= 0 {
		return []int{i}
	}
	return nil
}

// selectAll 勾选所有可见行。
func (l *library) selectAll() {
	for _, i := range l.visible() {
		l.marked.Add(i)
	}
}

// invertSelection 把可见行的勾选状态翻转。
func (l *library) invertSelection() {
	for _, i := range l.visible() {
		if l.marked.Has(i) {
			l.marked.Remove(i)
		} else {
			l.marked.Add(i)
		}
	}
}

// clearSelection 清空所有勾选并取消当前行。
func (l *library) clearSelection() {
	l.marked.Clear()
	l.selected = -1
}

// entry 是 i 处条目的安全访问，越界返回 nil。
func (l *library) entry(i int) *tag.FileEntry {
	if i < 0 || i >= len(l.entries) {
		return nil
	}
	return l.entries[i]
}

// indexOfPath 返回路径在 entries 里的下标，找不到返回 -1。
func (l *library) indexOfPath(path string) int {
	l.ensurePathIndex()
	if i, ok := l.pathIdx[path]; ok {
		return i
	}
	return -1
}

// ensurePathIndex 按需建路径索引；直接替换 entries 时也能靠长度和首指针发现变化。
func (l *library) ensurePathIndex() {
	var head *tag.FileEntry
	if len(l.entries) > 0 {
		head = l.entries[0]
	}
	if l.idxValid && l.idxLen == len(l.entries) && l.idxHead == head {
		return
	}
	l.pathIdx = make(map[string]int, len(l.entries))
	for i, e := range l.entries {
		if e == nil {
			continue
		}
		if _, ok := l.pathIdx[e.Path]; !ok {
			l.pathIdx[e.Path] = i
		}
	}
	l.idxLen = len(l.entries)
	l.idxHead = head
	l.idxValid = true
}

// selectionTotals 统计当前选中（勾选的优先，否则当前行）的条数、总时长和总大小。
func (l *library) selectionTotals() (n int, ms int64, size int64) {
	add := func(i int) {
		e := l.entry(i)
		if e == nil {
			return
		}
		n++
		size += e.Size
		if e.Props != nil {
			ms += e.Props.LengthMS
		}
	}
	if l.marked.Len() > 0 {
		for i := range l.marked.All() {
			add(i)
		}
		return n, ms, size
	}
	if i := l.current(); i >= 0 {
		add(i)
	}
	return n, ms, size
}

// byPath 按绝对路径找条目；重新扫描后用它替换可能失效的指针。
func (l *library) byPath(path string) *tag.FileEntry {
	if i := l.indexOfPath(path); i >= 0 {
		return l.entry(i)
	}
	return nil
}

// totals 返回条目总数、总时长（毫秒）和总大小（字节）。
func (l *library) totals() (n int, ms int64, size int64) {
	if l.totalsValid {
		return l.totalCount, l.totalMS, l.totalSize
	}
	for _, e := range l.entries {
		if e == nil {
			continue
		}
		n++
		size += e.Size
		if e.Props != nil {
			ms += e.Props.LengthMS
		}
	}
	l.totalCount, l.totalMS, l.totalSize = n, ms, size
	l.totalsValid = true
	return n, ms, size
}

// matches 判断条目是否包含关键词，匹配文件名和常见标签字段。
// 读取失败的文件始终显示，好让用户知道它出了问题。
func matches(e *tag.FileEntry, kw string) bool {
	return matchesField(e, kw, "any")
}

// matchesField 按过滤范围匹配：任意匹配所有字段，其余只匹配指定字段。
func matchesField(e *tag.FileEntry, kw, field string) bool {
	if e == nil {
		return false
	}
	if e.Error != "" {
		return true
	}
	contains := func(s string) bool {
		return s != "" && strings.Contains(strings.ToLower(s), kw)
	}
	switch field {
	case "title":
		return e.Tags != nil && contains(e.Tags.Title)
	case "artist":
		return e.Tags != nil && contains(e.Tags.Artist)
	case "album":
		return e.Tags != nil && contains(e.Tags.Album)
	case "filename":
		return contains(e.Filename)
	}
	if contains(e.Filename) {
		return true
	}
	if e.Tags == nil {
		return false
	}
	t := e.Tags
	return contains(t.Title) || contains(t.Artist) || contains(t.Album) ||
		contains(t.AlbumArtist) || contains(t.Genre) || contains(t.Comment)
}

// suggestions 返回某个字段在现有条目里出现过的值，按出现次数从多到少排。
// 结果按条目集合缓存，输入编辑不会清掉它，避免每次按键都遍历全库。
func (l *library) suggestions(field string) []string {
	if v, ok := l.suggCache[field]; ok {
		return v
	}
	if l.suggCache == nil {
		l.suggCache = map[string][]string{}
	}
	get := func(t *tag.CommonTags) string {
		switch field {
		case "title":
			return t.Title
		case "artist":
			return t.Artist
		case "album":
			return t.Album
		case "albumartist":
			return t.AlbumArtist
		case "genre":
			return t.Genre
		case "composer":
			return t.Composer
		case "lyricist":
			return t.Lyricist
		case "year":
			return t.Date
		case "trackstr":
			return t.TrackNumber
		case "discstr":
			return t.DiscNumber
		case "comment":
			return t.Comment
		}
		return ""
	}
	counts := map[string]int{}
	for _, e := range l.entries {
		if e == nil || e.Tags == nil {
			continue
		}
		if v := strings.TrimSpace(get(e.Tags)); v != "" {
			counts[v]++
		}
	}
	out := make([]string, 0, len(counts))
	for v := range counts {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		if counts[out[i]] != counts[out[j]] {
			return counts[out[i]] > counts[out[j]]
		}
		return out[i] < out[j]
	})
	if len(out) > 200 {
		out = out[:200]
	}
	l.suggCache[field] = out
	return out
}

// readEntry 重新读取单个文件的标签（保存或写入后刷新显示）。
func readEntry(path string) (*tag.FileEntry, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	return tag.ReadFile(path)
}

// rel 返回条目相对扫描根目录的路径，按路径缓存，避免每帧每格做 filepath.Rel。
func (l *library) rel(path string) string {
	if l.relRoot != l.dir || l.relCache == nil {
		l.relRoot = l.dir
		l.relCache = map[string]string{}
	}
	if v, ok := l.relCache[path]; ok {
		return v
	}
	v := relPath(l.dir, path)
	l.relCache[path] = v
	return v
}

// previewLimit 是歌词、注释在表格里最多显示的字数。
const previewLimit = 80

// previewText 只截取字符串开头一小段作为表格预览，换行和连续空白压成一个空格。
func previewText(s string) string {
	var b strings.Builder
	count := 0
	space := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			space = b.Len() > 0
			continue
		}
		if count == previewLimit {
			b.WriteRune('…')
			break
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
		count++
	}
	return b.String()
}

// columnField 把表头标题或列标识统一成列标识，排序键按它分派。
func columnField(col string) string {
	if _, ok := columnTitles[col]; ok {
		return col
	}
	if name, ok := columnNameByTitle[col]; ok {
		return name
	}
	return col
}

var columnNameByTitle = func() map[string]string {
	out := make(map[string]string, len(columnTitles))
	for name, title := range columnTitles {
		out[title] = name
	}
	return out
}()

// relPath 返回 entry 相对扫描根目录的路径，用于显示。
func relPath(root, path string) string {
	if root != "" {
		if r, err := filepath.Rel(root, path); err == nil {
			return r
		}
	}
	return filepath.Base(path)
}

// tagTypeOf 给出文件在「标签格式」列里的短名，按扩展名和属性格式判断。
func tagTypeOf(e *tag.FileEntry) string {
	ext := strings.ToLower(filepath.Ext(e.Filename))
	switch ext {
	case ".mp3":
		return "ID3v2.3"
	case ".m4a", ".mp4", ".aac":
		return "MP4"
	case ".flac":
		return "FLAC"
	case ".ogg", ".opus":
		return "Vorbis"
	case ".wav":
		return "RIFF"
	case ".aiff", ".aif", ".aifc":
		return "AIFF"
	case ".wma":
		return "ASF"
	case ".wv":
		return "APE"
	case ".ape":
		return "APE"
	case ".mpc":
		return "MPC"
	case ".dsf", ".dff":
		return "DSF"
	case ".tak":
		return "TAK"
	}
	if e.Props != nil && e.Props.Format != "" {
		return strings.ToUpper(e.Props.Format)
	}
	return ""
}
