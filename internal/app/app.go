package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	// 带上 MyGo 自带控件文案的简体中文，切到中文时搜索框、菜单角色名等跟着变。
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"music-tag/internal/history"
	"music-tag/internal/source"
	"music-tag/internal/tag"
)

// app 是窗口显示的全部状态。所有字段在构建界面的主线程上读写：
// 界面直接读它，后台任务的回调通过 win.Update 回到主线程再改它。
type app struct {
	win *mygo.Window
	lib *library
	set settings
	// filesList 是文件表格的状态；排序存在 lib.sort 里。
	filesList ui.ListState
	// note 是底部状态栏的一句提示。
	note string

	// 源
	srcs  map[string]source.MusicSource
	order []string // 启用的源，按搜索顺序
	// 匹配面板
	matches  []*source.SearchResult
	matchFor int  // 匹配对应的 entries 下标，-1 表示关闭
	matching bool // 搜索进行中
	chosen   int  // 匹配结果里选中的行
	matchSrc string

	// 歌词编辑器
	lyricOpen  bool
	lyricPath  string
	lyricDraft string

	// 显示列缓存：列显隐/顺序/宽度变了由 invalidateColumns 清掉。
	colsCache       []ColumnSetting
	colsCacheValid  bool
	colsLayoutValid bool

	// rowCache 缓存最近可见行的单元格文本，条目版本变化时失效。
	rowCache rowTextCache

	// coverType 是「添加封面」时写给新图片的类型，对应原版右键里的封面类型勾选。
	coverType string

	// 封面缓存：只为当前选中的文件保留一份缩略位图和元信息。
	// coverCacheSrc 记着位图对应的 CoverArt 指针，条目重读后指针变了就重做。
	coverCache     *ui.Bitmap
	coverCacheSrc  *tag.CoverArt
	coverCachePath string
	coverInfo      coverInfo
	coverJobs      map[*tag.CoverArt]bool

	// filterFocus 让「过滤」输入框在打开目录/按快捷键后获得焦点（暂未用）。

	// 对话框
	settingsOpen bool
	settingsPage string // 设置窗口左侧选中的分页
	dirsOpen     bool
	filenameOpen bool
	// 文件名批量处理对话框的临时状态，点「确定」才写回设置并执行。
	fnTab         int // 0 模板，1 正则表达式
	fnPreset      int // -1 自定义，0..5 预设
	fnCustom      string
	fnMode        int // 0 重命名文件，1 从文件名匹配信息更改标签
	fnRenameExtra bool
	fnRegex       string
	fnGroups      []string // 捕获组 1..8 对应字段名

	// 目录监控
	watcher     *mygo.FileWatcher
	watchCancel context.CancelFunc

	// 菜单栏图标
	tray *mygo.Tray

	// 标签历史，保存前留一份旧值用来撤销
	hist *history.Store
}

// fmtNote 把数量说成一句人话。
func fmtNote(n int) string {
	if n == 0 {
		return tr("未选中")
	}
	return fmt.Sprintf(tr("已选 %d 个"), n)
}

// openSettings 打开设置对话框，首次打开停在第一页。
func (a *app) openSettings() {
	if a.settingsPage == "" {
		a.settingsPage = "sources"
	}
	a.settingsOpen = true
}

// migrateUserData 把改名前的用户数据（设置、历史、窗口位置）搬到新目录。
// 新目录已有设置时不碰，避免覆盖用户后来做的选择。
func migrateUserData() {
	newDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join(newDir, "settings.json")); err == nil {
		return
	}
	oldName := "music-tag-mac"
	if strings.HasSuffix(mygo.App.Name(), " Dev") {
		oldName += " Dev"
	}
	oldDir := filepath.Join(filepath.Dir(newDir), oldName)
	for _, name := range []string{"settings.json", "tagshistory.json", "window-state.json"} {
		data, err := os.ReadFile(filepath.Join(oldDir, name))
		if err != nil {
			continue
		}
		_ = os.WriteFile(filepath.Join(newDir, name), data, 0o600)
	}
}

// run 启动应用。
func Run() error {
	// 声明应用写成的语言，默认简体中文；这样 SetLocale 才能在两种语言间切换，
	// 并让 MyGo 自带控件文案跟着走。
	mygo.App.SetLanguages("zh-Hans", "en")
	a := newApp()
	mygo.App.WhenReady(a.ready)
	return mygo.App.Run()
}

func newApp() *app {
	return &app{
		lib:       newLibrary(),
		set:       defaultSettings(),
		chosen:    -1,
		matchFor:  -1,
		coverType: "Front Cover",
		srcs:      newSourceRegistry("US"),
	}
}

// ready 在主循环就绪后建窗口，这时 App.Path 和菜单都能用了。
func (a *app) ready() {
	migrateUserData()
	a.set = loadSettings()
	// 先应用保存的外观与界面语言，再建窗口，首帧就是对的。
	curLang = parseLang(a.set.Language)
	curAppearance = a.set.Appearance
	applyAppearance(curAppearance)
	// 告诉 mygo 界面语言，它的控件文案和托盘菜单跟着用这种语言。
	mygo.App.SetLocale(langTag(curLang))
	a.rebuildOrder()
	a.srcs["itunes"] = source.NewITunes(a.set.ItunesCountry)
	a.hist = history.Open(historyPath())

	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "Music Tag",
		Width:     1280,
		Height:    820,
		MinWidth:  960,
		MinHeight: 600,
		StateKey:  "main",
		Content:   ui.View(a.view),
	})
	a.setMenu()
	if a.set.AlwaysShowIcon {
		a.setupTray()
	}
	// 拖文件到窗口就加入列表。
	a.win.OnFileDrop(func(e *mygo.FileDropEvent) {
		a.mergePaths(a.audioFromDrop(e.Paths))
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.stopWatch()
		_ = a.set.save()
	})
	// 系统外观变化（跟随系统模式）时重画窗口，用新主题重绘。
	mygo.Theme.OnUpdated(func() {
		a.redraw()
	})
	// 语言切换后重建托盘和应用菜单等一次性构造的界面，再重画窗口。
	mygo.App.OnLocaleChanged(func(string) {
		if a.set.AlwaysShowIcon {
			a.setupTray()
		}
		a.setMenu()
		a.redraw()
	})
}

// redraw 请求窗口重画。
func (a *app) redraw() {
	if a.win != nil {
		a.win.Invalidate()
	}
}

// update 在后台任务里投递一次状态改动到主线程。
func (a *app) update(fn func()) {
	w := a.win
	if w == nil {
		return
	}
	w.Update(fn)
}

// notify 在状态栏显示一句话。
func (a *app) notify(msg string) { a.note = msg }

// rebuildOrder 把设置里启用的组合源映射成按顺序排列的源名。
func (a *app) rebuildOrder() {
	a.order = a.order[:0]
	for _, s := range enabledSources(a.set.CombSources) {
		if name, ok := sourceNameBySrc[s.Src]; ok {
			a.order = append(a.order, name)
		}
	}
}

// cycleSource 依次切换搜索用的源。
func (a *app) cycleSource() {
	if len(a.order) == 0 {
		return
	}
	cur := a.matchSrcOrDefault()
	for i, name := range a.order {
		if name == cur {
			a.matchSrc = a.order[(i+1)%len(a.order)]
			return
		}
	}
	a.matchSrc = a.order[0]
}

// fmtDur 把毫秒格式化成 "m:ss"。
func fmtDur(ms int64) string {
	if ms <= 0 {
		return ""
	}
	s := ms / 1000
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
