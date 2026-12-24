package app

import (
	"path/filepath"

	"github.com/egoist/mygo"

	"music-tag/internal/tag"
)

// historyPath 返回历史文件位置，放在用户数据目录下。
func historyPath() string {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "tagshistory.json")
}

// recordBeforeSave 在写盘前留一份旧标签，供撤销用。
// 必须在后台写之前调用，读到的才是文件当前值。
func (a *app) recordBeforeSave(path string, old *tag.CommonTags) {
	if a.hist == nil || old == nil {
		return
	}
	a.hist.Record(path, old.FlatMap())
}

// undoLastSave 把上一次保存的标签还原回去。
func (a *app) undoLastSave() {
	i := a.currentEntryIndex()
	if i < 0 {
		a.notify(tr("先选一个文件"))
		return
	}
	e := a.lib.entry(i)
	if e == nil || a.hist == nil {
		return
	}
	snap, ok := a.hist.Last(e.Path)
	if !ok {
		a.notify(tr("没有可撤销的保存记录"))
		return
	}
	path := e.Path
	tags := tag.FromFlatMap(snap.Tags)
	go func() {
		err := tag.ReplaceTags(path, tags)
		updated, rerr := readEntry(path)
		a.update(func() {
			if err != nil {
				a.notify(tr("撤销失败: ") + err.Error())
				return
			}
			a.hist.Drop(path)
			if rerr == nil {
				if cur := a.lib.byPath(path); cur != nil {
					*cur = *updated
				}
			}
			a.notify(tr("已撤销上一次保存"))
			a.redraw()
		})
	}()
}
