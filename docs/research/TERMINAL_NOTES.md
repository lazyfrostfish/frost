# mygo terminal plugin — Orbit research notes

Research for task-4 (terminal-probe). Scope: notes only, no app wiring.

Sources read (module cache, v1.0.0-beta.15):

- `C:\Users\Administrator\go\pkg\mod\github.com\egoist\mygo@v1.0.0-beta.15\docs-zh\plugins\terminal.md` (402 lines)
- `...\plugins\terminal\terminal.go`, `view.go`, `font.go`, `theme.go`, `library.go`, `pty_windows.go`
- `...\examples\terminal\main.go` (45 lines) and its `mygo.json`
- API names/signatures re-checked with `go doc` against the compiled probe (see §8)

## 1. Bottom line

- Import: `github.com/egoist/mygo/plugins/terminal`.
- Create with `term, err := terminal.New(terminal.Options{...})` **once, outside a view builder**
  (e.g. inside `mygo.App.WhenReady`). It loads the native libghostty-vt library and starts the PTY program.
- Show it with `terminal.View(term)` **inside a `ui.View(func(){...})` builder**, sized like any element:
  `terminal.View(term).Style(s.Width(s.Fill), s.Height(s.Fill)).Focus()`.
  `Focus()` returns **no value** — in Go it is a statement, not something you can use in an expression
  (the probe first failed exactly there, see §8). Clicking the view also focuses it.
- One terminal can be shown in one view at a time. The program starts when a view first shows the
  terminal (so it can size the first screen to the view); with no view it starts 500 ms after `New`
  at 80×24.
- Close it from the window close hook: `win.OnClosed(func(){ term.Close() })`.
- `terminal.Load()` can be called before `New` to surface a missing native library early.

## 2. Minimal correct snippet (verbatim shape from docs-zh/plugins/terminal.md:9-35)

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		term, err := terminal.New(terminal.Options{})
		if err != nil {
			log.Fatal(err)
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title: "Terminal",
			Content: ui.View(func() {
				terminal.View(term).Style(s.Width(s.Fill), s.Height(s.Fill)).Focus()
			}),
		})
		win.OnClosed(func() { term.Close() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

This is the docs' own main; `examples/terminal/main.go` is the same app plus `Width: 760, Height: 480`
and a `ready` channel for `OnTitle`/`OnExit` (see §6).

## 3. Orbit panel sketch (Windows, auto-run `go run .`)

Adapted from the docs/examples; uses the `ready` channel pattern from `examples/terminal/main.go`.
Called from `mygo.App.WhenReady`.

```go
// Call only from mygo.App.WhenReady (main thread, before mygo.App.Run()).
func OpenTerminalPanel() *terminal.Terminal {
	var win *mygo.Window
	ready := make(chan struct{})

	term, err := terminal.New(terminal.Options{
		// Auto-run the app in the project dir; -NoExit keeps the pane open
		// after `go run .` ends.
		Command: []string{"pwsh", "-NoLogo", "-NoExit", "-Command", "go run ."},
		Dir:     `D:\Works\Go\Orbit`,
		Env:     []string{"ORBIT_TERMINAL=1"},
		Font:    terminal.Font{Family: "JetBrains Mono", Size: 14},
		Theme:   terminal.DarkTheme(), // follows the window when nil
		Cursor:  terminal.CursorBar,   // block when zero
		OnTitle: func(title string) { <-ready; win.SetTitle(title) },
		OnExit:  func(int) { <-ready; win.Close() },
	})
	if err != nil {
		log.Fatal(err)
	}

	win = mygo.NewWindow(mygo.WindowOptions{
		Title: "Orbit — Terminal",
		Content: ui.View(func() {
			terminal.View(term).Style(s.Width(s.Fill), s.Height(s.Fill)).Focus()
		}),
	})
	close(ready)
	win.OnClosed(func() { term.Close() })
	return term
}
```

After the terminal is open, type a command instead of passing `Command`:

```go
term.Send([]byte("go run .\r")) // "\r" = Enter; Send writes to the program's stdin/PTY
```

Alternatives for Windows: leave `Command` empty and the plugin itself picks
`pwsh.exe` → `powershell.exe` → `%COMSPEC%` → `cmd.exe` (see §7).

## 4. Options (terminal.Options, terminal.go:75)

Most important fields for Orbit:

| Field | Type | Notes |
| --- | --- | --- |
| `Command` | `[]string` | Program + args. Empty = login shell: `$SHELL`, else `/bin/zsh` (macOS), `/bin/sh`; on Windows PowerShell. Passed on Windows as `[]string{"pwsh", ...}` if given explicitly. |
| `Dir` | `string` | Working directory. Empty = user's home. |
| `Env` | `[]string` | Extra `KEY=value` entries; added to the app's environment. Plugin sets `TERM=xterm-256color`, `COLORTERM=truecolor`, and a UTF-8 `LANG` when no locale is set (non-Windows). |
| `Font` | `terminal.Font` | Zero = system monospace at 13 DIPs. `Font{Family: "JetBrains Mono", Size: 14}`; `ui.RegisterFont` adds app fonts (Orbit has JetBrainsMono ttf in `assets/fonts`). |
| `Theme`, `DarkTheme` | `*terminal.Theme` | `terminal.DarkTheme()` / `LightTheme()` use window colors + VS Code palette. Nil = follows window appearance. `GhosttyTheme(name)`, `ParseGhosttyTheme`, `GhosttyThemes()` exist. |
| `Cursor`, `NoBlink` | `CursorStyle`, `bool` | `CursorBlock` = 0 default, `CursorBar`, `CursorUnderline`; programs can change shape. |
| `Scrollback` | `int` | Bytes kept above the screen; 0 → 10 MB, negative → none. |
| `Padding` | `terminal.Padding{X, Y float32}` | DIPs around grid; zero → X=6, Y=4; negative → none. `PaddingColor` (`PaddingBackground` zero, `PaddingExtend`, `PaddingExtendAlways`). |
| `ScrollMultiplier` | `terminal.ScrollMultiplier` | `Discrete` (wheel lines, default 3; on Windows scaled by the OS "lines to scroll" setting), `Precision`. `SetScrollMultiplier` at runtime. |
| `MinimumContrast` | `float32` | WCAG 1–21; zero = none. |
| `Transparent` | `bool` | Leaves terminal background undrawn. |
| `ClipboardRead` | `ClipboardAccess` | `ClipboardDeny` default; `ClipboardAllow`, `ClipboardAsk` (+ `OnClipboardRequest`). `NoClipboardWrite` denies OSC 52 writes. |
| `RightClick` | `RightClickAction` | `RightClickContextMenu` default; `RightClickPaste`, `RightClickCopy`, `RightClickCopyOrPaste`, `RightClickIgnore`. |
| `CopyOnSelect` | `CopyOnSelect` | `CopyOnSelectNone` default, `CopyOnSelectClipboard`. |
| `OptionAsAlt` | `bool` | macOS only (Option = Alt/Meta). |
| `ShellIntegration` | `bool` | Local zsh prompt marks (OSC 133) only; no effect on Windows. Default off. |
| `Keybinds`, `NoDefaultKeybinds` | `[]Keybind`, `bool` | Extra bindings over `terminal.DefaultKeybinds()`. |
| `OnTitle`, `OnExit`, `OnBell`, `OnNotify` | funcs | Run on the terminal's goroutine (may run before the window exists → `ready` channel). |
| `OnDirChange`, `OnShellStatus`, `OnResize`, `OnSearch`, `OnCopy`, `OnHoverLink`, `OnPaste`, `OnDrop`, `OnKey`, `OnScroll`, `OnZoom`, `OnClear`, ... | callbacks | See `go doc github.com/egoist/mygo/plugins/terminal.Options` for the full list (large). |
| `Conn` | `io.ReadWriteCloser` | Terminal over a connection instead of a local program (`Command`, `Dir`, `Env` ignored). `ResizeByConn` for server-owned size. Not needed for Orbit. |
| `NoExitMessage` | `bool` | Suppress "[Process exited]" line on program end. |
| `ImageLimit` | `int64` | Kitty graphics storage; 0 → 320 MB. |

`terminal.Font` fields: `Family string` (comma list; "" = system monospace), `Size float32` (DIPs;
0 → 13), `Weight int` (100–900; 0 → 400), `Features []string`, `CellWidth float32` (1 default),
`LineHeight float32` (1 default), `Thicken bool`, `Antialiased bool` (last two macOS only).

## 5. Terminal methods (safe from any goroutine)

From `go doc .../terminal.Terminal`:

- Input: `Send(data []byte)` — write to program (use `"\r"` for Enter), `Paste(text string)`,
  `PasteData(d transfer.Data)`.
- Lifecycle: `Close() error` (hang up; frees), `Done() <-chan struct{}` (closed after program exits),
  `ExitCode() int` (-1 if it could not start).
- State: `Title() string` (OSC 0/2), `Dir() string` (OSC 7 only, may be ""), `Size() (cols, rows int)`,
  `Text() string`, `Snapshot() []byte`, `History() []byte`, `ShellStatus() ShellStatus`,
  `ProgramStatuses() []ProgramStatus`, `RowText(y int) string`, `CursorRow() (row int, alt bool)`.
- Sizing/theme/font at runtime: `Resize(cols, rows int)`, `ResizePixels(...)`, `SetFont(Font)`,
  `SetTheme(theme, dark *Theme)`, `UseTheme(*Theme)`, `SetScrollMultiplier`, `SetMinimumContrast`,
  `SetCopyOnSelect`, `SetRightClick`, `SetLinkClickEnabled`, `SetCopyVisibleOnly`, `SetCursorPainter`.
- Screen: `ClearScreen() bool`, `ClearScrollback()`, `ScrollToBottom()`, `ScrollToRow(row int)`,
  `ClearSelection()`, `Search(text string)` + `SearchNext/SearchPrevious/EndSearch/SearchStatus`.
- `EditMenu(m *ui.Menu)` exposes Copy/Paste/Select All to app menus.

## 6. Lifecycle / callback gotchas

- `New` must be called **once, outside the view builder**. `terminal.View` goes inside `ui.View(...)`.
- `View` is retained: output changes repaint only changed rows; the element is cheap to rebuild.
- A terminal shows in **one view at a time**. Its size (in font cells) sets the PTY size.
- Callback threading: `OnTitle`, `OnExit`, `OnBell`, `OnNotify` run on a terminal goroutine and may
  fire before `NewWindow` has assigned `win`. Use the example's pattern: declare `var win *mygo.Window`,
  `ready := make(chan struct{})`, callbacks begin with `<-ready`, then after `win = mygo.NewWindow(...)`
  do `close(ready)`. (`examples/terminal/main.go` does exactly this.)
- Without a view for 500 ms, the program starts anyway at 80×24.
- On exit the terminal writes a dim "[Process exited]" line (or "[Disconnected]" with Conn) unless
  `NoExitMessage`; `OnExit`, `Done`, `ExitCode` are unaffected.
- `win.OnClosed(func(){ term.Close() })` is the documented cleanup; `defer term.Close()` in main also fine.

## 7. Windows caveats

- **OS requirement**: Windows 10 1903/1809+ with ConPTY, x64 and arm64 (docs line 378:
  "Windows 10 1809 或更高版本上，其 ConPTY 运行程序"). `pty_windows.go` returns
  "pty: ConPTY needs Windows 10 1809 or later" on older builds.
- **Default shell**: `pwsh.exe` → `powershell.exe` → `%COMSPEC%` → `cmd.exe` (via `exec.LookPath`).
  On Windows PowerShell is used for the empty `Command` (docs line 78). Passing an explicit
  `Command: []string{"pwsh", "-NoLogo", "-NoExit", "-Command", "go run ."}` is the way to auto-run.
- **Native library**: `ghostty-vt.dll` must be present. `mygo build` / `mygo dev` bundle it into
  app resources; plain `go run` / `go test` download it once to `<cache>/mygo/natives/` (SHA-256
  checked). `terminal.Load()` returns an error if missing; `terminal.LibraryPath()` shows the path;
  `$MYGO_GHOSTTY_VT` overrides the library path. Applications built without the CLI (go run) need
  network/cache on first run.
- **Keys**: on Windows the defaults additionally include Ctrl+C = ActionCopy, Ctrl+V = ActionPaste,
  Ctrl+Shift+K = ActionClearScreen, Ctrl+Shift+PageUp/Down = page scroll, Ctrl+Shift+Home/End.
  Ctrl+C/Ctrl+V copy/paste bindings are **performable** (only intercept when a selection/clipboard
  operation is valid) so Ctrl+C still interrupts a running program when nothing is selected.
  Linux/Windows base defaults remain Ctrl+Shift+C/V and Ctrl+Insert / Shift+Insert.
- **win32-input-mode**: once ConPTY asks for mode 9001, keys are sent as console input records, so
  Shift+Enter keeps its Shift (docs line 47).
- **Wheel**: on Windows scroll lines respect the OS "lines to scroll" setting (default 3) — docs
  line 85/163.
- **Locale**: the plugin sets `LANG=en_US.UTF-8` only on non-Windows; don't rely on it.
- **ShellIntegration**: zsh-only — no effect on Windows.
- `OptionAsAlt`, `Thicken`, `Antialiased` are macOS-only (no effect on Windows).
- Paths: `OpenLink` accepts Windows paths printed by programs (drive-letter paths); file links work.
- `mygo.json` / `minimumSystemVersion: "13.0"` is a macOS packaging requirement only — irrelevant
  for Windows (docs line 378).

## 8. Compile probe (`internal/termprobe`) and module note

Created `D:\Works\Go\Orbit\internal\termprobe\probe.go` — compile-only API probe (package can
never be imported/run: `terminal.New` starts a shell and `terminal.Load` loads a native library).
It exercises: `terminal.New(terminal.Options{...})` with all fields above; `terminal.View(t)` +
`Style(s.Width(s.Fill), s.Height(s.Fill))`; `el.Focus()` as a statement; `t.Send([]byte(line+"\r"))`;
`t.Title()`, `t.Dir()`, `t.Size()`, `t.ExitCode()`, `t.Text()`, `t.Close()`.

Build result: **PASS** (plain command, after the root module was tidied):

```
cd D:\Works\Go\Orbit
go build ./internal/termprobe/     # exit 0
go vet ./internal/termprobe/       # exit 0
```

Module note (was a blocker during the first build): plain `go build ./internal/termprobe/` first failed with

```
missing go.sum entry for module providing package github.com/go-text/typesetting/segmenter
(imported by github.com/egoist/mygo/internal/text);
  C:\...\mygo@v1.0.0-beta.15\internal\text\edit.go:8:2
```

Root go.mod initially required mygo + 6 indirect modules but had no `github.com/go-text/typesetting`
entry in go.sum (mygo's ui/text path needs it). Root files were outside this task's write scope,
so the probe was first verified with an alternate modfile copy in the same dir:

```
Copy-Item go.mod internal\termprobe\probe.mod
Copy-Item go.sum internal\termprobe\probe.sum
go mod tidy -modfile=internal/termprobe/probe.mod
```

After that tidy: `probe.mod` requires mygo directly and adds `github.com/go-text/typesetting v0.3.5
// indirect`; `probe.sum` (20 lines) adds go-text/typesetting(+typesetting-utils), x/net v0.59.0.
Lead then ran `go mod tidy` at the repo root: root go.mod now directly requires mygo and adds
`github.com/go-text/typesetting v0.3.5 // indirect`; root go.sum is 20 lines; plain
`go build ./internal/termprobe/` now passes (exit 0, re-verified).
Quirk: in pwsh the `-modfile` argument must be quoted (`go build "-modfile=internal/termprobe/probe.mod" ...`),
otherwise Go loses the `.mod` suffix.

One compile error was fixed on the way: `terminal.View(t).Style(...).Focus() (no value) used as
value` — `Focus()` returns nothing; split into `el := ...; el.Focus(); return el`.

Files: `internal/termprobe/probe.go` (55 lines), plus `probe.mod`/`probe.sum` (alt-modfile copies kept as build evidence).
