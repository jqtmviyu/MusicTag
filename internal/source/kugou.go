package source

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"music-tag/internal/krc"
)

// KugouSource 酷狗音乐源适配器。
// 搜索走 songsearch.kugou.com 的 v2 接口（HTTPS 证书正常）。
// 歌词是 KRC，解密后转成普通 LRC。
type KugouSource struct {
	client *http.Client
}

func NewKugou() *KugouSource {
	return &KugouSource{client: &http.Client{}}
}

func (k *KugouSource) Name() string { return "kugou" }

func (k *KugouSource) Search(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 30
	}
	params := url.Values{
		"keyword":        {query},
		"page":           {"1"},
		"pagesize":       {strconv.Itoa(limit)},
		"platform":       {"WebFilter"},
		"userid":         {"0"},
		"clientver":      {"2000"},
		"iscorrection":   {"1"},
		"privilege_filter": {"0"},
		"filter":         {"10"},
		"appid":          {"1014"},
	}
	req, err := http.NewRequest("GET",
		"https://songsearch.kugou.com/song_search_v2?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])

	resp, err := k.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("酷狗搜索请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("酷狗搜索 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data struct {
		Data struct {
			Lists []struct {
				SongName   string `json:"SongName"`
				SingerName string `json:"SingerName"`
				AlbumName  string `json:"AlbumName"`
				AlbumID    string `json:"AlbumID"`
				FileHash   string `json:"FileHash"`
				Duration   int64  `json:"Duration"`
			} `json:"lists"`
		} `json:"data"`
		Status int `json:"status"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("酷狗结果解析失败: %w", err)
	}
	out := make([]SearchResult, 0, len(data.Data.Lists))
	for _, s := range data.Data.Lists {
		artist := strings.TrimSpace(s.SingerName)
		out = append(out, SearchResult{
			Source:     "kugou",
			SourceID:   s.FileHash,
			Title:      strings.TrimSpace(s.SongName),
			Artist:     artist,
			Album:      s.AlbumName,
			AlbumID:    s.AlbumID,
			DurationMS: s.Duration * 1000,
			LyricsURL:  s.FileHash,
		})
	}
	return out, nil
}

// GetLyrics 先按 FileHash 搜歌词候选，再下载 KRC 解密成 LRC。
func (k *KugouSource) GetLyrics(result *SearchResult) (string, string, error) {
	if result.SourceID == "" {
		return "", "", nil
	}
	dur := result.DurationMS / 1000
	// 第一步：拿歌词 id 与 accesskey。
	searchURL := fmt.Sprintf(
		"https://krcs.kugou.com/search?ver=1&man=yes&client=mobi&keyword=&duration=%d&hash=%s&album_audio_id=",
		dur, url.QueryEscape(result.SourceID))
	body, err := k.get(searchURL)
	if err != nil {
		return "", "", err
	}
	var cand struct {
		Candidates []struct {
			ID        string `json:"id"`
			AccessKey string `json:"accesskey"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(body, &cand); err != nil || len(cand.Candidates) == 0 {
		return "", "", nil
	}
	id, access := cand.Candidates[0].ID, cand.Candidates[0].AccessKey
	// 第二步：下载 base64 KRC 并解密。
	dl := fmt.Sprintf(
		"https://lyrics.kugou.com/download?ver=1&client=pc&id=%s&accesskey=%s&fmt=krc&charset=utf8",
		url.QueryEscape(id), url.QueryEscape(access))
	body, err = k.get(dl)
	if err != nil {
		return "", "", err
	}
	var dlResp struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(body, &dlResp); err != nil || dlResp.Content == "" {
		return "", "", nil
	}
	plain, err := krc.Decode(dlResp.Content)
	if err != nil {
		return "", "", nil
	}
	return krc.ParseLines(plain), "", nil
}

// get 发一个 GET 并返回响应体。
func (k *KugouSource) get(rawURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])
	resp, err := k.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (k *KugouSource) GetCoverURL(result *SearchResult) string {
	if result.AlbumID != "" {
		return "https://imge.kugou.com/stdmusic/480/" + result.AlbumID + ".jpg"
	}
	return ""
}
