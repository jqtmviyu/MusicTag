package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"go.senan.xyz/taglib"

	"music-tag/internal/tag"
)

// columnTagKeys 把表格列名映射到对应的 taglib 字段键，非标签列不在表里。
var columnTagKeys = map[string]string{
	"title":       taglib.Title,
	"artist":      taglib.Artist,
	"album":       taglib.Album,
	"albumartist": taglib.AlbumArtist,
	"year":        taglib.Date,
	"trackstr":    taglib.TrackNumber,
	"discstr":     taglib.DiscNumber,
	"genre":       taglib.Genre,
	"composer":    taglib.Composer,
	"lyricist":    taglib.Lyricist,
	"comment":     taglib.Comment,
	"lyrics":      taglib.Lyrics,
}

// cellEdited 报告某列对应的标签字段在内存里被改过、尚未保存。
func cellEdited(e *tag.FileEntry, col string) bool {
	if e == nil || len(e.Edited) == 0 {
		return false
	}
	key := columnTagKeys[col]
	return key != "" && e.Edited[key]
}

// dirtyTint 是已修改未保存的淡警示底色，表格单元格和左栏输入框共用。
func dirtyTint(t *ui.Theme) ui.Color {
	return t.Warning.Alpha(0.16)
}

// revertDirty 丢弃所选文件内存里未保存的修改；有勾选时处理勾选的，否则处理当前行。
func (a *app) revertDirty() {
	a.revertEntries(a.lib.targets())
}

// revertEntries 把指定条目还原到读入时的标签，并刷新列表与歌词草稿。
func (a *app) revertEntries(idxs []int) {
	done := 0
	for _, i := range idxs {
		e := a.lib.entry(i)
		if e == nil || !e.Revert() {
			continue
		}
		if a.lyricPath == e.Path {
			a.lyricDraft = e.Tags.Lyrics
		}
		done++
	}
	if done == 0 {
		a.notify(tr("没有未保存的修改"))
		return
	}
	a.lib.invalidate()
	a.notify(fmt.Sprintf(tr("已还原 %d 个文件的未保存修改"), done))
	a.redraw()
}
