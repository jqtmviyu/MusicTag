package app

import (
	_ "embed"

	"github.com/egoist/mygo"
)

// menuIcon 是菜单栏图标，用应用图标缩放给系统菜单使用。
//
//go:embed trayicon.png
var appIconPNG []byte

// trayMenu 按当前语言构造菜单栏图标的菜单。
func (a *app) trayMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: tr("显示 Music Tag"), Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Focus()
				a.win.Show()
			}
		}},
		mygo.Separator(),
		{Label: tr("设置…"), Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		mygo.Separator(),
		{Role: mygo.RoleQuit, Label: tr("退出 Music Tag")},
	})
}

// setupTray 在菜单栏放一个图标，点开能显示窗口或退出。
// 图标在 macOS 上设为模板色，随深浅色自动适配。已有图标时只换菜单，
// 不然切换语言会多出一个重复图标。
func (a *app) setupTray() {
	if a.tray != nil {
		a.tray.SetMenu(a.trayMenu())
		return
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "main",
		Icon:           appIconPNG,
		IconIsTemplate: true,
		ToolTip:        "Music Tag",
		Menu:           a.trayMenu(),
	})
	if err == nil {
		a.tray = tray
	}
}
