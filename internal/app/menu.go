package app

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"music-tag/internal/lyrics"
)

// setMenu 只保留 macOS 应用菜单里系统约定的角色，功能菜单都画在窗口顶部。
// 这样系统菜单栏里不再出现和窗口菜单重复的入口。
func (a *app) setMenu() {
	appMenu := []*mygo.MenuItem{
		{Role: mygo.RoleAbout, Label: tr("关于 Music Tag")},
		mygo.Separator(),
	}
	if runtime.GOOS == "darwin" {
		appMenu = append(appMenu,
			&mygo.MenuItem{Role: mygo.RoleServices, Label: tr("服务")},
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleHide, Label: tr("隐藏 Music Tag")},
			&mygo.MenuItem{Role: mygo.RoleHideOthers, Label: tr("隐藏其他")},
			&mygo.MenuItem{Role: mygo.RoleUnhide, Label: tr("全部显示")},
			mygo.Separator(),
		)
	}
	appMenu = append(appMenu, &mygo.MenuItem{Role: mygo.RoleQuit, Label: tr("退出 Music Tag")})
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "Music Tag", Submenu: appMenu},
	}))
}

// menuBar 画出窗口内的顶部菜单栏，替代原先放在系统菜单栏里的功能菜单。
func (a *app) menuBar(c *ui.Context) {
	t := c.Theme()
	button := func(label string, build func(*ui.Menu)) {
		b := ui.ButtonBase(c).Label(label).Padding(3, 9).Radius(t.Radius).Children(func() {
			ui.Text(c, label).FontSize(13)
		})
		if b.Hovered() {
			b.Background(t.SurfaceHover)
		}
		b.PopoverMenuButton(build)
	}
	ui.Row(c).Role(ui.RoleMenuBar).Label(tr("主菜单")).AlignItems(ui.Center).Gap(1).Padding(2, 4).Children(func() {
		button(tr("文件"), a.fileMenu)
		button(tr("编辑"), a.editMenu)
		button(tr("标签源"), a.tagSourceMenu)
		button(tr("批量"), a.batchMenu)
	})
}

// item 往菜单里加一项，带快捷键，选中后执行并重画。
func (a *app) item(m *ui.Menu, label string, mods ui.Modifiers, key ui.Key, fn func()) {
	it := m.Item(label)
	if mods != 0 || key != 0 {
		it.Shortcut(mods, key)
	}
	if it.Chosen() {
		fn()
		a.redraw()
	}
}

func (a *app) fileMenu(m *ui.Menu) {
	a.item(m, tr("添加文件…"), ui.Cmd|ui.Shift, ui.KeyO, a.addFiles)
	a.item(m, tr("添加目录…"), ui.Cmd, ui.KeyO, a.pickFolder)
	a.item(m, tr("管理目录…"), 0, 0, a.openDirs)
	a.item(m, tr("刷新"), ui.Cmd, ui.KeyR, a.refresh)
	m.Separator()
	a.item(m, tr("保存标签"), ui.Cmd, ui.KeyS, a.saveCurrent)
	a.item(m, tr("全部保存"), ui.Cmd|ui.Alt, ui.KeyS, a.saveAll)
	m.Separator()
	a.item(m, tr("删除文件"), ui.Cmd, ui.KeyBackspace, a.deleteSelected)
	a.item(m, tr("重命名"), ui.Cmd|ui.Shift, ui.KeyR, a.renameSelected)
	a.item(m, tr("在访达中显示"), ui.Cmd|ui.Shift, ui.KeyF, a.revealInFinder)
	a.item(m, tr("播放"), 0, 0, a.openFile)
	m.Separator()
	a.item(m, tr("关闭窗口"), ui.Cmd, ui.KeyW, func() {
		if a.win != nil {
			a.win.Close()
		}
	})
}

func (a *app) editMenu(m *ui.Menu) {
	a.item(m, tr("撤销上次保存"), ui.Cmd, ui.KeyZ, a.undoLastSave)
	a.item(m, tr("还原未保存的修改"), ui.Cmd|ui.Shift, ui.KeyZ, a.revertDirty)
	m.Separator()
	a.item(m, tr("全选"), ui.Cmd, ui.KeyA, a.lib.selectAll)
	a.item(m, tr("反选"), ui.Cmd, ui.KeyI, a.invertSelection)
	a.item(m, tr("取消选定"), ui.Cmd, ui.KeyD, a.clearSelection)
}

func (a *app) tagSourceMenu(m *ui.Menu) {
	m.Submenu(tr("标签"), func(m *ui.Menu) {
		a.item(m, tr("在线匹配"), ui.Cmd, ui.KeyF, a.searchCurrent)
		a.item(m, tr("清空标签"), 0, 0, a.clearTags)
	})
	m.Submenu(tr("歌词"), func(m *ui.Menu) {
		a.item(m, tr("下载当前歌词"), ui.Cmd|ui.Shift, ui.KeyL, a.downloadLyricsCurrent)
		a.item(m, tr("编辑歌词…"), ui.Cmd, ui.KeyL, a.toggleLyric)
		a.item(m, tr("导入歌词…"), 0, 0, func() {
			if i := a.currentEntryIndex(); i >= 0 {
				a.importLrc(i)
			} else {
				a.notify(tr("先选文件"))
			}
		})
	})
	m.Submenu(tr("封面"), func(m *ui.Menu) {
		a.item(m, tr("下载当前封面"), 0, 0, a.downloadCoverCurrent)
		a.item(m, tr("导入封面…"), 0, 0, a.pickCover)
		a.item(m, tr("打开封面"), 0, 0, a.openCover)
		a.item(m, tr("从标签取出封面"), 0, 0, a.extractCoverCurrent)
		a.item(m, tr("更改分辨率"), 0, 0, a.resizeCover)
		a.item(m, tr("删除封面"), 0, 0, a.removeCover)
	})
}

func (a *app) batchMenu(m *ui.Menu) {
	a.item(m, tr("自动匹配标签"), ui.Cmd|ui.Shift, ui.KeyM, a.searchAll)
	m.Separator()
	m.Submenu(tr("歌词"), func(m *ui.Menu) {
		a.item(m, tr("下载歌词"), 0, 0, a.batchLyrics)
		a.item(m, tr("另存歌词为 Lrc 文件"), 0, 0, a.batchSaveLrc)
		a.item(m, tr("导入 Lrc…"), 0, 0, a.batchImportLrc)
		m.Separator()
		a.item(m, tr("删空行"), 0, 0, func() { a.batchLyricOp(tr("删空行"), lyrics.RemoveBlankLines) })
		a.item(m, tr("删头标签"), 0, 0, func() { a.batchLyricOp(tr("删头标签"), lyrics.RemoveHeaderTags) })
		a.item(m, tr("格式化时间轴"), 0, 0, func() { a.batchLyricOp(tr("格式化时间轴"), lyrics.ReformatTimetag) })
		a.item(m, tr("删除时间轴"), 0, 0, func() { a.batchLyricOp(tr("删除时间轴"), lyrics.RemoveTimetag) })
		a.item(m, tr("重置时间轴"), 0, 0, func() { a.batchLyricOp(tr("重置时间轴"), lyrics.ResetTimetag) })
		a.item(m, tr("时间轴提前 0.5s"), 0, 0, func() {
			a.batchLyricOp(tr("时间轴提前 0.5s"), func(s string) string { return lyrics.AdjustTimetag(s, -500) })
		})
		a.item(m, tr("时间轴延后 0.5s"), 0, 0, func() {
			a.batchLyricOp(tr("时间轴延后 0.5s"), func(s string) string { return lyrics.AdjustTimetag(s, 500) })
		})
	})
	a.item(m, tr("提取封面"), 0, 0, a.batchExtractCover)
	m.Separator()
	// 改名和全部保存在「文件」菜单里，这里不再重复放。
	a.item(m, tr("从文件名回填标签"), 0, 0, a.backfillFromFilename)
	a.item(m, tr("文件名相关批量处理…"), 0, 0, a.openFilename)
	m.Separator()
	a.item(m, tr("标签简体转繁体"), 0, 0, func() { a.convertChineseSelected(true) })
	a.item(m, tr("标签繁体转简体"), 0, 0, func() { a.convertChineseSelected(false) })
	a.item(m, tr("文件名简体转繁体"), 0, 0, func() { a.convertFilenameChinese(true) })
	a.item(m, tr("文件名繁体转简体"), 0, 0, func() { a.convertFilenameChinese(false) })
	m.Separator()
	a.item(m, tr("全部删除标签"), 0, 0, a.clearTagsAll)
}

// bindShortcuts 把菜单里标出的快捷键注册到窗口上，原生菜单收起后仍能按键触发。
func (a *app) bindShortcuts(c *ui.Context) {
	bind := func(mods ui.Modifiers, key ui.Key, fn func()) {
		c.OnWindowShortcut(mods, key, func() {
			fn()
			a.redraw()
		})
	}
	bind(ui.Cmd|ui.Shift, ui.KeyO, a.addFiles)
	bind(ui.Cmd, ui.KeyO, a.pickFolder)
	bind(ui.Cmd, ui.KeyR, a.refresh)
	bind(ui.Cmd, ui.KeyS, a.saveCurrent)
	bind(ui.Cmd|ui.Alt, ui.KeyS, a.saveAll)
	bind(ui.Cmd, ui.KeyBackspace, a.deleteSelected)
	bind(ui.Cmd|ui.Shift, ui.KeyR, a.renameSelected)
	bind(ui.Cmd|ui.Shift, ui.KeyF, a.revealInFinder)
	bind(ui.Cmd, ui.KeyW, func() {
		if a.win != nil {
			a.win.Close()
		}
	})
	bind(ui.Cmd, ui.KeyZ, a.undoLastSave)
	bind(ui.Cmd|ui.Shift, ui.KeyZ, a.revertDirty)
	bind(ui.Cmd, ui.KeyA, a.lib.selectAll)
	bind(ui.Cmd, ui.KeyI, a.invertSelection)
	bind(ui.Cmd, ui.KeyD, a.clearSelection)
	bind(ui.Cmd, ui.KeyF, a.searchCurrent)
	bind(ui.Cmd|ui.Shift, ui.KeyL, a.downloadLyricsCurrent)
	bind(ui.Cmd, ui.KeyL, a.toggleLyric)
	bind(ui.Cmd|ui.Shift, ui.KeyM, a.searchAll)
	bind(ui.Cmd, ui.KeyComma, a.openSettings)
}
