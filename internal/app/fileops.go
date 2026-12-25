package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"go.senan.xyz/taglib"

	"music-tag/internal/filename"
	"music-tag/internal/lyrics"
	"music-tag/internal/scanner"
	"music-tag/internal/tag"
)

// addFiles 用对话框添加单个或多个文件。
func (a *app) addFiles() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:       tr("添加文件"),
		ButtonLabel: tr("添加"),
		Multiple:    true,
		Filters:     []mygo.FileFilter{{Name: tr("音频"), Extensions: a.audioExtList()}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	a.mergePaths(paths)
}

// mergePaths 把新路径读成条目并合并进列表，跳过早就在列表里的。
func (a *app) mergePaths(paths []string) {
	known := map[string]bool{}
	for _, e := range a.lib.entries {
		if e != nil {
			known[e.Path] = true
		}
	}
	var added []*tag.FileEntry
	for _, p := range paths {
		if known[p] {
			continue
		}
		e, err := tag.ReadFile(p)
		if err != nil {
			continue
		}
		added = append(added, e)
	}
	if len(added) == 0 {
		a.notify(tr("没有可添加的新文件"))
		return
	}
	a.lib.entries = append(a.lib.entries, added...)
	a.lib.dir = commonDir(a.lib.entries)
	a.lib.invalidateEntries()
	a.notify(fmt.Sprintf(tr("添加了 %d 个文件"), len(added)))
	a.redraw()
}

// commonDir 取所有条目所在的公共目录，用于显示相对路径。
func commonDir(entries []*tag.FileEntry) string {
	if len(entries) == 0 {
		return ""
	}
	dir := filepath.Dir(entries[0].Path)
	for _, e := range entries[1:] {
		for !strings.HasPrefix(e.Path, dir+string(filepath.Separator)) {
			parent := filepath.Dir(dir)
			if parent == dir {
				return dir
			}
			dir = parent
		}
	}
	return dir
}

// deleteSelected 把勾选（否则当前）的文件移到废纸篓，并从列表移除。
func (a *app) deleteSelected() {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		a.notify(tr("先选文件"))
		return
	}
	if !confirm(a.win, tr("删除文件"), fmt.Sprintf(tr("把 %d 个文件移到废纸篓？"), len(idxs))) {
		return
	}
	var kept []*tag.FileEntry
	del := map[int]bool{}
	for _, i := range idxs {
		del[i] = true
	}
	var failed int
	for _, i := range idxs {
		if e := a.lib.entry(i); e != nil {
			if err := mygo.Shell.TrashItem(e.Path); err != nil {
				failed++
			}
		}
	}
	for i, e := range a.lib.entries {
		if !del[i] {
			kept = append(kept, e)
		}
	}
	a.lib.entries = kept
	a.lib.selected = -1
	a.lib.marked.Clear()
	a.lib.invalidateEntries()
	a.notify(fmt.Sprintf(tr("已删除 %d 个文件"), len(idxs)-failed))
	a.redraw()
}

// revealInFinder 在访达里显示当前文件。
func (a *app) revealInFinder() {
	i := a.currentEntryIndex()
	if i < 0 {
		return
	}
	if e := a.lib.entry(i); e != nil {
		mygo.Shell.ShowItemInFolder(e.Path)
	}
}

// openFile 用系统默认程序打开当前文件。
func (a *app) openFile() {
	i := a.currentEntryIndex()
	if i < 0 {
		return
	}
	if e := a.lib.entry(i); e != nil {
		_ = mygo.Shell.OpenPath(e.Path)
	}
}

// filenamePresets 是模板页签里的六个预设，按界面左列、右列交替排列。
var filenamePresets = []string{
	"@2 - @1",
	"@1 - @2",
	"@5. @1",
	"@5. @2 - @1",
	"@4@5. @1",
	"@4@5. @2 - @1",
}

// renameSelected 按模板把当前文件的文件名改成标签拼出来的名字。
func (a *app) renameSelected() {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		a.notify(tr("先选文件"))
		return
	}
	a.renameWithPattern(idxs, a.set.FilenamePattern)
}

// renameWithPattern 对一批条目按模板改名，成功后就地更新路径。
func (a *app) renameWithPattern(idxs []int, pattern string) {
	var done, skipped int
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil || e.Tags == nil {
			continue
		}
		dst := filename.RenderTarget(e.Path, pattern, e.Tags)
		if dst == "" || dst == e.Path {
			skipped++
			continue
		}
		if err := os.Rename(e.Path, dst); err != nil {
			skipped++
			continue
		}
		if a.set.FilenameRelRenExtra {
			renameCompanions(e.Path, dst)
		}
		e.Path = dst
		e.Filename = filepath.Base(dst)
		done++
	}
	a.lib.invalidateEntries()
	a.notify(fmt.Sprintf(tr("已重命名 %d 个文件（跳过 %d）"), done, skipped))
	a.redraw()
}

// renameCompanions 跟着音频一起改名同目录同名的 .lrc 和封面图片。
func renameCompanions(oldPath, newPath string) {
	oldBase := strings.TrimSuffix(oldPath, filepath.Ext(oldPath))
	newBase := strings.TrimSuffix(newPath, filepath.Ext(newPath))
	for _, ext := range []string{".lrc", ".jpg", ".jpeg", ".png"} {
		from, to := oldBase+ext, newBase+ext
		if from == to {
			continue
		}
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if _, err := os.Stat(to); err == nil {
			continue
		}
		_ = os.Rename(from, to)
	}
}

// backfillFromFilename 按模板从文件名回填标签（只改内存，保存时落盘）。
func (a *app) backfillFromFilename() {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		a.notify(tr("先选文件"))
		return
	}
	a.backfillWith(idxs, a.set.FilenamePattern)
}

// backfillWith 用给定模板批量回填标签。
func (a *app) backfillWith(idxs []int, pattern string) {
	var done, failed int
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil || e.Tags == nil {
			continue
		}
		keys, err := filename.ApplyTemplate(pattern, e.Filename, e.Tags)
		if err != nil {
			failed++
			continue
		}
		for _, k := range keys {
			e.MarkEdited(k)
		}
		e.Dirty = true
		done++
	}
	a.lib.invalidateEntries()
	a.notify(fmt.Sprintf(tr("从文件名回填 %d 个（%d 个不匹配）"), done, failed))
	a.redraw()
}

// backfillRegex 用正则把文件名分组回填标签，组号按用户配置的字段映射。
func (a *app) backfillRegex(idxs []int, rule filename.RegexRule) {
	var done, failed int
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil || e.Tags == nil {
			continue
		}
		keys, err := filename.ApplyRegex(rule, e.Filename, e.Tags)
		if err != nil {
			failed++
			continue
		}
		for _, k := range keys {
			e.MarkEdited(k)
		}
		e.Dirty = true
		done++
	}
	a.lib.invalidateEntries()
	a.notify(fmt.Sprintf(tr("按正则回填 %d 个（%d 个不匹配）"), done, failed))
	a.redraw()
}

// batchLyrics 对每个勾选文件下载歌词并处理，写进内存等保存。
func (a *app) batchLyrics() {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		idxs = allIndexes(a.lib.entries)
	}
	srcs := a.sourcesFor(a.set.LyricSources)
	if len(srcs) == 0 {
		a.notify(tr("没有可用的歌词源"))
		return
	}
	// 在主线程把查询词、标题和路径抓出来，后台只读这份快照。
	type lyricJob struct {
		path, query, title string
	}
	var jobs []lyricJob
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil || e.Tags == nil {
			continue
		}
		if q := a.queryFor(e); q != "" {
			jobs = append(jobs, lyricJob{path: e.Path, query: q, title: e.Tags.Title})
		}
	}
	if len(jobs) == 0 {
		a.notify(tr("没有可下载歌词的文件"))
		return
	}
	a.notify(tr("批量下载歌词中…"))
	opts := a.lyricOptions()
	workers := a.set.AutoMatchThreads
	if workers < 1 {
		workers = 1
	}
	go func() {
		var done atomic.Int32
		var wg sync.WaitGroup
		ch := make(chan lyricJob)
		for w := 0; w < workers && w < len(jobs); w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := range ch {
					out := ""
					for _, src := range srcs {
						results, err := src.Search(j.query, 3)
						if err != nil || len(results) == 0 {
							continue
						}
						raw, trans, err := src.GetLyrics(&results[0])
						if err != nil || (strings.TrimSpace(raw) == "" && strings.TrimSpace(trans) == "") {
							continue
						}
						if out = lyrics.ProcessTitle(raw, trans, j.title, opts); out != "" {
							break
						}
					}
					if out == "" {
						continue
					}
					done.Add(1)
					a.update(func() {
						cur := a.lib.byPath(j.path)
						if cur == nil || cur.Tags == nil {
							return
						}
						cur.Tags.Lyrics = out
						cur.MarkEdited(taglib.Lyrics)
						cur.Dirty = true
						if a.lyricPath == j.path {
							a.lyricDraft = out
						}
						a.lib.invalidate()
					})
				}
			}()
		}
		for _, j := range jobs {
			ch <- j
		}
		close(ch)
		wg.Wait()
		a.update(func() { a.notify(fmt.Sprintf(tr("批量歌词完成：%d 个"), int(done.Load()))) })
	}()
}

// lyricOptions 把设置翻译成歌词处理选项。
func (a *app) lyricOptions() lyrics.Options {
	l := a.set.Lyric
	format := lyrics.TranslationFormat(l.TransFormat)
	if format < 1 || format > 4 {
		format = lyrics.FormatTwoLines
	}
	conn := l.Connector
	if conn == "" {
		conn = "|"
	}
	return lyrics.Options{
		RemoveBlankLines:  l.DeleteBlankLines,
		RemoveHeaderTags:  l.DeleteHeadTags,
		ReformatTimetag:   l.ReformatTimetag,
		RemoveTimetag:     l.RemoveTimetag,
		DontDownloadOrig:  l.TransNoOrig,
		MergeTranslation:  l.DownloadTrans,
		TranslationFormat: format,
		Connector:         conn,
	}
}

// pathsFor 抓下索引对应的路径，后台任务用它回主线程重新定位条目。
func (a *app) pathsFor(idxs []int) map[int]string {
	m := make(map[int]string, len(idxs))
	for _, i := range idxs {
		if e := a.lib.entry(i); e != nil {
			m[i] = e.Path
		}
	}
	return m
}

// batchSaveLrc 把每个文件的歌词导出成 .lrc。
func (a *app) batchSaveLrc() {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		idxs = allIndexes(a.lib.entries)
	}
	var done int
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil || e.Tags == nil || e.Tags.Lyrics == "" {
			continue
		}
		if err := a.writeLrcAt(e.Path, e.Tags, e.Tags.Lyrics); err == nil {
			done++
		}
	}
	a.notify(fmt.Sprintf(tr("导出 %d 个 Lrc 文件"), done))
}

// batchExtractCover 把封面导出成图片文件，和音频同目录同名；读图与写盘放在后台。
func (a *app) batchExtractCover() {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		idxs = allIndexes(a.lib.entries)
	}
	type coverJob struct{ path, mime string }
	var jobs []coverJob
	for _, i := range idxs {
		e := a.lib.entry(i)
		if !hasCover(e) {
			continue
		}
		jobs = append(jobs, coverJob{path: e.Path, mime: e.Cover.MimeType})
	}
	if len(jobs) == 0 {
		a.notify(fmt.Sprintf(tr("提取 %d 张封面"), 0))
		return
	}
	go func() {
		var done int
		for _, j := range jobs {
			data, err := tag.ReadCoverData(j.path)
			if err != nil || len(data) == 0 {
				continue
			}
			ext := coverExt(j.mime, data)
			out := strings.TrimSuffix(j.path, filepath.Ext(j.path)) + ext
			if os.WriteFile(out, data, 0o644) == nil {
				done++
			}
		}
		a.update(func() {
			a.notify(fmt.Sprintf(tr("提取 %d 张封面"), done))
			a.redraw()
		})
	}()
}

// allIndexes 返回 0..n-1。
func allIndexes(entries []*tag.FileEntry) []int {
	out := make([]int, len(entries))
	for i := range entries {
		out[i] = i
	}
	return out
}

// writeLrcAt 把歌词按当前设置在音频对应位置落盘，返回实际路径。
func (a *app) writeLrcAt(audioPath string, tags *tag.CommonTags, content string) error {
	out := a.set.lyricOutPath(audioPath, tags)
	data, err := a.set.encodeLyric(content)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o644)
}

// convertChineseSelected 对勾选文件的标签和歌词做简繁转换。
func (a *app) convertChineseSelected(toTraditional bool) {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		a.notify(tr("先选文件"))
		return
	}
	conv := textConv(toTraditional)
	var done int
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil || e.Tags == nil {
			continue
		}
		t := e.Tags
		t.Title, t.Artist, t.Album, t.AlbumArtist, t.Composer, t.Lyricist, t.Comment =
			conv(t.Title), conv(t.Artist), conv(t.Album), conv(t.AlbumArtist), conv(t.Composer), conv(t.Lyricist), conv(t.Comment)
		t.Lyrics = conv(t.Lyrics)
		for _, k := range []string{taglib.Title, taglib.Artist, taglib.Album, taglib.AlbumArtist, taglib.Composer, taglib.Lyricist, taglib.Comment, taglib.Lyrics} {
			e.MarkEdited(k)
		}
		e.Dirty = true
		done++
	}
	a.lib.invalidateEntries()
	msg := fmt.Sprintf(tr("已把 %d 个文件转成简体"), done)
	if toTraditional {
		msg = fmt.Sprintf(tr("已把 %d 个文件转成繁体"), done)
	}
	a.notify(msg)
	a.redraw()
}

// batchLyricOp 对勾选（否则可见）文件的歌词跑一个纯函数，改完等保存。
func (a *app) batchLyricOp(label string, fn func(string) string) {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		idxs = a.lib.visible()
	}
	done := 0
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil || e.Tags == nil || e.Tags.Lyrics == "" {
			continue
		}
		out := fn(e.Tags.Lyrics)
		if out == e.Tags.Lyrics {
			continue
		}
		e.Tags.Lyrics = out
		e.MarkEdited(taglib.Lyrics)
		e.Dirty = true
		if a.lyricPath == e.Path {
			a.lyricDraft = out
		}
		done++
	}
	if done > 0 {
		a.lib.invalidate()
	}
	a.notify(fmt.Sprintf(tr("歌词%s：%d 个文件"), label, done))
	a.redraw()
}

// convertFilenameChinese 把勾选（否则可见）文件的文件名和标签一起做简繁转换，并改磁盘文件名。
func (a *app) convertFilenameChinese(toTraditional bool) {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		idxs = a.lib.visible()
	}
	conv := textConv(toTraditional)
	var done, skipped int
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil {
			continue
		}
		dir := filepath.Dir(e.Path)
		ext := filepath.Ext(e.Path)
		base := strings.TrimSuffix(e.Filename, ext)
		newBase := conv(base)
		if newBase == "" || newBase == base {
			skipped++
			continue
		}
		dst := filepath.Join(dir, newBase+ext)
		if _, err := os.Stat(dst); err == nil {
			skipped++
			continue
		}
		if err := os.Rename(e.Path, dst); err != nil {
			skipped++
			continue
		}
		if a.set.FilenameRelRenExtra {
			renameCompanions(e.Path, dst)
		}
		e.Path = dst
		e.Filename = filepath.Base(dst)
		done++
	}
	if done > 0 {
		a.lib.invalidateEntries()
	}
	msg := fmt.Sprintf(tr("文件名转简体：%d 个（跳过 %d）"), done, skipped)
	if toTraditional {
		msg = fmt.Sprintf(tr("文件名转繁体：%d 个（跳过 %d）"), done, skipped)
	}
	a.notify(msg)
	a.redraw()
}

// batchImportLrc 选多个 .lrc 文件，按同名（忽略扩展名）匹配列表里的音频填入歌词。
func (a *app) batchImportLrc() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:       tr("批量导入 Lrc"),
		ButtonLabel: tr("导入"),
		Multiple:    true,
		Filters:     []mygo.FileFilter{{Name: tr("歌词"), Extensions: []string{"lrc", "txt"}}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	byBase := map[string]*tag.FileEntry{}
	for _, e := range a.lib.entries {
		if e == nil {
			continue
		}
		base := strings.ToLower(strings.TrimSuffix(e.Filename, filepath.Ext(e.Filename)))
		if _, ok := byBase[base]; !ok {
			byBase[base] = e
		}
	}
	var matched, unmatched int
	for _, p := range paths {
		base := strings.ToLower(strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)))
		e := byBase[base]
		if e == nil {
			unmatched++
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if e.Tags == nil {
			e.Tags = &tag.CommonTags{}
		}
		e.Tags.Lyrics = string(b)
		e.MarkEdited(taglib.Lyrics)
		e.Dirty = true
		if a.lyricPath == e.Path {
			a.lyricDraft = e.Tags.Lyrics
		}
		matched++
	}
	if matched > 0 {
		a.lib.invalidate()
	}
	a.notify(fmt.Sprintf(tr("已导入 %d 个歌词（%d 个没有同名音频）"), matched, unmatched))
	a.redraw()
}

// importLrc 选一个 .lrc 文件把内容读进当前条目的歌词。
func (a *app) importLrc(i int) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:       tr("导入 Lrc 文件"),
		ButtonLabel: tr("导入"),
		Filters:     []mygo.FileFilter{{Name: tr("歌词"), Extensions: []string{"lrc", "txt"}}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	b, err := os.ReadFile(paths[0])
	if err != nil {
		a.notify(tr("读取失败: ") + err.Error())
		return
	}
	e := a.lib.entry(i)
	if e == nil || e.Tags == nil {
		return
	}
	e.Tags.Lyrics = string(b)
	a.lyricDraft = e.Tags.Lyrics
	e.MarkEdited(taglib.Lyrics)
	e.Dirty = true
	a.lib.invalidate()
	a.notify(tr("已导入歌词"))
	a.redraw()
}

// saveLrcCurrent 把当前歌词另存为 .lrc 文件。
func (a *app) saveLrcCurrent(i int) {
	e := a.lib.entry(i)
	if e == nil || e.Tags == nil || e.Tags.Lyrics == "" {
		a.notify(tr("没有歌词可保存"))
		return
	}
	name := strings.TrimSuffix(filepath.Base(e.Path), filepath.Ext(e.Path)) + ".lrc"
	dst, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Title:       tr("另存为 Lrc"),
		DefaultPath: filepath.Join(filepath.Dir(e.Path), name),
		Filters:     []mygo.FileFilter{{Name: tr("歌词"), Extensions: []string{"lrc"}}},
	})
	if err != nil || dst == "" {
		return
	}
	data, err := a.set.encodeLyric(e.Tags.Lyrics)
	if err == nil {
		err = os.WriteFile(dst, data, 0o644)
	}
	if err != nil {
		a.notify(tr("保存失败: ") + err.Error())
		return
	}
	a.notify(fmt.Sprintf(tr("已保存 %s"), filepath.Base(dst)))
}

// audioExtList 给文件对话框用的扩展名列表，按设置里允许的扩展名来。
func (a *app) audioExtList() []string {
	var exts []string
	for ext := range scanner.AllowedExts(a.set.RestrictFileExts) {
		exts = append(exts, strings.TrimPrefix(ext, "."))
	}
	sort.Strings(exts)
	return exts
}

// audioFromDrop 从拖进来的路径里挑出音频文件，目录展开为其中的文件。
func (a *app) audioFromDrop(paths []string) []string {
	allowed := scanner.AllowedExts(a.set.RestrictFileExts)
	var out []string
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if info.IsDir() {
			filepath.Walk(p, func(path string, fi os.FileInfo, err error) error {
				if err == nil && !fi.IsDir() && allowed[strings.ToLower(filepath.Ext(path))] {
					out = append(out, path)
				}
				return nil
			})
			continue
		}
		if allowed[strings.ToLower(filepath.Ext(p))] {
			out = append(out, p)
		}
	}
	return out
}

// confirm 弹一个确认框，返回是否点了确认。
func confirm(parent *mygo.Window, title, msg string) bool {
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:  parent,
		Type:    mygo.MessageQuestion,
		Title:   title,
		Message: msg,
		Buttons: []string{tr("取消"), tr("确定")},
	})
	return err == nil && res.Button == 1
}
