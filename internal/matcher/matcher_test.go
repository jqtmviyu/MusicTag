package matcher

import "testing"

// 多人歌手的结果里，本地单个歌手应对上其中一个，不该被整串比较压低。
func TestArtistSimilaritySplitsRemote(t *testing.T) {
	if got := artistSimilarity("周杰伦", "蔡依林/周杰伦"); got < 0.99 {
		t.Fatalf("artist in a duet = %.3f, want ~1", got)
	}
	if got := artistSimilarity("周杰伦", "蔡依林"); got > 0.5 {
		t.Fatalf("wrong artist = %.3f", got)
	}
}

// 标题相同、歌手上也对得上的结果要排在标题相近但歌手不同的前面。
func TestTitleExactBeatsFuzzy(t *testing.T) {
	exact := similarity(normalize("晴天"), normalize("晴天"))
	fuzzy := similarity(normalize("晴天"), normalize("晴天 (女声版)"))
	if !(exact > fuzzy) {
		t.Fatalf("exact %.3f not above fuzzy %.3f", exact, fuzzy)
	}
}
