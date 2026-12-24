// Package history 记录保存前的标签快照，用来撤销上一次写入。
// 原版存在 SQLite 里；这里用每个文件一条 JSON 记录，够撤销即可。
package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Snapshot 是一次保存前抓下的标签值。
type Snapshot struct {
	Path string            `json:"path"`
	At   time.Time         `json:"at"`
	Tags map[string]string `json:"tags"` // taglib 键 → 值
}

// Store 把快照写进一个 JSON 文件，按文件路径保留最近一条。
type Store struct {
	mu    sync.Mutex
	path  string
	items map[string]Snapshot // path → 最近一次
}

// Open 打开或新建历史文件。path 为空时只在内存里工作。
func Open(path string) *Store {
	s := &Store{path: path, items: map[string]Snapshot{}}
	if path == "" {
		return s
	}
	if b, err := os.ReadFile(path); err == nil {
		var list []Snapshot
		if json.Unmarshal(b, &list) == nil {
			for _, it := range list {
				s.items[it.Path] = it
			}
		}
	}
	return s
}

// Record 保存写盘前的旧值。
func (s *Store) Record(path string, tags map[string]string) {
	if len(tags) == 0 {
		return
	}
	s.mu.Lock()
	s.items[path] = Snapshot{Path: path, At: time.Now(), Tags: tags}
	s.mu.Unlock()
	s.flush()
}

// Last 取某个文件最近一次快照，没有就返回 ok=false。
func (s *Store) Last(path string) (Snapshot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[path]
	return it, ok
}

// Drop 丢掉某个文件的快照，撤销后不该再撤一次。
func (s *Store) Drop(path string) {
	s.mu.Lock()
	delete(s.items, path)
	s.mu.Unlock()
	s.flush()
}

// Clear 丢掉全部快照并落盘。
func (s *Store) Clear() {
	s.mu.Lock()
	s.items = map[string]Snapshot{}
	s.mu.Unlock()
	s.flush()
}

// flush 把全部快照写回磁盘。最多保留 500 条，防止无限增长。
func (s *Store) flush() {
	if s.path == "" {
		return
	}
	s.mu.Lock()
	list := make([]Snapshot, 0, len(s.items))
	for _, it := range s.items {
		list = append(list, it)
	}
	s.mu.Unlock()
	sort.Slice(list, func(i, j int) bool { return list[i].At.After(list[j].At) })
	if len(list) > 500 {
		list = list[:500]
	}
	b, err := json.Marshal(list)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return
	}
	_ = os.WriteFile(s.path, b, 0o600)
}
