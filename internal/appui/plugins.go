package appui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ---- plugin protocol ----
//
// A plugin is a directory containing plugin.json:
//
//	{
//	  "name": "Formatter",
//	  "id": "formatter",
//	  "version": "1.0.0",
//	  "description": "Runs a formatter on the current file",
//	  "enabled": true,
//	  "onActivate": "echo activated",
//	  "commands": [
//	    {"id": "run", "title": "格式化当前文件", "description": "...", "command": "gofmt -w ."}
//	  ]
//	}
//
// Plugins are discovered in ~/.orbit/plugins and <project>/.orbit/plugins.
// Enabled plugin commands are registered in the command palette; invoking one
// runs its shell command and reports the result as a toast. The enabled state
// is persisted in ~/.orbit/plugin_state.json.

type PluginCommand struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Command     string   `json:"command"`
	Args        []string `json:"args"`
}

type PluginManifest struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Version     string          `json:"version"`
	Description string          `json:"description"`
	Author      string          `json:"author"`
	Enabled     *bool           `json:"enabled"`
	OnActivate  string          `json:"onActivate"`
	Commands    []PluginCommand `json:"commands"`
}

type pluginRecord struct {
	key      string // absolute directory path
	dir      string
	scope    string // "用户" or "项目"
	manifest PluginManifest
	enabled  bool
	loadErr  string
}

var (
	pluginMu      sync.RWMutex
	plugins       []*pluginRecord
	pluginState   = ui.NewSignal(0) // bump to refresh UI/palette
	pluginRootDir string
	pluginStateDb = map[string]bool{} // dir -> enabled override
)

func pluginsInit() {
	home, _ := os.UserHomeDir()
	if home != "" {
		loadPluginStateFile(filepath.Join(home, ".orbit", "plugin_state.json"))
		scanPluginDir(filepath.Join(home, ".orbit", "plugins"), "用户")
	}
}

func pluginStatePath() string {
	home, _ := os.UserHomeDir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".orbit", "plugin_state.json")
}

func loadPluginStateFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var m map[string]bool
	if json.Unmarshal(data, &m) == nil && m != nil {
		pluginMu.Lock()
		pluginStateDb = m
		pluginMu.Unlock()
	}
}

func savePluginState() {
	path := pluginStatePath()
	if path == "" {
		return
	}
	pluginMu.RLock()
	data, _ := json.MarshalIndent(pluginStateDb, "", "  ")
	pluginMu.RUnlock()
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, data, 0o644)
}

func loadProjectPlugins(root string) {
	pluginMu.Lock()
	pluginRootDir = root
	// drop previously loaded project plugins before rescanning
	kept := plugins[:0]
	for _, p := range plugins {
		if p.scope == "用户" {
			kept = append(kept, p)
		}
	}
	plugins = kept
	pluginMu.Unlock()
	if root != "" {
		scanPluginDir(filepath.Join(root, ".orbit", "plugins"), "项目")
	}
	pluginState.Update(func(v int) int { return v + 1 })
}

func scanPluginDir(dir, scope string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		full := filepath.Join(dir, e.Name())
		rec := readPluginDir(full, scope)
		rec.key = full
		rec.dir = full
		rec.scope = scope
		pluginMu.Lock()
		replaced := false
		for i, old := range plugins {
			if old.key == full {
				plugins[i] = rec
				replaced = true
				break
			}
		}
		if !replaced {
			plugins = append(plugins, rec)
		}
		pluginMu.Unlock()
	}
	sortPlugins()
}

func readPluginDir(dir, scope string) *pluginRecord {
	rec := &pluginRecord{key: dir, dir: dir, scope: scope}
	data, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		rec.loadErr = "缺少 plugin.json"
		rec.manifest.Name = filepath.Base(dir)
		return rec
	}
	if err := json.Unmarshal(data, &rec.manifest); err != nil {
		rec.loadErr = "plugin.json 解析失败: " + err.Error()
		rec.manifest.Name = filepath.Base(dir)
		return rec
	}
	m := &rec.manifest
	m.ID = strings.TrimSpace(m.ID)
	if m.ID == "" {
		m.ID = strings.ToLower(filepath.Base(dir))
	}
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		m.Name = m.ID
	}
	rec.enabled = true
	if m.Enabled != nil {
		rec.enabled = *m.Enabled
	}
	pluginMu.RLock()
	if v, ok := pluginStateDb[dir]; ok {
		rec.enabled = v
	}
	pluginMu.RUnlock()
	return rec
}

func sortPlugins() {
	pluginMu.Lock()
	sort.SliceStable(plugins, func(i, j int) bool {
		a, b := plugins[i], plugins[j]
		if a.scope != b.scope {
			return a.scope == "项目"
		}
		return strings.ToLower(a.manifest.Name) < strings.ToLower(b.manifest.Name)
	})
	pluginMu.Unlock()
}

func reloadPlugins() {
	home, _ := os.UserHomeDir()
	pluginMu.Lock()
	plugins = nil
	root := pluginRootDir
	pluginMu.Unlock()
	if home != "" {
		scanPluginDir(filepath.Join(home, ".orbit", "plugins"), "用户")
	}
	if root != "" {
		scanPluginDir(filepath.Join(root, ".orbit", "plugins"), "项目")
	}
	pluginState.Update(func(v int) int { return v + 1 })
}

func pluginsSnapshot() []*pluginRecord {
	pluginMu.RLock()
	defer pluginMu.RUnlock()
	out := make([]*pluginRecord, len(plugins))
	copy(out, plugins)
	return out
}

func setPluginEnabled(key string, enabled bool) {
	pluginMu.Lock()
	for _, p := range plugins {
		if p.key == key {
			p.enabled = enabled
			pluginStateDb[key] = enabled
			break
		}
	}
	pluginMu.Unlock()
	savePluginState()
	pluginState.Update(func(v int) int { return v + 1 })
}

// enabledPluginCommands returns palette entries contributed by enabled plugins.
func enabledPluginCommands() []struct {
	rec *pluginRecord
	cmd PluginCommand
} {
	var out []struct {
		rec *pluginRecord
		cmd PluginCommand
	}
	for _, p := range pluginsSnapshot() {
		if !p.enabled || p.loadErr != "" {
			continue
		}
		for _, c := range p.manifest.Commands {
			if strings.TrimSpace(c.Title) == "" || strings.TrimSpace(c.Command) == "" {
				continue
			}
			out = append(out, struct {
				rec *pluginRecord
				cmd PluginCommand
			}{p, c})
		}
	}
	return out
}

// runPluginCommand executes a plugin command's shell line in the project root.
func (a *App) runPluginCommand(pluginKey, cmdID string) {
	var rec *pluginRecord
	var cmd *PluginCommand
	for _, p := range pluginsSnapshot() {
		if p.key != pluginKey || !p.enabled {
			continue
		}
		for i := range p.manifest.Commands {
			c := &p.manifest.Commands[i]
			if c.ID == cmdID || cmdID == "" && i == 0 {
				rec, cmd = p, c
				break
			}
		}
	}
	if rec == nil || cmd == nil {
		a.toast("插件命令不可用")
		return
	}
	name, line := rec.manifest.Name, cmd.Command
	if v := strings.TrimSpace(cmd.Title); v != "" {
		name = name + " · " + v
	}
	dir := ""
	if p := a.project.Peek(); p != nil {
		dir = p.Root
	}
	safeGo("appui goroutine", func() {
		out, err := runShellLine(dir, line, cmd.Args)
		postUI(func() {
			if err != nil {
				msg := strings.TrimSpace(out)
				if msg == "" {
					msg = err.Error()
				}
				a.toast(name + " 失败: " + truncateRunes(msg, 120))
				return
			}
			if strings.TrimSpace(out) != "" {
				a.toast(name + ": " + truncateRunes(strings.TrimSpace(out), 120))
			} else {
				a.toast(name + " 已执行")
			}
		})
	})
}

func runShellLine(dir, line string, args []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	if len(args) > 0 {
		cmd = exec.CommandContext(ctx, args[0], args[1:]...)
	} else if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", line)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", line)
	}
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func (a *App) openPluginsSettings() {
	a.openSettings("plugins")
}

func (a *App) settingsPluginsPage() {
	pluginState.Get()
	list := pluginsSnapshot()
	settingsCard("已安装插件", func() ui.Element {
		return ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text("从 ~/.orbit/plugins 和 <项目>/.orbit/plugins 读取 plugin.json；启用的插件命令会出现在命令面板中").Style(s.FontSize(11.5), s.TextColor(cTextFaint))
				ui.Spacer().Style(s.Grow(1))
				ui.Button("重新加载全部").OnClick(func() {
					reloadPlugins()
					a.toast("插件已重新加载")
				})
			})
			if len(list) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Padding(18), s.Gap(6), s.Radius(10), s.Background(cFrame), s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center)).Children(func() {
					iconEl("package", 22, cTextFaint)
					ui.Text("尚未安装插件").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(cTextSecond))
					ui.Text("在 ~/.orbit/plugins 或项目 .orbit/plugins 下创建目录并放置 plugin.json").Style(s.FontSize(11.5), s.TextColor(cTextFaint))
				})
				return
			}
			for _, p := range list {
				p := p
				ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(8), s.Radius(10),
					s.Background(cFrame), s.BorderWidth(1), s.BorderColor(cBorder)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
						iconEl("package", 16, cTextSecond)
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
								ui.Text(p.manifest.Name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
								if p.manifest.Version != "" {
									ui.Text("v"+p.manifest.Version).Style(s.FontSize(11), s.TextColor(cTextFaint))
								}
								ui.Text(p.scope).Style(s.FontSize(10.5), s.TextColor(cTextFaint))
							})
							desc := p.manifest.Description
							if desc == "" {
								desc = p.dir
							}
							ui.Text(desc).Style(s.FontSize(11.5), s.TextColor(cTextMuted))
						})
						badge := "已启用"
						badgeColor := cSuccess
						if !p.enabled {
							badge, badgeColor = "已停用", cTextFaint
						}
						if p.loadErr != "" {
							badge, badgeColor = "加载失败", cDanger
						}
						ui.Text(badge).Style(s.FontSize(11), s.TextColor(badgeColor), s.MarginRight(6))
						if p.enabled {
							ui.Button("停用").OnClick(func() {
								setPluginEnabled(p.key, false)
								a.toast("已停用插件 " + p.manifest.Name)
							})
						} else {
							ui.Button("启用").OnClick(func() {
								setPluginEnabled(p.key, true)
								a.toast("已启用插件 " + p.manifest.Name)
								if script := strings.TrimSpace(p.manifest.OnActivate); script != "" {
									dir := p.dir
									safeGo("appui goroutine", func() {
										out, err := runShellLine(dir, script, nil)
										postUI(func() {
											if err != nil {
												a.toast("插件激活失败: " + truncateRunes(strings.TrimSpace(out+" "+err.Error()), 100))
											}
										})
									})
								}
							})
						}
						ui.Button("重新加载").OnClick(func() {
							pluginMu.Lock()
							rec := readPluginDir(p.dir, p.scope)
							for i, old := range plugins {
								if old.key == p.key {
									plugins[i] = rec
									break
								}
							}
							pluginMu.Unlock()
							sortPlugins()
							pluginState.Update(func(v int) int { return v + 1 })
							a.toast("已重新加载 " + rec.manifest.Name)
						})
					})
					if p.loadErr != "" {
						ui.Text(p.loadErr).Style(s.FontSize(11.5), s.TextColor(cDanger))
						return
					}
					if len(p.manifest.Commands) > 0 {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.PaddingTop(4)).Children(func() {
							for i, c := range p.manifest.Commands {
								i, c := i, c
								title := c.Title
								if title == "" {
									title = c.ID
								}
								if title == "" {
									title = fmt.Sprintf("命令 %d", i+1)
								}
								ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
									iconEl("terminal", 11, cTextFaint)
									ui.Text(title).Style(s.FontSize(11.5), s.TextColor(cTextSecond))
									ui.Spacer().Style(s.Grow(1))
									ui.Button("运行").OnClick(func() {
										a.runPluginCommand(p.key, c.ID)
									})
								})
							}
						})
					}
				})
			}
		})
	})
}
