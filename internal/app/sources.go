package app

import (
	"strings"

	"music-tag/internal/source"
)

// 原版 SOURCE 枚举的编号。这里保留全部编号，
// 有实现的接适配器，没有实现的在设置界面标成"未实现"。
const (
	SrcMusic163   = 0
	SrcQQ         = 1
	SrcXiami      = 2
	SrcKugou      = 3
	SrcMiniLyrics = 4
	SrcITunes     = 5
	SrcLastfm     = 6
	SrcBrainz     = 7
	SrcVgmdb      = 8
	SrcKuwo       = 9
	SrcLrclib     = 10 // 原版枚举没有，新增的公开歌词库
	SrcMigu       = 11 // 原版枚举没有，新增的咪咕音乐
)

// sourceNameBySrc 把原版编号映射到适配器名；没有适配器的编号不出现在此处。
var sourceNameBySrc = map[int]string{
	SrcMusic163: "netease",
	SrcQQ:       "qq",
	SrcKugou:    "kugou",
	SrcITunes:   "itunes",
	SrcBrainz:   "brainz",
	SrcKuwo:     "kuwo",
	SrcLrclib:   "lrclib",
	SrcMigu:     "migu",
}

// sourceLabelBySrc 是设置界面里显示的名字，照原版叫法；显示时再按语言翻译。
var sourceLabelBySrc = map[int]string{
	SrcMusic163:   "网易云音乐",
	SrcQQ:         "QQ 音乐",
	SrcXiami:      "虾米音乐（已停服）",
	SrcKugou:      "酷狗音乐",
	SrcMiniLyrics: "MiniLyrics",
	SrcITunes:     "iTunes",
	SrcLastfm:     "Last.fm",
	SrcBrainz:     "MusicBrainz",
	SrcVgmdb:      "VGMdb",
	SrcKuwo:       "酷我音乐",
	SrcLrclib:     "LRCLIB（歌词库）",
	SrcMigu:       "咪咕音乐",
}

// sourceLabel 返回某个源在当前语言下的显示名。
func sourceLabel(src int) string {
	return tr(sourceLabelBySrc[src])
}

// newSourceRegistry 建适配器表。只放真正能用的源。
// iTunes 的地区由调用方在设置里改，这里给默认 US。
func newSourceRegistry(itunesCountry string) map[string]source.MusicSource {
	return map[string]source.MusicSource{
		"netease": source.NewNetease(),
		"qq":      source.NewQQ(),
		"kugou":   source.NewKugou(),
		"itunes":  source.NewITunes(itunesCountry),
		"brainz":  source.NewBrainz(),
		"kuwo":    source.NewKuwo(),
		"lrclib":  source.NewLrclib(),
		"migu":    source.NewMigu(),
	}
}

// setItunesCountry 更新 iTunes 商店地区，重建对应适配器并保存设置。
func (a *app) setItunesCountry(country string) {
	country = strings.ToUpper(strings.TrimSpace(country))
	if country == "" {
		country = "US"
	}
	a.set.ItunesCountry = country
	a.srcs["itunes"] = source.NewITunes(country)
	a.saveSet()
}

// implementedSource 报告某个原版编号是否有可用适配器。
func implementedSource(src int) bool {
	_, ok := sourceNameBySrc[src]
	return ok
}
