package app

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"strings"

	_ "image/gif"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"

	"music-tag/internal/tag"
)

// coverInfo 是左栏封面下方显示的元信息：格式、像素尺寸、体积。
type coverInfo struct {
	valid bool
	mime  string
	w, h  int
	bytes int
}

// coverTypes 是与原版右键「封面类型」一致的全部 ID3 APIC 图片类型，
// 顺序照原版菜单：Other 在最前，Publisher Logo 在最后。
var coverTypes = []string{
	"Other", "File Icon", "Other File Icon", "Front Cover", "Back Cover",
	"Leaflet Page", "Media", "Lead Artist", "Artist", "Conductor",
	"Band", "Composer", "Lyricist", "Recording Location", "During Recording",
	"During Performance", "Movie Screen Capture", "Coloured Fish", "Illustration",
	"Band Logo", "Publisher Logo",
}

// setCoverType 把当前封面改成指定类型，类型写回文件的第一张图片。
// 文件里还没有封面时只记住选择，等下次「添加封面」时用。
func (a *app) setCoverType(kind string) {
	a.coverType = kind
	i := a.currentEntryIndex()
	if i < 0 {
		return
	}
	e := a.lib.entry(i)
	if e == nil || e.Cover == nil || (!e.Cover.HasCover && len(e.Cover.Data) == 0) {
		a.notify(fmt.Sprintf(tr("已选择封面类型：%s"), kind))
		return
	}
	data, err := a.coverData(e)
	if err != nil || len(data) == 0 {
		a.notify(tr("读取封面失败"))
		return
	}
	path := e.Path
	go func() {
		err := tag.WriteCoverTyped(path, data, 0, kind)
		a.update(func() {
			if err != nil {
				a.notify(tr("写入封面类型失败: ") + err.Error())
				return
			}
			if cur := a.lib.byPath(path); cur != nil && cur.Cover != nil {
				cur.Cover.Type = kind
			}
			a.lib.invalidateEntries()
			a.notify(fmt.Sprintf(tr("封面类型已改为 %s"), kind))
			a.redraw()
		})
	}()
}

// coverExt 按 MIME 或文件头选导出封面的扩展名。
func coverExt(mime string, data []byte) string {
	if mime == "" && len(data) > 0 {
		mime = http.DetectContentType(data)
	}
	switch mime {
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/bmp":
		return ".bmp"
	default:
		return ".jpg"
	}
}

// coverData 返回条目的封面字节。扫描时为了省内存不读图，
// 这里在用户真正操作封面时按需从文件读一次并缓存回条目。
func (a *app) coverData(e *tag.FileEntry) ([]byte, error) {
	if e == nil || e.Cover == nil {
		return nil, nil
	}
	if len(e.Cover.Data) > 0 {
		return e.Cover.Data, nil
	}
	if !e.Cover.HasCover {
		return nil, nil
	}
	data, err := tag.ReadCoverData(e.Path)
	if err != nil || len(data) == 0 {
		return nil, err
	}
	e.Cover.Data = data
	if e.Cover.MimeType == "" || e.Cover.MimeType == "application/octet-stream" {
		e.Cover.MimeType = http.DetectContentType(data)
	}
	return data, nil
}

// coverReady 报告当前封面的位图和元信息是否已经处理过。
// 以 CoverArt 指针为凭：条目被重新读取后指针会换掉，缓存自然失效。
func (a *app) coverReady(e *tag.FileEntry) bool {
	return e != nil && e.Cover != nil && a.coverCacheSrc == e.Cover && a.coverCachePath == e.Path
}

// requestCover 为选中条目在后台读封面、解码成缩略位图并算好元信息。
// 读盘和 JPEG 解码都不在主线程做，切歌时界面不会卡一下。
func (a *app) requestCover(e *tag.FileEntry) {
	if e == nil || e.Cover == nil || (!e.Cover.HasCover && len(e.Cover.Data) == 0) {
		return
	}
	if a.coverReady(e) {
		return
	}
	if a.coverJobs[e.Cover] {
		return
	}
	if a.coverJobs == nil {
		a.coverJobs = map[*tag.CoverArt]bool{}
	}
	cover := e.Cover
	path := e.Path
	a.coverJobs[cover] = true
	go func() {
		data, err := a.readCover(path, cover)
		if err != nil || len(data) == 0 {
			a.update(func() {
				delete(a.coverJobs, cover)
			})
			return
		}
		info := coverInfo{valid: true, mime: http.DetectContentType(data), bytes: len(data)}
		if cfg, _, cerr := image.DecodeConfig(bytes.NewReader(data)); cerr == nil {
			info.w, info.h = cfg.Width, cfg.Height
		}
		bm, _ := ui.DecodeBitmapScaled(data, 280)
		a.update(func() {
			delete(a.coverJobs, cover)
			cur := a.lib.byPath(path)
			if cur == nil || cur.Cover != cover {
				return
			}
			if a.lib.currentPath() != path {
				return
			}
			a.coverCache = bm
			a.coverCacheSrc = cover
			a.coverCachePath = path
			a.coverInfo = info
			a.redraw()
		})
	}()
}

// readCover 优先用条目里已带的数据，否则从文件读。
func (a *app) readCover(path string, cover *tag.CoverArt) ([]byte, error) {
	if len(cover.Data) > 0 {
		return cover.Data, nil
	}
	return tag.ReadCoverData(path)
}

// resizeCover 把当前封面缩放到设置里指定的分辨率边长再写回。
// 目标为 0 时提示先去设置里填写。
func (a *app) resizeCover() {
	i := a.currentEntryIndex()
	if i < 0 {
		return
	}
	e := a.lib.entry(i)
	data, err := a.coverData(e)
	if err != nil || len(data) == 0 {
		a.notify(tr("没有封面"))
		return
	}
	target := a.set.PictureResolutionMin
	if target <= 0 {
		a.notify(tr("请先在设置里填写目标分辨率"))
		return
	}
	resized, err := resizeImage(data, target)
	if err != nil {
		a.notify(tr("缩放失败: ") + err.Error())
		return
	}
	path := e.Path
	// 缩放只换图片数据，原封面的类型和描述保持不变。
	kind := coverTypeLabel(e)
	go func() {
		err := tag.WriteCoverTyped(path, resized, 0, kind)
		a.update(func() {
			if err != nil {
				a.notify(tr("写入封面失败: ") + err.Error())
				return
			}
			if cur := a.lib.byPath(path); cur != nil {
				cur.Cover = &tag.CoverArt{Data: resized, HasCover: true, MimeType: http.DetectContentType(resized), Type: kind, Count: 1}
			}
			a.lib.invalidateEntries()
			a.notify(fmt.Sprintf(tr("封面已缩放到 %dpx"), target))
			a.redraw()
		})
	}()
}

// resizeImage 把图片缩放到指定边长，按原格式编码。
func resizeImage(data []byte, size int) ([]byte, error) {
	src, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	var buf bytes.Buffer
	switch format {
	case "png":
		err = png.Encode(&buf, dst)
	default:
		err = jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90})
	}
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// formatBytes 把字节数格式化成状态栏用的 KB/MB/GB。
func formatBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2fGB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.2fMB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.2fKB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}

// formatClock 把毫秒格式化成状态栏的 hh:mm:ss，小时可以超过 24。
func formatClock(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	s := ms / 1000
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s%3600)/60, s%60)
}

// mimeShort 返回封面元信息第一行的简短格式名。
func mimeShort(e *tag.FileEntry) string {
	mime := ""
	if e != nil && e.Cover != nil {
		mime = e.Cover.MimeType
	}
	if mime == "" || mime == "application/octet-stream" {
		return ""
	}
	return strings.TrimSpace(mime)
}
