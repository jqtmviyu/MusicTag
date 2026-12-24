package app

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"go.senan.xyz/taglib"

	"music-tag/internal/filename"
	"music-tag/internal/lyrics"
	"music-tag/internal/scanner"
	"music-tag/internal/tag"
)

// dialogs 画出窗口上的对话框。
func (a *app) dialogs(c *ui.Context) {
	a.settingsDialog(c)
	a.dirsDialog(c)
	a.filenameDialog(c)
	a.matchDialog(c)
	a.lyricDialog(c)
}

// lyricDialog 是歌词编辑器窗口：多行文本框加原版那一套时间轴处理按钮。
func (a *app) lyricDialog(c *ui.Context) {
	if !a.lyricOpen {
		return
	}
	t := c.Theme()
	open := true
	ui.Modal(c, &open, func() {
		e := a.lib.byPath(a.lyricPath)
		if e == nil || e.Tags == nil {
			open = false
			return
		}
		ui.Column(c).Width(700).Height(640).Gap(12).Children(func() {
			dialogHeader(c, tr("歌词编辑器"), e.Filename, nil)
			if ui.TextArea(c, &a.lyricDraft).Grow(1).Label(tr("歌词内容")).Changed() {
				e.Tags.Lyrics = a.lyricDraft
				e.MarkEdited(taglib.Lyrics)
				a.lib.invalidate()
			}
			ui.Column(c).Gap(6).Padding(10, 12).Background(pageColor(t)).Radius(t.Radius).Children(func() {
				ui.Text(c, tr("歌词处理")).FontSize(12).FontWeight(600).TextColor(t.TextMuted)
				ui.Row(c).Gap(6).Wrap().Children(func() {
					op := func(label string, fn func(string) string) {
						if ui.Button(c, label).Height(28).Clicked() {
							a.lyricApplyEntry(e, fn)
						}
					}
					op(tr("删空行"), lyrics.RemoveBlankLines)
					op(tr("删头标签"), lyrics.RemoveHeaderTags)
					op(tr("格式化时间轴"), lyrics.ReformatTimetag)
					op(tr("删时间轴"), lyrics.RemoveTimetag)
					op(tr("重置时间轴"), lyrics.ResetTimetag)
					if ui.Button(c, tr("提前 0.5s")).Height(28).Clicked() {
						a.lyricAdjustEntry(e, -500)
					}
					if ui.Button(c, tr("延后 0.5s")).Height(28).Clicked() {
						a.lyricAdjustEntry(e, 500)
					}
				})
			})
			dialogFooter(c, func() {
				if ui.Button(c, tr("导入 Lrc…")).Height(32).Clicked() {
					a.importLrcPath(e.Path)
				}
				if ui.Button(c, tr("另存为 Lrc…")).Height(32).Clicked() {
					if i := a.lib.indexOfPath(e.Path); i >= 0 {
						a.saveLrcCurrent(i)
					}
				}
				ui.Spacer(c)
				ui.Textf(c, tr("%d 字符"), len([]rune(a.lyricDraft))).FontSize(12).TextColor(t.TextMuted)
				if primaryButton(c, tr("关闭"), false) {
					open = false
				}
			})
		})
	})
	if !open {
		a.lyricOpen = false
	}
}

// lyricApplyEntry 对条目的歌词跑一个纯函数，并同步编辑器草稿。
func (a *app) lyricApplyEntry(e *tag.FileEntry, fn func(string) string) {
	if e == nil || e.Tags == nil {
		return
	}
	e.Tags.Lyrics = fn(e.Tags.Lyrics)
	a.lyricDraft = e.Tags.Lyrics
	e.MarkEdited(taglib.Lyrics)
	a.lib.invalidate()
}

// lyricAdjustEntry 平移时间轴。
func (a *app) lyricAdjustEntry(e *tag.FileEntry, offsetMS int) {
	if e == nil || e.Tags == nil {
		return
	}
	e.Tags.Lyrics = lyrics.AdjustTimetag(e.Tags.Lyrics, offsetMS)
	a.lyricDraft = e.Tags.Lyrics
	e.MarkEdited(taglib.Lyrics)
	a.lib.invalidate()
}

// importLrcPath 选一个 .lrc 读进指定条目，刷新歌词草稿。
func (a *app) importLrcPath(path string) {
	i := a.lib.indexOfPath(path)
	if i < 0 {
		return
	}
	a.importLrc(i)
}

// filenameDialog 是「文件名相关批量处理」窗口，分模板和正则表达式两个页签。
func (a *app) filenameDialog(c *ui.Context) {
	if !a.filenameOpen {
		return
	}
	ui.Modal(c, &a.filenameOpen, func() {
		ui.Column(c).Width(680).Height(640).Gap(12).Children(func() {
			dialogHeader(c, tr("文件名相关批量处理"), tr("按模板重命名或回填标签，先用上面的页签选择方式"), nil)
			ui.Tabs(c, &a.fnTab, tr("模板"), tr("正则表达式"))
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Gap(10).Children(func() {
					if a.fnTab == 0 {
						a.filenameTemplateTab(c)
					} else {
						a.filenameRegexTab(c)
					}
				})
			})
			dialogFooter(c, func() {
				ui.Spacer(c)
				if secondaryButton(c, tr("取消")) {
					a.filenameOpen = false
				}
				valid := a.filenameValid()
				if primaryButton(c, tr("确定"), !valid) && valid {
					a.confirmFilename()
				}
			})
		})
	})
}

// filenameGroup 画出对话框里带边框和标题的一组设置。
func filenameGroup(c *ui.Context, title string, fn func()) {
	t := c.Theme()
	ui.Column(c).Gap(6).Padding(12).Background(cardColor(t)).Border(1, t.Border).Radius(t.Radius).Children(func() {
		ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(t.TextMuted)
		fn()
	})
}

// filenameTemplateTab 是按模板改名或回填标签的页签。
func (a *app) filenameTemplateTab(c *ui.Context) {
	filenameGroup(c, tr("模板"), func() {
		ui.RadioGroup(c, func() {
			for row := 0; row < 3; row++ {
				ui.Row(c).Gap(28).Children(func() {
					for side := 0; side < 2; side++ {
						idx := row*2 + side
						ui.Radio(c, &a.fnPreset, idx, filenamePresets[idx]).Width(250)
					}
				})
			}
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Radio(c, &a.fnPreset, -1, tr("自定义:"))
				if ui.TextInput(c, &a.fnCustom).Grow(1).Changed() {
					a.fnPreset = -1
				}
			})
		}).Label(tr("模板"))
	})
	filenameGroup(c, tr("操作模式"), func() {
		ui.RadioGroup(c, func() {
			ui.Radio(c, &a.fnMode, 0, tr("重命名文件"))
			ui.Row(c).PaddingLeft(24).Children(func() {
				ui.Checkbox(c, &a.fnRenameExtra, tr("重命名相关 Lrc 文件和图片文件")).Disabled(a.fnMode != 0)
			})
			ui.Radio(c, &a.fnMode, 1, tr("从文件名中匹配信息更改标签"))
		}).Label(tr("操作模式"))
	})
	filenameGroup(c, tr("参数定义"), func() {
		defs := [][3]string{
			{tr("@1 - 标题"), tr("@2 - 艺术家"), tr("@3 - 专辑")},
			{tr("@4 - 碟号"), tr("@5 - 音轨号"), tr("@6 - 年份")},
			{tr("@7 - 注释"), tr("@8 - 专辑艺术家"), tr("@0 - 无用途")},
		}
		for _, row := range defs {
			ui.Row(c).Gap(18).Children(func() {
				for _, item := range row {
					ui.Text(c, item).FontSize(12).Width(180)
				}
			})
		}
	})
}

// filenameRegexTab 是用正则表达式和捕获组回填标签的页签。
func (a *app) filenameRegexTab(c *ui.Context) {
	t := c.Theme()
	filenameGroup(c, tr("正则表达式"), func() {
		ui.TextInput(c, &a.fnRegex)
	})
	filenameGroup(c, tr("捕获组"), func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.Text(c, tr("组号")).FontSize(11).TextColor(t.TextMuted).Width(36)
			ui.Text(c, tr("匹配")).FontSize(11).TextColor(t.TextMuted)
		})
		ui.Scroll(c).Height(136).Children(func() {
			ui.Column(c).Gap(4).Children(func() {
				for i := 0; i < 8; i++ {
					idx := i
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Textf(c, "%d", idx+1).Width(28)
						cur := regexGroupLabel(a.fnGroups[idx])
						if ui.Select(c, &cur, regexGroupOptions).Width(180).Changed() {
							a.fnGroups[idx] = regexGroupName(cur)
						}
					})
				}
			})
		})
		ui.Row(c).Justify(ui.End).Children(func() {
			if ui.Button(c, tr("清空")).Clicked() {
				for i := range a.fnGroups {
					a.fnGroups[i] = ""
				}
			}
		})
	})
	filenameGroup(c, tr("操作模式"), func() {
		one := 1
		ui.RadioGroup(c, func() {
			ui.Radio(c, &one, 1, tr("从文件名中匹配信息更改标签"))
		}).Label(tr("操作模式"))
	})
	filenameGroup(c, tr("例子"), func() {
		ui.Column(c).Gap(2).Padding(8).Height(104).Border(1, t.Border).Radius(t.Radius).Children(func() {
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).Gap(2).Children(func() {
					for _, line := range a.regexPreviewLines() {
						ui.Text(c, line).FontSize(12).Selectable().SingleLine()
					}
				})
			})
		})
	})
}

// regexGroupOptions 是捕获组下拉框的选项，第一项表示这个组不使用。
var regexGroupOptions = func() []string {
	out := []string{fieldLabel(filename.FieldNone)}
	for _, f := range filename.AllFields {
		out = append(out, fieldLabel(f))
	}
	return out
}()

func regexGroupLabel(name string) string {
	if f := filename.FieldByName(name); f != filename.FieldNone {
		return fieldLabel(f)
	}
	return fieldLabel(filename.FieldNone)
}

func regexGroupName(label string) string {
	for _, f := range filename.AllFields {
		if fieldLabel(f) == label {
			return f.Name()
		}
	}
	return ""
}

// fnActivePattern 返回模板页签当前选中的模板（预设或自定义输入框）。
func (a *app) fnActivePattern() string {
	if a.fnPreset >= 0 && a.fnPreset < len(filenamePresets) {
		return filenamePresets[a.fnPreset]
	}
	return a.fnCustom
}

// regexRule 把当前对话框里的正则和捕获组映射组装成回填规则。
func (a *app) regexRule() filename.RegexRule {
	rule := filename.RegexRule{Pattern: a.fnRegex, GroupMap: make(map[int]filename.Field)}
	for i := 0; i < 8 && i < len(a.fnGroups); i++ {
		if f := filename.FieldByName(a.fnGroups[i]); f != filename.FieldNone {
			rule.GroupMap[i+1] = f
		}
	}
	return rule
}

// regexPreviewLines 生成正则页签底部的例子：拿第一个目标文件的文件名试跑当前规则。
func (a *app) regexPreviewLines() []string {
	rawName := "03. xxartist - xxtitle.mp3"
	if idxs := a.lib.targets(); len(idxs) > 0 {
		if e := a.lib.entry(idxs[0]); e != nil && e.Filename != "" {
			rawName = e.Filename
		}
	}
	name := strings.Join(strings.Fields(strings.TrimSuffix(rawName, filepath.Ext(rawName))), " ")
	lines := []string{tr("文件名: ") + name, tr("正则表达式: ") + a.fnRegex}
	var groups []string
	for i := 0; i < 8 && i < len(a.fnGroups); i++ {
		if f := filename.FieldByName(a.fnGroups[i]); f != filename.FieldNone {
			groups = append(groups, fmt.Sprintf("%d - %s", i+1, fieldLabel(f)))
		}
	}
	if len(groups) == 0 {
		lines = append(lines, tr("捕获组: （未设置）"))
	} else {
		lines = append(lines, tr("捕获组: ")+strings.Join(groups, ", "))
	}
	if strings.TrimSpace(a.fnRegex) == "" {
		return append(lines, tr("结果: （请填写正则表达式）"))
	}
	tags := &tag.CommonTags{}
	if _, err := filename.ApplyRegex(a.regexRule(), rawName, tags); err != nil {
		return append(lines, tr("结果: ")+err.Error())
	}
	var parts []string
	seen := map[filename.Field]bool{}
	for i := 0; i < 8 && i < len(a.fnGroups); i++ {
		f := filename.FieldByName(a.fnGroups[i])
		if f == filename.FieldNone || seen[f] {
			continue
		}
		seen[f] = true
		if v := f.Get(tags); v != "" {
			parts = append(parts, fieldLabel(f)+" - "+v)
		}
	}
	if len(parts) == 0 {
		return append(lines, tr("结果: （没有回填字段）"))
	}
	return append(lines, tr("结果: ")+strings.Join(parts, ", "))
}

// filenameValid 报告当前页签的输入能否点确定：模板非空，正则能编译。
func (a *app) filenameValid() bool {
	if a.fnTab == 0 {
		return strings.TrimSpace(a.fnActivePattern()) != ""
	}
	if strings.TrimSpace(a.fnRegex) == "" {
		return false
	}
	_, err := regexp.Compile(a.fnRegex)
	return err == nil
}

// confirmFilename 把对话框的设置写回并执行对应的批量操作。
func (a *app) confirmFilename() {
	idxs := a.lib.targets()
	if a.fnTab == 0 {
		pattern := a.fnActivePattern()
		if strings.TrimSpace(pattern) == "" {
			return
		}
		a.set.FilenamePreset = a.fnPreset
		a.set.FilenameCustomPattern = a.fnCustom
		a.set.FilenamePattern = pattern
		a.set.FilenameRelMode = a.fnMode == 1
		a.set.FilenameRelRenExtra = a.fnRenameExtra
		a.set.FilenameRelTab = "template"
		a.saveSet()
		a.filenameOpen = false
		if a.fnMode == 0 {
			a.renameWithPattern(idxs, pattern)
		} else {
			a.backfillWith(idxs, pattern)
		}
		return
	}
	rule := a.regexRule()
	if strings.TrimSpace(rule.Pattern) == "" {
		return
	}
	if _, err := regexp.Compile(rule.Pattern); err != nil {
		return
	}
	a.set.FilenameRelRegex = a.fnRegex
	a.set.FilenameRegexGroups = append([]string(nil), a.fnGroups...)
	a.set.FilenameRelTab = "regex"
	a.saveSet()
	a.filenameOpen = false
	a.backfillRegex(idxs, rule)
}

// openFilename 打开文件名对话框，并把上次的设置带进输入框。
func (a *app) openFilename() {
	a.fnTab = 0
	if a.set.FilenameRelTab == "regex" {
		a.fnTab = 1
	}
	a.fnPreset = a.set.FilenamePreset
	if a.fnPreset < -1 || a.fnPreset >= len(filenamePresets) {
		a.fnPreset = -1
	}
	a.fnCustom = a.set.FilenameCustomPattern
	if a.fnCustom == "" {
		a.fnCustom = a.set.FilenamePattern
	}
	if a.fnCustom == "" {
		a.fnCustom = "@5－@1"
	}
	a.fnMode = 0
	if a.set.FilenameRelMode {
		a.fnMode = 1
	}
	a.fnRenameExtra = a.set.FilenameRelRenExtra
	a.fnRegex = a.set.FilenameRelRegex
	a.fnGroups = normalizeRegexGroups(a.set.FilenameRegexGroups)
	a.filenameOpen = true
}

// dirsDialog 管理已添加过的目录，可快速重扫或移除。
func (a *app) dirsDialog(c *ui.Context) {
	if !a.dirsOpen {
		return
	}
	t := c.Theme()
	ui.Modal(c, &a.dirsOpen, func() {
		ui.Column(c).Width(480).Height(460).Gap(12).Children(func() {
			dialogHeader(c, tr("管理目录"), tr("扫描过的目录会记在这里，下次可以直接重扫"), func() {
				if ui.PrimaryButton(c, tr("添加目录…")).Height(32).Clicked() {
					a.pickFolder()
				}
			})
			if len(a.set.Dirs) == 0 {
				ui.Box(c).Grow(1).Center().Children(func() {
					ui.Text(c, tr("还没有添加过目录")).TextColor(t.TextMuted).FontSize(12)
				})
			} else {
				ui.Scroll(c).Grow(1).Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						for i, d := range a.set.Dirs {
							dir := d
							ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(6, 10).Radius(t.Radius).Background(pageColor(t)).Children(func() {
								ui.Text(c, dir).SingleLine().TruncateMiddle().Grow(1).FontSize(12)
								if ui.Button(c, tr("扫描")).Height(26).Clicked() {
									a.dirsOpen = false
									a.loadDir(dir)
								}
								if ui.Button(c, tr("移除")).Height(26).Clicked() {
									a.set.Dirs = append(a.set.Dirs[:i], a.set.Dirs[i+1:]...)
									a.saveSet()
									a.redraw()
								}
							})
						}
					})
				})
			}
			dialogFooter(c, func() {
				ui.Spacer(c)
				if primaryButton(c, tr("完成"), false) {
					a.dirsOpen = false
				}
			})
		})
	})
}

// settingsDialog 是设置窗口：左侧分页切换各组设置，右侧只显示当前页，
// 改动即时写进 settings 并落盘。
func (a *app) settingsDialog(c *ui.Context) {
	if !a.settingsOpen {
		return
	}
	t := c.Theme()
	pages := []struct {
		id, label, desc string
		body            func(*ui.Context)
	}{
		{"sources", tr("源"), tr("选择在线匹配用的音乐源、搜索条数与并发"), a.settingsSources},
		{"tag", tr("标签"), tr("标签写入方式与扫描文件过滤"), a.settingsTag},
		{"match", tr("匹配"), tr("搜索词由哪些信息拼成，匹配结果怎么写回"), a.settingsOverwrite},
		{"lyric", tr("歌词"), tr("歌词清洗、翻译格式与 Lrc 文件导出"), a.settingsLyric},
		{"cover", tr("封面"), tr("下载和导入封面的限制"), a.settingsCover},
		{"filename", tr("文件名"), tr("重命名与回填标签用的模板"), a.settingsFilename},
		{"misc", tr("界面"), tr("菜单栏与窗口行为"), a.settingsMisc},
	}
	ui.Modal(c, &a.settingsOpen, func() {
		ui.Column(c).Width(760).Height(580).Gap(12).Children(func() {
			dialogHeader(c, tr("设置"), tr("改动即时生效并自动保存"), nil)
			ui.Box(c).Height(1).Background(t.Border)
			ui.Row(c).Grow(1).Gap(14).AlignItems(ui.Stretch).Children(func() {
				ui.Sidebar(c, &a.settingsPage, func() {
					for _, p := range pages {
						ui.SidebarItem(c, p.id, nil, p.label)
					}
				}).Width(150)
				ui.Scroll(c).Grow(1).Children(func() {
					ui.Column(c).Gap(14).Children(func() {
						for _, p := range pages {
							if p.id == a.settingsPage {
								ui.Text(c, p.label).FontSize(18).FontWeight(600)
								ui.Text(c, p.desc).FontSize(12).TextColor(t.TextMuted)
								p.body(c)
								break
							}
						}
					})
				})
			})
			dialogFooter(c, func() {
				ui.Spacer(c)
				if primaryButton(c, tr("完成"), false) {
					a.settingsOpen = false
				}
			})
		})
	})
}

// saveSet 改动设置后统一落盘。
func (a *app) saveSet() { _ = a.set.save() }

// settingsSources 是三个源列表的开关与顺序。
func (a *app) settingsSources(c *ui.Context) {
	section(c, tr("组合标签源"), func() {
		a.sourceList(c, tr("在线匹配时按顺序搜索，勾选启用"), &a.set.CombSources)
	})
	section(c, tr("图片源"), func() {
		a.sourceList(c, tr("下载封面时按顺序搜索，勾选启用"), &a.set.PictureSources)
	})
	section(c, tr("歌词源"), func() {
		a.sourceList(c, tr("下载歌词时按顺序回退，勾选启用"), &a.set.LyricSources)
	})
	section(c, tr("搜索"), func() {
		formRow(c, tr("iTunes 商店地区"), func() {
			country := a.set.ItunesCountry
			if ui.TextInput(c, &country).Width(70).Tooltip(tr("如 US、CN、JP、HK；iTunes 不出歌词，只提供元数据与高清封面")).Changed() {
				a.setItunesCountry(country)
			}
		})
		formRow(c, tr("结果列表每次显示"), func() {
			v := float64(a.set.WebSearchItemsLimit)
			if ui.NumberInput(c, &v, 5, 100, 5).Changed() {
				a.set.WebSearchItemsLimit = int(v)
				a.saveSet()
			}
			if !isEn() {
				ui.Text(c, "条").FontSize(12).TextColor(c.Theme().TextMuted)
			}
		})
		formRow(c, tr("批量匹配并发线程"), func() {
			v := float64(a.set.AutoMatchThreads)
			if ui.NumberInput(c, &v, 1, 16, 1).Changed() {
				a.set.AutoMatchThreads = int(v)
				a.saveSet()
			}
			if !isEn() {
				ui.Text(c, "个").FontSize(12).TextColor(c.Theme().TextMuted)
			}
		})
	})
}

// sourceList 画一组源的启用勾选，两列排布节省纵向空间。原版编号里没有适配器的置灰并注明。
func (a *app) sourceList(c *ui.Context, hint string, list *[]SourceSetting) {
	t := c.Theme()
	ui.Text(c, hint).FontSize(11).TextColor(t.TextMuted)
	ui.Column(c).Gap(6).Children(func() {
		for i := 0; i < len(*list); i += 2 {
			row := i
			ui.Row(c).Gap(16).Children(func() {
				for k := row; k < row+2 && k < len(*list); k++ {
					s := (*list)[k]
					ui.Box(c).Width(230).Children(func() {
						label := sourceLabel(s.Src)
						if !implementedSource(s.Src) {
							label += tr("（未实现）")
						}
						on := s.Enabled && implementedSource(s.Src)
						if ui.Checkbox(c, &on, label).Disabled(!implementedSource(s.Src)).Changed() {
							s.Enabled = on
							a.rebuildOrder()
							a.saveSet()
						}
					})
				}
			})
		}
	})
}

// settingsTag 是标签写入相关的设置。
func (a *app) settingsTag(c *ui.Context) {
	section(c, tr("标签写入"), func() {
		formRow(c, tr("ID3v2 版本"), func() {
			idxs := a.set.ID3v2Version - 3
			if idxs != 3 {
				idxs = 1
			}
			if ui.Segmented(c, &idxs, "ID3v2.3", "ID3v2.4").Changed() {
				a.set.ID3v2Version = 3 + idxs
				a.saveSet()
			}
		})
		formRow(c, tr("多艺术家连接符"), func() {
			if ui.TextInput(c, &a.set.ConnectorsArtists).Width(80).Changed() {
				a.saveSet()
			}
			ui.Text(c, tr("匹配到多个艺术家时用")).FontSize(11).TextColor(c.Theme().TextMuted)
		})
		setCheck(a, c, &a.set.CommentTagWrite163Key, tr(`注释标签写入 "163 key" 标记（使用网易云源）`))
		setCheck(a, c, &a.set.SaveTagsKeepUpdateTime, tr("保存标签时不改变文件修改时间"))
		setCheck(a, c, &a.set.Recursive, tr("扫描目录时包含子目录"))
	})
	section(c, tr("文件过滤"), func() {
		ui.Text(c, tr("只处理以下扩展名的文件（分号分隔）")).FontSize(12)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if ui.TextInput(c, &a.set.RestrictFileExts).Grow(1).Changed() {
				a.saveSet()
			}
			if ui.Button(c, tr("还原")).Height(28).Clicked() {
				a.set.RestrictFileExts = scanner.DefaultExtList
				a.saveSet()
			}
		})
		setCheck(a, c, &a.set.FileFilterIgnoreVideo, tr("忽略 MP4 视频文件（带视频轨的 MP4）"))
		formRow(c, tr("音频时长过滤"), func() {
			ui.Text(c, tr("跳过短于")).FontSize(12)
			v := float64(a.set.FileFilterByDuration)
			if ui.NumberInput(c, &v, 0, 3600, 10).Changed() {
				a.set.FileFilterByDuration = int(v)
				a.saveSet()
			}
			ui.Text(c, tr("秒的音频（0 不限）")).FontSize(12)
		})
	})
	section(c, tr("标签历史"), func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, tr("撤销上次保存用的历史快照")).FontSize(12).Grow(1).TextColor(c.Theme().TextMuted)
			if ui.Button(c, tr("清除所有标签历史")).Height(28).Clicked() {
				a.doClearHistory()
			}
		})
	})
}

// doClearHistory 清空全部标签历史快照，清空后不可恢复。
func (a *app) doClearHistory() {
	if !confirm(a.win, tr("清除所有标签历史"), tr("清除后所有文件都不能再撤销上次保存，确定清除？")) {
		return
	}
	if a.hist != nil {
		a.hist.Clear()
	}
	a.notify(tr("已清除所有标签历史"))
}

// settingsOverwrite 是组合匹配时每个字段的写入策略。
// 每行选「覆盖」或「跳过」，对应原版 AutoMatchTagsCondition。
func (a *app) settingsOverwrite(c *ui.Context) {
	t := c.Theme()
	fields := []struct{ key, label string }{
		{"title", tr("标题")},
		{"artist", tr("艺术家")},
		{"album", tr("专辑")},
		{"year", tr("年份")},
		{"trackstr", tr("音轨")},
		{"discstr", tr("碟号")},
		{"genre", tr("流派")},
		{"lyrics", tr("歌词")},
		{"cover", tr("封面")},
	}
	section(c, tr("网络搜索条件"), func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			titleMode := tr("标题或文件名")
			if a.set.SearchUseOnlyFilename {
				titleMode = tr("文件名")
			}
			if ui.Select(c, &titleMode, []string{tr("标题或文件名"), tr("文件名")}).Width(140).Changed() {
				a.set.SearchUseOnlyFilename = titleMode == tr("文件名")
				a.saveSet()
			}
			useArtist := a.set.SearchUseArtist
			if ui.Checkbox(c, &useArtist, tr("艺术家")).Changed() {
				a.set.SearchUseArtist = useArtist
				a.saveSet()
			}
			useAlbum := a.set.SearchUseAlbum
			if ui.Checkbox(c, &useAlbum, tr("专辑")).Changed() {
				a.set.SearchUseAlbum = useAlbum
				a.saveSet()
			}
		})
		ui.Text(c, tr("标题或文件名：有标题时用标题，没有标题时用文件名；勾选艺术家、专辑会把它们一起拼进搜索词")).FontSize(11).TextColor(t.TextMuted)
	})
	section(c, tr("匹配写入策略"), func() {
		ui.Text(c, tr("选择「跳过」的字段在组合匹配时保留文件原值")).FontSize(11).TextColor(t.TextMuted)
		for _, f := range fields {
			f := f
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, f.label).FontSize(12).Width(64)
				idx := 0
				if p, ok := a.set.Overwrite[f.key]; ok && p.Mode == "Skip" {
					idx = 1
				}
				if ui.Segmented(c, &idx, tr("覆盖"), tr("跳过")).Changed() {
					mode := "SaveToTag"
					if idx == 1 {
						mode = "Skip"
					}
					p := a.set.Overwrite[f.key]
					p.Mode = mode
					a.set.Overwrite[f.key] = p
					a.saveSet()
				}
			})
		}
	})
}

// settingsLyric 是歌词处理设置。
func (a *app) settingsLyric(c *ui.Context) {
	section(c, tr("歌词清洗"), func() {
		checks := []struct {
			label string
			ptr   *bool
		}{
			{tr("删除空白文字的行"), &a.set.Lyric.DeleteBlankLines},
			{tr("删除头部标签"), &a.set.Lyric.DeleteHeadTags},
			{tr("格式化时间轴（三位毫秒转两位）"), &a.set.Lyric.ReformatTimetag},
			{tr("删除时间轴"), &a.set.Lyric.RemoveTimetag},
			{tr("下载翻译"), &a.set.Lyric.DownloadTrans},
			{tr("有翻译时不下载原词"), &a.set.Lyric.TransNoOrig},
			{tr("纯音乐不下载歌词"), &a.set.Lyric.SkipInstrumental},
			{tr("保存标签时同时保存 Lrc 文件"), &a.set.Lyric.SaveWhileSave},
		}
		for _, ch := range checks {
			setCheck(a, c, ch.ptr, ch.label)
		}
		if ui.Segmented(c, &a.set.Lyric.TransFormat, tr("仅原文"), tr("两行"), tr("同行"), tr("仅译文"), tr("交替")).Changed() {
			a.saveSet()
		}
		formRow(c, tr("原词与译文连接符"), func() {
			if ui.TextInput(c, &a.set.Lyric.Connector).Width(60).Changed() {
				a.saveSet()
			}
		})
	})
	section(c, tr("Lrc 文件"), func() {
		formRow(c, tr("文件编码"), func() {
			enc := a.set.Lyric.SaveEncoding
			if enc == "" {
				enc = "UTF-8"
			}
			if ui.Select(c, &enc, lyricEncodingNames).Width(130).Changed() {
				a.set.Lyric.SaveEncoding = enc
				a.saveSet()
			}
		})
		formRow(c, tr("保存目录"), func() {
			hint := tr("和歌曲目录相同")
			if a.set.lyricSaveDir() != "" {
				hint = a.set.lyricSaveDir()
			}
			ui.Text(c, hint).FontSize(12).Grow(1).SingleLine().TruncateMiddle()
			if ui.Button(c, tr("选择…")).Height(28).Clicked() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: tr("选择 Lrc 保存目录"), Directory: true})
				if err == nil && len(paths) > 0 {
					a.set.Lyric.SaveDir = paths[0]
					a.saveSet()
				}
			}
			if ui.Button(c, tr("还原")).Height(28).Disabled(a.set.lyricSaveDir() == "").Clicked() {
				a.set.Lyric.SaveDir = ""
				a.saveSet()
			}
		})
		formRow(c, tr("文件名格式"), func() {
			labels := []string{tr("和歌曲文件名相同"), tr("艺术家 - 标题"), tr("标题 - 艺术家")}
			cur := labels[0]
			for i, v := range lyricFilenameFormats {
				if v == a.set.Lyric.SaveNameFormat {
					cur = labels[i]
				}
			}
			if ui.Select(c, &cur, labels).Width(160).Changed() {
				for i, label := range labels {
					if label == cur {
						a.set.Lyric.SaveNameFormat = lyricFilenameFormats[i]
					}
				}
				a.saveSet()
			}
		})
	})
}

// settingsCover 是封面限制设置。
func (a *app) settingsCover(c *ui.Context) {
	section(c, tr("封面限制"), func() {
		formRow(c, tr("图片大小上限"), func() {
			v := float64(a.set.PictureSizeLimitsKB)
			if ui.NumberInput(c, &v, 0, 10000, 100).Changed() {
				a.set.PictureSizeLimitsKB = int(v)
				a.saveSet()
			}
			ui.Text(c, "KB").FontSize(12).TextColor(c.Theme().TextMuted)
		})
		formRow(c, tr("更改分辨率目标边长"), func() {
			v := float64(a.set.PictureResolutionMin)
			if ui.NumberInput(c, &v, 0, 4096, 100).Changed() {
				a.set.PictureResolutionMin = int(v)
				a.saveSet()
			}
			ui.Text(c, tr("px（0 表示不改）")).FontSize(12).TextColor(c.Theme().TextMuted)
		})
		formRow(c, tr("允许的图片格式"), func() {
			if ui.TextInput(c, &a.set.PictureFormatLimits).Width(100).Tooltip("AUTO / JPG / PNG").Changed() {
				a.saveSet()
			}
		})
		setCheck(a, c, &a.set.OverwritePicture, tr("添加后覆盖已存在的封面"))
	})
}

// settingsFilename 是改名模板与回填规则。
func (a *app) settingsFilename(c *ui.Context) {
	section(c, tr("文件名模板"), func() {
		formRow(c, tr("模板"), func() {
			if ui.TextInput(c, &a.set.FilenamePattern).Grow(1).Changed() {
				a.set.FilenameCustomPattern = a.set.FilenamePattern
				a.set.FilenamePreset = -1
				a.saveSet()
			}
		})
		ui.Text(c, tr("占位符：@1 标题 @2 艺术家 @3 专辑 @4 碟号 @5 音轨 @6 年份 @7 注释 @8 专辑艺术家")).
			FontSize(11).TextColor(c.Theme().TextMuted)
		ui.Text(c, tr("按模板批量改名或回填标签，请用「批量 → 文件名相关批量处理…」")).
			FontSize(11).TextColor(c.Theme().TextMuted)
	})
}

// settingsMisc 是界面与其它选项。
func (a *app) settingsMisc(c *ui.Context) {
	section(c, tr("外观"), func() {
		formRow(c, tr("主题"), func() {
			modes := []string{"system", "light", "dark"}
			labels := []string{tr("跟随系统"), tr("浅色"), tr("深色")}
			idx := 0
			for i, m := range modes {
				if m == appearanceMode() {
					idx = i
				}
			}
			if ui.Segmented(c, &idx, labels...).Changed() {
				curAppearance = modes[idx]
				a.set.Appearance = curAppearance
				applyAppearance(curAppearance)
				a.saveSet()
				a.redraw()
			}
		})
		ui.Text(c, tr("跟随系统会随 macOS 的深浅色自动切换")).FontSize(11).TextColor(c.Theme().TextMuted)
	})
	section(c, tr("语言"), func() {
		formRow(c, tr("界面语言"), func() {
			langs := []lang{langZh, langEn}
			labels := []string{"简体中文", "English"}
			idx := 0
			for i, l := range langs {
				if l == curLang {
					idx = i
				}
			}
			if ui.Segmented(c, &idx, labels...).Changed() {
				curLang = langs[idx]
				a.set.Language = langName(curLang)
				// 同步给 mygo：控件自带文案（搜索框占位、清除按钮等）也跟着变。
				mygo.App.SetLocale(langTag(curLang))
				a.saveSet()
				a.redraw()
			}
		})
	})
	section(c, tr("菜单栏与窗口"), func() {
		setCheck(a, c, &a.set.AlwaysShowIcon, tr("总在菜单栏显示图标"))
		setCheck(a, c, &a.set.MinimizeToTray, tr("最小化到菜单栏"))
	})
}
