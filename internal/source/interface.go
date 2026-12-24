package source

// SearchResult 是一次搜索返回的单条结果。
type SearchResult struct {
	Source      string // "netease", "qq", "kuwo"
	SourceID    string // 源内部 ID
	Title       string
	Artist      string
	Album       string
	AlbumID     string
	DurationMS  int64  // 毫秒
	AlbumArtURL string // 封面 URL
	LyricsURL   string // 歌词获取路径（如果有）
	TransURL    string // 翻译歌词地址（如果有）
	CoverURL    string // 封面图片 URL
}

// TrackDetails 是获取到的完整音轨信息（含歌词）。
type TrackDetails struct {
	SearchResult
	Lyrics    string // 原始 LRC 歌词
	Translate string // 翻译歌词（如果有）
}

// MusicSource 是音乐源适配器接口。
type MusicSource interface {
	Name() string
	Search(query string, limit int) ([]SearchResult, error)
	GetLyrics(result *SearchResult) (string, string, error) // 返回 (lyrics, translate, error)
	GetCoverURL(result *SearchResult) string
}

// CommonHeaders 是所有源共享的请求头。
func commonHeaders() map[string]string {
	return map[string]string{
		"User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}
