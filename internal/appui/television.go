package appui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// televisionBinary is the executable used by the Television integration;
// ORBIT_TV_PATH overrides the PATH lookup for custom installs.
func televisionBinary() string {
	if v := strings.TrimSpace(os.Getenv("ORBIT_TV_PATH")); v != "" {
		return v
	}
	return "tv"
}

// televisionInstalled resolves the tv executable on this machine.
func televisionInstalled() (string, bool) {
	bin := televisionBinary()
	if filepath.IsAbs(bin) || strings.ContainsAny(bin, `/\`) {
		if st, err := os.Stat(bin); err == nil && !st.IsDir() {
			return bin, true
		}
		return "", false
	}
	p, err := exec.LookPath(bin)
	if err != nil {
		return "", false
	}
	return p, true
}

func psSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func shSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// televisionCommand builds the shell line that runs one Television channel
// in the project root and captures only its stdout selection into outPath;
// Television draws its TUI on the terminal while the chosen entry comes out
// of stdout, like fzf.
func televisionCommand(bin, channel, outPath string) string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf(`powershell.exe -NoLogo -NoProfile -Command "& %s %s 1> %s"`,
			psSingleQuote(bin), psSingleQuote(channel), psSingleQuote(outPath))
	}
	return fmt.Sprintf("%s %s > %s", shSingleQuote(bin), shSingleQuote(channel), shSingleQuote(outPath))
}

// openTelevisionFiles runs the Television `files` channel in an Orbit
// terminal tab and opens the chosen file(s) in the editor when tv exits.
func (a *App) openTelevisionFiles() {
	bin, ok := televisionInstalled()
	if !ok {
		a.toast("未找到 Television (tv)，请先安装并确保 tv 在 PATH 中（可用 ORBIT_TV_PATH 指定）")
		return
	}
	p := a.project.Peek()
	if p == nil {
		a.toast("请先打开项目文件夹")
		return
	}
	f, err := os.CreateTemp("", "orbit-tv-*.txt")
	if err != nil {
		a.errorToast(err)
		return
	}
	outPath := f.Name()
	_ = f.Close()
	_ = os.Remove(outPath)
	cmd := televisionCommand(bin, "files", outPath)
	id, ok := a.startCommandTerminal(cmd, "tv")
	if !ok {
		_ = os.Remove(outPath)
		return
	}
	sess := termSessionByID(id)
	root := p.Root
	termActive.Set(id)
	a.bottomOpen.Set(true)
	a.bottomTool.Set("terminal")
	a.toast("Television 已启动：按 Enter 打开所选文件，Esc 取消")
	safeGo("appui goroutine", func() {
		if sess != nil {
			<-sess.Done()
		} else {
			time.Sleep(300 * time.Millisecond)
		}
		data, err := os.ReadFile(outPath)
		_ = os.Remove(outPath)
		var lines []string
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
				if line != "" {
					lines = append(lines, line)
				}
			}
		}
		postUI(func() {
			if len(lines) == 0 {
				a.toast("Television 未选择文件")
				return
			}
			opened := 0
			for _, line := range lines {
				path := strings.TrimSpace(line)
				path = strings.Trim(path, `"'`)
				if path == "" {
					continue
				}
				if !filepath.IsAbs(path) {
					path = filepath.Join(root, path)
				}
				if st, err := os.Stat(path); err == nil && !st.IsDir() {
					a.openFile(path)
					opened++
				}
			}
			if opened == 0 {
				a.toast("Television 未返回可打开的文件")
			}
		})
	})
}
