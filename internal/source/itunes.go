package source

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ITunesSource 是 iTunes Search API 适配器。返回 Apple 的曲目元数据与封面。
// 在中国区常返回 0 条，可用 Country 切换地区。
type ITunesSource struct {
	client  *http.Client
	country string
}

// NewITunes 建一个 iTunes 源，country 形如 "US"、"CN"。
func NewITunes(country string) *ITunesSource {
	if country == "" {
		country = "US"
	}
	return &ITunesSource{client: sharedClient, country: country}
}

func (i *ITunesSource) Name() string { return "itunes" }

func (i *ITunesSource) Search(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 30
	}
	params := url.Values{
		"term":    {query},
		"media":   {"music"},
		"entity":  {"song"},
		"limit":   {strconv.Itoa(limit)},
		"country": {i.country},
	}
	req, err := newRequest("GET", "https://itunes.apple.com/search?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	status, body, err := doRequest(i.client, req)
	if err != nil {
		return nil, fmt.Errorf("iTunes 搜索请求失败: %w", err)
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("iTunes 搜索 HTTP %d", status)
	}
	var data struct {
		Results []struct {
			TrackName       string `json:"trackName"`
			ArtistName      string `json:"artistName"`
			CollectionName  string `json:"collectionName"`
			TrackID         int64  `json:"trackId"`
			CollectionID    int64  `json:"collectionId"`
			TrackTimeMillis int64  `json:"trackTimeMillis"`
			ArtworkURL      string `json:"artworkUrl100"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("iTunes 结果解析失败: %w", err)
	}
	out := make([]SearchResult, 0, len(data.Results))
	for _, r := range data.Results {
		out = append(out, SearchResult{
			Source:     "itunes",
			SourceID:   strconv.FormatInt(r.TrackID, 10),
			Title:      r.TrackName,
			Artist:     r.ArtistName,
			Album:      r.CollectionName,
			AlbumID:    strconv.FormatInt(r.CollectionID, 10),
			DurationMS: r.TrackTimeMillis,
			CoverURL:   r.ArtworkURL,
		})
	}
	return out, nil
}

// GetLyrics iTunes 不提供歌词。
func (i *ITunesSource) GetLyrics(result *SearchResult) (string, string, error) {
	return "", "", nil
}

func (i *ITunesSource) GetCoverURL(result *SearchResult) string {
	// 搜索接口给的 artworkUrl100 是 100×100 缩略图，把尺寸段换成 800×800 取高清图。
	if result == nil || result.CoverURL == "" {
		return ""
	}
	if strings.Contains(result.CoverURL, "100x100bb") {
		return strings.Replace(result.CoverURL, "100x100bb", "800x800bb", 1)
	}
	return result.CoverURL
}
