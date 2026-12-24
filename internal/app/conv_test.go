package app

import "testing"

// 简转繁、繁转简各查几个常见字。
func TestTextConv(t *testing.T) {
	toT := textConv(true)
	if got := toT("听海"); got != "聽海" {
		t.Errorf("简转繁 听→聽 失败: %q", got)
	}
	toS := textConv(false)
	if got := toS("聽海"); got != "听海" {
		t.Errorf("繁转简 聽→听 失败: %q", got)
	}
}

// 英文和数字应原样保留。
func TestTextConvKeepsASCII(t *testing.T) {
	if got := textConv(true)("abc123 - x"); got != "abc123 - x" {
		t.Errorf("ASCII 被改动: %q", got)
	}
}
