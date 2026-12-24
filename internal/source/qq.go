package source

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// QQSource QQ 音乐源适配器。
// 搜索走 soso 的 client_search_cp（new_json=1，字段是 mid/name/singer）；
// 歌词走 musicu.fcg 的 GetPlayLyricInfo，返回 base64 的 LRC。
type QQSource struct {
	client *http.Client
}

func NewQQ() *QQSource {
	return &QQSource{client: &http.Client{Timeout: 15e9}}
}

func (q *QQSource) Name() string { return "qq" }

func (q *QQSource) Search(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 30
	}

	apiURL := "https://c.y.qq.com/soso/fcgi-bin/client_search_cp"
	params := url.Values{
		"new_json": {"1"},
		"w":        {query},
		"format":   {"json"},
		"p":        {"1"},
		"n":        {fmt.Sprintf("%d", limit)},
	}

	req, err := http.NewRequest("GET", apiURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])
	req.Header.Set("Referer", "https://y.qq.com/")

	resp, err := q.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("QQ 音乐搜索请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// new_json=1 下字段是 mid/title/name，旧字段 songmid/songname 不存在。
	var data struct {
		Data struct {
			Song struct {
				List []struct {
					Mid      string `json:"mid"`
					Title    string `json:"title"`
					Name     string `json:"name"`
					Interval int    `json:"interval"` // 秒
					Singer   []struct {
						Name string `json:"name"`
					} `json:"singer"`
					Album struct {
						Mid  string `json:"mid"`
						Name string `json:"name"`
						ID   int    `json:"id"`
					} `json:"album"`
				} `json:"list"`
			} `json:"song"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析 QQ 音乐响应失败: %w", err)
	}

	var results []SearchResult
	for _, s := range data.Data.Song.List {
		singers := make([]string, len(s.Singer))
		for i, sg := range s.Singer {
			singers[i] = sg.Name
		}
		title := s.Title
		if title == "" {
			title = s.Name
		}
		coverURL := ""
		if s.Album.Mid != "" {
			coverURL = fmt.Sprintf("https://y.gtimg.cn/music/photo_new/T002R800x800M000%s.jpg", s.Album.Mid)
		}
		results = append(results, SearchResult{
			Source:     "qq",
			SourceID:   s.Mid,
			Title:      title,
			Artist:     strings.Join(singers, "/"),
			Album:      s.Album.Name,
			AlbumID:    fmt.Sprintf("%d", s.Album.ID),
			DurationMS: int64(s.Interval) * 1000,
			CoverURL:   coverURL,
			// 歌词要 songmid，存进 LyricsURL 让 GetLyrics 用。
			LyricsURL: s.Mid,
		})
	}
	return results, nil
}

func (q *QQSource) GetLyrics(result *SearchResult) (string, string, error) {
	mid := result.LyricsURL
	if mid == "" {
		mid = result.SourceID
	}
	if mid == "" {
		return "", "", fmt.Errorf("无 songmid")
	}

	payload, _ := json.Marshal(map[string]any{
		"comm": map[string]any{"ct": 24, "cv": 0},
		"req": map[string]any{
			"module": "music.musichallSong.PlayLyricInfo",
			"method": "GetPlayLyricInfo",
			"param":  map[string]any{"songMID": mid, "songID": 0},
		},
	})
	req, err := http.NewRequest("POST", "https://u.y.qq.com/cgi-bin/musicu.fcg", bytes.NewReader(payload))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])
	req.Header.Set("Referer", "https://y.qq.com/")
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("获取歌词失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	var data struct {
		Req struct {
			Data struct {
				Lyric string `json:"lyric"`
				Trans string `json:"trans"`
			} `json:"data"`
		} `json:"req"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", "", fmt.Errorf("解析歌词响应失败: %w", err)
	}

	return decodeBase64(data.Req.Data.Lyric), decodeBase64(data.Req.Data.Trans), nil
}

func (q *QQSource) GetCoverURL(result *SearchResult) string {
	return result.CoverURL
}
