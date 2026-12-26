package orbit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"v1.0.1", "1.0.0", 1},
		{"1.2", "1.2.0", 0},
		{"1.2.0", "1.10.0", -1},
		{"2.0.0-beta.1", "1.9.9", 1},
		{"v0.9", "v1", -1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%q,%q)=%d want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckUpdateAndDownload(t *testing.T) {
	payload := []byte("new binary contents")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/update.json":
			_ = json.NewEncoder(w).Encode(UpdateInfo{
				Version: "1.2.0", URL: srv.URL + "/orbit-new.exe", SHA256: hexSum, Asset: "orbit-new.exe",
			})
		case "/orbit-new.exe":
			_, _ = w.Write(payload)
		case "/bad.json":
			_ = json.NewEncoder(w).Encode(UpdateInfo{Version: "1.2.0", URL: srv.URL + "/orbit-new.exe", SHA256: "deadbeef"})
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	info, newer, err := CheckUpdate(context.Background(), "1.0.0", srv.URL+"/update.json")
	if err != nil || !newer || info.Version != "1.2.0" {
		t.Fatalf("CheckUpdate newer: %+v %v %v", info, newer, err)
	}
	if _, newer, err := CheckUpdate(context.Background(), "1.2.0", srv.URL+"/update.json"); err != nil || newer {
		t.Fatalf("CheckUpdate same should not be newer: %v %v", newer, err)
	}
	if _, _, err := CheckUpdate(context.Background(), "1.0.0", ""); err == nil {
		t.Fatal("empty manifest URL should error")
	}

	dir := t.TempDir()
	var lastDone int64
	path, err := DownloadUpdate(context.Background(), info, dir, func(done, total int64) { lastDone = done })
	if err != nil {
		t.Fatalf("DownloadUpdate: %v", err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != string(payload) || lastDone != int64(len(payload)) {
		t.Fatalf("downloaded = %q lastDone=%d", data, lastDone)
	}

	var bad UpdateInfo
	_, _, _ = CheckUpdate(context.Background(), "1.0.0", srv.URL+"/update.json")
	bad = info
	bad.SHA256 = "deadbeef"
	if _, err := DownloadUpdate(context.Background(), bad, dir, nil); err == nil {
		t.Fatal("expected checksum mismatch")
	}
}
