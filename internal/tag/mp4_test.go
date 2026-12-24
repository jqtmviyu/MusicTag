package tag

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func box(typ string, payload []byte) []byte {
	b := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(b[:4], uint32(len(b)))
	copy(b[4:8], typ)
	copy(b[8:], payload)
	return b
}

func hdlr(handler string) []byte {
	payload := make([]byte, 12)
	copy(payload[8:12], handler)
	return box("hdlr", payload)
}

// 构造最小 MP4 文件：moov/trak/mdia/hdlr 的 handler 决定有没有视频轨。
func TestMP4HasVideo(t *testing.T) {
	moovWith := func(handler string) []byte {
		var buf bytes.Buffer
		buf.Write(box("ftyp", []byte("M4A isom")))
		buf.Write(box("moov", box("trak", box("mdia", hdlr(handler)))))
		return buf.Bytes()
	}
	data := moovWith("vide")
	if !mp4HasVideo(bytes.NewReader(data), 0, int64(len(data)), 0) {
		t.Fatal("video handler not detected")
	}
	data = moovWith("soun")
	if mp4HasVideo(bytes.NewReader(data), 0, int64(len(data)), 0) {
		t.Fatal("audio handler misread as video")
	}
}
