package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"go.senan.xyz/taglib"

	"music-tag/internal/tag"
)

// panel 是左侧固定的标签编辑栏，对应原版左边那一列字段和封面。
func (a *app) panel(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).FillHeight().Background(pageColor(t)).Children(func() {
		i := a.lib.current()
		if i < 0 {
			ui.Box(c).Fill().Center().Children(func() {
				ui.Icon(c, iconMusic).FontSize(28).TextColor(t.TextMuted)
				ui.Text(c, tr("选择一个文件查看和编辑标签")).TextColor(t.TextMuted).FontSize(12).MarginTop(6)
			})
			return
		}
		e := a.lib.entries[i]
		if e == nil {
			return
		}
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Padding(12, 12).Gap(8).Children(func() {
				if e.Error != "" {
					ui.Text(c, e.Filename).FontSize(12).Bold().SingleLine()
					ui.Text(c, e.Error).FontSize(12).TextColor(t.Danger)
					return
				}
				if e.Tags == nil {
					return
				}
				ui.Column(c).Gap(2).Padding(0, 0, 6, 0).Children(func() {
					ui.Text(c, e.Filename).FontSize(13).FontWeight(600).SingleLine().TruncateMiddle()
					var badges []string
					if e.Dirty {
						badges = append(badges, tr("已修改未保存"))
					}
					if e.Props != nil && e.Props.Format != "" {
						badges = append(badges, formatLabel(e.Props.Format))
					}
					if len(badges) > 0 {
						ui.Row(c).Gap(6).Children(func() {
							for _, b := range badges {
								ui.Badge(c, b)
							}
						})
					}
				})
				a.field(c, e, tr("标题"), taglib.Title, &e.Tags.Title, "title")
				a.field(c, e, tr("艺术家"), taglib.Artist, &e.Tags.Artist, "artist")
				a.field(c, e, tr("专辑"), taglib.Album, &e.Tags.Album, "album")
				a.field(c, e, tr("年份"), taglib.Date, &e.Tags.Date, "year")
				a.fieldPair(c, e,
					tr("音轨号"), taglib.TrackNumber, &e.Tags.TrackNumber, "trackstr",
					tr("碟号"), taglib.DiscNumber, &e.Tags.DiscNumber, "discstr",
				)
				a.field(c, e, tr("风格"), taglib.Genre, &e.Tags.Genre, "genre")
				a.field(c, e, tr("专辑艺术家"), taglib.AlbumArtist, &e.Tags.AlbumArtist, "albumartist")
				a.field(c, e, tr("作曲家"), taglib.Composer, &e.Tags.Composer, "composer")
				a.field(c, e, tr("作词家"), taglib.Lyricist, &e.Tags.Lyricist, "lyricist")
				a.field(c, e, tr("注释"), taglib.Comment, &e.Tags.Comment, "comment")
				a.lyricField(c, e)
				a.coverField(c, e)
				if e.Props != nil {
					line := fmt.Sprintf(tr("%s · %d kbps · %d Hz · %d 声道"),
						formatLabel(e.Props.Format), e.Props.BitRate, e.Props.SampleRate, e.Props.Channels)
					if e.Props.BitDepth > 0 {
						line += fmt.Sprintf(" · %d bit", e.Props.BitDepth)
					}
					if e.Size > 0 {
						line += " · " + formatBytes(e.Size)
					}
					ui.Text(c, line).FontSize(11).TextColor(t.TextMuted).SingleLine().MarginTop(2)
				}
			})
		})
	})
}

// formatLabel 把 taglib 的小写格式名转成显示用的大写缩写。
func formatLabel(s string) string {
	switch s {
	case "mpeg":
		return "MP3"
	case "mp4":
		return "MP4"
	case "flac":
		return "FLAC"
	case "ogg":
		return "OGG"
	case "wav":
		return "WAV"
	case "aiff":
		return "AIFF"
	case "asf":
		return "WMA"
	case "ape":
		return "APE"
	}
	if s == "" {
		return ""
	}
	return s
}

// field 是「标签 + 带历史候选的输入框 + 清空按钮」一组。改动直接写进绑定的字符串，
// 并记下改过的键，保存时据此把清空的字段也写回空值。
func (a *app) field(c *ui.Context, e *tag.FileEntry, label, key string, value *string, sugg string) {
	ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, label).FontSize(11).FontWeight(500).TextColor(c.Theme().TextMuted)
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			if ui.Autocomplete(c, value, a.lib.suggestions(sugg)).Label(label).Grow(1).Changed() {
				e.MarkEdited(key)
				a.lib.invalidate()
			}
			if ghostButton(c, tr("清空")+label, "×", tr("清空")+label) {
				*value = ""
				e.MarkEdited(key)
				a.lib.invalidate()
			}
		})
	})
}

// fieldPair 把两组短字段（音轨号 / 碟号）并排放，节省左栏纵向空间。
func (a *app) fieldPair(c *ui.Context, e *tag.FileEntry,
	label1, key1 string, value1 *string, sugg1 string,
	label2, key2 string, value2 *string, sugg2 string,
) {
	half := func(label, key string, value *string, sugg string) {
		ui.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
			ui.Text(c, label).FontSize(11).FontWeight(500).TextColor(c.Theme().TextMuted)
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				if ui.Autocomplete(c, value, a.lib.suggestions(sugg)).Label(label).Grow(1).Changed() {
					e.MarkEdited(key)
					a.lib.invalidate()
				}
				if ghostButton(c, tr("清空")+label, "×", tr("清空")+label) {
					*value = ""
					e.MarkEdited(key)
					a.lib.invalidate()
				}
			})
		})
	}
	ui.Row(c).Gap(6).Children(func() {
		half(label1, key1, value1, sugg1)
		half(label2, key2, value2, sugg2)
	})
}

// lyricField 在左栏显示一行歌词预览，点右侧按钮打开歌词编辑器。
func (a *app) lyricField(c *ui.Context, e *tag.FileEntry) {
	t := c.Theme()
	ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, tr("歌词")).FontSize(11).FontWeight(500).TextColor(t.TextMuted)
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			preview := lyricPreview(e)
			box := ui.Box(c).Grow(1).Height(28).Padding(0, 8).AlignItems(ui.Center).
				Background(cardColor(t)).Border(1, t.Border).Radius(t.Radius).Children(func() {
				if preview == "" {
					ui.Text(c, tr("（无歌词）")).FontSize(12).TextColor(t.TextMuted).SingleLine()
				} else {
					ui.Text(c, preview).FontSize(12).SingleLine()
				}
			})
			_ = box
			if subtleIconButton(c, tr("下载歌词"), iconDownLyric, tr("按歌词源下载当前歌曲的歌词")) {
				a.downloadLyricsCurrent()
			}
			if subtleIconButton(c, tr("编辑歌词"), iconFileText, tr("打开歌词编辑器")) {
				if i := a.currentEntryIndex(); i >= 0 {
					a.openLyric(i)
				}
			}
		})
	})
}

// lyricPreview 取歌词第一行非空内容作为左栏预览。
func lyricPreview(e *tag.FileEntry) string {
	if e == nil || e.Tags == nil {
		return ""
	}
	for _, line := range splitLines(e.Tags.Lyrics) {
		if line != "" {
			r := []rune(line)
			if len(r) > 60 {
				return string(r[:60]) + "…"
			}
			return line
		}
	}
	return ""
}

// splitLines 按换行拆行并去掉首尾空白。
func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' || s[i] == '\r' {
			out = append(out, trimSpace(s[start:i]))
			if s[i] == '\r' && i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, trimSpace(s[start:]))
	}
	return out
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}

// coverTypeMenu 是原版封面类型子菜单：列出全部 ID3 APIC 类型，
// 已有封面时把文件里实际的类型打勾；选中后写回文件，没有封面时记住供下次添加使用。
func (a *app) coverTypeMenu(m *ui.Menu, e *tag.FileEntry) {
	hasCover := e != nil && e.Cover != nil && (e.Cover.HasCover || len(e.Cover.Data) > 0)
	current := coverTypeLabel(e)
	for _, kind := range coverTypes {
		kind := kind
		it := m.Item(kind)
		if hasCover {
			it.Checked(current == kind)
		} else {
			it.Checked(a.coverType == kind)
		}
		if it.Chosen() {
			a.setCoverType(kind)
			a.redraw()
		}
	}
}

// coverContextMenu 是封面缩略图右键菜单，对应原版的「添加封面 / 更改分辨率 /
// 删除封面 / 打开封面 / 提取封面 / 封面类型」。
func (a *app) coverContextMenu(m *ui.Menu, e *tag.FileEntry) {
	hasCover := e != nil && e.Cover != nil && (e.Cover.HasCover || len(e.Cover.Data) > 0)
	m.Submenu(tr("添加封面"), func(m *ui.Menu) {
		if m.Item(tr("选择本地文件…")).Chosen() {
			a.pickCover()
		}
		if m.Item(tr("从网络下载…")).Chosen() {
			a.downloadCoverCurrent()
		}
	})
	if m.Item(tr("更改分辨率")).Disabled(!hasCover).Chosen() {
		a.resizeCover()
	}
	if m.Item(tr("删除封面")).Disabled(!hasCover).Chosen() {
		a.removeCover()
	}
	if m.Item(tr("打开封面")).Disabled(!hasCover).Chosen() {
		a.openCover()
	}
	if m.Item(tr("提取封面")).Disabled(!hasCover).Chosen() {
		a.extractCoverCurrent()
	}
	m.Submenu(tr("封面类型"), func(m *ui.Menu) { a.coverTypeMenu(m, e) })
}

// coverField 画出封面缩略图、右边的格式/尺寸/体积信息和「覆盖」勾选框。
func (a *app) coverField(c *ui.Context, e *tag.FileEntry) {
	t := c.Theme()
	hasCover := e.Cover != nil && (e.Cover.HasCover || len(e.Cover.Data) > 0)
	if hasCover && !a.coverReady(e) {
		a.requestCover(e)
	}
	ui.Row(c).AlignItems(ui.Start).Gap(10).MarginTop(4).Children(func() {
		ui.Box(c).Size(146, 146).Radius(t.Radius).Background(cardColor(t)).Border(1, t.Border).Clip().
			ContextMenu(func(m *ui.Menu) { a.coverContextMenu(m, e) }).Children(func() {
			if a.coverReady(e) && a.coverCache != nil {
				ui.Image(c, a.coverCache).Size(146, 146).Fit(ui.Contain)
			} else {
				ui.Box(c).Fill().Center().Children(func() {
					if hasCover {
						ui.Spinner(c)
					} else {
						ui.Column(c).AlignItems(ui.Center).Gap(4).Children(func() {
							ui.Icon(c, iconImage).FontSize(26).TextColor(t.TextMuted)
							ui.Text(c, tr("无封面")).FontSize(11).TextColor(t.TextMuted)
							ui.Text(c, tr("右键可添加")).FontSize(10).TextColor(t.TextMuted)
						})
					}
				})
			}
		})
		ui.Column(c).Grow(1).Gap(2).AlignSelf(ui.Stretch).Children(func() {
			lines := a.coverMetaLines(e)
			if len(lines) == 0 {
				lines = []string{tr("无封面")}
			}
			for _, ln := range lines {
				ui.Text(c, ln).FontSize(11).TextColor(t.TextMuted).SingleLine()
			}
			ui.Spacer(c)
			ov := a.set.OverwritePicture
			if ui.Checkbox(c, &ov, tr("覆盖")).Tooltip(tr("导入封面时覆盖已有封面")).Changed() {
				a.set.OverwritePicture = ov
				a.saveSet()
			}
		})
	})
}

// coverMetaLines 返回封面右侧四行元信息：格式、尺寸、体积、类型。
func (a *app) coverMetaLines(e *tag.FileEntry) []string {
	if e == nil || e.Cover == nil || (!e.Cover.HasCover && len(e.Cover.Data) == 0) {
		return nil
	}
	if a.coverReady(e) && a.coverInfo.valid {
		info := a.coverInfo
		return []string{
			info.mime,
			fmt.Sprintf("%dx%d", info.w, info.h),
			formatBytes(int64(info.bytes)),
			"Media",
		}
	}
	mime := mimeShort(e)
	if mime == "" {
		mime = tr("图片")
	}
	return []string{mime, "…", "…", coverTypeLabel(e)}
}

// coverTypeLabel 返回封面上显示的类型名；未知时按 ID3 默认的 Front Cover。
func coverTypeLabel(e *tag.FileEntry) string {
	if e != nil && e.Cover != nil && e.Cover.Type != "" {
		return e.Cover.Type
	}
	return "Front Cover"
}
