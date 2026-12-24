package tag

import (
	"encoding/binary"
	"io"
	"os"
)

// MP4HasVideo 报告 MP4 容器里是否有视频轨。
// 只沿 moov/trak/mdia/hdlr 读盒子头，不解码媒体数据。
func MP4HasVideo(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return mp4HasVideo(f, 0, fi.Size(), 0)
}

func mp4HasVideo(r io.ReaderAt, start, end int64, depth int) bool {
	if depth > 6 {
		return false
	}
	for off := start; off+8 <= end; {
		var hdr [8]byte
		if _, err := r.ReadAt(hdr[:], off); err != nil {
			return false
		}
		size := int64(binary.BigEndian.Uint32(hdr[:4]))
		typ := string(hdr[4:8])
		header := int64(8)
		switch size {
		case 0:
			size = end - off
		case 1:
			if off+16 > end {
				return false
			}
			var ext [8]byte
			if _, err := r.ReadAt(ext[:], off+8); err != nil {
				return false
			}
			size = int64(binary.BigEndian.Uint64(ext[:]))
			header = 16
		}
		if size < header || off+size > end {
			return false
		}
		payload := off + header
		payloadSize := size - header
		switch typ {
		case "moov", "trak", "mdia":
			if mp4HasVideo(r, payload, off+size, depth+1) {
				return true
			}
		case "hdlr":
			// hdlr 负载前 8 字节是版本/标志和预定义值，接着 4 字节是 handler_type。
			if payloadSize >= 12 {
				var b [12]byte
				if _, err := r.ReadAt(b[:], payload); err == nil && string(b[8:12]) == "vide" {
					return true
				}
			}
		}
		off += size
	}
	return false
}
