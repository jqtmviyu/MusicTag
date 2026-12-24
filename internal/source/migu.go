package source

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// MiguSource 是咪咕音乐适配器。搜索和歌词都走网页/移动端的公开接口，
// 不需要 key；歌词是同目录下的文本文件，封面图把 .webp 换成 .jpg 取 JPEG。
type MiguSource struct {
	client  *http.Client
	baseURL string
}

func NewMigu() *MiguSource {
	return &MiguSource{
		client:  &http.Client{Timeout: 12 * time.Second},
		baseURL: "https://pd.musicapp.migu.cn",
	}
}

func (m *MiguSource) Name() string { return "migu" }

func (m *MiguSource) get(rawURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", commonHeaders()["User-Agent"])
	req.Header.Set("Referer", "https://music.migu.cn/")
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("咪咕音乐请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("咪咕音乐返回 HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// miguImageURL 选最大尺寸的封面并把 .webp 改成 .jpg：同一个资源路径下
// 换扩展名即可拿到 JPEG，嵌入封面兼容性比 webp 好。
func miguImageURL(items []miguImgItem) string {
	pick := ""
	for _, size := range []string{"03", "02", "01"} {
		for _, it := range items {
			if it.ImgSizeType == size && it.Img != "" {
				pick = it.Img
				break
			}
		}
		if pick != "" {
			break
		}
	}
	if pick == "" && len(items) > 0 {
		pick = items[0].Img
	}
	if pick == "" {
		return ""
	}
	if strings.HasPrefix(pick, "//") {
		pick = "https:" + pick
	}
	if strings.HasSuffix(pick, ".webp") {
		pick = strings.TrimSuffix(pick, ".webp") + ".jpg"
	}
	return pick
}

func miguAbsURL(raw string) string {
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	return raw
}

type miguImgItem struct {
	ImgSizeType string `json:"imgSizeType"`
	Img         string `json:"img"`
}

func (m *MiguSource) Search(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	searchSwitch := `{"song":1,"album":0,"singer":0,"tag":0,"playlist":0,"mv":0,"all":0}`
	params := url.Values{
		"isCorrect":    {"1"},
		"isCopyright":  {"1"},
		"searchSwitch": {searchSwitch},
		"pageNo":       {"1"},
		"pageSize":     {strconv.Itoa(limit)},
		"text":         {query},
	}
	rawURL := m.baseURL + "/MIGUM2.0/v1.0/content/search_all.do?" + params.Encode()
	body, err := m.get(rawURL)
	if err != nil {
		return nil, err
	}
	var data struct {
		Code           string `json:"code"`
		Info           string `json:"info"`
		SongResultData struct {
			Result []struct {
				ID          string `json:"id"`
				Name        string `json:"name"`
				CopyrightID string `json:"copyrightId"`
				Singers     []struct {
					Name string `json:"name"`
				} `json:"singers"`
				Albums []struct {
					Name string `json:"name"`
				} `json:"albums"`
				LyricURL string        `json:"lyricUrl"`
				TrcURL   string        `json:"trcUrl"`
				ImgItems []miguImgItem `json:"imgItems"`
			} `json:"result"`
		} `json:"songResultData"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析咪咕音乐响应失败: %w", err)
	}
	if data.Code != "" && data.Code != "000000" {
		return nil, fmt.Errorf("咪咕音乐搜索失败: %s %s", data.Code, data.Info)
	}
	out := make([]SearchResult, 0, len(data.SongResultData.Result))
	for _, r := range data.SongResultData.Result {
		if r.Name == "" {
			continue
		}
		artists := make([]string, 0, len(r.Singers))
		for _, s := range r.Singers {
			if s.Name != "" {
				artists = append(artists, s.Name)
			}
		}
		album := ""
		if len(r.Albums) > 0 {
			album = r.Albums[0].Name
		}
		id := r.CopyrightID
		if id == "" {
			id = r.ID
		}
		out = append(out, SearchResult{
			Source:    "migu",
			SourceID:  id,
			Title:     r.Name,
			Artist:    strings.Join(artists, "/"),
			Album:     album,
			CoverURL:  miguImageURL(r.ImgItems),
			LyricsURL: miguAbsURL(r.LyricURL),
			TransURL:  miguAbsURL(r.TrcURL),
		})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *MiguSource) GetLyrics(result *SearchResult) (string, string, error) {
	if result == nil || result.LyricsURL == "" {
		return "", "", fmt.Errorf("无歌词 URL")
	}
	body, err := m.get(result.LyricsURL)
	if err != nil {
		return "", "", err
	}
	lyrics := strings.TrimPrefix(string(body), "\uFEFF")
	trans := ""
	if result.TransURL != "" {
		if b, err := m.get(result.TransURL); err == nil {
			trans = strings.TrimPrefix(string(b), "\uFEFF")
		}
	}
	return lyrics, trans, nil
}

func (m *MiguSource) GetCoverURL(result *SearchResult) string {
	if result == nil {
		return ""
	}
	return result.CoverURL
}
