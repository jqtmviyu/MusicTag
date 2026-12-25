package app

import "github.com/egoist/mygo/ui"

// choice 是设置里的一个枚举选项：Value 写进设置，Label 是中文原文，渲染时按当前语言翻译。
type choice[T comparable] struct {
	Value T
	Label string
}

// 设置页用到的枚举都集中在这里，标签与取值的映射只有一份。
var (
	appearanceChoices = []choice[string]{
		{"system", "跟随系统"},
		{"light", "浅色"},
		{"dark", "深色"},
	}
	languageChoices = []choice[string]{
		{"zh-CHS", "简体中文"},
		{"en", "English"},
	}
	id3VersionChoices = []choice[int]{
		{3, "ID3v2.3"},
		{4, "ID3v2.4"},
	}
	titleModeChoices = []choice[bool]{
		{false, "标题或文件名"},
		{true, "文件名"},
	}
	overwriteChoices = []choice[string]{
		{"SaveToTag", "覆盖"},
		{"Skip", "跳过"},
	}
	transFormatChoices = []choice[int]{
		{0, "仅原文"},
		{1, "两行"},
		{2, "同行"},
		{3, "仅译文"},
		{4, "交替"},
	}
	lyricFormatChoices = []choice[string]{
		{"SameAsSongFileName", "和歌曲文件名相同"},
		{"Artist_Title", "艺术家 - 标题"},
		{"Title_Artist", "标题 - 艺术家"},
	}
	lyricEncodingChoices = []choice[string]{
		{"UTF-8", "UTF-8"},
		{"UTF-16", "UTF-16"},
		{"GBK", "GBK"},
		{"GB18030", "GB18030"},
		{"GB2312", "GB2312"},
		{"BIG5", "BIG5"},
	}
)

// choiceIndex 返回值在选项表里的下标，未知值落到第一项。
func choiceIndex[T comparable](opts []choice[T], v T) int {
	for i, o := range opts {
		if o.Value == v {
			return i
		}
	}
	return 0
}

// hasChoice 报告值是否在选项表里，读取老设置时用来修正未知值。
func hasChoice[T comparable](opts []choice[T], v T) bool {
	for _, o := range opts {
		if o.Value == v {
			return true
		}
	}
	return false
}

// choiceLabels 返回翻译后的选项标签。
func choiceLabels[T comparable](opts []choice[T]) []string {
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = tr(o.Label)
	}
	return labels
}

// segmentedChoice 画分段选择并回写 target；变化时先跑 after 再保存设置。
func segmentedChoice[T comparable](a *app, c *ui.Context, target *T, opts []choice[T], after func()) bool {
	if len(opts) == 0 {
		return false
	}
	idx := choiceIndex(opts, *target)
	if !ui.Segmented(c, &idx, choiceLabels(opts)...).Changed() {
		return false
	}
	*target = opts[idx].Value
	if after != nil {
		after()
	}
	a.saveSet()
	return true
}

// selectChoice 画下拉选择并回写 target；变化时先跑 after 再保存设置。
func selectChoice[T comparable](a *app, c *ui.Context, target *T, opts []choice[T], width float32, after func()) bool {
	if len(opts) == 0 {
		return false
	}
	labels := choiceLabels(opts)
	cur := labels[choiceIndex(opts, *target)]
	if !ui.Select(c, &cur, labels).Width(width).Changed() {
		return false
	}
	for i, label := range labels {
		if label == cur {
			*target = opts[i].Value
			if after != nil {
				after()
			}
			a.saveSet()
			return true
		}
	}
	return false
}
