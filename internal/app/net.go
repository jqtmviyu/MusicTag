package app

import (
	"context"
	"io"
	"net/http"
	"os"
	"time"
)

// httpClient 是所有网络请求共用的客户端，带超时，避免批量匹配僵住。
var httpClient = &http.Client{Timeout: 15 * time.Second}

// fetch 下载一个 URL 的内容（封面等）。
func fetch(url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120 Safari/537.36")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errStatus(resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

type errStatus int

func (e errStatus) Error() string { return "HTTP " + itoa(int(e)) }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// readFile 读本地文件，封面和歌词导入都用。
func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
