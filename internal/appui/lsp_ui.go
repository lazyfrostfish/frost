package appui

import (
	"fmt"
	"strings"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// indexStatusBar is the bottom status-bar indicator for language-server
// background indexing / work-done progress: it shows "正在获取" with a
// progress bar (for example Rust Analyzer's roots scanning) only while a
// server is actively working or starting.
func (a *App) indexStatusBar() {
	ui.Dynamic(func() {
		progress := a.lspProgress.Get()
		starting := false
		if len(progress) == 0 {
			for _, info := range lspServers.Get() {
				if info.State == "starting" {
					starting = true
					break
				}
			}
			if !starting {
				return
			}
		}
		var primary orbit.LSPProgressInfo
		hasPrimary := false
		currentLang := ""
		if t := a.activeTabR(); t != nil {
			currentLang = lspLangKey(t.lang)
		}
		for _, p := range progress {
			if currentLang != "" && p.Language == currentLang {
				primary, hasPrimary = p, true
				break
			}
		}
		if !hasPrimary && len(progress) > 0 {
			primary, hasPrimary = progress[0], true
		}
		label := "正在获取"
		percent := float32(-1)
		if hasPrimary && primary.HasPercent {
			percent = float32(primary.Percentage)
			if percent < 0 {
				percent = 0
			}
			if percent > 100 {
				percent = 100
			}
		}
		tooltip := func() string {
			if !hasPrimary {
				return "语言服务器正在启动并建立索引"
			}
			var parts []string
			if t := strings.TrimSpace(primary.Title); t != "" {
				parts = append(parts, t)
			}
			if m := strings.TrimSpace(primary.Message); m != "" {
				parts = append(parts, m)
			}
			if primary.HasPercent {
				parts = append(parts, fmt.Sprintf("%.0f%%", primary.Percentage))
			}
			if len(parts) == 0 {
				return "语言服务器正在建立索引"
			}
			return strings.Join(parts, " · ")
		}()
		ui.Row().
			Style(s.Height(22), s.Radius(5), s.PaddingX(6), s.Gap(6), s.Align(s.Center),
				s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotionFast).
			Tooltip(tooltip).
			OnClick(func() {
				a.lspReload()
				lspOpen.Set(!lspOpen.Peek())
			}).
			Children(func() {
				iconEl("loader-circle", 12, cAccent)
				ui.Text(label).Style(s.FontSize(11), s.TextColor(cTextSecond), s.NoWrap(true))
				ui.Box().
					Style(s.Width(72), s.Height(4), s.Radius(2), s.Background(cBorderSubtle), s.Overflow(s.Clip)).
					Children(func() {
						w := float32(30)
						if percent >= 0 {
							w = 72 * percent / 100
							if w < 3 {
								w = 3
							}
						}
						ui.Box().Style(s.Width(w), s.Height(4), s.Radius(2), s.Background(cAccent))
					})
				if percent >= 0 {
					ui.Text(fmt.Sprintf("%.0f%%", percent)).Style(s.FontSize(10.5), s.TextColor(cTextMuted), s.NoWrap(true), s.MinWidth(28))
				}
				if n := len(progress); n > 1 {
					ui.Text(fmt.Sprintf("+%d", n-1)).Style(s.FontSize(10), s.TextColor(cTextFaint))
				}
			})
	})
}
