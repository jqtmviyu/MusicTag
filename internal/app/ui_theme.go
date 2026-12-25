package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// themeCache 记住上次解析出的主题；同一帧内多次调用或重画时直接复用。
var themeCache struct {
	valid  bool
	dark   bool
	accent ui.Color
	theme  *ui.Theme
}

// appTheme 按当前外观设置（跟随系统 / 浅色 / 深色）和系统强调色生成主题：
// 保留系统的强调色与无障碍偏好，只调整间距、圆角和底色，让层次更清楚。
// base 是窗口默认主题，它的 Dark 反映系统当前外观。
func appTheme(base *ui.Theme) *ui.Theme {
	dark := base.Dark
	switch appearanceMode() {
	case "light":
		dark = false
	case "dark":
		dark = true
	}
	if themeCache.valid && themeCache.dark == dark && themeCache.accent == base.Accent {
		return themeCache.theme
	}
	var th ui.Theme
	if dark {
		th = *ui.DarkTheme()
	} else {
		th = *ui.LightTheme()
	}
	th.Spacing = 4
	th.Radius = 8
	th.TooltipDelay = 250 * time.Millisecond
	// 跟随系统强调色，用户选过的配色优先于出厂蓝。
	if a := base.Accent; a != ui.Hex("#2563eb") && a != ui.Hex("#3b82f6") {
		th = *th.WithAccent(a)
	}
	if dark {
		th.Background = ui.Hex("#1a1b1f")
		th.Surface = ui.Hex("#24262c")
		th.SurfaceHover = ui.Hex("#2e3139")
		th.SurfacePressed = ui.Hex("#3a3e48")
		th.Border = ui.Hex("#3a3e48")
		th.Text = ui.Hex("#f2f3f5")
		th.TextMuted = ui.Hex("#9ca3af")
		th.Inverse = ui.Hex("#f2f3f5")
		th.InverseText = ui.Hex("#1a1b1f")
	} else {
		th.Background = ui.Hex("#ffffff")
		th.Surface = ui.Hex("#f4f5f8")
		th.SurfaceHover = ui.Hex("#e9ebf0")
		th.SurfacePressed = ui.Hex("#dde1e8")
		th.Border = ui.Hex("#d6dae2")
		th.Text = ui.Hex("#171a21")
		th.TextMuted = ui.Hex("#6b7280")
	}
	themeCache.valid = true
	themeCache.dark = dark
	themeCache.accent = base.Accent
	themeCache.theme = &th
	return &th
}

// appearanceMode 返回设置里的外观模式，默认跟随系统。
func appearanceMode() string {
	if curAppearance == "light" || curAppearance == "dark" {
		return curAppearance
	}
	return "system"
}

// curAppearance 是当前生效的外观模式，ready 时按设置初始化，设置页改写。
var curAppearance = "system"

// appearanceSource 把外观模式映射成 mygo 的主题来源，未知值按跟随系统。
func appearanceSource(mode string) mygo.ThemeSource {
	switch mode {
	case "light":
		return mygo.ThemeLight
	case "dark":
		return mygo.ThemeDark
	}
	return mygo.ThemeSystem
}

// applyAppearance 把外观模式转成 mygo 的主题来源并应用。
// 系统模式跟随 macOS 的深浅色自动切换。
func applyAppearance(mode string) {
	mygo.Theme.SetSource(appearanceSource(mode))
}

// pageColor 是设置页的分组底色：浅色下是灰底铺白卡片，深色下反过来。
func pageColor(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.Background
	}
	return t.Surface
}

// cardColor 是设置页上卡片的底色，与 pageColor 形成一浅一深的对比。
func cardColor(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.Surface
	}
	return t.Background
}

// section 画设置页里的一个分组：小标题加一张卡片。
func section(c *ui.Context, title string, fn func()) {
	t := c.Theme()
	ui.Column(c).Gap(6).Children(func() {
		ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(t.TextMuted)
		ui.Column(c).Gap(8).Padding(10, 12).Background(cardColor(t)).Border(1, t.Border).Radius(t.Radius).Children(fn)
	})
}

// setCheck 画一个直接绑定设置字段的复选框，改动后立即落盘。
func setCheck(a *app, c *ui.Context, ptr *bool, text string) {
	if ui.Checkbox(c, ptr, text).Changed() {
		a.saveSet()
	}
}

// formRow 是设置卡片里的一行：左侧固定宽度的标签，右侧是控件。
func formRow(c *ui.Context, text string, fn func()) {
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, text).FontSize(12).Width(140)
		fn()
	})
}

// checkRow 把复选框排成一行，给卡片内统一的行距；返回是否被点了。
func checkRow(c *ui.Context, checked *bool, text string) bool {
	return ui.Checkbox(c, checked, text).Changed()
}

// primaryButton 是对话框的主操作按钮，统一最小宽度与高度。
func primaryButton(c *ui.Context, text string, disabled bool) bool {
	return ui.PrimaryButton(c, text).MinWidth(84).Height(32).Disabled(disabled).Clicked()
}

// secondaryButton 是取消、关闭这类次要按钮，大小和主按钮一致。
func secondaryButton(c *ui.Context, text string) bool {
	return ui.Button(c, text).MinWidth(84).Height(32).Clicked()
}

// dialogHeader 画对话框顶部：标题、可选副标题说明和右侧操作区。
func dialogHeader(c *ui.Context, title, subtitle string, trailing func()) {
	t := c.Theme()
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Column(c).Gap(1).Grow(1).Children(func() {
			ui.Text(c, title).FontSize(17).FontWeight(600)
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(12).TextColor(t.TextMuted).SingleLine().TruncateMiddle()
			}
		})
		if trailing != nil {
			trailing()
		}
	})
}

// dialogFooter 画对话框底部操作栏：一条上边框把按钮区和内容分开。
func dialogFooter(c *ui.Context, fn func()) {
	t := c.Theme()
	ui.Box(c).Height(1).Background(t.Border)
	ui.Row(c).AlignItems(ui.Center).Gap(8).PaddingTop(12).Children(fn)
}

// ghostButton 是无边框的次要按钮，只有悬停或按下时才显出底色。
// 用在清空字段的「×」、移除等不会误触销毁数据的小操作上。
func ghostButton(c *ui.Context, label, display string, tip string) bool {
	t := c.Theme()
	b := ui.ButtonBase(c).Label(label).Tooltip(tip).Padding(4, 6).Radius(t.Radius).Children(func() {
		ui.Text(c, display).FontSize(12)
	})
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered():
		b.Background(t.SurfaceHover)
	}
	return b.Clicked()
}

// subtleIconButton 是只显示图标的次要按钮，悬停时出现浅底色。
func subtleIconButton(c *ui.Context, label string, icon *ui.SVG, tip string) bool {
	t := c.Theme()
	b := ui.ButtonBase(c).Label(label).Tooltip(tip).Padding(6, 7).Radius(t.Radius).Children(func() {
		ui.Icon(c, icon).FontSize(15)
	})
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered():
		b.Background(t.SurfaceHover)
	}
	return b.Clicked()
}
