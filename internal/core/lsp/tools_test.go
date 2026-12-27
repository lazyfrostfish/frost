package lsp

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// writeTestZip creates a zip archive containing files (name -> content).
func writeTestZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestToolsLookPathAndEnv(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ORBIT_TOOLS_DIR", root)
	if got := ToolsRoot(); got != root {
		t.Fatalf("ToolsRoot = %q, want %q", got, root)
	}
	bin := ToolsBinDir()
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "orbit-test-lsp"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	toolPath := filepath.Join(bin, name)
	if err := os.WriteFile(toolPath, []byte("fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := LookPath("orbit-test-lsp")
	if err != nil {
		t.Fatalf("LookPath: %v", err)
	}
	if !strings.EqualFold(got, toolPath) {
		t.Fatalf("LookPath = %q, want %q", got, toolPath)
	}
	env := envWithTools()
	found := false
	for _, kv := range env {
		if strings.HasPrefix(strings.ToUpper(kv), "PATH=") {
			found = true
			if !strings.Contains(kv, bin) {
				t.Fatalf("PATH does not contain tools bin %q: %q", bin, kv)
			}
		}
	}
	if !found {
		t.Fatal("envWithTools did not set PATH")
	}
}

func TestReleaseSpecsAndLangLookup(t *testing.T) {
	cases := []struct {
		lang string
		cmd  string
	}{
		{"dotenv", "phoxite-lsp"},
		{"java", "java-analyzer"},
		{"zig", "zls"},
		{"odin", "ols"},
		{"elixir", "elixir-ls"},
		{"helm-template", "helm_ls"},
		{"xml", "lemminx"},
		{"c", "clangd"},
	}
	for _, tc := range cases {
		cmd, ok := ReleaseInstallForLang(tc.lang)
		if !ok || cmd != tc.cmd {
			t.Fatalf("ReleaseInstallForLang(%q) = %q, %v; want %q", tc.lang, cmd, ok, tc.cmd)
		}
		if _, ok := releaseSpecFor(tc.cmd); !ok {
			t.Fatalf("releaseSpecFor(%q) not found", tc.cmd)
		}
	}
	if _, ok := ReleaseInstallForLang("go"); ok {
		t.Fatal("go should use its install command, not a release recipe")
	}
}

type testAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

func TestPickReleaseAssetGlob(t *testing.T) {
	rel := &githubRelease{TagName: "v1"}
	rel.Assets = []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	}{
		{Name: "clangd-windows-19.1.0.zip", BrowserDownloadURL: "http://x/1"},
		{Name: "clangd-linux-19.1.0.zip", BrowserDownloadURL: "http://x/2"},
	}
	name, url, err := pickReleaseAsset(rel, "clangd-windows-*.zip")
	if err != nil || name != "clangd-windows-19.1.0.zip" || url != "http://x/1" {
		t.Fatalf("pickReleaseAsset = %q %q %v", name, url, err)
	}
	if _, _, err := pickReleaseAsset(rel, "no-such-*.zip"); err == nil {
		t.Fatal("missing asset should error")
	}
}

// testInstallServer serves a fake GitHub release API and asset endpoint for
// installRelease tests.
func testInstallServer(t *testing.T, assetName string, asset []byte) *httptest.Server {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/tool/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v1.0.0",
				"assets": []map[string]string{{
					"name":                 assetName,
					"browser_download_url": server.URL + "/asset/" + assetName,
				}},
			})
		case "/asset/" + assetName:
			_, _ = w.Write(asset)
		default:
			http.NotFound(w, r)
		}
	}))
	return server
}

func useTestAPI(t *testing.T, base string) {
	t.Helper()
	old := githubAPIBase
	githubAPIBase = base
	t.Setenv("ORBIT_GITHUB_API", "")
	t.Cleanup(func() { githubAPIBase = old })
}

func TestInstallReleaseRawBinary(t *testing.T) {
	t.Setenv("ORBIT_TOOLS_DIR", t.TempDir())
	asset := "fake-lsp-binary"
	server := testInstallServer(t, asset, []byte("BINARY-CONTENT"))
	defer server.Close()
	useTestAPI(t, server.URL)

	spec := releaseSpec{
		repo:    "test/tool",
		command: "orbit-raw-lsp",
		raw:     true,
		asset:   func(goos, goarch string) string { return asset },
	}
	if err := installRelease(context.Background(), spec); err != nil {
		t.Fatalf("installRelease: %v", err)
	}
	p, err := LookPath("orbit-raw-lsp")
	if err != nil {
		t.Fatalf("LookPath: %v", err)
	}
	data, err := os.ReadFile(p)
	if err != nil || string(data) != "BINARY-CONTENT" {
		t.Fatalf("installed binary = %q, err=%v", string(data), err)
	}
}

func TestInstallReleaseZip(t *testing.T) {
	t.Setenv("ORBIT_TOOLS_DIR", t.TempDir())
	zipPath := filepath.Join(t.TempDir(), "tool.zip")
	exeName := "orbit-ziptool"
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}
	writeTestZip(t, zipPath, map[string]string{
		"orbit-ziptool-1.2/bin/" + exeName: "ZIP-BINARY",
		"orbit-ziptool-1.2/README.txt":     "readme",
	})
	zipData, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	server := testInstallServer(t, "orbit-ziptool-1.2.zip", zipData)
	defer server.Close()
	useTestAPI(t, server.URL)

	spec := releaseSpec{
		repo:    "test/tool",
		command: "orbit-ziptool",
		locate:  []string{"orbit-ziptool", "orbit-ziptool.exe"},
		asset:   func(goos, goarch string) string { return "orbit-ziptool-*.zip" },
	}
	if err := installRelease(context.Background(), spec); err != nil {
		t.Fatalf("installRelease: %v", err)
	}
	p, err := LookPath("orbit-ziptool")
	if err != nil {
		t.Fatalf("LookPath: %v", err)
	}
	data, err := os.ReadFile(p)
	if err != nil || string(data) != "ZIP-BINARY" {
		t.Fatalf("installed zip binary = %q err=%v", string(data), err)
	}
}
