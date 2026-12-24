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

// BrainzSource 走 MusicBrainz 公开的录音搜索接口，不需要 API key。
// 封面取自 Cover Art Archive，用 release 的 MBID 拼。
type BrainzSource struct {
	client *http.Client
	mu     sync.Mutex
	last   time.Time // 上次请求时间，用来节流
}

// NewBrainz 建一个 MusicBrainz 源。
func NewBrainz() *BrainzSource { return &BrainzSource{client: &http.Client{}} }

func (b *BrainzSource) Name() string { return "brainz" }

// throttle 保证两次请求至少隔 1 秒：无 key 的公共接口超频会返回 busy。
func (b *BrainzSource) throttle() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if wait := time.Second - time.Since(b.last); wait > 0 {
		time.Sleep(wait)
	}
	b.last = time.Now()
}

// Search 查询录音，用 lucene 语法把词当整体匹配。
func (b *BrainzSource) Search(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 25
	}
	b.throttle()
	q := url.Values{
		"query": {query},
		"fmt":   {"json"},
		"limit": {strconv.Itoa(limit)},
	}
	body, err := b.doWithRetry("https://musicbrainz.org/ws/2/recording?" + q.Encode())
	if err != nil {
		return nil, err
	}
	var data struct {
		Recordings []struct {
			ID           string `json:"id"`
			Title        string `json:"title"`
			Length       int64  `json:"length"` // 毫秒
			ArtistCredit []struct {
				Name string `json:"name"`
			} `json:"artist-credit"`
			Releases []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"releases"`
		} `json:"recordings"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("MusicBrainz 结果解析失败: %w", err)
	}
	out := make([]SearchResult, 0, len(data.Recordings))
	for _, r := range data.Recordings {
		artist := ""
		for _, a := range r.ArtistCredit {
			artist += a.Name
		}
		album, albumID := "", ""
		if len(r.Releases) > 0 {
			album, albumID = r.Releases[0].Title, r.Releases[0].ID
		}
		res := SearchResult{
			Source:     "brainz",
			SourceID:   r.ID,
			Title:      r.Title,
			Artist:     artist,
			Album:      album,
			AlbumID:    albumID,
			DurationMS: r.Length,
		}
		if albumID != "" {
			res.CoverURL = b.GetCoverURL(&res)
		}
		out = append(out, res)
	}
	return out, nil
}

// doWithRetry 发请求；遇到 busy 或 503 就退避重试，最多三次。
func (b *BrainzSource) doWithRetry(rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			b.throttle()
		}
		req, err := http.NewRequest("GET", rawURL, nil)
		if err != nil {
			return nil, err
		}
		// MusicBrainz 要求带可识别的 UA，否则限流封禁。
		req.Header.Set("User-Agent", "Music-Tag/1.0 (https://github.com/)")
		resp, err := b.client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("MusicBrainz 请求失败: %w", err)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		// 服务器忙时返回 503，body 里是同样的错误 JSON。
		if resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusTooManyRequests {
			lastErr = fmt.Errorf("MusicBrainz 繁忙（HTTP %d）", resp.StatusCode)
			continue
		}
		return body, nil
	}
	return nil, lastErr
}

// GetLyrics MusicBrainz 不提供歌词。
func (b *BrainzSource) GetLyrics(result *SearchResult) (string, string, error) {
	return "", "", nil
}

// GetCoverURL 用 release MBID 拼 Cover Art Archive 的直接图片地址。
func (b *BrainzSource) GetCoverURL(result *SearchResult) string {
	if result.AlbumID == "" {
		return ""
	}
	return "https://coverartarchive.org/release/" + result.AlbumID + "/front-500"
}
