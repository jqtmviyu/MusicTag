package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"music-tag/internal/source"
	"music-tag/internal/tag"
)

// view 画出窗口的一帧。版式照原版 MusicTag：
// 顶部图标工具栏，左侧固定宽度的标签编辑栏，右侧文件表格，底部过滤框和统计栏。
func (a *app) view(c *ui.Context) {
	c.SetTheme(appTheme(c.Theme()))
	t := c.Theme()
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		a.bindShortcuts(c)
		a.menuBar(c)
		ui.Box(c).Height(1).Background(t.Border)
		a.toolbar(c)
		ui.Box(c).Height(1).Background(t.Border)
		sp := ui.Split(c, &a.set.PanelWidth, func() {
			a.panel(c)
		}, func() {
			a.files(c)
		}).Grow(1)
		if sp.Changed() {
			_ = a.set.save()
		}
		ui.Box(c).Height(1).Background(t.Border)
		a.filterBar(c)
		a.statusBar(c)
	})
	a.dialogs(c)
}

// toolButton 是一个只带图标、悬停有提示的工具栏按钮。
func toolButton(c *ui.Context, label string, icon *ui.SVG, disabled bool) bool {
	return ui.Button(c, "").Label(label).Tooltip(label).Disabled(disabled).Padding(6, 7).Children(func() {
		ui.Icon(c, icon).FontSize(17)
	}).Clicked()
}

// toolbar 是窗口顶部的图标工具栏，对应原版那一排小图标。
func (a *app) toolbar(c *ui.Context) {
	t := c.Theme()
	sep := func() { ui.Box(c).Width(1).Height(16).Background(t.Border).MarginX(3) }
	hasCur := a.lib.current() >= 0
	hasAny := len(a.lib.entries) > 0
	ui.Toolbar(c, func() {
		if toolButton(c, tr("添加文件"), iconAddFile, false) {
			a.addFiles()
		}
		if toolButton(c, tr("添加目录"), iconAddDir, false) {
			a.pickFolder()
		}
		if toolButton(c, tr("管理目录"), iconFolder, len(a.set.Dirs) == 0) {
			a.openDirs()
		}
		if toolButton(c, tr("刷新"), iconRefresh, a.lib.dir == "") {
			a.refresh()
		}
		sep()
		if toolButton(c, tr("保存标签"), iconSave, !hasCur) {
			a.saveCurrent()
		}
		if toolButton(c, tr("全部保存"), iconSaveAll, !hasAny) {
			a.saveAll()
		}
		sep()
		if toolButton(c, tr("在线匹配"), iconCloud, !hasCur) {
			a.searchCurrent()
		}
		if toolButton(c, tr("下载当前歌词"), iconDownLyric, !hasCur) {
			a.downloadLyricsCurrent()
		}
		if toolButton(c, tr("下载当前封面"), iconDownCover, !hasCur) {
			a.downloadCoverCurrent()
		}
		if toolButton(c, tr("播放"), iconPlay, !hasCur) {
			a.openFile()
		}
		if toolButton(c, tr("批量匹配"), iconBatch, !hasAny) {
			a.searchAll()
		}
		if toolButton(c, tr("批量下载歌词"), iconMusic, !hasAny) {
			a.batchLyrics()
		}
		if toolButton(c, tr("批量提取封面"), iconImage, !hasAny) {
			a.batchExtractCover()
		}
		sep()
		if toolButton(c, tr("文件名批量处理"), iconFileText, false) {
			a.openFilename()
		}
		if toolButton(c, tr("清空标签"), iconTrash, !hasCur) {
			a.clearTags()
		}
		sep()
		if toolButton(c, tr("撤销上次保存"), iconUndo, !hasCur) {
			a.undoLastSave()
		}
		if toolButton(c, tr("还原未保存的修改"), iconRevert, !hasCur) {
			a.revertDirty()
		}
		ui.Spacer(c)
		if a.lib.scanning {
			ui.Spinner(c)
			ui.Textf(c, tr("扫描中 %d…"), a.lib.scanDone).TextColor(t.TextMuted).FontSize(11)
		}
		if toolButton(c, tr("设置"), iconGear, false) {
			a.openSettings()
		}
	}).Label(tr("主工具栏")).Padding(6, 10).Gap(2)
}

// files 是右侧主区域：文件表格占满，匹配结果作为弹窗显示。
func (a *app) files(c *ui.Context) {
	ui.Column(c).Fill().Children(func() {
		a.table(c)
	})
}

// table 把过滤后的文件画成表格。列与显隐来自设置，行顺序来自 lib.visible()。
func (a *app) table(c *ui.Context) {
	t := c.Theme()
	vis := a.lib.visible()
	s := &a.filesList
	s.Sort = &a.lib.sort
	s.Selected = &a.lib.selected
	s.Selection = &a.lib.marked
	s.Key = func(i int) any { return vis[i] }
	s.RowHeight = 28
	s.VirtualColumns = true
	s.RoundRows = true

	colDefs := a.visibleColumns()
	if !a.colsLayoutValid {
		order := make([]string, len(colDefs))
		widths := make(map[string]float32, len(colDefs))
		for i, d := range colDefs {
			w := d.Width
			if w < 32 {
				w = 80
			}
			order[i] = d.Name
			widths[d.Name] = w
		}
		s.Columns = ui.TableLayout{Order: order, Widths: widths}
		a.colsLayoutValid = true
	}

	// 列表头右键弹出显示列菜单；勾选即时显隐，拖动表头直接调整顺序。
	s.HeaderMenu = a.columnHeaderMenu

	cols := make([]ui.TableColumn, len(colDefs))
	for i, d := range colDefs {
		w := s.Columns.Widths[d.Name]
		if w < 32 {
			w = d.Width
		}
		cols[i] = ui.TableColumn{
			Title:    columnTitle(d.Name),
			ID:       d.Name,
			Width:    w,
			MinWidth: 32,
			Sortable: columnSortable(d.Name),
			Frozen:   i == 0 && len(colDefs) > 1,
		}
	}

	table := ui.Table(c, s, cols, len(vis), func(row, col int) {
		e := a.lib.entry(vis[row])
		if e == nil {
			return
		}
		name := colDefs[col].Name
		text, ok := a.rowCache.get(e, a.lib, name)
		if !ok {
			text = a.cellText(name, e)
			a.rowCache.put(e, a.lib, name, text)
		}
		txt := ui.Text(c, text).SingleLine()
		if e.Error != "" {
			txt.TextColor(t.Danger)
		}
		if cellEdited(e, name) && !rowChosen(s, row, vis[row], &a.lib.marked) {
			if tint := dirtyTint(t); tint != ui.Transparent {
				// 文本盒只围着文字，底色要外扩到整个单元格；单元格的裁剪会切掉多出的部分。
				txt.Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X - 64, Y: r.Y - 64, W: r.W + 128, H: r.H + 128}, tint, 0)
				})
			}
		}
	}).Grow(1)
	// 双击一行就为它打开在线匹配窗口。
	if table.Submitted() {
		if i := a.lib.current(); i >= 0 {
			a.searchFor(i)
		}
	}
	if table.Changed() {
		a.applyTableLayout(s.Columns)
	}
}

// rowChosen 判断第 row 行是否处于选中状态（当前行或已勾选）。
func rowChosen(s *ui.ListState, row, idx int, marked *ui.Selection[int]) bool {
	if s.Selected != nil && *s.Selected == row {
		return true
	}
	return marked != nil && marked.Has(idx)
}

// columnHeaderMenu 在表头右键时列出全部列，勾选切换显隐；至少保留一列可见。
func (a *app) columnHeaderMenu(m *ui.Menu, col int) {
	visible := 0
	for _, c := range a.set.Columns {
		if c.Show {
			visible++
		}
	}
	order := make([]int, len(a.set.Columns))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return a.set.Columns[order[i]].Display < a.set.Columns[order[j]].Display
	})
	for _, idx := range order {
		c := a.set.Columns[idx]
		if m.Item(columnTitle(c.Name)).Checked(c.Show).Disabled(c.Show && visible <= 1).Chosen() {
			a.set.Columns[idx].Show = !c.Show
			a.invalidateColumns()
			a.saveSet()
			a.redraw()
		}
	}
}

// applyTableLayout 把用户拖动后的列顺序和宽度写回设置并保存。
func (a *app) applyTableLayout(layout ui.TableLayout) {
	// 以表格当前显示顺序为准，把 Display 重排；只更新仍然可见的列。
	pos := map[string]int{}
	for i, name := range layout.Order {
		pos[name] = i
	}
	for i := range a.set.Columns {
		col := &a.set.Columns[i]
		if w, ok := layout.Widths[col.Name]; ok && w >= 32 {
			col.Width = w
		}
		if p, ok := pos[col.Name]; ok {
			col.Display = p
		}
	}
	// 隐藏列的 Display 排在可见列之后，避免以后显示时插到中间。
	next := len(layout.Order)
	for i := range a.set.Columns {
		if !a.set.Columns[i].Show {
			a.set.Columns[i].Display = next
			next++
		}
	}
	a.invalidateColumns()
	_ = a.set.save()
}

// visibleColumns 按 Display 顺序返回要显示的列，结果缓存到列设置变化为止。
func (a *app) visibleColumns() []ColumnSetting {
	if a.colsCacheValid {
		return a.colsCache
	}
	out := make([]ColumnSetting, 0, len(a.set.Columns))
	for _, col := range a.set.Columns {
		if col.Show {
			out = append(out, col)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Display < out[j].Display })
	a.colsCache = out
	a.colsCacheValid = true
	return out
}

// invalidateColumns 在列显隐、顺序或宽度变了之后清掉缓存，并让表格重新套用布局。
func (a *app) invalidateColumns() {
	a.colsCacheValid = false
	a.colsLayoutValid = false
}

// rowTextCache 缓存最近可见行的单元格文本，避免每帧重复截取歌词、格式化和翻译。
// 只保留固定数量的行，条目版本或界面语言变化时整体失效。
type rowTextCache struct {
	rev  uint64
	lang lang
	rows map[*tag.FileEntry]map[string]string
	keys []*tag.FileEntry
	next int
}

const rowCacheLimit = 128

func (rc *rowTextCache) sync(lib *library) {
	if rc.rows != nil && rc.rev == lib.rev && rc.lang == curLang {
		return
	}
	rc.rev = lib.rev
	rc.lang = curLang
	rc.rows = make(map[*tag.FileEntry]map[string]string, 64)
	clear(rc.keys)
	rc.keys = rc.keys[:0]
	rc.next = 0
}

func (rc *rowTextCache) get(e *tag.FileEntry, lib *library, col string) (string, bool) {
	rc.sync(lib)
	row := rc.rows[e]
	if row == nil {
		return "", false
	}
	v, ok := row[col]
	return v, ok
}

func (rc *rowTextCache) put(e *tag.FileEntry, lib *library, col, text string) {
	rc.sync(lib)
	row := rc.rows[e]
	if row == nil {
		row = make(map[string]string, 8)
		rc.rows[e] = row
		if len(rc.keys) < rowCacheLimit {
			rc.keys = append(rc.keys, e)
		} else {
			delete(rc.rows, rc.keys[rc.next])
			rc.keys[rc.next] = e
			rc.next = (rc.next + 1) % rowCacheLimit
		}
	}
	row[col] = text
}

// columnTitle 返回列的中文表头。
func columnTitle(name string) string {
	if t, ok := columnTitles[name]; ok {
		return tr(t)
	}
	return name
}

// columnSortable 报告这一列是否可以点表头排序。
func columnSortable(name string) bool {
	switch name {
	case "filename", "filedir", "tagtypes", "title", "artist", "album", "albumartist",
		"year", "trackstr", "discstr", "genre", "composer", "lyricist", "comment",
		"haspicture", "lyrics", "updatetime", "durationinms", "bitrate", "samplerate",
		"channels", "bitpersample":
		return true
	}
	return false
}

// cellText 取出某列在条目里显示的文本。
func (a *app) cellText(name string, e *tag.FileEntry) string {
	switch name {
	case "filename":
		text := e.Filename
		if text == "" {
			text = filepath.Base(e.Path)
		}
		if e.Error != "" {
			text += tr("（读取失败）")
		}
		return text
	case "filedir":
		dir := filepath.Dir(a.lib.rel(e.Path))
		if dir == "." {
			return ""
		}
		return dir
	case "tagtypes":
		if e.Tags == nil {
			return ""
		}
		return tagTypeOf(e)
	case "title":
		return tagText(e, func(x *tag.CommonTags) string { return x.Title })
	case "artist":
		return tagText(e, func(x *tag.CommonTags) string { return x.Artist })
	case "album":
		return tagText(e, func(x *tag.CommonTags) string { return x.Album })
	case "albumartist":
		return tagText(e, func(x *tag.CommonTags) string { return x.AlbumArtist })
	case "year":
		return tagText(e, func(x *tag.CommonTags) string { return x.Date })
	case "trackstr":
		return tagText(e, func(x *tag.CommonTags) string { return x.TrackNumber })
	case "discstr":
		return tagText(e, func(x *tag.CommonTags) string { return x.DiscNumber })
	case "genre":
		return tagText(e, func(x *tag.CommonTags) string { return x.Genre })
	case "composer":
		return tagText(e, func(x *tag.CommonTags) string { return x.Composer })
	case "lyricist":
		return tagText(e, func(x *tag.CommonTags) string { return x.Lyricist })
	case "comment":
		return previewText(tagText(e, func(x *tag.CommonTags) string { return x.Comment }))
	case "haspicture":
		if hasCover(e) {
			return "✓"
		}
		return ""
	case "lyrics":
		return previewText(tagText(e, func(x *tag.CommonTags) string { return x.Lyrics }))
	case "durationinms":
		return propsText(e)
	case "bitrate":
		if e.Props != nil && e.Props.BitRate > 0 {
			return fmt.Sprintf("%d kbps", e.Props.BitRate)
		}
		return ""
	case "samplerate":
		if e.Props != nil && e.Props.SampleRate > 0 {
			return fmt.Sprintf("%d Hz", e.Props.SampleRate)
		}
		return ""
	case "channels":
		if e.Props != nil && e.Props.Channels > 0 {
			return fmt.Sprintf("%d", e.Props.Channels)
		}
		return ""
	case "bitpersample":
		if e.Props != nil && e.Props.BitDepth > 0 {
			return fmt.Sprintf("%d bit", e.Props.BitDepth)
		}
		return ""
	case "updatetime":
		if !e.ModTime.IsZero() {
			return e.ModTime.Format("2006-01-02 15:04")
		}
		return ""
	}
	return ""
}

// columnTitles 是各列的中文表头；运行时不翻译，columnTitle 按当前语言查。
var columnTitles = map[string]string{
	"filename":     "文件名",
	"filedir":      "目录",
	"tagtypes":     "标签格式",
	"title":        "标题",
	"artist":       "艺术家",
	"album":        "专辑",
	"albumartist":  "专辑艺术家",
	"year":         "年份",
	"trackstr":     "音轨",
	"discstr":      "碟号",
	"genre":        "流派",
	"composer":     "作曲",
	"lyricist":     "作词",
	"comment":      "注释",
	"haspicture":   "封面",
	"lyrics":       "歌词",
	"bitpersample": "位深",
	"channels":     "声道",
	"samplerate":   "采样率",
	"bitrate":      "比特率",
	"durationinms": "时长",
	"updatetime":   "修改时间",
}

// filterBar 是表格下方那行「过滤:」输入框。
func (a *app) filterBar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Padding(8, 12).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Icon(c, iconSearch).FontSize(14).TextColor(t.TextMuted)
		ui.SearchField(c, &a.lib.filter).Label(tr("过滤")).Placeholder(tr("输入关键词过滤标题、艺术家、专辑、文件名…")).Grow(1)
	})
}

// statusBar 是窗口最底部的统计栏：选中项和全部项的条数、总时长、总大小。
func (a *app) statusBar(c *ui.Context) {
	t := c.Theme()
	selN, selMS, selSize := a.lib.selectionTotals()
	totN, totMS, totSize := a.lib.totals()
	ui.Row(c).Padding(6, 12).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Textf(c, tr("选中 %d 个 · %s · %s"), selN, formatClock(selMS), formatBytes(selSize)).FontSize(11).TextColor(t.Text)
		ui.Box(c).Width(1).Height(12).Background(t.Border)
		ui.Textf(c, tr("全部 %d 个 · %s · %s"), totN, formatClock(totMS), formatBytes(totSize)).FontSize(11).TextColor(t.TextMuted)
		ui.Spacer(c)
		if a.note != "" {
			ui.Text(c, a.note).FontSize(11).TextColor(t.Accent).SingleLine().TruncateMiddle()
		}
	})
}

func tagText(e *tag.FileEntry, f func(*tag.CommonTags) string) string {
	if e.Tags == nil {
		return ""
	}
	return strings.TrimSpace(f(e.Tags))
}

func propsText(e *tag.FileEntry) string {
	if e.Props == nil {
		return ""
	}
	return e.Props.Length
}

// matchDialog 是在线匹配弹窗：对应原版搜索 MP3 标签的独立窗口。
func (a *app) matchDialog(c *ui.Context) {
	if a.matchFor < 0 {
		return
	}
	t := c.Theme()
	open := true
	var e *tag.FileEntry
	if a.matchFor < len(a.lib.entries) {
		e = a.lib.entries[a.matchFor]
	}
	ui.Modal(c, &open, func() {
		ui.Column(c).Width(640).Height(560).Gap(12).Children(func() {
			subtitle := ""
			if e != nil {
				subtitle = e.Filename
			}
			dialogHeader(c, tr("在线匹配"), subtitle, func() {
				if ui.Button(c, tr("关闭")).Height(32).Clicked() {
					open = false
				}
			})
			ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8, 12).Background(pageColor(t)).Radius(t.Radius).Children(func() {
				ui.Text(c, tr("搜索源")).FontSize(12).TextColor(t.TextMuted)
				ui.Text(c, sourceLabelFor(a.matchSrcOrDefault())).FontSize(12).FontWeight(600).Grow(1)
				if ui.Button(c, tr("切换源")).Height(28).Clicked() {
					a.cycleSource()
				}
				if e != nil && ui.Button(c, tr("重新搜索")).Height(28).Clicked() {
					a.searchFor(a.matchFor)
				}
			})
			ui.Box(c).Grow(1).Clip().Children(func() {
				switch {
				case a.matching:
					ui.Box(c).Fill().Center().Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Spinner(c)
							ui.Text(c, tr("正在搜索…")).TextColor(t.TextMuted)
						})
					})
				case len(a.matches) == 0:
					ui.Box(c).Fill().Center().Children(func() {
						ui.Text(c, tr("没有找到候选结果，可以换个来源或在列表里双击重新搜索")).TextColor(t.TextMuted)
					})
				default:
					ui.Scroll(c).Grow(1).Children(func() {
						ui.Column(c).Gap(4).Children(func() {
							for i, m := range a.matches {
								a.matchRow(c, i, m)
							}
						})
					})
				}
			})
			dialogFooter(c, func() {
				if primaryButton(c, tr("写入选中"), a.chosen < 0 || a.matching) && a.chosen >= 0 && !a.matching {
					a.applyMatch()
				}
				ui.Text(c, fmt.Sprintf(tr("共 %d 条，双击直接写入"), len(a.matches))).FontSize(11).TextColor(t.TextMuted)
				ui.Spacer(c)
				if e != nil {
					ui.Textf(c, tr("当前：%s"), a.queryFor(e)).FontSize(11).TextColor(t.TextMuted).SingleLine().TruncateMiddle()
				}
			})
		})
	})
	if !open {
		a.matchFor = -1
		a.matches = nil
		a.matching = false
		a.chosen = -1
	}
}

// sourceLabelFor 把适配器名翻成原版里的中文叫法。
func sourceLabelFor(name string) string {
	for src, n := range sourceNameBySrc {
		if n == name {
			return sourceLabel(src)
		}
	}
	return name
}

// matchRow 是匹配结果里的一行：单击选中，双击直接写入。
func (a *app) matchRow(c *ui.Context, i int, m *source.SearchResult) {
	t := c.Theme()
	row := ui.Row(c).Padding(8, 12).Gap(10).Radius(t.Radius).AlignItems(ui.Center)
	on := i == a.chosen
	titleColor, subColor := t.Text, t.TextMuted
	if on {
		row = row.Background(t.Accent)
		titleColor, subColor = t.AccentText, t.AccentText
	} else {
		row = row.Background(pageColor(t))
	}
	row = row.Label(m.Title + " " + m.Artist)
	row.Children(func() {
		ui.Column(c).Grow(1).Gap(1).Children(func() {
			ui.Text(c, m.Title).SingleLine().FontWeight(600).TextColor(titleColor)
			ui.Text(c, m.Artist+" · "+m.Album).TextColor(subColor).FontSize(11).SingleLine()
		})
		ui.Text(c, fmtDur(m.DurationMS)).TextColor(subColor).FontSize(11)
	})
	if row.Clicked() {
		a.chosen = i
	}
	if row.DoubleClicked() {
		a.chosen = i
		a.applyMatch()
	}
}
