package source

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// 所有源共用一个带超时的客户端，复用连接并避免某个请求无限等下去。
var sharedClient = &http.Client{Timeout: 15 * time.Second}

// maxResponseBytes 限制单次响应体大小，防止异常响应把内存撑爆。
const maxResponseBytes = 8 << 20

const browserUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

// doRequest 用指定客户端发请求，返回状态码和最多 8 MB 的响应体。
func doRequest(client *http.Client, req *http.Request) (int, []byte, error) {
	if client == nil {
		client = sharedClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, body, nil
}

// newRequest 建一个带默认 User-Agent 的请求，headers 逐对覆盖或追加。
func newRequest(method, rawURL string, body io.Reader, headers ...[2]string) (*http.Request, error) {
	req, err := http.NewRequest(method, rawURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browserUserAgent)
	for _, h := range headers {
		req.Header.Set(h[0], h[1])
	}
	return req, nil
}

// Fetch 下载一个 URL 的内容，复用共享客户端并限制响应体大小，非 2xx 返回状态错误。
func Fetch(rawURL string) ([]byte, error) {
	req, err := newRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	status, body, err := doRequest(sharedClient, req)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("HTTP %d", status)
	}
	return body, nil
}
