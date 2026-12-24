package lyrics

import (
	"strings"
	"testing"
)

// 头部标签和空行要按默认选项清掉，时间轴保留。
func TestProcessStripsHeadersAndBlanks(t *testing.T) {
	raw := "[ti:晴天]\n[ar:周杰伦]\n\n[00:00.00]故事的小黄花\n\n[00:04.00]从出生那年就飘着\n"
	out := Process(raw, "", DefaultOptions())
	if strings.Contains(out, "[ti:") || strings.Contains(out, "[ar:") {
		t.Errorf("头部标签没删掉: %q", out)
	}
	if strings.Contains(out, "\n\n") {
		t.Errorf("空行没删掉: %q", out)
	}
	if !strings.Contains(out, "[00:00.00]故事的小黄花") {
		t.Errorf("时间轴丢了: %q", out)
	}
}

// 三种翻译格式都应产出预期的行结构。
func TestTranslationFormats(t *testing.T) {
	orig := "[00:01.00]I love you\n[00:02.00]Goodbye\n"
	trans := "[00:01.00]我爱你\n[00:02.00]再见\n"

	two := Process(orig, trans, Options{MergeTranslation: true, TranslationFormat: FormatTwoLines})
	if !strings.Contains(two, "[00:01.00]I love you\n[00:01.00]我爱你") {
		t.Errorf("两行格式错: %q", two)
	}

	inline := Process(orig, trans, Options{MergeTranslation: true, TranslationFormat: FormatInline, Connector: "|"})
	if !strings.Contains(inline, "I love you|我爱你") {
		t.Errorf("同行格式错: %q", inline)
	}

	only := Process(orig, trans, Options{MergeTranslation: true, TranslationFormat: FormatTranslatedOnly})
	if strings.Contains(only, "I love you") || !strings.Contains(only, "我爱你") {
		t.Errorf("仅译文格式错: %q", only)
	}

	inter := Process(orig, trans, Options{MergeTranslation: true, TranslationFormat: FormatInterleave})
	if !strings.Contains(inter, "[00:01.00]I love you") || !strings.Contains(inter, "[00:01.00]我爱你") {
		t.Errorf("交替格式错: %q", inter)
	}
}

// 时间轴三位毫秒要压成两位，分钟补零。
func TestReformatTimetag(t *testing.T) {
	got := ReformatTimetag("[1:5.123]a\n[12:34.5]b\n")
	if !strings.Contains(got, "[01:05.12]a") || !strings.Contains(got, "[12:34.50]b") {
		t.Fatalf("ReformatTimetag = %q", got)
	}
}

// 去时间轴只留文字。
func TestRemoveTimetag(t *testing.T) {
	got := RemoveTimetag("[00:01.00]第一行\n[00:02.00]第二行\n")
	if got != "第一行\n第二行" {
		t.Fatalf("RemoveTimetag = %q", got)
	}
}

// 平移时间轴，负数归零。
func TestAdjustTimetag(t *testing.T) {
	got := AdjustTimetag("[00:01.00]a\n[00:00.50]b\n", -700)
	if !strings.Contains(got, "[00:00.30]a") || !strings.Contains(got, "[00:00.00]b") {
		t.Fatalf("AdjustTimetag = %q", got)
	}
}

// 纯音乐按标题跳过。
func TestProcessTitleSkipsInstrumental(t *testing.T) {
	if out := ProcessTitle("[00:01.00]la\n", "", "晴天（伴奏）", DefaultOptions()); out != "" {
		t.Errorf("纯音乐没跳过: %q", out)
	}
}
