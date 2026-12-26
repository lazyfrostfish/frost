package appui

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"

	"orbit/internal/lang"
	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The language-server panel data lives at package level, like the other
// tool-window signals: the App struct belongs to app.go.
var (
	langToolList    = ui.NewSignal(&[]orbit.LSPToolInfo{})
	langToolRunning = ui.NewSignal("") // language key being installed
	langToolErr     = ui.NewSignal("")
	langToolNote    = ui.NewSignal("")
	langToolMu      sync.Mutex
)

// lspToolsSync refreshes the cached install status of the language
// servers. It only stats binaries, so it is cheap enough for the UI thread.
func (a *App) lspToolsSync() {
	list := a.svc.LSPTools()
	langToolList.Set(&list)
}

// lspToolHome shortens an absolute install path by replacing the user's
// home directory with ~, the way the IDEs display runtime paths.
// shortToolPath keeps install paths readable in the narrow status line:
// home becomes ~ and very long paths keep the start and the binary name.
func shortToolPath(path string) string {
	p := lspToolHome(path)
	r := []rune(p)
	if len(r) <= 30 {
		return p
	}
	return "…" + string(r[len(r)-26:])
}

func lspToolHome(path string) string {
	if path == "" {
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if strings.HasPrefix(path, home) {
			return "~" + path[len(home):]
		}
	}
	return path
}

func langServerIconKey(langID string) string {
	if l := lang.ByID(langID); l != nil {
		for _, e := range l.Extensions {
			if e := strings.TrimPrefix(e, "."); e != "" {
				if k, ok := expuiFileExt[e]; ok && k != "file" {
					return k
				}
			}
		}
		if k, ok := expuiFileExt[strings.ToLower(strings.ReplaceAll(langID, ".", ""))]; ok {
			return k
		}
	}
	switch langID {
	case "go", "gomod", "go.mod", "gowork", "go.work", "gotmpl":
		return "file-go"
	case "python":
		return "file-python"
	case "rust":
		return "file-rust"
	case "typescript", "typescriptreact":
		return "file-ts"
	case "javascript", "javascriptreact":
		return "file-js"
	case "java":
		return "file-java"
	case "kotlin":
		return "file-kotlin"
	case "c", "cpp", "objective-c", "objective-cpp":
		return "file-cpp"
	case "csharp":
		return "file-csharp"
	case "json", "jsonc":
		return "file-json"
	case "yaml":
		return "file-yaml"
	case "toml":
		return "file-toml"
	case "html", "vue", "svelte", "astro":
		return "file-html"
	case "css", "scss", "less", "sass":
		return "file-css"
	case "xml", "xaml":
		return "file-xml"
	case "shellscript":
		return "file-shell"
	case "powershell":
		return "file-powershell"
	case "sql":
		return "file-sql"
	case "markdown", "mdx":
		return "file-md"
	case "dockerfile":
		return "file-config"
	case "lua":
		return "file-lua"
	case "php":
		return "file-php"
	case "ruby":
		return "file-ruby"
	case "dart":
		return "file-dart"
	case "swift":
		return "file-swift"
	}
	return "file-config"
}

func langServerDisplayName(lang string) string {
	return orbit.LSPToolLabel(lang)
}

// langServerInfo finds the current cached status of lang.
func langServerInfo(lang string) (orbit.LSPToolInfo, bool) {
	for _, info := range *langToolList.Get() {
		if info.Language == lang {
			return info, true
		}
	}
	return orbit.LSPToolInfo{}, false
}

// installLanguageServer runs the install command of one language server
// in the background and refreshes the panel when it finishes.
func (a *App) installLanguageServer(lang string) {
	langToolMu.Lock()
	if langToolRunning.Peek() != "" {
		langToolMu.Unlock()
		return
	}
	langToolRunning.Set(lang)
	langToolMu.Unlock()
	langToolErr.Set("")
	langToolNote.Set("")
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
		defer cancel()
		info, err := a.svc.LSPInstall(ctx, lang)
		list := a.svc.LSPTools()
		postUI(func() {
			langToolList.Set(&list)
			langToolRunning.Set("")
			if err != nil {
				langToolErr.Set(err.Error())
				return
			}
			name := info.Name
			if name == "" {
				name = "语言服务器"
			}
			langToolNote.Set("已安装 " + name + "，打开对应语言的文件后会自动启动。")
			a.lspReload()
		})
	})
}

// settingsServersPage is the "语言服务器" page of the settings dialog:
// detection, one-click install and live status of each supported server.
func (a *App) settingsServersLegacyPage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("语言服务行为",
			settingsBoolRow("内联提示", "在代码中显示语言服务器推断的类型、参数名等提示，不修改文件内容", setInlayHints, true),
			settingsBoolRow("问题面板", "在状态栏显示错误与警告入口，点击打开按文件列出诊断的问题面板", setProblemsPanel, true),
			settingsBoolRow("启动所有项目的语言服务器", "打开项目时直接启动找到的语言服务器，不再询问（服务器可能运行项目中的代码）", setLspStartAll, false),
			settingsNumberRow("初始化超时（秒）", "等待语言服务器完成初始化的最长时间（5–120 秒，默认 120）", setLspTimeout, 5, 120, 1, 120, 100),
		)
		// overview card
		ui.Column().
			Style(s.Width(s.Fill), s.Padding(14), s.Radius(10), s.Background(cElev),
				s.BorderWidth(1), s.BorderColor(cBorder), s.Gap(7)).
			Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					iconEl("terminal", 14, cAccent)
					ui.Text("自动配置语言服务").
						Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
					ui.Spacer().Style(s.Grow(1))
					toolButton("refresh-cw", "重新检测", false, func() {
						settingsLoadingMu.Lock()
						settingsLspSynced = false
						settingsLoadingMu.Unlock()
						safeGo("appui goroutine", func() { postUI(a.syncSettingsWork) })
						a.toast("正在重新检测语言服务器…")
					})
				})
				ui.Text("Orbit 在打开对应语言的文件时按需启动语言服务器，提供补全、跳转与诊断。未安装的服务可以在这里一键安装并自动完成配置。").
					Style(s.FontSize(11.5), s.TextColor(cTextMuted))
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
					iconEl("info", 11, cTextFaint)
					ui.Text("安装需要可用的 Go、pip、cargo 或 npm 包管理器。").
						Style(s.FontSize(11), s.TextColor(cTextFaint), s.Grow(1), s.MinWidth(0), s.NoWrap(true), s.Ellipsis("…"))
				})
			})

		// server list card
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Text("语言服务器").
				Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextMuted),
					s.LetterSpacing(0.2), s.PaddingLeft(2))
			ui.Column().
				Style(s.Width(s.Fill), s.Radius(10), s.Background(cElev), s.BorderWidth(1),
					s.BorderColor(cBorder), s.Overflow(s.Clip)).
				Children(func() {
					ui.Dynamic(func() {
						list := *langToolList.Get()
						if len(list) == 0 {
							ui.Text("没有可配置的语言服务器").
								Style(s.FontSize(12), s.TextColor(cTextMuted), s.Padding(14))
							return
						}
						for i, info := range list {
							if i > 0 {
								ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle))
							}
							a.langServerRow(info)
						}
					})
				})
		})

		// install progress / result
		ui.Show(func() bool {
			return langToolRunning.Get() != "" || langToolErr.Get() != "" || langToolNote.Get() != ""
		}, func() {
			ui.Column().
				Style(s.Width(s.Fill), s.Padding(14), s.Radius(10), s.Background(cElev),
					s.BorderWidth(1), s.Dynamic(func() s.Attr {
						if langToolErr.Get() != "" {
							return s.BorderColor(s.RGBA(224, 82, 82, 0.32))
						}
						return s.BorderColor(cBorder)
					}), s.Gap(7)).
				Children(func() {
					ui.Dynamic(func() {
						if running := langToolRunning.Get(); running != "" {
							ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
								iconEl("loader-circle", 14, cAccent)
								ui.Text("正在安装 "+langServerDisplayName(running)+" 语言服务器…").
									Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
							})
							if info, ok := langServerInfo(running); ok && info.InstallCmd != "" {
								ui.Text(info.InstallCmd).
									Style(s.FontSize(11), s.TextColor(cTextMuted), s.Font(fontMono),
										s.NoWrap(true), s.Ellipsis("…")).Tooltip(info.InstallCmd)
							}
							ui.Text("首次安装可能需要下载依赖，请保持网络连接；完成后这里会自动更新状态。").
								Style(s.FontSize(11.5), s.TextColor(cTextFaint))
							return
						}
						if errMsg := langToolErr.Get(); errMsg != "" {
							ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
								iconEl("circle-alert", 14, cDanger)
								ui.Text("安装失败").
									Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cDanger))
							})
							ui.Text(errMsg).
								Style(s.FontSize(11.5), s.TextColor(cDanger), s.Font(fontMono), s.Width(s.Fill))
							return
						}
						if note := langToolNote.Get(); note != "" {
							ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
								iconEl("circle-check", 14, cSuccess)
								ui.Text(note).Style(s.FontSize(12), s.TextColor(cTextSecond))
							})
						}
					})
				})
		})
	})
}

// langServerRow is one language server of the settings list: icon, name,
// install path, status badge and the install button.
func (a *App) langServerRow(info orbit.LSPToolInfo) {
	ui.Row().
		Style(s.Width(s.Fill), s.PaddingLeft(14), s.PaddingRight(12), s.PaddingY(11), s.Gap(12), s.Align(s.Center)).
		Children(func() {
			ui.Box().
				Style(s.Width(34), s.Height(34), s.Radius(9), s.Background(cInput), s.BorderWidth(1),
					s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					iconEl(expuiPath(langServerIconKey(info.Language)), 18, cTextSecond)
				})
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(7), s.Align(s.Center)).Children(func() {
					ui.Text(langServerDisplayName(info.Language)).
						Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cTextStrong), s.NoWrap(true))
					ui.Text(info.Name).
						Style(s.FontSize(11), s.TextColor(cTextMuted), s.Font(fontMono),
							s.Grow(1), s.MinWidth(0), s.NoWrap(true), s.Ellipsis("…"))
				})
				if info.Installed {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5), s.Align(s.Center)).Children(func() {
						ui.Text("已安装").
							Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.NoWrap(true))
						ui.Text("· "+shortToolPath(info.Path)).
							Style(s.FontSize(11), s.TextColor(cTextFaint), s.Grow(1), s.MinWidth(0),
								s.NoWrap(true), s.Ellipsis("…")).
							Tooltip(info.Path)
					})
				} else {
					hint := "未安装 · 打开该语言的文件时按需启动"
					if info.InstallCmd == "" {
						hint = "未安装 · 暂无自动安装命令"
					}
					ui.Text(hint).
						Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.Width(s.Fill), s.MinWidth(0),
							s.NoWrap(true), s.Ellipsis("…")).Tooltip(func() string {
						if info.InstallCmd != "" {
							return "安装命令: " + info.InstallCmd
						}
						return hint
					})
				}
			})
			ui.Dynamic(func() {
				running := langToolRunning.Get()
				if running != "" {
					if running == info.Language {
						ui.Row().
							Style(s.Height(28), s.PaddingX(10), s.Radius(7), s.Gap(6), s.Align(s.Center),
								s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder)).
							Children(func() {
								iconEl("loader-circle", 12, cAccent)
								ui.Text("安装中…").Style(s.FontSize(11.5), s.TextColor(cTextSecond))
							})
					} else {
						ui.Box().
							Style(s.Height(28), s.PaddingX(12), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
								s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.Opacity(0.5)).
							Children(func() {
								ui.Text("安装").Style(s.FontSize(11.5), s.TextColor(cTextMuted))
							})
					}
					return
				}
				if info.Installed {
					ui.Row().
						Style(s.Height(26), s.PaddingX(9), s.Radius(7), s.Gap(5), s.Align(s.Center),
							s.Background(s.RGBA(87, 170, 90, 0.14))).
						Children(func() {
							ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(cSuccess))
							ui.Text("已就绪").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cSuccess))
						})
					return
				}
				if info.InstallCmd == "" {
					ui.Text("不可自动安装").Style(s.FontSize(11.5), s.TextColor(cTextFaint))
					return
				}
				kind := info.Language
				ui.Box().
					Style(s.Height(28), s.PaddingX(13), s.Radius(7), s.Background(cAccent),
						s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(cAccentHover)), s.Pressed(s.Background(cAccentPress)), motionFast).
					Tooltip("运行: " + info.InstallCmd).
					OnClick(func() { a.installLanguageServer(kind) }).
					Children(func() {
						ui.Text("安装").
							Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(cWhite))
					})
			})
		})
}

// languageServiceSummaryCard is the compact language-service card on the
// "功能" settings page, with a shortcut to the full server manager.
func (a *App) languageServiceSummaryCard() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text("语言服务").
			Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextMuted),
				s.LetterSpacing(0.2), s.PaddingLeft(2))
		ui.Column().
			Style(s.Width(s.Fill), s.Radius(10), s.Background(cElev), s.BorderWidth(1),
				s.BorderColor(cBorder), s.Overflow(s.Clip)).
			Children(func() {
				ui.Dynamic(func() {
					list := *langToolList.Get()
					for i, info := range list {
						if i > 0 {
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle))
						}
						rowInfo := info
						ui.Row().
							Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(10), s.Gap(10), s.Align(s.Center)).
							Children(func() {
								iconEl(expuiPath(langServerIconKey(rowInfo.Language)), 16, cTextSecond)
								ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(7), s.Align(s.Center)).Children(func() {
										ui.Text(langServerDisplayName(rowInfo.Language)).
											Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextStrong), s.NoWrap(true))
										ui.Text(rowInfo.Name).
											Style(s.FontSize(11), s.TextColor(cTextMuted), s.Font(fontMono),
												s.Grow(1), s.MinWidth(0), s.NoWrap(true), s.Ellipsis("…"))
									})
									ui.Text(func() string {
										if rowInfo.Installed {
											return "已安装 · " + shortToolPath(rowInfo.Path)
										}
										return "未安装 · 可在语言服务器页面一键安装"
									}).Style(s.FontSize(11), s.TextColor(cTextMuted), s.Width(s.Fill), s.MinWidth(0),
										s.NoWrap(true), s.Ellipsis("…"))
								})
								if rowInfo.Installed {
									ui.Box().
										Style(s.Height(22), s.PaddingX(8), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
											s.Background(s.RGBA(87, 170, 90, 0.14))).
										Children(func() {
											ui.Text("就绪").Style(s.FontSize(11), s.TextColor(cSuccess))
										})
								} else {
									ui.Box().
										Style(s.Height(22), s.PaddingX(8), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
											s.Background(cInput)).
										Children(func() {
											ui.Text("未安装").Style(s.FontSize(11), s.TextColor(cTextMuted))
										})
								}
							})
					}
					if len(list) > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle))
					}
					ui.Row().
						Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(9), s.Gap(8), s.Align(s.Center),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), motionFast).
						OnClick(func() {
							a.lspToolsSync()
							a.settingsTab.Set("servers")
						}).
						Children(func() {
							iconEl("settings", 13, cTextMuted)
							ui.Text("管理语言服务器").Style(s.FontSize(12), s.TextColor(cTextSecond))
							ui.Spacer().Style(s.Grow(1))
							iconEl("chevron-right", 13, cTextFaint)
						})
				})
			})
	})
}
