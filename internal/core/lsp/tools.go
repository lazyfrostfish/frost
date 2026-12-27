package lsp

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"orbit/internal/lang"
)

// ToolsRoot is Orbit's private directory for language servers downloaded
// directly from GitHub releases (the servers that have no package-manager
// install command). It defaults to <user config>/Orbit/tools and can be
// overridden with ORBIT_TOOLS_DIR.
func ToolsRoot() string {
	if v := strings.TrimSpace(os.Getenv("ORBIT_TOOLS_DIR")); v != "" {
		return v
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "Orbit", "tools")
}

// ToolsBinDir is the directory holding shims/executables of tools installed
// into the private tool directory. It is prepended to PATH for language
// server processes and checked by LookPath.
func ToolsBinDir() string {
	return filepath.Join(ToolsRoot(), "bin")
}

// LookPath resolves a language-server command like exec.LookPath, but also
// searches Orbit's private tools bin directory first so servers installed
// from GitHub releases are detected and launched.
func LookPath(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", exec.ErrNotFound
	}
	if strings.ContainsAny(name, `/\`) {
		return exec.LookPath(name)
	}
	bin := ToolsBinDir()
	cands := []string{name}
	if runtime.GOOS == "windows" {
		lower := strings.ToLower(name)
		cands = nil
		if strings.HasSuffix(lower, ".exe") || strings.HasSuffix(lower, ".cmd") || strings.HasSuffix(lower, ".bat") {
			cands = append(cands, name)
		} else {
			cands = append(cands, name+".exe", name+".cmd", name+".bat", name)
		}
	}
	for _, c := range cands {
		p := filepath.Join(bin, c)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return exec.LookPath(name)
}

// envWithTools returns the process environment with Orbit's tools bin
// directory prepended to PATH, so a server's child processes (and wrappers)
// resolve installed servers too.
func envWithTools() []string {
	env := os.Environ()
	sep := string(os.PathListSeparator)
	add := ToolsBinDir()
	out := make([]string, 0, len(env)+1)
	foundPath := false
	for _, kv := range env {
		eq := strings.IndexByte(kv, '=')
		if eq < 0 {
			out = append(out, kv)
			continue
		}
		key := kv[:eq]
		if strings.EqualFold(key, "PATH") {
			out = append(out, key+"="+add+sep+kv[eq+1:])
			foundPath = true
			continue
		}
		out = append(out, kv)
	}
	if !foundPath {
		out = append(out, "PATH="+add)
	}
	return out
}

// releaseSpec describes how to install one tool from a GitHub release.
type releaseSpec struct {
	repo    string
	tag     string // empty = latest release
	command string // installed command name
	// asset returns an asset name or glob for the given platform.
	asset func(goos, goarch string) string
	// locate lists file basenames or globs (case-insensitive) of the
	// executable/script to install from the extracted archive. Empty means
	// the command name itself.
	locate []string
	// raw marks a release asset that is the executable itself (no archive).
	raw bool
}

// releaseSpecFor returns the GitHub release install recipe for a server
// command, or false when no recipe exists (it may still have a shell
// install command from the embedded language table).
func releaseSpecFor(cmd string) (releaseSpec, bool) {
	switch strings.ToLower(strings.TrimSpace(cmd)) {
	case "phoxite-lsp":
		return releaseSpec{
			repo: "samehelhawary/phoxite", command: "phoxite-lsp", raw: true,
			asset: func(goos, goarch string) string {
				arch := "x86_64"
				if goarch == "arm64" {
					arch = "aarch64"
				}
				switch goos {
				case "windows":
					return "phoxite-lsp-" + arch + "-pc-windows-msvc.exe"
				case "darwin":
					return "phoxite-lsp-" + arch + "-apple-darwin"
				default:
					return "phoxite-lsp-" + arch + "-unknown-linux-gnu"
				}
			},
		}, true
	case "clangd":
		return releaseSpec{
			repo: "clangd/clangd", command: "clangd",
			locate: []string{"clangd", "clangd.exe"},
			asset: func(goos, goarch string) string {
				switch goos {
				case "windows":
					return "clangd-windows-*.zip"
				case "darwin":
					return "clangd-mac-*.zip"
				default:
					return "clangd-linux-*.zip"
				}
			},
		}, true
	case "java-analyzer":
		return releaseSpec{
			repo: "l0ng-ai/java-analyzer", command: "java-analyzer",
			locate: []string{"java-analyzer", "java-analyzer.exe"},
			asset: func(goos, goarch string) string {
				arch := "x86_64"
				if goarch == "arm64" {
					arch = "aarch64"
				}
				switch goos {
				case "windows":
					return "java-analyzer-windows-" + arch + ".zip"
				case "darwin":
					return "java-analyzer-macos-" + arch + ".gz"
				default:
					return "java-analyzer-linux-" + arch + ".gz"
				}
			},
		}, true
	case "zls":
		return releaseSpec{
			repo: "zigtools/zls", command: "zls",
			locate: []string{"zls", "zls.exe"},
			asset: func(goos, goarch string) string {
				arch := "x86_64"
				if goarch == "arm64" {
					arch = "aarch64"
				}
				switch goos {
				case "windows":
					return "zls-" + arch + "-windows.zip"
				case "darwin":
					return "zls-" + arch + "-macos.tar.xz"
				default:
					return "zls-" + arch + "-linux.tar.xz"
				}
			},
		}, true
	case "ols":
		return releaseSpec{
			repo: "DanielGavin/ols", command: "ols",
			locate: []string{"ols", "ols.exe", "ols-*"},
			asset: func(goos, goarch string) string {
				arch := "x86_64"
				if goarch == "arm64" {
					arch = "arm64"
				}
				switch goos {
				case "windows":
					return "ols-" + arch + "-pc-windows-msvc.zip"
				case "darwin":
					return "ols-" + arch + "-darwin.zip"
				default:
					return "ols-" + arch + "-unknown-linux-gnu.zip"
				}
			},
		}, true
	case "elixir-ls":
		return releaseSpec{
			repo: "elixir-lsp/elixir-ls", command: "elixir-ls",
			locate: []string{"language_server.bat", "language_server.sh"},
			asset: func(goos, goarch string) string {
				return "elixir-ls-v*.zip"
			},
		}, true
	case "helm_ls":
		return releaseSpec{
			repo: "mrjosh/helm-ls", tag: "v0.5.4", command: "helm_ls", raw: true,
			asset: func(goos, goarch string) string {
				arch := "amd64"
				if goarch == "arm64" {
					arch = "arm64"
				}
				switch goos {
				case "windows":
					return "helm_ls_windows_" + arch + ".exe"
				case "darwin":
					return "helm_ls_darwin_" + arch
				default:
					return "helm_ls_linux_" + arch
				}
			},
		}, true
	case "lemminx":
		return releaseSpec{
			repo: "redhat-developer/vscode-xml", command: "lemminx",
			locate: []string{"lemminx", "lemminx.exe", "lemminx.bat", "lemminx.cmd", "lemminx.sh", "lemminx*"},
			asset: func(goos, goarch string) string {
				arch := "x86_64"
				if goarch == "arm64" {
					arch = "aarch64"
				}
				switch goos {
				case "windows":
					return "lemminx-win32.zip"
				case "darwin":
					return "lemminx-osx-" + arch + ".zip"
				default:
					return "lemminx-linux-" + arch + ".zip"
				}
			},
		}, true
	}
	return releaseSpec{}, false
}

// ReleaseInstallForLang reports the server command of lang that can be
// installed from a GitHub release when no shell install command is
// available. ok is false when the language has no release recipe.
func ReleaseInstallForLang(langID string) (string, bool) {
	for _, e := range lang.ServerCommandsFor(langID) {
		if _, ok := releaseSpecFor(e.Command); ok {
			return e.Command, true
		}
	}
	return "", false
}

// InstallRelease downloads and installs the GitHub-release server of langID
// into Orbit's private tools directory and returns the installed command.
func InstallRelease(ctx context.Context, langID string) (string, error) {
	cmd, ok := ReleaseInstallForLang(langID)
	if !ok {
		return "", fmt.Errorf("no release installer for %s", langID)
	}
	spec, _ := releaseSpecFor(cmd)
	if err := installRelease(ctx, spec); err != nil {
		return "", err
	}
	return spec.command, nil
}

// githubRelease is the subset of the GitHub release API Orbit uses.
type githubRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// githubAPIBase is the GitHub REST endpoint used for release lookups. It is
// overridable with ORBIT_GITHUB_API (mirrors/proxies) and by tests.
var githubAPIBase = "https://api.github.com"

func githubAPIBaseURL() string {
	if v := strings.TrimSpace(os.Getenv("ORBIT_GITHUB_API")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return strings.TrimRight(githubAPIBase, "/")
}

func fetchRelease(ctx context.Context, repo, tag string) (*githubRelease, error) {
	url := githubAPIBaseURL() + "/repos/" + repo + "/releases/latest"
	if tag != "" {
		url = githubAPIBaseURL() + "/repos/" + repo + "/releases/tags/" + tag
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Orbit-IDE")
	req.Header.Set("Accept", "application/vnd.github+json")
	if tok := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("查询 %s 发布信息失败：%w", repo, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("GitHub API %s: %s %s", repo, resp.Status, strings.TrimSpace(string(body)))
	}
	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

// pickReleaseAsset finds the asset matching pattern (wildcards allowed).
func pickReleaseAsset(rel *githubRelease, pattern string) (string, string, error) {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	var names []string
	for _, a := range rel.Assets {
		names = append(names, a.Name)
		ok, _ := filepath.Match(pattern, strings.ToLower(a.Name))
		if ok || strings.ToLower(a.Name) == pattern {
			return a.Name, a.BrowserDownloadURL, nil
		}
	}
	return "", "", fmt.Errorf("发布 %s 中没有匹配 %q 的下载文件（可用：%s）", rel.TagName, pattern, strings.Join(names, ", "))
}

func installRelease(ctx context.Context, spec releaseSpec) error {
	rel, err := fetchRelease(ctx, spec.repo, spec.tag)
	if err != nil {
		return err
	}
	assetName, assetURL, err := pickReleaseAsset(rel, spec.asset(runtime.GOOS, runtime.GOARCH))
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp("", "orbit-lsp-*"+filepath.Ext(assetName))
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		tmp.Close()
		return err
	}
	req.Header.Set("User-Agent", "Orbit-IDE")
	client := &http.Client{Timeout: 8 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		tmp.Close()
		return fmt.Errorf("下载 %s 失败：%w", assetName, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		tmp.Close()
		return fmt.Errorf("下载 %s 失败：%s", assetName, resp.Status)
	}
	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	root := ToolsRoot()
	work := filepath.Join(root, spec.command)
	if err := os.RemoveAll(work); err != nil {
		return err
	}
	if err := os.MkdirAll(work, 0o755); err != nil {
		return err
	}
	lowerName := strings.ToLower(assetName)
	var target string
	switch {
	case spec.raw || (!strings.HasSuffix(lowerName, ".zip") && !strings.HasSuffix(lowerName, ".tar.gz") &&
		!strings.HasSuffix(lowerName, ".tar.xz") && !strings.HasSuffix(lowerName, ".gz")):
		target = filepath.Join(work, spec.command+exeSuffixFor(assetName))
		if err := copyFile(tmpPath, target, 0o755); err != nil {
			return err
		}
	case strings.HasSuffix(lowerName, ".gz") && !strings.HasSuffix(lowerName, ".tar.gz"):
		target = filepath.Join(work, spec.command+exeSuffixFor(""))
		if err := gunzipFile(tmpPath, target); err != nil {
			return err
		}
		_ = os.Chmod(target, 0o755)
	case strings.HasSuffix(lowerName, ".zip"):
		if err := unzipTo(tmpPath, work); err != nil {
			return err
		}
	case strings.HasSuffix(lowerName, ".tar.gz"):
		if err := untarGzTo(tmpPath, work); err != nil {
			return err
		}
	case strings.HasSuffix(lowerName, ".tar.xz"):
		if err := untarXzTo(tmpPath, work); err != nil {
			return err
		}
	default:
		return fmt.Errorf("不支持的发布文件类型：%s", assetName)
	}
	if target == "" {
		target = locateInstalledBinary(work, spec)
	}
	if target == "" {
		return fmt.Errorf("已下载 %s，但未在压缩包中找到 %s 可执行文件", assetName, spec.command)
	}
	if err := installBinaryShim(spec.command, target); err != nil {
		return err
	}
	return nil
}

func exeSuffixFor(assetName string) string {
	if strings.HasSuffix(strings.ToLower(assetName), ".exe") || runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// locateInstalledBinary searches an extracted archive for the executable
// (or launcher script) named by spec.locate / spec.command.
func locateInstalledBinary(work string, spec releaseSpec) string {
	patterns := spec.locate
	if len(patterns) == 0 {
		patterns = []string{spec.command, spec.command + ".exe", spec.command + ".cmd", spec.command + ".bat", spec.command + ".sh"}
	}
	var files []string
	_ = filepath.Walk(work, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		files = append(files, path)
		return nil
	})
	lower := func(s string) string { return strings.ToLower(s) }
	// Prefer a pattern in order; within a pattern prefer a file whose base
	// matches exactly, then platform-appropriate extension, then path depth.
	best := ""
	bestScore := -1
	for pi, pat := range patterns {
		p := lower(pat)
		for _, f := range files {
			base := lower(filepath.Base(f))
			exact := base == p
			match, _ := filepath.Match(p, base)
			if !exact && !match {
				continue
			}
			score := (len(patterns)-pi)*1000 + len(strings.Split(filepath.ToSlash(f), "/"))*-10
			if exact {
				score += 500
			}
			if score > bestScore {
				bestScore = score
				best = f
			}
		}
	}
	return best
}

// installBinaryShim puts command on the tools bin path: a batch/shell
// wrapper for launcher scripts, or a copy of the executable (plus sibling
// DLLs) for native binaries.
func installBinaryShim(command, target string) error {
	bin := ToolsBinDir()
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	ext := strings.ToLower(filepath.Ext(target))
	absTarget, err := filepath.Abs(target)
	if err != nil {
		absTarget = target
	}
	switch ext {
	case ".bat", ".cmd":
		shim := filepath.Join(bin, command+".cmd")
		content := "@echo off\r\ncall \"" + absTarget + "\" %*\r\n"
		if err := os.WriteFile(shim, []byte(content), 0o755); err != nil {
			return err
		}
		// Also replace any stale native shim from an older install.
		_ = os.Remove(filepath.Join(bin, command+".exe"))
		return nil
	case ".sh":
		shim := filepath.Join(bin, command)
		content := "#!/bin/sh\nexec \"" + strings.ReplaceAll(absTarget, "\"", "\\\"") + "\" \"$@\"\n"
		if err := os.WriteFile(shim, []byte(content), 0o755); err != nil {
			return err
		}
		return nil
	}
	dst := filepath.Join(bin, command+exeSuffixFor(filepath.Base(target)))
	if err := copyFile(absTarget, dst, 0o755); err != nil {
		return err
	}
	_ = os.Chmod(dst, 0o755)
	// Copy sibling shared libraries the executable may need (Windows DLLs).
	dir := filepath.Dir(absTarget)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		le := strings.ToLower(e.Name())
		if strings.HasSuffix(le, ".dll") || strings.HasSuffix(le, ".so") || strings.HasSuffix(le, ".dylib") {
			_ = copyFile(filepath.Join(dir, e.Name()), filepath.Join(bin, e.Name()), 0o755)
		}
	}
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func gunzipFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	zr, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	defer zr.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, zr); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func cleanArchivePath(work, name string) (string, error) {
	name = strings.ReplaceAll(name, "\\", "/")
	p := filepath.Join(work, filepath.FromSlash(name))
	rel, err := filepath.Rel(work, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("invalid archive entry: " + name)
	}
	return p, nil
}

func unzipTo(archive, work string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		dst, err := cleanArchivePath(work, f.Name)
		if err != nil {
			continue
		}
		if f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") {
			_ = os.MkdirAll(dst, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode() | 0o644
		if strings.HasSuffix(strings.ToLower(f.Name), ".sh") || strings.Contains(strings.ToLower(f.Name), "bin/") {
			mode |= 0o111
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			rc.Close()
			return err
		}
		_, cerr := io.Copy(out, rc)
		rc.Close()
		_ = out.Close()
		if cerr != nil {
			return cerr
		}
		_ = os.Chmod(dst, mode)
	}
	return nil
}

func untarGzTo(archive, work string) error {
	in, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer in.Close()
	zr, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	defer zr.Close()
	return untarTo(zr, work)
}

// untarXzTo extracts a .tar.xz using the system tar (Windows 10+ ships bsdtar,
// Unix systems have GNU/bsd tar); the Go standard library has no xz decoder.
func untarXzTo(archive, work string) error {
	if _, err := exec.LookPath("tar"); err != nil {
		return fmt.Errorf("当前系统没有 tar，无法解开 .tar.xz（请手动安装）")
	}
	cmd := exec.Command("tar", "-xJf", archive, "-C", work)
	hideConsole(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Some bsdtar builds auto-detect compression without -J.
		cmd2 := exec.Command("tar", "-xf", archive, "-C", work)
		hideConsole(cmd2)
		if _, err2 := cmd2.CombinedOutput(); err2 == nil {
			return nil
		}
		return fmt.Errorf("tar 解压失败：%v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func untarTo(r io.Reader, work string) error {
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		dst, err := cleanArchivePath(work, hdr.Name)
		if err != nil {
			continue
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			_ = os.MkdirAll(dst, 0o755)
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(hdr.Mode) | 0o644
			out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			_, cerr := io.Copy(out, tr)
			_ = out.Close()
			if cerr != nil {
				return cerr
			}
			_ = os.Chmod(dst, mode)
		case tar.TypeSymlink:
			_ = os.Remove(dst)
			_ = os.MkdirAll(filepath.Dir(dst), 0o755)
			_ = os.Symlink(hdr.Linkname, dst)
		}
	}
}
