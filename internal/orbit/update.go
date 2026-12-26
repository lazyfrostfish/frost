package orbit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// UpdateInfo describes a published release, read from the JSON manifest at
// ORBIT_UPDATE_URL (or the URL passed to CheckUpdate).
type UpdateInfo struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256,omitempty"`
	Notes   string `json:"notes,omitempty"`
	Asset   string `json:"asset,omitempty"`
}

// CompareVersions compares two dotted semantic-ish versions. It ignores a
// leading "v" and any pre-release suffix; missing numeric parts are zero.
// Returns -1 if a < b, 0 if equal, 1 if a > b.
func CompareVersions(a, b string) int {
	pa := parseVersionParts(a)
	pb := parseVersionParts(b)
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

func parseVersionParts(v string) []int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v = v[:i]
	}
	segs := strings.Split(v, ".")
	out := make([]int, 0, len(segs))
	for _, seg := range segs {
		n, _ := strconv.Atoi(seg)
		out = append(out, n)
	}
	return out
}

// DefaultUpdateURL returns ORBIT_UPDATE_URL or "".
func DefaultUpdateURL() string { return strings.TrimSpace(os.Getenv("ORBIT_UPDATE_URL")) }

// CheckUpdate fetches the manifest and returns it when newer than current.
// ok is false when the current version is up to date.
func CheckUpdate(ctx context.Context, current, manifestURL string) (UpdateInfo, bool, error) {
	manifestURL = strings.TrimSpace(manifestURL)
	if manifestURL == "" {
		return UpdateInfo{}, false, fmt.Errorf("未配置更新地址（设置 ORBIT_UPDATE_URL）")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return UpdateInfo{}, false, err
	}
	req.Header.Set("User-Agent", "Orbit/"+current)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return UpdateInfo{}, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return UpdateInfo{}, false, fmt.Errorf("更新服务返回 HTTP %d", resp.StatusCode)
	}
	var info UpdateInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&info); err != nil {
		return UpdateInfo{}, false, fmt.Errorf("解析更新信息失败: %w", err)
	}
	if strings.TrimSpace(info.Version) == "" {
		return UpdateInfo{}, false, fmt.Errorf("更新信息缺少 version")
	}
	if CompareVersions(info.Version, current) <= 0 {
		return info, false, nil
	}
	return info, true, nil
}

// DownloadUpdate downloads info.URL to a temporary file next to the current
// executable, verifies sha256 when provided, and returns the temp file path.
// The caller decides when to swap the executable (typically on next launch).
func DownloadUpdate(ctx context.Context, info UpdateInfo, destDir string, progress func(done, total int64)) (string, error) {
	if strings.TrimSpace(info.URL) == "" {
		return "", fmt.Errorf("更新包缺少下载地址")
	}
	if destDir == "" {
		destDir = os.TempDir()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.URL, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}
	name := info.Asset
	if name == "" {
		name = filepath.Base(strings.Split(strings.Split(info.URL, "?")[0], "#")[0])
	}
	if name == "" || name == "." || name == "/" {
		name = "orbit-update"
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(destDir, "orbit-update-*"+filepath.Ext(name))
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			tmp.Close()
			os.Remove(tmpPath)
		}
	}()
	h := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, h), &progressReader{r: resp.Body, total: resp.ContentLength, fn: progress})
	if err != nil {
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if info.SHA256 != "" {
		sum := hex.EncodeToString(h.Sum(nil))
		if !strings.EqualFold(sum, strings.TrimSpace(info.SHA256)) {
			return "", fmt.Errorf("下载校验失败: sha256 不匹配 (%s)", sum)
		}
	}
	if resp.ContentLength > 0 && written != resp.ContentLength {
		return "", fmt.Errorf("下载不完整: %d/%d 字节", written, resp.ContentLength)
	}
	cleanup = false
	return tmpPath, nil
}

type progressReader struct {
	r     io.Reader
	total int64
	done  int64
	fn    func(done, total int64)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if p.fn != nil {
		p.fn(p.done, p.total)
	}
	return n, err
}
