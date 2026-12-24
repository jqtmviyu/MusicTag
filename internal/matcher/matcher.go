package matcher

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"music-tag/internal/source"
	"music-tag/internal/tag"
)

// MatchResult 是一次匹配的结果。
type MatchResult struct {
	Result *source.SearchResult
	Score  float64 // 0-100，越高越好
	Reason string  // 评分理由
}

// MatchConfig 是匹配参数。
type MatchConfig struct {
	MaxDurationDiffSec float64 // 最大时长差（秒），默认 3
	TitleWeight        float64 // 标题相似度权重
	ArtistWeight       float64 // 艺术家相似度权重
	DurationWeight     float64 // 时长权重
}

// DefaultConfig 返回默认匹配参数。
func DefaultConfig() MatchConfig {
	return MatchConfig{
		MaxDurationDiffSec: 3,
		TitleWeight:        0.5,
		ArtistWeight:       0.3,
		DurationWeight:     0.2,
	}
}

// Match 将本地文件与搜索结果列表进行匹配打分，返回按分数降序排列的结果。
func Match(entry *tag.FileEntry, results []source.SearchResult, cfg MatchConfig) []MatchResult {
	var matches []MatchResult

	fileTitle := entry.Tags.Title
	fileArtist := entry.Tags.Artist
	fileDurationMS := int64(0)
	if entry.Props != nil {
		fileDurationMS = entry.Props.LengthMS
	}

	for i := range results {
		r := &results[i]
		score, reason := scoreMatch(fileTitle, fileArtist, fileDurationMS, r, cfg)
		matches = append(matches, MatchResult{
			Result: r,
			Score:  score,
			Reason: reason,
		})
	}

	// 按分数降序排序
	sortMatches(matches)
	return matches
}

// scoreMatch 计算单个搜索结果的匹配分数。
func scoreMatch(fileTitle, fileArtist string, fileDurationMS int64, r *source.SearchResult, cfg MatchConfig) (float64, string) {
	titleScore := similarity(normalize(fileTitle), normalize(r.Title))
	artistScore := artistSimilarity(fileArtist, r.Artist)

	// 时长评分
	durationScore := 0.0
	reason := ""
	if fileDurationMS > 0 && r.DurationMS > 0 {
		diffSec := math.Abs(float64(fileDurationMS-r.DurationMS) / 1000.0)
		if diffSec > cfg.MaxDurationDiffSec {
			// 超过阈值，时长分数为 0，但不过滤（可能时长数据不准确）
			durationScore = 0
			reason = fmt.Sprintf("时长差 %.1fs 超阈值", diffSec)
		} else {
			// 在阈值内，线性衰减：差 0 秒得满分，差阈值得 0 分
			durationScore = 1.0 - (diffSec / cfg.MaxDurationDiffSec)
			reason = fmt.Sprintf("时长差 %.1fs", diffSec)
		}
	} else {
		// 没有时长数据，跳过时长评分，重新分配权重
		total := cfg.TitleWeight + cfg.ArtistWeight
		titleScore *= cfg.TitleWeight / total
		artistScore *= cfg.ArtistWeight / total
		score := (titleScore + artistScore) * 100
		return score, "无时长数据，仅按标题+艺术家评分"
	}

	score := (titleScore*cfg.TitleWeight + artistScore*cfg.ArtistWeight + durationScore*cfg.DurationWeight) * 100
	return score, reason
}

// similarity 计算两个字符串的相似度（0-1）。
// 使用混合算法：先检查包含关系，再用 Levenshtein 距离。
func similarity(a, b string) float64 {
	if a == "" && b == "" {
		return 1.0
	}
	if a == "" || b == "" {
		return 0.0
	}
	if a == b {
		return 1.0
	}

	// 包含关系加分
	if strings.Contains(a, b) || strings.Contains(b, a) {
		shorter := float64(min(len(a), len(b)))
		longer := float64(max(len(a), len(b)))
		return 0.7 + 0.3*(shorter/longer)
	}

	// Levenshtein 距离。短中文串里编辑距离会虚高（「周杰伦」和「蔡依林」
	// 字全不同却只得 0.67），所以再乘一个字符集合重合率把它压下来。
	dist := levenshtein(a, b)
	maxLen := max(len([]rune(a)), len([]rune(b)))
	if maxLen == 0 {
		return 1.0
	}
	base := 1.0 - float64(dist)/float64(maxLen)
	return base * bigramOverlap(a, b)
}

// bigramOverlap 是两个字符串有序相邻字符对的重合率（Dice 系数）。
// 字全不同时接近 0，一字之差时明显下降，能区分人名。
func bigramOverlap(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra) < 2 || len(rb) < 2 {
		// 单字没法组 bigram，退化为是否相等。
		if a == b {
			return 1
		}
		return 0
	}
	count := map[[2]rune]int{}
	for i := 0; i+1 < len(ra); i++ {
		count[[2]rune{ra[i], ra[i+1]}]++
	}
	shared := 0
	for i := 0; i+1 < len(rb); i++ {
		p := [2]rune{rb[i], rb[i+1]}
		if count[p] > 0 {
			count[p]--
			shared++
		}
	}
	total := len(ra) - 1 + len(rb) - 1
	return 2 * float64(shared) / float64(total)
}

// artistSimilarity 比较歌手。本地可能是单个歌手，源结果常是多人用 / 连接，
// 取「本地歌手与该结果任一歌手」的最相似值，避免整串比较把正确结果压下去。
func artistSimilarity(local, remote string) float64 {
	l := normalize(local)
	if l == "" {
		return 0
	}
	best := 0.0
	for _, part := range strings.FieldsFunc(remote, func(r rune) bool {
		return r == '/' || r == '&' || r == ',' || r == '、'
	}) {
		if s := similarity(l, normalize(part)); s > best {
			best = s
		}
	}
	if best == 0 {
		return similarity(l, normalize(remote))
	}
	return best
}

// normalize 归一化字符串以便比较：小写、去标点、去空格。
func normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// levenshtein 计算编辑距离。
func levenshtein(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la := len(ra)
	lb := len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			curr[j] = min(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}

// sortMatches 按分数降序排序。
func sortMatches(m []MatchResult) {
	for i := 1; i < len(m); i++ {
		for j := i; j > 0 && m[j].Score > m[j-1].Score; j-- {
			m[j], m[j-1] = m[j-1], m[j]
		}
	}
}

func min(a ...int) int {
	r := a[0]
	for _, v := range a[1:] {
		if v < r {
			r = v
		}
	}
	return r
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
