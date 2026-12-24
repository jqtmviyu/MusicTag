package source

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// KuwoSource 酷我音乐源适配器。
type KuwoSource struct {
	client *http.Client
}

func NewKuwo() *KuwoSource {
	return &KuwoSource{client: &http.Client{}}
}

func (k *KuwoSource) Name() string { return "kuwo" }

func (k *KuwoSource) Search(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 30
	}

	// 酷我搜索接口（反编译报告确认可用）
	apiURL := "https://search.kuwo.cn/r.s"
	params := url.Values{
		"all":         {query},
		"ft":          {"music"},
		"itemset":     {"web_2013"},
		"client":      {"kt"},
		"pn":          {"1"},
		"rn":          {fmt.Sprintf("%d", limit)},
		"rformat":     {"json"},
		"encoding":    {"utf8"},
		"pcmp4":       {"1"},
		"vipver":      {"MUSIC_9.1.1.2"},
		"platform":    {"WEB"},
	}

	req, err := http.NewRequest("GET", apiURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])
	req.Header.Set("Referer", "https://www.kuwo.cn/")
	req.Header.Set("cs", "00")
	req.Header.Set("Cookie", "kw_token=MusicTag")

	resp, err := k.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("酷我搜索请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 酷我返回的是单引号包起来的 JSON，标准库不认，先转成双引号。
	body = normalizeJSON(body)

	var data struct {
		AbsList []struct {
			MUSICRID string `json:"MUSICRID"` // "MUSIC_12345"
			NAME     string `json:"NAME"`
			ARTIST   string `json:"ARTIST"`
			ALBUM    string `json:"ALBUM"`
			AlbumID  string `json:"ALBUMID"`
			Duration string `json:"DURATION"` // 秒
			Pic      string `json:"web_albumpic_short"`
		} `json:"abslist"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析酷我响应失败: %w", err)
	}

	var results []SearchResult
	for _, s := range data.AbsList {
		musicID := strings.TrimPrefix(s.MUSICRID, "MUSIC_")
		durationMS := parseSeconds(s.Duration) * 1000
		coverURL := ""
		if s.Pic != "" {
			coverURL = "https://img1.kuwo.cn/star/albumCover/" + s.Pic
		}
		results = append(results, SearchResult{
			Source:     "kuwo",
			SourceID:   musicID,
			Title:      unescapeHTML(s.NAME),
			Artist:     unescapeHTML(s.ARTIST),
			Album:      unescapeHTML(s.ALBUM),
			AlbumID:    s.AlbumID,
			DurationMS: durationMS,
			CoverURL:   coverURL,
			LyricsURL:  fmt.Sprintf("https://m.kuwo.cn/newh5/singles/songinfoandlrc?musicId=%s", musicID),
		})
	}
	return results, nil
}

func (k *KuwoSource) GetLyrics(result *SearchResult) (string, string, error) {
	if result.LyricsURL == "" {
		return "", "", fmt.Errorf("无歌词 URL")
	}

	req, err := http.NewRequest("GET", result.LyricsURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])
	req.Header.Set("Referer", "https://www.kuwo.cn/")

	resp, err := k.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("获取歌词失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	var data struct {
		Data struct {
			Lrclist []struct {
				Time string `json:"time"`
				Line string `json:"lineLyric"`
			} `json:"lrclist"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return "", "", fmt.Errorf("解析歌词响应失败: %w", err)
	}

	// 没有歌词的曲目 data 是 null，返回空串而不是报错。
	if len(data.Data.Lrclist) == 0 {
		return "", "", nil
	}

	// 酷我把时间（秒）和歌词行分开返回，拼成标准 LRC。
	var b strings.Builder
	for _, line := range data.Data.Lrclist {
		sec, err := strconv.ParseFloat(line.Time, 64)
		if err != nil {
			continue
		}
		m := int(sec) / 60
		s := sec - float64(m*60)
		fmt.Fprintf(&b, "[%02d:%05.2f]%s\n", m, s, line.Line)
	}
	return b.String(), "", nil
}

func (k *KuwoSource) GetCoverURL(result *SearchResult) string {
	return result.CoverURL
}

// decodeBase64 安全解码 base64 字符串，失败时返回原文。
func decodeBase64(s string) string {
	if s == "" {
		return ""
	}
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(s)
		if err != nil {
			return s
		}
	}
	return string(decoded)
}

// normalizeJSON 把酷我的单引号 JSON 转成标准双引号形式。
// 它只出现在键和值两侧，不会和文本内容里的字符冲突到无法修复的程度。
func normalizeJSON(b []byte) []byte {
	return bytes.ReplaceAll(b, []byte("'"), []byte(`"`))
}

// parseSeconds 解析纯秒数，失败返回 0。
func parseSeconds(s string) int64 {
	var n int64
	for _, r := range s {
		if r < '0' || r > '9' {
			return n
		}
		n = n*10 + int64(r-'0')
	}
	return n
}

// unescapeHTML 还原酷我文本里的 &nbsp; 等实体。
func unescapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	return s
}
