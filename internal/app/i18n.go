package app

import (
	"strings"

	"music-tag/internal/filename"
)

// lang 是当前界面语言，只在主线程读写；view 每帧按它选文案。
type lang uint8

const (
	langZh lang = iota // 简体中文，界面默认
	langEn             // English
)

// curLang 由 ready 按设置初始化，设置页切换语言时改写。
var curLang = langZh

// isEn 报告当前界面语言是不是英文。
func isEn() bool { return curLang == langEn }

// tr 按当前语言翻译中文原文；英文没收录时退回中文，避免界面空白。
// 键就是代码里写的中文原文，对照表在 i18n_text.go。
func tr(zh string) string {
	if curLang == langEn {
		if en, ok := enText[zh]; ok && en != "" {
			return en
		}
	}
	return zh
}

// langTag 把界面语言转成 go-i18n 用的 BCP 47 标记。
func langTag(l lang) string {
	if l == langEn {
		return "en"
	}
	return "zh-Hans"
}

// parseLang 把设置里存的语言名解析成 lang；未知值按简体中文。
func parseLang(name string) lang {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "en", "en-us", "en-gb":
		return langEn
	}
	return langZh
}

// langName 把 lang 存回设置用的名字。
func langName(l lang) string {
	if l == langEn {
		return "en"
	}
	return "zh-CHS"
}

// fieldLabel 把文件名模板字段翻成当前语言的标签；未知字段显示「（无）」。
func fieldLabel(f filename.Field) string {
	return tr(f.Label())
}
