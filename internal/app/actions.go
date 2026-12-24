package app

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"go.senan.xyz/taglib"

	"music-tag/internal/lyrics"
	"music-tag/internal/matcher"
	"music-tag/internal/scanner"
	"music-tag/internal/source"
	"music-tag/internal/tag"
)

// currentEntryIndex 返回当前选中条目在 entries 里的下标，-1 表示没有。
// 面板只能通过它定位：表格的选择是本帧已渲染行里的位置，不能跨帧复用。
func (a *app) currentEntryIndex() int {
	return a.lib.current()
}

// 选中计数用于工具栏显示。
func (l *library) selectedCount() int {
	if n := l.marked.Len(); n > 0 {
		return n
	}
	if l.current() >= 0 {
		return 1
	}
	return 0
}

// markDirty 标记当前文件被改过。表格和面板都读这个标记。
func (a *app) markDirty() {
	if i := a.currentEntryIndex(); i >= 0 && a.lib.entries[i] != nil {
		a.lib.entries[i].Dirty = true
		a.lib.invalidate()
	}
}

// pickFolder 用系统对话框选目录，然后在后台扫描。
func (a *app) pickFolder() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:       tr("选择音乐目录"),
		ButtonLabel: tr("添加"),
		Directory:   true,
		Multiple:    false,
	})
	if err != nil || len(paths) == 0 {
		return
	}
	a.loadDir(paths[0])
}

// loadDir 扫描一个目录并把结果逐步放进列表。
// 每读完一个文件就交回主线程追加一行，扫描大目录时界面马上有内容。
func (a *app) loadDir(dir string) {
	a.stopWatch()
	a.lib.dir = dir
	a.lib.entries = nil
	a.lib.selected = -1
	a.lib.marked.Clear()
	a.lib.scanning = true
	a.lib.scanDone = 0
	a.lib.invalidateEntries()
	a.rememberDir(dir)
	a.redraw()
	go func() {
		var failed int
		// 按批交回主线程：每个文件都触发一次重画会拖慢扫描时的界面。
		var batch []*tag.FileEntry
		last := time.Now()
		flush := func() {
			if len(batch) == 0 {
				return
			}
			chunk := batch
			batch = nil
			last = time.Now()
			a.update(func() {
				a.lib.entries = append(a.lib.entries, chunk...)
				a.lib.scanDone = len(a.lib.entries)
				a.lib.invalidateEntries()
			})
		}
		filter := scanner.Filter{
			Allowed:       scanner.AllowedExts(a.set.RestrictFileExts),
			IgnoreVideo:   a.set.FileFilterIgnoreVideo,
			MinDurationMS: int64(a.set.FileFilterByDuration) * 1000,
		}
		err := scanner.ScanDirFiltered(dir, a.set.Recursive, 4, filter, func(e *tag.FileEntry, se *scanner.ScanError) {
			if se != nil {
				failed++
				return
			}
			batch = append(batch, e)
			if len(batch) >= 24 || time.Since(last) >= 80*time.Millisecond {
				flush()
			}
		})
		flush()
		a.update(func() {
			a.lib.scanning = false
			if err != nil {
				a.notify(tr("扫描失败: ") + err.Error())
				return
			}
			msg := fmt.Sprintf(tr("扫描完成，找到 %d 个音频文件"), len(a.lib.entries))
			if failed > 0 {
				msg += fmt.Sprintf(tr("（%d 个无法读取）"), failed)
			}
			a.notify(msg)
			a.startWatch(dir)
		})
	}()
}

// rememberDir 把目录记进设置并落盘，最近的在前面。
func (a *app) rememberDir(dir string) {
	for _, d := range a.set.Dirs {
		if d == dir {
			return
		}
	}
	a.set.Dirs = append([]string{dir}, a.set.Dirs...)
	if len(a.set.Dirs) > 20 {
		a.set.Dirs = a.set.Dirs[:20]
	}
	_ = a.set.save()
}

// refresh 重新扫描当前目录。
func (a *app) refresh() {
	if a.lib.dir != "" {
		a.loadDir(a.lib.dir)
	}
}

// saveCurrent 保存当前选中的文件。
func (a *app) saveCurrent() {
	i := a.currentEntryIndex()
	if i < 0 {
		a.notify(tr("没有选中的文件"))
		return
	}
	a.saveEntry(i)
}

// saveEntry 把内存里的标签写回文件，再重新读取刷新显示。
func (a *app) saveEntry(i int) {
	e := a.lib.entry(i)
	if e == nil || e.Tags == nil {
		return
	}
	// 复制一份标签和编辑集：写盘时用户可能还在改表单，不能让两边读同一块内存。
	path, lrc := e.Path, a.set.Lyric.SaveWhileSave
	keepTime := a.set.SaveTagsKeepUpdateTime
	snapshot := *e.Tags
	edited := make(map[string]bool, len(e.Edited))
	for k, v := range e.Edited {
		edited[k] = v
	}
	// 写盘前把磁盘上的旧值记进历史，撤销时用它。
	a.recordBeforeSave(path, e.Orig)
	// 保留修改时间要先记下原时间，写完再改回去。
	var modTime time.Time
	if keepTime {
		if fi, err := os.Stat(path); err == nil {
			modTime = fi.ModTime()
		}
	}
	go func() {
		var err error
		if len(edited) > 0 {
			err = tag.WriteEdited(path, &snapshot, edited)
		} else {
			err = tag.WriteTags(path, &snapshot)
		}
		if err == nil && keepTime && !modTime.IsZero() {
			_ = os.Chtimes(path, modTime, modTime)
		}
		if err == nil && lrc && snapshot.Lyrics != "" {
			_ = a.writeLrcAt(path, &snapshot, snapshot.Lyrics)
		}
		updated, rerr := readEntry(path)
		a.update(func() {
			if err != nil {
				a.notify(tr("保存失败: ") + err.Error())
				return
			}
			if rerr == nil {
				if cur := a.lib.byPath(path); cur != nil {
					*cur = *updated
				}
				a.lib.invalidateEntries()
			}
			a.notify(fmt.Sprintf(tr("已保存 %s"), filepath.Base(path)))
		})
	}()
}

// saveAll 批量保存所有改过的文件。
func (a *app) saveAll() {
	var dirty []int
	for i, e := range a.lib.entries {
		if e != nil && e.Tags != nil && e.Dirty {
			dirty = append(dirty, i)
		}
	}
	if len(dirty) == 0 {
		a.notify(tr("没有需要保存的改动"))
		return
	}
	for _, i := range dirty {
		a.saveEntry(i)
	}
	a.notify(fmt.Sprintf(tr("正在保存 %d 个文件"), len(dirty)))
}

// searchCurrent 搜索当前文件，打开匹配面板。
func (a *app) searchCurrent() {
	i := a.currentEntryIndex()
	if i < 0 {
		a.notify(tr("先选一个文件"))
		return
	}
	a.searchFor(i)
}

// searchAll 对每个有标题或文件名的文件做一次批量匹配。
func (a *app) searchAll() {
	if len(a.lib.entries) == 0 {
		return
	}
	a.notify(tr("批量搜索开始…"))
	go a.batchSearch()
}

// searchFor 用文件目前的信息查一个源，交回主线程显示结果。
func (a *app) searchFor(i int) {
	e := a.lib.entry(i)
	if e == nil || e.Tags == nil {
		return
	}
	q := a.queryFor(e)
	if q == "" {
		a.notify(tr("这个文件没有可搜索的信息"))
		return
	}
	src := a.source(a.matchSrcOrDefault())
	if src == nil {
		a.notify(tr("没有可用的音乐源"))
		return
	}
	// 打分在后台做，但要一份标签快照，避免和主线程的表单编辑抢同一块内存。
	snapshot := &tag.FileEntry{Path: e.Path, Filename: e.Filename, Tags: e.Tags, Props: e.Props}
	limit := a.set.WebSearchItemsLimit
	a.matching = true
	a.matchFor = i
	a.notify(tr("搜索中: ") + q)
	a.redraw()
	go func() {
		results, err := src.Search(q, limit)
		matched := matcher.Match(snapshot, results, matcher.DefaultConfig())
		a.update(func() {
			a.matching = false
			if err != nil {
				a.notify(tr("搜索失败: ") + err.Error())
				return
			}
			a.matches = make([]*source.SearchResult, len(matched))
			for k := range matched {
				a.matches[k] = matched[k].Result
			}
			if len(a.matches) > 0 {
				a.chosen = 0
			}
			a.notify(fmt.Sprintf(tr("找到 %d 个候选"), len(a.matches)))
		})
	}()
}

// batchSearch 对每个文件匹配一次，把最佳结果写进内存，等用户保存。
// 后台只做网络和打分，写入统一回到主线程；匹配完由用户决定是否落盘。
func (a *app) batchSearch() {
	srcs := a.sourcesFor(a.set.CombSources)
	if len(srcs) == 0 {
		a.update(func() { a.notify(tr("没有可用的音乐源")) })
		return
	}
	// 先把要搜的词和条目路径在主线程抓出来，后台不再碰共享状态。
	type job struct {
		path string
		q    string
	}
	var jobs []job
	for _, e := range a.lib.entries {
		if e == nil || e.Tags == nil {
			continue
		}
		if q := a.queryFor(e); q != "" {
			jobs = append(jobs, job{path: e.Path, q: q})
		}
	}
	if len(jobs) == 0 {
		a.update(func() { a.notify(tr("没有可搜索的文件")) })
		return
	}
	limit := a.set.WebSearchItemsLimit
	workers := a.set.AutoMatchThreads
	if workers < 1 {
		workers = 1
	}
	if workers > len(jobs) {
		workers = len(jobs)
	}
	jobCh := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				var results []source.SearchResult
				for _, src := range srcs {
					r, err := src.Search(j.q, limit)
					if err == nil && len(r) > 0 {
						results = r
						break
					}
				}
				if len(results) == 0 {
					continue
				}
				a.update(func() {
					e := a.lib.byPath(j.path)
					if e == nil || e.Tags == nil {
						return
					}
					matched := matcher.Match(e, results, matcher.DefaultConfig())
					if len(matched) == 0 || matched[0].Score < 60 {
						return
					}
					// 按用户的字段策略写入：Skip 的字段不覆盖。
					a.applyBatchFields(e, matched[0].Result)
					a.lib.invalidate()
				})
			}
		}()
	}
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)
	wg.Wait()
	a.update(func() { a.notify(fmt.Sprintf(tr("批量匹配完成（%d 个文件），记得保存"), len(jobs))) })
}

// applyBatchFields 把匹配结果按 Overwrite 策略填进条目，空值和跳过的字段不动。
func (a *app) applyBatchFields(e *tag.FileEntry, r *source.SearchResult) {
	allow := func(field string) bool {
		p, ok := a.set.Overwrite[field]
		return !ok || p.Mode != "Skip"
	}
	set := func(field, key string, dst *string, src string) {
		if src == "" || !allow(field) {
			return
		}
		if *dst != src {
			*dst = src
			e.MarkEdited(key)
		}
	}
	set("title", taglib.Title, &e.Tags.Title, r.Title)
	set("artist", taglib.Artist, &e.Tags.Artist, r.Artist)
	set("album", taglib.Album, &e.Tags.Album, r.Album)
}

// queryFor 按搜索条件用标签或文件名拼一个搜索词。
// SearchUseOnlyFilename 为真时直接用文件名；否则用标题，并按开关带上艺术家和专辑。
func (a *app) queryFor(e *tag.FileEntry) string {
	if e == nil {
		return ""
	}
	base := strings.TrimSpace(strings.TrimSuffix(e.Filename, filepath.Ext(e.Filename)))
	if a.set.SearchUseOnlyFilename || e.Tags == nil || e.Tags.Title == "" {
		return base
	}
	parts := []string{e.Tags.Title}
	if a.set.SearchUseArtist && e.Tags.Artist != "" {
		parts = append(parts, e.Tags.Artist)
	}
	if a.set.SearchUseAlbum && e.Tags.Album != "" {
		parts = append(parts, e.Tags.Album)
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

// sourcesFor 把一组源设置翻成按 Seq 排好的适配器列表，跳过没有实现的源。
func (a *app) sourcesFor(list []SourceSetting) []source.MusicSource {
	var out []source.MusicSource
	for _, s := range enabledSources(list) {
		name, ok := sourceNameBySrc[s.Src]
		if !ok {
			continue
		}
		if src := a.source(name); src != nil {
			out = append(out, src)
		}
	}
	return out
}

// source 按名字取源。
func (a *app) source(name string) source.MusicSource {
	if s, ok := a.srcs[name]; ok {
		return s
	}
	return nil
}

// matchSrcOrDefault 返回当前匹配源，没设过就用第一个启用的。
func (a *app) matchSrcOrDefault() string {
	if a.matchSrc != "" {
		return a.matchSrc
	}
	if len(a.order) > 0 {
		return a.order[0]
	}
	return "netease"
}

// applyMatch 把选中的匹配结果写进当前文件（先存内存，保存时落盘）。
// 每个字段是否覆盖由设置里的 AutoMatchTagsCondition 决定。
func (a *app) applyMatch() {
	i, m := a.matchFor, a.chosen
	if i < 0 || m < 0 || m >= len(a.matches) || i >= len(a.lib.entries) {
		return
	}
	e := a.lib.entries[i]
	if e == nil || e.Tags == nil {
		return
	}
	r := a.matches[m]
	changed := false
	// policy 返回该字段允许写入；"Skip" 表示既不覆盖也不填空。
	policy := func(field string) bool {
		p, ok := a.set.Overwrite[field]
		if !ok {
			return true
		}
		return p.Mode != "Skip"
	}
	set := func(field, key string, dst *string, src string) {
		if src == "" || !policy(field) {
			return
		}
		if *dst != src {
			*dst = src
			e.MarkEdited(key)
			changed = true
		}
	}
	set("title", taglib.Title, &e.Tags.Title, r.Title)
	set("artist", taglib.Artist, &e.Tags.Artist, r.Artist)
	set("album", taglib.Album, &e.Tags.Album, r.Album)
	if changed {
		e.Dirty = true
		a.lib.invalidate()
	}
	// 歌词和封面单独获取，各自受策略控制。
	src := a.source(r.Source)
	if src == nil {
		a.notify(tr("已写入标签字段"))
		a.redraw()
		return
	}
	path := e.Path
	coverURL := src.GetCoverURL(r)
	wantLyric := policy("lyrics")
	wantCover := policy("cover")
	if !wantLyric && !wantCover {
		if changed {
			a.notify(tr("已写入标签字段"))
		}
		a.redraw()
		return
	}
	go func() {
		var lyrics string
		var lerr error
		if wantLyric {
			lyrics, _, lerr = src.GetLyrics(r)
		}
		var cover []byte
		if wantCover && coverURL != "" {
			cover, _ = fetch(coverURL)
		}
		a.update(func() {
			// 回到主线程后按路径重新定位，避免列表已重新扫描、指针失效。
			cur := a.lib.byPath(path)
			if cur == nil {
				return
			}
			if wantLyric && lerr == nil && lyrics != "" && cur.Tags != nil {
				cur.Tags.Lyrics = lyrics
				cur.MarkEdited(taglib.Lyrics)
				cur.Dirty = true
				a.lib.invalidate()
			}
			if wantCover && len(cover) > 0 {
				kind := coverTypeLabel(cur)
				if err := tag.WriteCoverTyped(path, cover, 0, kind); err == nil {
					cur.Cover = &tag.CoverArt{Data: cover, HasCover: true, MimeType: http.DetectContentType(cover), Type: kind, Count: 1}
					a.lib.invalidateEntries()
				}
			}
			a.notify(fmt.Sprintf(tr("已匹配 %s · %s"), r.Title, r.Artist))
			a.redraw()
		})
	}()
}

// downloadLyricsCurrent 为当前文件按歌词源顺序下载并处理歌词，写入内存等保存。
func (a *app) downloadLyricsCurrent() {
	i := a.currentEntryIndex()
	if i < 0 {
		a.notify(tr("先选一个文件"))
		return
	}
	e := a.lib.entry(i)
	if e == nil {
		return
	}
	q := a.queryFor(e)
	if q == "" {
		a.notify(tr("这个文件没有可搜索的信息"))
		return
	}
	srcs := a.sourcesFor(a.set.LyricSources)
	if len(srcs) == 0 {
		a.notify(tr("没有可用的歌词源"))
		return
	}
	path := e.Path
	title := ""
	if e.Tags != nil {
		title = e.Tags.Title
	}
	opts := a.lyricOptions()
	a.notify(tr("正在下载歌词…"))
	go func() {
		for _, src := range srcs {
			results, err := src.Search(q, 3)
			if err != nil || len(results) == 0 {
				continue
			}
			raw, trans, err := src.GetLyrics(&results[0])
			if err != nil || (strings.TrimSpace(raw) == "" && strings.TrimSpace(trans) == "") {
				continue
			}
			out := lyrics.ProcessTitle(raw, trans, title, opts)
			if out == "" {
				continue
			}
			a.update(func() {
				cur := a.lib.byPath(path)
				if cur == nil || cur.Tags == nil {
					return
				}
				cur.Tags.Lyrics = out
				cur.MarkEdited(taglib.Lyrics)
				cur.Dirty = true
				a.lib.invalidate()
				if a.lyricPath == path {
					a.lyricDraft = out
				}
				a.notify(tr("歌词已下载，记得保存"))
			})
			return
		}
		a.update(func() { a.notify(tr("没有找到歌词")) })
	}()
}

// downloadCoverCurrent 为当前文件按图片源顺序下载封面并直接写进文件。
func (a *app) downloadCoverCurrent() {
	i := a.currentEntryIndex()
	if i < 0 {
		a.notify(tr("先选一个文件"))
		return
	}
	e := a.lib.entry(i)
	if e == nil {
		return
	}
	q := a.queryFor(e)
	if q == "" {
		a.notify(tr("这个文件没有可搜索的信息"))
		return
	}
	if e.Cover != nil && e.Cover.HasCover && !a.set.OverwritePicture {
		a.notify(tr("已有封面且未开启覆盖"))
		return
	}
	srcs := a.sourcesFor(a.set.PictureSources)
	if len(srcs) == 0 {
		a.notify(tr("没有可用的图片源"))
		return
	}
	path := e.Path
	sizeKB := a.set.PictureSizeLimitsKB
	formatLim := strings.ToUpper(a.set.PictureFormatLimits)
	a.notify(tr("正在下载封面…"))
	go func() {
		for _, src := range srcs {
			results, err := src.Search(q, 3)
			if err != nil || len(results) == 0 {
				continue
			}
			url := src.GetCoverURL(&results[0])
			if url == "" {
				continue
			}
			data, err := fetch(url)
			if err != nil || len(data) == 0 {
				continue
			}
			if sizeKB > 0 && len(data) > sizeKB*1024 {
				continue
			}
			mime := http.DetectContentType(data)
			if formatLim != "" && formatLim != "AUTO" && formatLim != formatFromMime(mime) {
				continue
			}
			kind := "Front Cover"
			if e != nil && e.Cover != nil && e.Cover.HasCover {
				kind = coverTypeLabel(e)
			}
			if err := tag.WriteCoverTyped(path, data, 0, kind); err != nil {
				continue
			}
			a.update(func() {
				if cur := a.lib.byPath(path); cur != nil {
					cur.Cover = &tag.CoverArt{Data: data, HasCover: true, MimeType: mime, Type: kind, Count: 1}
				}
				a.lib.invalidateEntries()
				a.notify(tr("封面已更新"))
				a.redraw()
			})
			return
		}
		a.update(func() { a.notify(tr("没有找到可用封面")) })
	}()
}

// toggleLyric 打开或关闭歌词编辑器。
func (a *app) toggleLyric() {
	if a.lyricOpen {
		a.lyricOpen = false
		return
	}
	i := a.currentEntryIndex()
	if i < 0 {
		a.notify(tr("先选一个文件"))
		return
	}
	a.openLyric(i)
}

// openLyric 用文件的歌词填满编辑器。
func (a *app) openLyric(i int) {
	e := a.lib.entries[i]
	if e == nil || e.Tags == nil {
		return
	}
	a.lyricDraft = e.Tags.Lyrics
	a.lyricPath = e.Path
	a.lyricOpen = true
	a.notify(tr("歌词编辑器已打开"))
}

// pickCover 选一张本地图片作封面。
func (a *app) pickCover() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:     tr("选择封面图片"),
		Directory: false,
		Filters:   []mygo.FileFilter{{Name: tr("图片"), MIMETypes: []string{"image/*"}}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	i := a.currentEntryIndex()
	if i < 0 {
		a.notify(tr("先选一个文件"))
		return
	}
	e := a.lib.entries[i]
	if e == nil {
		return
	}
	data, err := readFile(paths[0])
	if err != nil {
		a.notify(tr("读取图片失败: ") + err.Error())
		return
	}
	if !a.coverAllowed(data) {
		return
	}
	path := e.Path
	kind := a.coverType
	// 有封面且开了「覆盖」就替换第一张；否则追加为新的一张，原封面保留。
	index := 0
	if e.Cover != nil && (e.Cover.HasCover || len(e.Cover.Data) > 0) && !a.set.OverwritePicture {
		index = e.Cover.Count
		if index < 1 {
			index = 1
		}
	}
	go func() {
		err := tag.WriteCoverTyped(path, data, index, kind)
		updated, rerr := readEntry(path)
		a.update(func() {
			if err != nil {
				a.notify(tr("写入封面失败: ") + err.Error())
				return
			}
			if rerr == nil {
				if cur := a.lib.byPath(path); cur != nil {
					*cur = *updated
				}
				a.lib.invalidateEntries()
			}
			a.notify(fmt.Sprintf(tr("封面已写入（%s）"), kind))
		})
	}()
}

// coverAllowed 检查封面大小和格式是否符合设置，不合规时提示并返回 false。
func (a *app) coverAllowed(data []byte) bool {
	if kb := a.set.PictureSizeLimitsKB; kb > 0 && len(data) > kb*1024 {
		a.notify(fmt.Sprintf(tr("封面超过 %d KB 限制"), kb))
		return false
	}
	mime := http.DetectContentType(data)
	fmtName := formatFromMime(mime)
	if lim := strings.ToUpper(a.set.PictureFormatLimits); lim != "" && lim != "AUTO" && lim != fmtName {
		a.notify(tr("封面格式不符合限制: ") + fmtName)
		return false
	}
	return true
}

// formatFromMime 把 image MIME 转成 JPG/PNG 之类的短名。
func formatFromMime(mime string) string {
	switch mime {
	case "image/jpeg":
		return "JPG"
	case "image/png":
		return "PNG"
	case "image/gif":
		return "GIF"
	case "image/bmp":
		return "BMP"
	case "image/webp":
		return "WEBP"
	}
	return "AUTO"
}

// openCover 把当前封面导出到临时文件再用系统程序打开。
func (a *app) openCover() {
	i := a.currentEntryIndex()
	if i < 0 {
		return
	}
	e := a.lib.entry(i)
	data, err := a.coverData(e)
	if err != nil || len(data) == 0 {
		a.notify(tr("没有封面"))
		return
	}
	ext := coverExt(e.Cover.MimeType, data)
	out := filepath.Join(os.TempDir(), "musictag-cover"+ext)
	if err := os.WriteFile(out, data, 0o644); err != nil {
		a.notify(tr("导出封面失败: ") + err.Error())
		return
	}
	_ = mygo.Shell.OpenPath(out)
}

// extractCoverCurrent 把当前文件的封面导出成图片文件。
func (a *app) extractCoverCurrent() {
	i := a.currentEntryIndex()
	if i < 0 {
		return
	}
	e := a.lib.entry(i)
	data, err := a.coverData(e)
	if err != nil || len(data) == 0 {
		a.notify(tr("没有封面"))
		return
	}
	ext := coverExt(e.Cover.MimeType, data)
	out := strings.TrimSuffix(e.Path, filepath.Ext(e.Path)) + ext
	if err := os.WriteFile(out, data, 0o644); err != nil {
		a.notify(tr("提取封面失败: ") + err.Error())
		return
	}
	a.notify(fmt.Sprintf(tr("封面已提取到 %s"), filepath.Base(out)))
}

// removeCover 删掉当前文件的封面。
func (a *app) removeCover() {
	i := a.currentEntryIndex()
	if i < 0 {
		a.notify(tr("先选文件"))
		return
	}
	e := a.lib.entries[i]
	if e == nil {
		return
	}
	path := e.Path
	go func() {
		err := tag.WriteCover(path, nil)
		a.update(func() {
			if err != nil {
				a.notify(tr("删除封面失败: ") + err.Error())
				return
			}
			if cur := a.lib.byPath(path); cur != nil {
				cur.Cover = &tag.CoverArt{}
			}
			a.lib.invalidateEntries()
			a.notify(tr("封面已删除"))
			a.redraw()
		})
	}()
}

// clearTags 清空当前文件的所有标签。
func (a *app) clearTags() {
	i := a.currentEntryIndex()
	if i < 0 {
		return
	}
	e := a.lib.entries[i]
	if e == nil {
		return
	}
	path := e.Path
	go func() {
		err := tag.ClearTags(path)
		updated, rerr := readEntry(path)
		a.update(func() {
			if err != nil {
				a.notify(tr("清空失败: ") + err.Error())
				return
			}
			if rerr == nil {
				if cur := a.lib.byPath(path); cur != nil {
					*cur = *updated
				}
				a.lib.invalidateEntries()
			}
			a.notify(tr("标签已清空"))
		})
	}()
}

// clearTagsAll 清空所有勾选文件的标签。
func (a *app) clearTagsAll() {
	idxs := a.lib.targets()
	if len(idxs) == 0 {
		a.notify(tr("先选文件"))
		return
	}
	if !confirm(a.win, tr("清空标签"), tr("清空所选文件的全部标签？此操作不可撤销。")) {
		return
	}
	paths := a.pathsFor(idxs)
	go func() {
		var done int
		for _, i := range idxs {
			p := paths[i]
			if p == "" {
				continue
			}
			if err := tag.ClearTags(p); err == nil {
				if updated, err := readEntry(p); err == nil {
					a.update(func() {
						if cur := a.lib.byPath(p); cur != nil {
							*cur = *updated
						}
						a.lib.invalidateEntries()
					})
					done++
				}
			}
		}
		a.update(func() { a.notify(fmt.Sprintf(tr("已清空 %d 个文件的标签"), done)) })
	}()
}

// invertSelection 反选当前可见行。
func (a *app) invertSelection() {
	a.lib.invertSelection()
	a.redraw()
}

// clearSelection 取消全部勾选。
func (a *app) clearSelection() {
	a.lib.clearSelection()
	a.redraw()
}

// openDirs 打开管理目录对话框。
func (a *app) openDirs() { a.dirsOpen = true }
