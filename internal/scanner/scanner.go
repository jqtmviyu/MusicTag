package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"music-tag/internal/tag"
)

// supportedExts 是 taglib 能读写的扩展名，也是设置里扩展名列表的默认值。
var supportedExts = map[string]bool{
	".mp3":  true,
	".flac": true,
	".m4a":  true,
	".mp4":  true,
	".aac":  true,
	".ogg":  true,
	".opus": true,
	".wav":  true,
	".aiff": true,
	".aif":  true,
	".ape":  true,
	".wv":   true,
	".mpc":  true,
	".wma":  true,
	".dsf":  true,
	".dff":  true,
	".tak":  true,
}

// DefaultExtList 是设置里扩展名输入框的出厂值，分号分隔。
const DefaultExtList = ".aac;.aif;.aifc;.aiff;.ape;.dff;.dsf;.flac;.m4a;.mp3;.mp4;.mpc;.ogg;.opus;.tak;.wav;.wma;.wv;"

// ParseExts 把分号分隔的扩展名列表解析成集合。
// 会补齐前导点并转小写；列表为空时返回 nil，表示不按扩展名额外筛选。
func ParseExts(list string) map[string]bool {
	var out map[string]bool
	for _, part := range strings.Split(list, ";") {
		ext := strings.ToLower(strings.TrimSpace(part))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		if out == nil {
			out = map[string]bool{}
		}
		out[ext] = true
	}
	return out
}

// AllowedExts 返回设置列表与内置支持集合的交集；列表为空时就是内置支持集合。
// 扫描、拖入、目录监控都用它判断一个文件要不要处理。
func AllowedExts(list string) map[string]bool {
	listSet := ParseExts(list)
	out := map[string]bool{}
	for ext := range supportedExts {
		if listSet == nil || listSet[ext] {
			out[ext] = true
		}
	}
	return out
}

// Filter 是一次扫描要用的文件过滤条件，零值表示全部放行。
type Filter struct {
	// Allowed 是允许的扩展名集合；nil 表示只按内置支持集合判断。
	Allowed map[string]bool
	// IgnoreVideo 为真时跳过 MP4 容器里带视频轨的文件。
	IgnoreVideo bool
	// MinDurationMS 大于 0 时跳过短于它的文件（原版按时间长短过滤）。
	MinDurationMS int64
}

// AllowEntry 判断已读入的条目是否通过时长过滤。
func (f Filter) AllowEntry(e *tag.FileEntry) bool {
	if e == nil {
		return false
	}
	if f.MinDurationMS > 0 && e.Props != nil && e.Props.LengthMS < f.MinDurationMS {
		return false
	}
	return true
}

// AllowPath 判断一个路径的扩展名是否在允许集合里。
func (f Filter) AllowPath(path string) bool {
	return f.extAllowed(path)
}

func (f Filter) extAllowed(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	if !supportedExts[ext] {
		return false
	}
	return f.Allowed == nil || f.Allowed[ext]
}

// skipVideo 判断文件是否该按视频跳过。只有 MP4 系容器可能带视频轨。
func (f Filter) skipVideo(path string) bool {
	if !f.IgnoreVideo {
		return false
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".mp4" && ext != ".m4a" && ext != ".mov" {
		return false
	}
	return tag.MP4HasVideo(path)
}

// ScanResult 是扫描结果。
type ScanResult struct {
	Entries []*tag.FileEntry
	Errors  []ScanError
}

// ScanError 是扫描单个文件时的错误。
type ScanError struct {
	Path  string
	Error string
}

type scanOutcome struct {
	idx   int
	entry *tag.FileEntry
	err   *ScanError
}

// ScanDir 递归扫描目录，读取所有支持的音频文件标签。
// concurrency 控制并行读取标签的 goroutine 数量。
func ScanDir(dir string, recursive bool, concurrency int) (*ScanResult, error) {
	result := &ScanResult{}
	err := ScanDirFiltered(dir, recursive, concurrency, Filter{}, func(entry *tag.FileEntry, scanErr *ScanError) {
		if scanErr != nil {
			result.Errors = append(result.Errors, *scanErr)
			return
		}
		result.Entries = append(result.Entries, entry)
	})
	return result, err
}

// ScanDirStream 边扫描边按路径顺序回调：文件读完一个就交出一个，
// 界面不用等整个目录扫完才有内容。回调在扫描 goroutine 上执行。
func ScanDirStream(dir string, recursive bool, concurrency int, emit func(*tag.FileEntry, *ScanError)) error {
	return ScanDirFiltered(dir, recursive, concurrency, Filter{}, emit)
}

// ScanDirFiltered 是带过滤条件的扫描，被过滤掉的文件既不回调也不报错。
func ScanDirFiltered(dir string, recursive bool, concurrency int, filter Filter, emit func(*tag.FileEntry, *ScanError)) error {
	if concurrency < 1 {
		concurrency = 4
	}
	var paths []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 跳过无法访问的路径
		}
		if info.IsDir() {
			if path != dir && !recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if filter.extAllowed(path) {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return nil
	}

	type job struct {
		idx  int
		path string
	}
	out := make(chan scanOutcome, concurrency*2)
	go func() {
		jobs := make(chan job)
		var wg sync.WaitGroup
		for i := 0; i < concurrency; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := range jobs {
					if filter.skipVideo(j.path) {
						out <- scanOutcome{idx: j.idx}
						continue
					}
					entry, err := tag.ReadFile(j.path)
					if err != nil {
						out <- scanOutcome{idx: j.idx, err: &ScanError{Path: j.path, Error: err.Error()}}
						continue
					}
					if !filter.AllowEntry(entry) {
						out <- scanOutcome{idx: j.idx}
						continue
					}
					out <- scanOutcome{idx: j.idx, entry: entry}
				}
			}()
		}
		for i, p := range paths {
			jobs <- job{idx: i, path: p}
		}
		close(jobs)
		wg.Wait()
		close(out)
	}()

	// 读取并发进行，回调按路径顺序发出，列表顺序稳定。
	pending := make([]scanOutcome, len(paths))
	ready := make([]bool, len(paths))
	next := 0
	for res := range out {
		pending[res.idx] = res
		ready[res.idx] = true
		for next < len(paths) && ready[next] {
			r := pending[next]
			if r.entry != nil || r.err != nil {
				emit(r.entry, r.err)
			}
			next++
		}
	}
	return nil
}

// IsSupported 检查文件扩展名是否受内置支持集合支持。
func IsSupported(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return supportedExts[ext]
}

// SupportedExts 返回内置支持的扩展名集合。
func SupportedExts() map[string]bool {
	return supportedExts
}
