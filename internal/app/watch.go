package app

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"music-tag/internal/scanner"
	"music-tag/internal/tag"
)

// startWatch 监视当前目录，扫描到新文件时自动加入列表，删除时自动移除。
// 监控通过 MyGo 的 WatchFiles（macOS 上是 kqueue/FSEvents）实现。
func (a *app) startWatch(dir string) {
	a.stopWatch()
	if dir == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	watcher, err := mygo.WatchFiles(ctx, dir, mygo.FileWatchOptions{
		Recursive: a.set.Recursive,
		// 非音频文件不需要进监控快照，1312 首曲库里省掉大量无关条目。
		Ignore: func(path string, isDir bool) bool {
			return (isDir && strings.HasPrefix(filepath.Base(path), ".")) ||
				(!isDir && !scanner.IsSupported(path))
		},
	})
	if err != nil {
		cancel()
		return
	}
	a.watchCancel = cancel
	a.watcher = watcher

	go func() {
		for {
			events, err := watcher.Next(ctx)
			if err != nil {
				return
			}
			for _, ev := range events {
				a.applyWatchEvent(dir, ev)
			}
		}
	}()
}

// applyWatchEvent 把单条文件事件反映到列表上。
func (a *app) applyWatchEvent(root string, ev mygo.FileEvent) {
	abs := filepath.Join(root, filepath.FromSlash(ev.Path))
	if ev.IsDir || !a.isAudioExt(abs) {
		return
	}
	switch ev.Op {
	case mygo.FileCreate, mygo.FileWrite:
		// 已有条目就重读；否则作为新文件加入。
		if cur := a.lib.byPath(abs); cur != nil {
			if updated, err := tag.ReadFile(abs); err == nil {
				a.update(func() {
					if cur := a.lib.byPath(abs); cur != nil && !cur.Dirty {
						*cur = *updated
						a.lib.invalidateEntries()
					}
				})
			}
			return
		}
		if updated, err := tag.ReadFile(abs); err == nil {
			a.update(func() {
				if a.lib.byPath(abs) == nil {
					a.lib.entries = append(a.lib.entries, updated)
					a.lib.invalidateEntries()
				}
			})
		}
	case mygo.FileRemove:
		a.update(func() {
			a.removeByPath(abs)
		})
	case mygo.FileRename:
		old := filepath.Join(root, filepath.FromSlash(ev.OldPath))
		a.update(func() {
			a.removeByPath(old)
			if updated, err := tag.ReadFile(abs); err == nil {
				a.lib.entries = append(a.lib.entries, updated)
			}
			a.lib.invalidateEntries()
		})
	}
}

// removeByPath 从列表里删掉一个路径。
func (a *app) removeByPath(path string) {
	out := a.lib.entries[:0]
	for _, e := range a.lib.entries {
		if e != nil && e.Path != path {
			out = append(out, e)
		}
	}
	a.lib.entries = out
	a.lib.invalidateEntries()
}

// stopWatch 停掉当前目录监控。
func (a *app) stopWatch() {
	if a.watchCancel != nil {
		a.watchCancel()
		a.watchCancel = nil
	}
	a.watcher = nil
}

// isAudioExt 判断扩展名是否受内置支持和设置里的扩展名列表允许。
func (a *app) isAudioExt(path string) bool {
	return scanner.AllowedExts(a.set.RestrictFileExts)[strings.ToLower(filepath.Ext(path))]
}
