package source

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// LrclibSource 从 lrclib.net 取歌词。这是公开的歌词库，不需要 key，
// 但要求带上能识别应用的 User-Agent，并按官方建议在请求之间留一点间隔。
type LrclibSource struct {
	client   *http.Client
	baseURL  string
	minGap   time.Duration
	mu       sync.Mutex
	lastCall time.Time
}

const lrclibUA = "Music-Tag/0.1.0 (https://github.com/nuc/MusicTag)"

func NewLrclib() *LrclibSource {
	return &LrclibSource{
		client:  &http.Client{Timeout: 12 * time.Second},
		baseURL: "https://lrclib.net",
		minGap:  250 * time.Millisecond,
	}
}

func (l *LrclibSource) Name() string { return "lrclib" }

// lrclibRecord 是 /api/search 和 /api/get 共用的记录结构。
type lrclibRecord struct {
	ID           int64   `json:"id"`
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	AlbumName    string  `json:"albumName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  string  `json:"plainLyrics"`
	SyncedLyrics string  `json:"syncedLyrics"`
}

// wait 让相邻请求至少间隔 minGap，避免触发 lrclib 的限流。
func (l *LrclibSource) wait() {
	if l.minGap <= 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if d := l.minGap - time.Since(l.lastCall); d > 0 {
		time.Sleep(d)
	}
	l.lastCall = time.Now()
}

func (l *LrclibSource) get(rawURL string) ([]byte, error) {
	l.wait()
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", lrclibUA)
	req.Header.Set("Accept", "application/json")
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lrclib 请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("lrclib 没有找到这首歌")
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("lrclib 请求过于频繁")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("lrclib 返回 HTTP %d", resp.StatusCode)
	}
	return body, nil
}

func (l *LrclibSource) Search(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 20 {
		limit = 20 // /api/search 一次最多返回 20 条
	}
	rawURL := l.baseURL + "/api/search?" + url.Values{"q": {query}}.Encode()
	body, err := l.get(rawURL)
	if err != nil {
		return nil, err
	}
	var records []lrclibRecord
	if err := json.Unmarshal(body, &records); err != nil {
		return nil, fmt.Errorf("解析 lrclib 搜索响应失败: %w", err)
	}
	out := make([]SearchResult, 0, len(records))
	for _, r := range records {
		if r.TrackName == "" || (r.Instrumental && r.SyncedLyrics == "" && r.PlainLyrics == "") {
			continue
		}
		out = append(out, SearchResult{
			Source:     "lrclib",
			SourceID:   strconv.FormatInt(r.ID, 10),
			Title:      r.TrackName,
			Artist:     r.ArtistName,
			Album:      r.AlbumName,
			DurationMS: int64(r.Duration * 1000),
			LyricsURL:  l.baseURL + "/api/get/" + strconv.FormatInt(r.ID, 10),
		})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (l *LrclibSource) GetLyrics(result *SearchResult) (string, string, error) {
	if result == nil || result.LyricsURL == "" {
		return "", "", fmt.Errorf("无歌词 URL")
	}
	body, err := l.get(result.LyricsURL)
	if err != nil {
		return "", "", err
	}
	var r lrclibRecord
	if err := json.Unmarshal(body, &r); err != nil {
		return "", "", fmt.Errorf("解析 lrclib 歌词响应失败: %w", err)
	}
	// 优先带时间轴的歌词，没有时退到纯文本歌词；lrclib 不提供翻译。
	if r.SyncedLyrics != "" {
		return r.SyncedLyrics, "", nil
	}
	return r.PlainLyrics, "", nil
}

// GetCoverURL 报告没有封面：lrclib 只管歌词。
func (l *LrclibSource) GetCoverURL(result *SearchResult) string { return "" }
