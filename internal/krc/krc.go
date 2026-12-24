// Package krc 解密酷狗的 KRC 歌词：base64 → 去头部 → XOR → zlib。
// KRC 里混着 [id:..] 之类头部标签，解密后交给歌词处理流程统一清理。
package krc

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// key 是酷狗固定的 16 字节异或密钥。
var key = []byte{
	0x40, 0x47, 0x61, 0x77, 0x5e, 0x32, 0x74, 0x47,
	0x51, 0x36, 0x31, 0x2d, 0xce, 0xd2, 0x6e, 0x69,
}

// Decode 把一段 KRC（base64 文本）解成明文字符串。
func Decode(b64 string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return "", err
	}
	return DecodeBytes(raw)
}

// DecodeBytes 解密原始 KRC 字节。
// 开头的 "krc1" 头部长度固定 4 字节，之后才是 XOR + zlib 的内容。
func DecodeBytes(raw []byte) (string, error) {
	if len(raw) <= 4 {
		return "", errors.New("KRC 数据太短")
	}
	if string(raw[:4]) != "krc1" {
		return "", errors.New("不是 KRC 格式")
	}
	data := raw[4:]
	for i := range data {
		data[i] ^= key[i%len(key)]
	}
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	defer zr.Close()
	b, err := io.ReadAll(zr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ParseLines 从解密后的 KRC 文本里取出 [time,duration] 与歌词，拼成 LRC。
// KRC 的正文行形如 `[1234,500]<0,100,0>字<0,200,0>词`，这里转成标准 `[00:01.23]字词`。
func ParseLines(text string) string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		// 头部标签 [id:..] 等没有逗号，跳过。
		close := strings.Index(line, "]")
		if close < 0 {
			continue
		}
		tag := line[1:close]
		if !strings.Contains(tag, ",") {
			continue
		}
		var start int
		head := strings.SplitN(tag, ",", 2)[0]
		n, err := strconv.Atoi(strings.TrimSpace(head))
		if err != nil {
			continue
		}
		start = n
		body := line[close+1:]
		body = stripAngleTags(body)
		if strings.TrimSpace(body) == "" {
			continue
		}
		out = append(out, formatTimetag(start)+body)
	}
	return strings.Join(out, "\n")
}

// angleTag 匹配 KRC 行内的 <offset,duration,0> 逐字时间标记。
var angleTag = regexp.MustCompile(`<[^>]*>`)

func stripAngleTags(s string) string {
	return angleTag.ReplaceAllString(s, "")
}

// formatTimetag 把毫秒格式化成标准 LRC 的 [mm:ss.xx]。
func formatTimetag(ms int) string {
	if ms < 0 {
		ms = 0
	}
	min := ms / 60000
	sec := (ms % 60000) / 1000
	cs := (ms % 1000) / 10
	return fmt.Sprintf("[%02d:%02d.%02d]", min, sec, cs)
}
