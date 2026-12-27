package appui

import (
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"unicode"

	"orbit/internal/core/lsp"
	"orbit/internal/lang"
	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// lspServerOverride is the persisted custom launch spec of one language
// server (Settings > Language Servers > Custom executable).
type lspServerOverride struct {
	Command string `json:"command,omitempty"`
	Args    string `json:"args,omitempty"`
}

var (
	lspOverridesSig = ui.NewSignalFunc(map[string]lspServerOverride{}, func(a, b map[string]lspServerOverride) bool {
		if len(a) != len(b) {
			return false
		}
		for k, v := range a {
			if b[k] != v {
				return false
			}
		}
		return true
	})
	lspSettingsQuery    = ui.NewSignal("")
	lspSettingsSelected = ui.NewSignal("go")
	lspSettingsEditLang = ui.NewSignal("")
	lspSettingsEditCmd  = ui.NewSignal("")
	lspSettingsEditArgs = ui.NewSignal("")
)

func cloneLspOverrides(src map[string]lspServerOverride) map[string]lspServerOverride {
	out := map[string]lspServerOverride{}
	for k, v := range src {
		out[k] = v
	}
	return out
}

func lspOverridesCopy() map[string]lspServerOverride {
	return cloneLspOverrides(lspOverridesSig.Peek())
}

// parseArgsString splits a command-line argument string, honouring single
// and double quotes. Outside quotes a backslash only escapes whitespace and
// quote characters (so Windows paths like C:\tools\server.exe keep their
// backslashes); inside double quotes it escapes only \" and \\.
func parseArgsString(s string) []string {
	var out []string
	var b strings.Builder
	var quote rune
	inToken := false
	rs := []rune(s)
	flush := func() {
		if inToken {
			out = append(out, b.String())
			b.Reset()
			inToken = false
		}
	}
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if quote != 0 {
			if r == quote {
				quote = 0
				inToken = true
				continue
			}
			if quote == '"' && r == '\\' && i+1 < len(rs) && (rs[i+1] == '"' || rs[i+1] == '\\') {
				b.WriteRune(rs[i+1])
				i++
				inToken = true
				continue
			}
			b.WriteRune(r)
			inToken = true
			continue
		}
		switch {
		case r == '"' || r == '\'':
			quote = r
			inToken = true
		case r == '\\' && i+1 < len(rs) && (unicode.IsSpace(rs[i+1]) || rs[i+1] == '"' || rs[i+1] == '\'' || rs[i+1] == '\\'):
			b.WriteRune(rs[i+1])
			i++
			inToken = true
		case unicode.IsSpace(r):
			flush()
		default:
			b.WriteRune(r)
			inToken = true
		}
	}
	flush()
	return out
}

// applyLSPOverrides copies the saved custom server configs to the service.
func (a *App) applyLSPOverrides() {
	src := lspOverridesCopy()
	out := map[string]orbit.LSPServerOverride{}
	for id, ov := range src {
		cmd := strings.TrimSpace(ov.Command)
		args := parseArgsString(ov.Args)
		if cmd == "" && len(args) == 0 {
			continue
		}
		out[id] = orbit.LSPServerOverride{Command: cmd, Args: args}
	}
	a.svc.SetLSPServerOverrides(out)
}

func (a *App) saveLSPOverride(id string) {
	if id == "" {
		return
	}
	cmd := strings.TrimSpace(lspSettingsEditCmd.Peek())
	rawArgs := strings.TrimSpace(lspSettingsEditArgs.Peek())
	m := lspOverridesCopy()
	if cmd == "" && rawArgs == "" {
		delete(m, id)
	} else {
		m[id] = lspServerOverride{Command: cmd, Args: rawArgs}
	}
	lspOverridesSig.Set(m)
	a.applyLSPOverrides()
	a.persistSettings()
	a.lspReload()
	a.restartLSPForLang(id)
	if cmd == "" && rawArgs == "" {
		a.toast("已恢复默认语言服务器配置")
		return
	}
	if cmd != "" {
		if _, err := lsp.LookPath(cmd); err != nil {
			a.toast("已保存自定义配置（未找到可执行文件：" + cmd + "）")
			return
		}
	}
	a.toast("已保存自定义配置：" + lang.Label(id))
}

func (a *App) resetLSPOverride(id string) {
	m := lspOverridesCopy()
	delete(m, id)
	lspOverridesSig.Set(m)
	lspSettingsEditCmd.Set("")
	lspSettingsEditArgs.Set("")
	a.applyLSPOverrides()
	a.persistSettings()
	a.lspReload()
	a.restartLSPForLang(id)
	a.toast("已恢复默认语言服务器配置")
}

// restartLSPForLang re-opens the active tab of a language so a freshly saved
// custom launch configuration is applied immediately.
func (a *App) restartLSPForLang(id string) {
	if t := a.activeTab(); t != nil && lspLangKey(t.lang) == id {
		a.lspDidOpen(t)
	}
}

func lspOverrideActive(ov lspServerOverride) bool {
	return strings.TrimSpace(ov.Command) != "" || strings.TrimSpace(ov.Args) != ""
}

// lspSettingsView is the redesigned "语言服务器" settings page: a searchable
// language list on the left, and the selected language's servers, install
// status and custom executable/arguments on the right, like OpenIDEA.
func (a *App) lspSettingsView() {
	// Load the editor fields whenever another language is selected.
	safeEffect(func() {
		sel := lspSettingsSelected.Get()
		if lspSettingsEditLang.Peek() == sel {
			return
		}
		lspSettingsEditLang.Set(sel)
		ov := lspOverridesCopy()[sel]
		lspSettingsEditCmd.Set(ov.Command)
		lspSettingsEditArgs.Set(ov.Args)
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("语言服务行为",
			settingsBoolRow("内联提示", "在代码中显示语言服务器推断的类型、参数名等提示，不修改文件内容", setInlayHints, true),
			settingsBoolRow("问题面板", "在状态栏显示错误与警告入口，点击打开按文件列出诊断的问题面板", setProblemsPanel, true),
			settingsBoolRow("启动所有项目的语言服务器", "打开项目时直接启动找到的语言服务器，不再询问（服务器可能运行项目中的代码）", setLspStartAll, false),
			settingsNumberRow("初始化超时（秒）", "等待语言服务器完成初始化的最长时间（5–120 秒，默认 120）", setLspTimeout, 5, 120, 1, 120, 100),
		)

		// Search + list/detail workspace.
		ui.Dynamic(func() {
			list := *langToolList.Get()
			infos := make([]orbit.LSPToolInfo, len(list))
			copy(infos, list)
			sort.SliceStable(infos, func(i, j int) bool {
				ni, nj := infos[i].DisplayName, infos[j].DisplayName
				if ni == "" {
					ni = lang.Label(infos[i].Language)
				}
				if nj == "" {
					nj = lang.Label(infos[j].Language)
				}
				return strings.ToLower(ni) < strings.ToLower(nj)
			})
			overrides := lspOverridesSig.Get()
			query := strings.ToLower(strings.TrimSpace(lspSettingsQuery.Get()))
			var filtered []orbit.LSPToolInfo
			for _, info := range infos {
				name := info.DisplayName
				if name == "" {
					name = lang.Label(info.Language)
				}
				ov := overrides[info.Language]
				hay := strings.ToLower(name + " " + info.Language + " " + info.Name + " " + ov.Command)
				if query != "" && !strings.Contains(hay, query) {
					continue
				}
				filtered = append(filtered, info)
			}
			selID := lspSettingsSelected.Get()
			var sel orbit.LSPToolInfo
			found := false
			for _, info := range infos {
				if info.Language == selID {
					sel, found = info, true
					break
				}
			}
			if !found && len(infos) > 0 {
				sel = infos[0]
			}

			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
				// Left: searchable language list.
				ui.Column().
					Style(s.Width(252), s.Height(560), s.Radius(10), s.Background(cElev), s.BorderWidth(1),
						s.BorderColor(cBorder), s.Overflow(s.Clip)).
					Children(func() {
						ui.Row().Style(s.Height(38), s.Width(s.Fill), s.PaddingLeft(9), s.PaddingRight(7), s.Gap(6), s.Align(s.Center),
							s.BorderWidth(0, 0, 1, 0), s.BorderColor(cBorderSubtle)).Children(func() {
							iconEl("search", 13, cTextMuted)
							ui.TextInputBase(lspSettingsQuery).
								Placeholder("搜索语言或服务器").
								OnSubmit(func() {}).
								Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(24), s.Padding(0),
									s.FontSize(12), s.TextColor(cText), s.Background(s.Transparent), s.BorderWidth(0))
							ui.Show(func() bool { return lspSettingsQuery.Get() != "" }, func() {
								ui.Box().
									Style(s.Width(18), s.Height(18), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
										s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover))).
									OnClick(func() { lspSettingsQuery.Set("") }).
									Children(func() { iconEl("x", 11, cTextMuted) })
							})
						})
						ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Padding(6), s.Gap(1)).Children(func() {
								if len(infos) == 0 {
									ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(6), s.Align(s.Center)).Children(func() {
										iconEl("loader-circle", 18, cTextFaint)
										ui.Text("正在检测语言服务器…").Style(s.FontSize(11.5), s.TextColor(cTextMuted))
									})
									return
								}
								if len(filtered) == 0 {
									ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(5), s.Align(s.Center)).Children(func() {
										iconEl("search", 18, cTextFaint)
										ui.Text("没有匹配的语言").Style(s.FontSize(11.5), s.TextColor(cTextMuted))
										ui.Text("试试语言名、服务器名或命令").Style(s.FontSize(10.5), s.TextColor(cTextFaint))
									})
									return
								}
								for _, info := range filtered {
									info := info
									selected := info.Language == sel.Language
									name := info.DisplayName
									if name == "" {
										name = lang.Label(info.Language)
									}
									ov := overrides[info.Language]
									ui.Row().
										Style(s.Width(s.Fill), s.Height(42), s.Radius(6), s.PaddingLeft(8), s.PaddingRight(8),
											s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)),
											s.Dynamic(func() s.Attr {
												if selected {
													return s.Background(cSelected)
												}
												return s.Background(s.Transparent)
											})).
										OnClick(func() { lspSettingsSelected.Set(info.Language) }).
										Children(func() {
											iconElDyn(expuiPath(langServerIconKey(info.Language)), 17, func() s.Color {
												if selected {
													return cAccent
												}
												return cTextSecond
											})
											ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
												ui.Text(name).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true), s.Ellipsis("…"),
													s.Dynamic(func() s.Attr {
														if selected {
															return s.TextColor(cTextStrong)
														}
														return s.TextColor(cText)
													}))
												ui.Row().Style(s.Gap(4), s.Align(s.Center), s.MinWidth(0)).Children(func() {
													ui.Text(info.Name).Style(s.FontSize(10.5), s.Font(fontMono), s.TextColor(cTextMuted),
														s.NoWrap(true), s.Ellipsis("…"), s.MinWidth(0))
													if lspOverrideActive(ov) {
														ui.Text("· 自定义").Style(s.FontSize(10), s.TextColor(cAccent), s.Shrink(0))
													}
												})
											})
											if lspToolInstalled(info, ov) {
												ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(cSuccess), s.Shrink(0))
											} else {
												ui.Text("未安装").Style(s.FontSize(10), s.TextColor(cTextFaint), s.Shrink(0))
											}
										})
								}
							})
						})
					})

				// Right: selected language details and custom config. The
				// column grows with its content and the outer page scrolls,
				// so the custom launch fields and Save button are never
				// trapped below a nested scroll viewport.
				ui.Column().
					Style(s.Grow(1), s.MinWidth(0), s.Radius(10), s.Background(cElev), s.BorderWidth(1),
						s.BorderColor(cBorder), s.Overflow(s.Clip)).
					Children(func() {
						if len(infos) == 0 {
							ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
								iconEl("loader-circle", 24, cAccent)
								ui.Text("正在检测语言服务器…").Style(s.FontSize(12.5), s.TextColor(cTextMuted))
							})
							return
						}
						if !found && len(filtered) > 0 {
							// Selection filtered out: keep showing the selected language's detail.
							_ = filtered
						}
						a.lspSettingsDetail(sel, overrides[sel.Language])
					})
			})
		})

		// Install progress / result.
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
								ui.Text("正在安装 "+lang.Label(running)+" 语言服务器…").
									Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
							})
							if info, ok := langServerInfo(running); ok {
								line := info.InstallCmd
								if line == "" && lspInstallKind(info) == "release" {
									line = "从 GitHub Release 自动下载并安装到 " + lsp.ToolsBinDir()
								}
								if line != "" {
									ui.Text(line).
										Style(s.FontSize(11), s.TextColor(cTextMuted), s.Font(fontMono),
											s.NoWrap(true), s.Ellipsis("…")).Tooltip(line)
								}
							}
							ui.Text("首次安装可能需要下载依赖，请保持网络连接；完成后这里会自动更新状态。").
								Style(s.FontSize(11.5), s.TextColor(cTextFaint))
							return
						}
						if errMsg := langToolErr.Get(); errMsg != "" {
							ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
								iconEl("circle-alert", 14, cDanger)
								ui.Text("安装失败").Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cDanger))
							})
							ui.Text(errMsg).Style(s.FontSize(11.5), s.TextColor(cDanger), s.Font(fontMono), s.Width(s.Fill))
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

// lspToolInstalled reports whether a language's preferred server (or its
// custom override command) is available on PATH or in Orbit's private tools
// directory.
func lspToolInstalled(info orbit.LSPToolInfo, ov lspServerOverride) bool {
	if cmd := strings.TrimSpace(ov.Command); cmd != "" {
		_, err := lsp.LookPath(cmd)
		return err == nil
	}
	return info.Installed
}

// openInstallURL opens an external download/documentation page in the
// system browser.
func openInstallURL(url string) {
	if strings.TrimSpace(url) == "" {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

// lspInstallKind returns the install mode of a language server:
// "command" (package manager), "release" (GitHub release download) or
// "manual" (show the embedded install hint).
func lspInstallKind(info orbit.LSPToolInfo) string {
	if info.InstallKind != "" {
		return info.InstallKind
	}
	if info.InstallCmd != "" {
		return "command"
	}
	return "manual"
}

// lspSettingsDetail renders the right-hand panel for one selected language.
func (a *App) lspSettingsDetail(info orbit.LSPToolInfo, ov lspServerOverride) {
	name := info.DisplayName
	if name == "" {
		name = lang.Label(info.Language)
	}
	cmd := strings.TrimSpace(ov.Command)
	custom := lspOverrideActive(ov)
	installed := lspToolInstalled(info, ov)
	path := info.Path
	displayName := info.Name
	if cmd != "" {
		displayName = cmd
		if p, err := lsp.LookPath(cmd); err == nil {
			path = p
		} else {
			path = ""
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
		// Header.
		ui.Row().Style(s.Width(s.Fill), s.Gap(11), s.Align(s.Center)).Children(func() {
			ui.Box().
				Style(s.Width(34), s.Height(34), s.Radius(9), s.Background(cInput), s.BorderWidth(1),
					s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() { iconEl(expuiPath(langServerIconKey(info.Language)), 20, cTextSecond) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
					ui.Text(name).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(cTextStrong), s.NoWrap(true))
					if installed {
						ui.Box().Style(s.Height(19), s.PaddingX(7), s.Radius(5), s.Gap(4), s.Align(s.Center), s.Justify(s.Center),
							s.Background(s.RGBA(87, 170, 90, 0.16))).Children(func() {
							ui.Text("已安装").Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(cSuccess))
						})
					} else {
						ui.Box().Style(s.Height(19), s.PaddingX(7), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
							s.Background(s.RGBA(224, 82, 82, 0.16))).Children(func() {
							ui.Text("未安装").Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(cDanger))
						})
					}
					if custom {
						ui.Box().Style(s.Height(19), s.PaddingX(7), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
							s.Background(cSelected)).Children(func() {
							ui.Text("自定义配置").Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(cAccent))
						})
					}
				})
				ui.Text(displayName).Style(s.FontSize(11.5), s.Font(fontMono), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
			})
			if !installed {
				switch lspInstallKind(info) {
				case "command", "release":
					label, tip := "一键安装", "运行安装命令并自动检测"
					if lspInstallKind(info) == "release" {
						label, tip = "一键下载安装", "从 GitHub Release 自动下载并安装"
					}
					ui.Button(label).Tooltip(tip).
						OnClick(func() { a.installLanguageServer(info.Language) }).
						Disabled(func() bool { return langToolRunning.Get() != "" })
				default:
					if info.InstallURL != "" {
						ui.Button("打开下载页").OnClick(func() { openInstallURL(info.InstallURL) })
					}
					if info.InstallHint != "" {
						ui.Button("复制安装说明").OnClick(func() {
							copyText(info.InstallHint)
							a.toast("已复制安装说明")
						})
					}
				}
			}
		})

		// Active server state (if any).
		ui.Dynamic(func() {
			cur := lspServers.Get()
			for _, srv := range cur {
				if srv.Language != info.Language {
					continue
				}
				ui.Row().Style(s.Width(s.Fill), s.Padding(9, 11), s.Radius(8), s.Background(cInput),
					s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(lspStateColor(srv.State)))
					ui.Text(lspStateLabel(srv.State)).Style(s.FontSize(11.5), s.TextColor(cTextSecond))
					if v := strings.TrimSpace(srv.Version); v != "" {
						ui.Text(v).Style(s.FontSize(10.5), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
					}
					if srv.Error != "" {
						ui.Text(srv.Error).Style(s.FontSize(10.5), s.TextColor(cDanger), s.Grow(1), s.MinWidth(0),
							s.NoWrap(true), s.Ellipsis("…")).Tooltip(srv.Error)
					}
					ui.Spacer().Style(s.Grow(1))
					ui.Button("重启").OnClick(func() { a.lspServe(info.Language, true) }).
						Disabled(func() bool { return lspBusy.Get() })
				})
				break
			}
		})

		// Custom executable / args: shown right under the header (before
		// the long install hints) so the fields and Save button are always
		// reachable without hunting through a nested scroll panel.
		ui.Column().
			Style(s.Width(s.Fill), s.Gap(8), s.Padding(12), s.Radius(8), s.Background(cInput),
				s.BorderWidth(1), s.BorderColor(cBorderSubtle)).
			Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					iconEl("terminal", 13, cTextMuted)
					ui.Text("自定义启动配置").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
					if custom {
						ui.Box().Style(s.Height(17), s.PaddingX(5), s.Radius(4), s.Background(cSelected), s.Align(s.Center)).Children(func() {
							ui.Text("已启用").Style(s.FontSize(9.5), s.TextColor(cAccent))
						})
					}
					ui.Spacer().Style(s.Grow(1))
					ui.Text("留空则使用默认命令自动检测").Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true))
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
						ui.Text("可执行文件").Style(s.FontSize(11), s.TextColor(cTextMuted))
						settingsInputBox(lspSettingsEditCmd, "例如 rust-analyzer.exe 或完整路径（默认："+info.Name+"）", 0)
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
						ui.Text("启动参数").Style(s.FontSize(11), s.TextColor(cTextMuted))
						settingsInputBox(lspSettingsEditArgs, "例如 --stdio 或 --log-file=...", 0)
					})
				})
				if custom {
					summary := "自定义配置：" + cmd
					if args := strings.TrimSpace(ov.Args); args != "" {
						summary += " " + args
					}
					tone := cSuccess
					text := summary + " · 已找到可执行文件"
					if path == "" {
						tone = cDanger
						text = summary + " · 未找到可执行文件，请检查命令或填写完整路径"
					}
					ui.Text(text).Style(s.FontSize(10.5), s.Font(fontMono), s.TextColor(tone),
						s.NoWrap(true), s.Ellipsis("…")).Tooltip(text)
				} else if path != "" {
					ui.Text("当前路径："+path).Style(s.FontSize(10.5), s.TextColor(cTextFaint),
						s.NoWrap(true), s.Ellipsis("…")).Tooltip(path)
				} else {
					ui.Text("当前路径：未在 PATH 中找到 "+info.Name+"，可填写完整路径或先安装").
						Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"))
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					primaryButton("保存并应用", func() { a.saveLSPOverride(info.Language) })
					ui.Button("恢复默认").OnClick(func() { a.resetLSPOverride(info.Language) }).
						Disabled(func() bool { return !custom })
					ui.Spacer().Style(s.Grow(1))
					ui.Button("重新检测").OnClick(func() {
						settingsLoadingMu.Lock()
						settingsLspSynced = false
						settingsLoadingMu.Unlock()
						safeGo("appui goroutine", func() { postUI(a.syncSettingsWork) })
						a.lspToolsSync()
						a.lspReload()
					})
				})
				ui.Text("保存后立即生效，运行中的语言服务会自动重启；参数支持引号包裹带空格的路径。").
					Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.LineHeight(1.5))
			})

		// Installed server entries from the embedded OpenIDEA table.
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text("语言服务器").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
			entries := lang.ServerCommandsFor(info.Language)
			for i, e := range entries {
				_, lookErr := lsp.LookPath(e.Command)
				ok := lookErr == nil
				ui.Row().
					Style(s.Width(s.Fill), s.Padding(9, 10), s.Radius(8), s.Background(cInput),
						s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Gap(8), s.Align(s.Center)).
					Children(func() {
						iconElDyn("circle-check", 13, func() s.Color {
							if ok {
								return cSuccess
							}
							return cTextFaint
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
							ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
								ui.Text(e.Command).Style(s.FontSize(12), s.Font(fontMono), s.TextColor(cText), s.NoWrap(true))
								if i == 0 {
									ui.Text("首选").Style(s.FontSize(10), s.TextColor(cAccent))
								}
								if i == 0 && cmd == "" && info.Installed {
									ui.Text("当前使用").Style(s.FontSize(10), s.TextColor(cSuccess))
								}
							})
							if len(e.Args) > 0 {
								ui.Text(strings.Join(e.Args, " ")).Style(s.FontSize(10.5), s.Font(fontMono), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
							}
							if !ok && e.Install != "" {
								ui.Text(e.Install).Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…")).
									Tooltip(e.Install)
							}
						})
						ui.Text(map[bool]string{true: "已安装", false: "未安装"}[ok]).
							Style(s.FontSize(10.5), s.Dynamic(func() s.Attr {
								if ok {
									return s.TextColor(cSuccess)
								}
								return s.TextColor(cTextFaint)
							}))
					})
			}
			if !installed {
				switch lspInstallKind(info) {
				case "release":
					ui.Text("安装方式：从 GitHub 最新 Release 自动下载并安装到 Orbit 工具目录（无需手动配置）。").
						Style(s.FontSize(11), s.TextColor(cTextMuted), s.LineHeight(1.5))
				case "manual":
					if info.InstallHint != "" {
						ui.Text("安装提示："+info.InstallHint).
							Style(s.FontSize(11), s.TextColor(cTextMuted), s.LineHeight(1.5))
					}
					if info.InstallURL != "" {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							iconEl("external-link", 12, cLink)
							ui.Text(info.InstallURL).Style(s.FontSize(10.5), s.TextColor(cLink), s.NoWrap(true), s.Ellipsis("…")).
								Tooltip(info.InstallURL)
						})
					}
				}
			}
		})
	})
}
