package app

import "github.com/egoist/mygo/ui"

// 工具栏图标用内联 SVG 画，走主题文字色，深浅色模式自动适配。
func makeIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	iconAddFile  = makeIcon(`<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5"/><path d="M12 12v6"/><path d="M9 15h6"/>`)
	iconAddDir   = makeIcon(`<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M12 11v6"/><path d="M9 14h6"/>`)
	iconSave     = makeIcon(`<path d="M5 3h11l3 3v13a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M8 3v6h8V3"/><path d="M7 21v-7h10v7"/>`)
	iconSaveAll  = makeIcon(`<path d="M8 3h10l3 3v11a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M10 3v5h6V3"/><path d="M3 7v12a2 2 0 0 0 2 2h11"/>`)
	iconTrash    = makeIcon(`<path d="M4 7h16"/><path d="M9 7V4h6v3"/><path d="M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12"/><path d="M10 11v6"/><path d="M14 11v6"/>`)
	iconRefresh  = makeIcon(`<path d="M20 12a8 8 0 0 1-14 5"/><path d="M4 12a8 8 0 0 1 14-5"/><path d="M18 3v4h-4"/><path d="M6 21v-4h4"/>`)
	iconSearch   = makeIcon(`<circle cx="11" cy="11" r="7"/><path d="M21 21l-4.3-4.3"/>`)
	iconCloud    = makeIcon(`<path d="M12 13v7"/><path d="M9 17l3 3 3-3"/><path d="M6 17a4 4 0 0 1 .5-8 5.5 5.5 0 0 1 10.7 1.2A3.5 3.5 0 0 1 17 17"/>`)
	iconBatch    = makeIcon(`<path d="M4 6h12"/><path d="M4 12h8"/><path d="M4 18h8"/><path d="M17 12l1.3 3.2L21.5 16.5l-3.2 1.3L17 21l-1.3-3.2L12.5 16.5l3.2-1.3z"/>`)
	iconMusic    = makeIcon(`<path d="M9 18V5l10-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="16" cy="16" r="3"/>`)
	iconImage    = makeIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="M21 16l-5-5-8 8"/>`)
	iconFileText = makeIcon(`<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5"/><path d="M9 13h6"/><path d="M9 17h4"/>`)
	iconUndo     = makeIcon(`<path d="M9 14L4 9l5-5"/><path d="M4 9h10a6 6 0 0 1 0 12h-3"/>`)
	// 还原未保存修改：和「撤销上次保存」的弯箭头区分开，用带叉的回转箭头。
	iconRevert    = makeIcon(`<path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v5h5"/><path d="M9.5 9.5l5 5"/><path d="M14.5 9.5l-5 5"/>`)
	iconGear      = makeIcon(`<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.9l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.9-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.9.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.9 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.9l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.9.3h.1a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.9-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.9v.1a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>`)
	iconFolder    = makeIcon(`<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v1H3z"/><path d="M3 10h18l-2 8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`)
	iconEdit      = makeIcon(`<path d="M4 20h4L19 9l-4-4L4 16z"/><path d="M14 6l4 4"/>`)
	iconDownLyric = makeIcon(`<path d="M9 17V5l10-2v11"/><circle cx="6" cy="17" r="3"/><circle cx="16" cy="14" r="3"/><path d="M19 13v5"/><path d="M17 16l2 2 2-2"/>`)
	iconDownCover = makeIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="M21 15l-4-4-7 7"/><path d="M17 18v3"/><path d="M15 19l2 2 2-2"/>`)
	iconPlay      = makeIcon(`<path d="M7 4l13 8-13 8z"/>`)
)
