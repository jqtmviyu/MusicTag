package app

import "strings"

// textConv 返回一个逐字转换函数：toTraditional 为真时简转繁，否则繁转简。
// 只做单字替换，原版也是这么做的。
func textConv(toTraditional bool) func(string) string {
	table := tsMap
	if !toTraditional {
		table = stMap
	}
	return func(s string) string {
		if s == "" {
			return s
		}
		var b strings.Builder
		b.Grow(len(s))
		for _, r := range s {
			if to, ok := table[r]; ok {
				b.WriteRune(to)
			} else {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
}
