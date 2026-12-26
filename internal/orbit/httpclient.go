package orbit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// HTTPRequest is a single request of the built-in HTTP client.
type HTTPRequest struct {
	Method    string            `json:"method"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      string            `json:"body,omitempty"`
	TimeoutMs int               `json:"timeoutMs,omitempty"`
}

// HTTPResponse is the result of HTTPSend. Err is set when no response was
// received; a non-2xx status is still a successful HTTP exchange.
type HTTPResponse struct {
	Status     int               `json:"status"`
	StatusText string            `json:"statusText"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	DurationMs int64             `json:"durationMs"`
	Size       int               `json:"size"`
	Err        string            `json:"err,omitempty"`
}

const maxHTTPBody = 16 << 20 // 16 MiB response cap

var httpClient = &http.Client{Timeout: 30 * time.Second}

// HTTPSend performs req with net/http. It never panics and reports failures in
// HTTPResponse.Err so the UI can render them directly.
func HTTPSend(req HTTPRequest) HTTPResponse {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		return HTTPResponse{Err: "请输入 URL"}
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return HTTPResponse{Err: "无效的 URL（需要 http:// 或 https://）"}
	}
	var body io.Reader
	if req.Body != "" {
		body = bytes.NewBufferString(req.Body)
	}
	r, err := http.NewRequest(method, rawURL, body)
	if err != nil {
		return HTTPResponse{Err: err.Error()}
	}
	for k, v := range req.Headers {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		// Header names in net/http are canonicalised; setting the map entry
		// directly also supports Host and repeated-ish raw values per key.
		r.Header.Set(k, strings.TrimSpace(v))
	}
	timeout := httpClient.Timeout
	if req.TimeoutMs > 0 && req.TimeoutMs <= 300000 {
		timeout = time.Duration(req.TimeoutMs) * time.Millisecond
	}
	client := &http.Client{Timeout: timeout}
	start := time.Now()
	resp, err := client.Do(r)
	elapsed := time.Since(start).Milliseconds()
	if err != nil {
		return HTTPResponse{DurationMs: elapsed, Err: friendlyHTTPError(err)}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxHTTPBody+1))
	if err != nil {
		return HTTPResponse{Status: resp.StatusCode, StatusText: resp.Status, DurationMs: elapsed, Err: err.Error()}
	}
	truncated := false
	if len(data) > maxHTTPBody {
		data = data[:maxHTTPBody]
		truncated = true
	}
	headers := map[string]string{}
	for k, vals := range resp.Header {
		headers[k] = strings.Join(vals, ", ")
	}
	text := string(data)
	if truncated {
		text += "\n…（响应内容超过 16 MiB，已截断）"
	}
	// Render JSON responses pretty-printed when they are well-formed.
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "json") || looksLikeJSON(text) {
		if pretty := PrettyJSON(text); pretty != "" && !truncated {
			text = pretty
		}
	}
	return HTTPResponse{
		Status: resp.StatusCode, StatusText: resp.Status, Headers: headers,
		Body: text, DurationMs: elapsed, Size: len(data),
	}
}

func friendlyHTTPError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "请求超时"
	}
	msg := err.Error()
	if strings.Contains(strings.ToLower(msg), "timeout") || strings.Contains(strings.ToLower(msg), "deadline exceeded") {
		return "请求超时: " + msg
	}
	return msg
}

// PrettyJSON indents a JSON document; it returns "" when s is not JSON.
func PrettyJSON(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || (trimmed[0] != '{' && trimmed[0] != '[') {
		return ""
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(trimmed), "", "  "); err != nil {
		return ""
	}
	return buf.String()
}

func looksLikeJSON(s string) bool {
	t := strings.TrimSpace(s)
	return strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[")
}

// ParseHeaders parses lines of "Name: value" into a map. Blank lines and
// lines starting with # are ignored.
func ParseHeaders(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, ':')
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(line[idx+1:])
		if k != "" {
			out[k] = v
		}
	}
	return out
}

// FormatHeaders renders a response header map as sorted "Name: value" lines.
func FormatHeaders(h map[string]string) string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s: %s\n", k, h[k])
	}
	return b.String()
}
