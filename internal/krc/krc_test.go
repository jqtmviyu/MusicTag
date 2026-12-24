package krc

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"strings"
	"testing"
)

// encode 按解密的反向流程造一段 KRC，用来验证 Decode 能还原。
func encode(t *testing.T, plain string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write([]byte(plain)); err != nil {
		t.Fatal(err)
	}
	zw.Close()
	data := buf.Bytes()
	for i := range data {
		data[i] ^= key[i%len(key)]
	}
	raw := append([]byte("krc1"), data...)
	return base64.StdEncoding.EncodeToString(raw)
}

func TestDecodeRoundTrip(t *testing.T) {
	plain := "[ti:测试]\n[1000,500]<0,100,0>Hello"
	b64 := encode(t, plain)
	got, err := Decode(b64)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("got %q want %q", got, plain)
	}
}

func TestDecodeRejectsBadHeader(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString([]byte("abcdxxxx"))
	if _, err := Decode(b64); err == nil {
		t.Fatal("非 krc1 头应该报错")
	}
}

func TestParseLines(t *testing.T) {
	text := "[ti:晴天]\n[1000,500]<0,100,0>故事<0,200,0>的小黄花\n[2500,500]<0,100,0>从<0,200,0>前从前\n"
	out := ParseLines(text)
	if !strings.Contains(out, "[00:01.00]故事的小黄花") {
		t.Fatalf("缺第一行: %q", out)
	}
	if !strings.Contains(out, "[00:02.50]从 前从前") && !strings.Contains(out, "[00:02.50]从前从前") {
		t.Fatalf("缺第二行: %q", out)
	}
	if strings.Contains(out, "[ti:") {
		t.Fatalf("头部标签没过滤: %q", out)
	}
}
