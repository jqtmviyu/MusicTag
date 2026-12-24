package source

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// NeteaseSource 网易云音乐源适配器。
// 使用明文 API（不需要 weapi 加密）。
type NeteaseSource struct {
	client *http.Client
}

func NewNetease() *NeteaseSource {
	return &NeteaseSource{client: &http.Client{}}
}

func (n *NeteaseSource) Name() string { return "netease" }

func (n *NeteaseSource) Search(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 30
	}

	// 明文搜索 API（反编译报告确认可用）
	apiURL := "https://music.163.com/api/cloudsearch/pc"
	params := url.Values{
		"s":      {query},
		"type":   {"1"}, // 1=歌曲
		"limit":  {fmt.Sprintf("%d", limit)},
		"offset": {"0"},
	}

	req, err := http.NewRequest("POST", apiURL, strings.NewReader(params.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])
	req.Header.Set("Referer", "https://music.163.com/")
	req.Header.Set("Cookie", "os=pc; appver=2.9.7")

	resp, err := n.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("网易云搜索请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data struct {
		Result struct {
			Songs []struct {
				ID      int    `json:"id"`
				Name    string `json:"name"`
				Dt      int64  `json:"dt"` // 时长毫秒
				Ar      []struct {
					Name string `json:"name"`
				} `json:"ar"`
				Al struct {
					ID   int    `json:"id"`
					Name string `json:"name"`
					Pic  string `json:"picUrl"`
				} `json:"al"`
			} `json:"songs"`
		} `json:"result"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析网易云响应失败: %w", err)
	}

	var results []SearchResult
	for _, s := range data.Result.Songs {
		artists := make([]string, len(s.Ar))
		for i, a := range s.Ar {
			artists[i] = a.Name
		}
		results = append(results, SearchResult{
			Source:      "netease",
			SourceID:    fmt.Sprintf("%d", s.ID),
			Title:       s.Name,
			Artist:      strings.Join(artists, "/"),
			Album:       s.Al.Name,
			AlbumID:     fmt.Sprintf("%d", s.Al.ID),
			DurationMS:  s.Dt,
			CoverURL:    s.Al.Pic,
			LyricsURL:   fmt.Sprintf("https://music.163.com/api/song/lyric?os=pc&id=%d&lv=-1&kv=-1&tv=-1", s.ID),
		})
	}
	return results, nil
}

func (n *NeteaseSource) GetLyrics(result *SearchResult) (string, string, error) {
	if result.LyricsURL == "" {
		return "", "", fmt.Errorf("无歌词 URL")
	}

	req, err := http.NewRequest("GET", result.LyricsURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])
	req.Header.Set("Referer", "https://music.163.com/")

	resp, err := n.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("获取歌词失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	var data struct {
		Lrc struct {
			Lyric string `json:"lyric"`
		} `json:"lrc"`
		Tlyric struct {
			Lyric string `json:"lyric"`
		} `json:"tlyric"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", "", fmt.Errorf("解析歌词响应失败: %w", err)
	}

	return data.Lrc.Lyric, data.Tlyric.Lyric, nil
}

func (n *NeteaseSource) GetCoverURL(result *SearchResult) string {
	if result.CoverURL != "" {
		// 可加尺寸参数
		return result.CoverURL + "?param=800y800"
	}
	return ""
}
