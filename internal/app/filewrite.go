package app

import "music-tag/internal/tag"

// writeFileSync 在后台执行写盘 op 并重读文件；写失败返回 error，读回失败时 updated 为 nil。
func writeFileSync(path string, op func() error) (*tag.FileEntry, error) {
	if err := op(); err != nil {
		return nil, err
	}
	updated, _ := readEntry(path)
	return updated, nil
}

// finishFileWrite 在主线程把重读结果放回列表；onDone 在替换后调用，读回失败时收到 nil。
func (a *app) finishFileWrite(path string, updated *tag.FileEntry, onDone func(*tag.FileEntry)) {
	if updated != nil {
		a.replaceEntry(path, updated)
	}
	if onDone != nil {
		onDone(updated)
	}
}

// writeFile 在后台执行一次写盘，然后回主线程重读文件、刷新条目、通知并重绘。
// failPrefix 是失败提示前缀；op 内需要分阶段提示时自行拼好 error 并把 failPrefix 留空。
func (a *app) writeFile(path string, op func() error, failPrefix, okText string, onDone func(*tag.FileEntry)) {
	go func() {
		updated, err := writeFileSync(path, op)
		if err != nil {
			msg := err.Error()
			if failPrefix != "" {
				msg = failPrefix + msg
			}
			a.update(func() {
				a.notify(msg)
				a.redraw()
			})
			return
		}
		a.update(func() {
			a.finishFileWrite(path, updated, onDone)
			if okText != "" {
				a.notify(okText)
			}
			a.redraw()
		})
	}()
}
