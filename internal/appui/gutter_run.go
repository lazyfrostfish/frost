package appui

import (
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// runEntry describes how the active file should be run from the editor:
// which run target (label shown in the tooltip) and the command to run.
// The command is derived from the file itself rather than only from the
// project-wide run config, so the green ▶ in the gutter of main.go runs
// that file even when the user selected a different run configuration.
type runEntry struct {
	Target  string // e.g. "main.go"
	Command string // full command line, run from the project root (or dir)
}

// fileRunEntry computes the run target of one tab. dir is returned when
// the command should run in a folder other than the project root; ok is
// false when the file cannot be executed directly.
func fileRunEntry(t *tab, projectRoot string) (entry runEntry, dir string, ok bool) {
	if t == nil || t.path == "" || t.large {
		return runEntry{}, "", false
	}
	ext := strings.ToLower(fileExt(t.name))
	switch ext {
	case ".go":
		// A file outside package main (a library) cannot run alone.
		if isGoLibraryFile(t) {
			return runEntry{}, "", false
		}
		rel := relPathForRun(projectRoot, t.path)
		// If the file sits in its own Go module nested inside the project
		// (go.mod is a descendant of the project root), run from that
		// module's folder so `go run main.go` resolves it. A go.mod found
		// *above* the project root does not change the run directory: the
		// command still runs from the project root with the relative path.
		if modDir := goModuleDir(t.path); modDir != "" && projectRoot != "" &&
			sameOrUnderPath(modDir, projectRoot) && !samePath(modDir, projectRoot) {
			relInMod, err := filepath.Rel(modDir, t.path)
			if err != nil || relInMod == "" || strings.HasPrefix(relInMod, "..") {
				relInMod = t.name
			}
			return runEntry{Target: t.name, Command: "go run " + shellQuote(relInMod)}, modDir, true
		}
		return runEntry{Target: t.name, Command: "go run " + shellQuote(rel)}, "", true
	case ".py":
		rel := relPathForRun(projectRoot, t.path)
		return runEntry{Target: t.name, Command: "python " + shellQuote(rel)}, "", true
	case ".rs":
		if projectRoot != "" && exists(joinPath(projectRoot, "Cargo.toml")) {
			return runEntry{Target: t.name, Command: "cargo run"}, "", true
		}
		exe := strings.TrimSuffix(t.name, ".rs")
		if isWindowsHost() {
			exe += ".exe"
		}
		return runEntry{Target: t.name, Command: "rustc " + shellQuote(t.name) + " && " + shellQuote(exeName(exe))}, folderOf(t.path), true
	case ".js", ".mjs", ".cjs":
		rel := relPathForRun(projectRoot, t.path)
		return runEntry{Target: t.name, Command: "node " + shellQuote(rel)}, "", true
	case ".ts":
		return runEntry{Target: t.name, Command: "npx tsx " + shellQuote(t.name)}, folderOf(t.path), true
	case ".php":
		rel := relPathForRun(projectRoot, t.path)
		return runEntry{Target: t.name, Command: "php " + shellQuote(rel)}, "", true
	case ".rb":
		rel := relPathForRun(projectRoot, t.path)
		return runEntry{Target: t.name, Command: "ruby " + shellQuote(rel)}, "", true
	case ".lua":
		return runEntry{Target: t.name, Command: "lua " + shellQuote(t.name)}, folderOf(t.path), true
	case ".sh", ".bash":
		rel := relPathForRun(projectRoot, t.path)
		return runEntry{Target: t.name, Command: "bash " + shellQuote(rel)}, "", true
	case ".ps1":
		rel := relPathForRun(projectRoot, t.path)
		return runEntry{Target: t.name, Command: "pwsh -File " + shellQuote(rel)}, "", true
	case ".java":
		return runEntry{Target: t.name, Command: "java " + shellQuote(t.name)}, folderOf(t.path), true
	case ".kt", ".kts":
		stem := strings.TrimSuffix(t.name, fileExt(t.name))
		jar := stem + ".jar"
		return runEntry{Target: t.name, Command: "kotlinc " + shellQuote(t.name) + " -include-runtime -d " + shellQuote(jar) + " && java -jar " + shellQuote(jar)}, folderOf(t.path), true
	case ".c", ".cpp", ".cc", ".cxx":
		stem := strings.TrimSuffix(t.name, fileExt(t.name))
		cc := "gcc"
		if ext != ".c" {
			cc = "g++"
		}
		exe := stem + ".exe"
		runName := exe
		if !isWindowsHost() {
			exe = "./" + stem
			runName = stem
		}
		return runEntry{Target: t.name, Command: cc + " " + shellQuote(t.name) + " -o " + shellQuote(exeName(exe)) + " && " + shellQuote(runName)}, folderOf(t.path), true
	case ".cs":
		if projectRoot != "" {
			return runEntry{Target: t.name, Command: "dotnet run"}, "", true
		}
	case ".swift":
		return runEntry{Target: t.name, Command: "swift " + shellQuote(t.name)}, folderOf(t.path), true
	case ".dart":
		rel := relPathForRun(projectRoot, t.path)
		return runEntry{Target: t.name, Command: "dart run " + shellQuote(rel)}, "", true
	case ".zig":
		return runEntry{Target: t.name, Command: "zig run " + shellQuote(t.name)}, folderOf(t.path), true
	case ".gd":
		if projectRoot != "" {
			return runEntry{Target: t.name, Command: godotRunCommand(projectRoot)}, "", true
		}
	}
	return runEntry{}, "", false
}

// exeName returns a quoted executable path runnable on every platform.
func exeName(s string) string {
	if strings.HasPrefix(s, "./") {
		return s
	}
	if isWindowsHost() {
		return s
	}
	return "./" + s
}

// isGoLibraryFile reports whether a Go file cannot be run on its own: only
// files in package main have an entry point.
func isGoLibraryFile(t *tab) bool {
	if t == nil || t.buf == nil {
		return true
	}
	text := t.buf.String()
	inBlock := false
	for _, line := range strings.Split(text, "\n") {
		trim := strings.TrimSpace(line)
		if inBlock {
			if idx := strings.Index(trim, "*/"); idx >= 0 {
				trim = strings.TrimSpace(trim[idx+2:])
				inBlock = false
			} else {
				continue
			}
		}
		if strings.HasPrefix(trim, "/*") && !strings.Contains(trim, "*/") {
			inBlock = true
			continue
		}
		if strings.HasPrefix(trim, "package ") {
			fields := strings.Fields(trim)
			return len(fields) < 2 || fields[1] != "main"
		}
	}
	return true
}

func godotRunCommand(projectRoot string) string {
	if projectRoot == "" {
		return "godot"
	}
	if exists(joinPath(projectRoot, "project.godot")) {
		return "godot --path ."
	}
	return "godot"
}

func isWindowsHost() bool {
	return runtime.GOOS == "windows"
}

func fileExt(name string) string {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		return name[i:]
	}
	return ""
}

// relPathForRun returns the path of file relative to root, in the form a
// shell command expects (native separators, quoted when needed).
func relPathForRun(root, file string) string {
	if root == "" || file == "" {
		return file
	}
	r, err := filepath.Rel(root, file)
	if err != nil || r == "" || strings.HasPrefix(r, "..") {
		return file
	}
	return r
}

func folderOf(file string) string {
	if file == "" {
		return ""
	}
	return filepath.Dir(file)
}

// goModuleDir walks up from a Go file looking for go.mod and returns the
// directory containing it ("" when none is found).
func goModuleDir(path string) string {
	dir := folderOf(path)
	for i := 0; dir != "" && i < 12; i++ {
		if exists(joinPath(dir, "go.mod")) {
			return dir
		}
		next := folderOf(dir)
		if next == dir {
			break
		}
		dir = next
	}
	return ""
}

func joinPath(a, b string) string { return filepath.Join(a, b) }

// sameOrUnderPath reports whether path is base itself or inside base.
func sameOrUnderPath(path, base string) bool {
	if path == "" || base == "" {
		return false
	}
	lp, lb := strings.ToLower(filepath.Clean(path)), strings.ToLower(filepath.Clean(base))
	if lp == lb {
		return true
	}
	return strings.HasPrefix(lp, lb+string(filepath.Separator))
}

// shellQuote wraps a path in double quotes when it contains characters
// the shell would split on.
func shellQuote(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\"&|<>()^%!") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

// runGutterMarksFor returns no gutter marks: the editable run glyph is drawn
// by runGlyphOverlay (a clickable play triangle painted over the editor)
// rather than by mygo's round gutter dot.
func runGutterMarksFor(t *tab, projectRoot string) []editor.GutterMark {
	return nil
}

// runGlyphGeometry computes the run glyph's paint box inside the editor's
// content box r: a triangle h high (w wide, about 0.82*h) at the left of the
// gutter, vertically centred on the first row. top is the row's top in
// editor-local coordinates (the scroll offset is applied), lh the actual
// row height, visible reports whether the glyph's row intersects r.
func runGlyphGeometry(r ui.Rect, scrollY float64, lh, gutterW float32) (x, y, w, h, top float32, visible bool) {
	if lh < 14 {
		lh = 14
	}
	h = lh * 0.52
	if h < 9 {
		h = 9
	}
	if h > 14 {
		h = 14
	}
	w = h * 0.82
	x = r.X + 4
	top = r.Y + float32(-scrollY)
	y = top + (lh-h)/2
	visible = gutterW > 0 && y+lh >= r.Y && y <= r.Y+r.H
	return
}

// runGlyphLineHeight returns the actual row height of a tab's editor in DIPs:
// the font size times the line height set in Orbit, or 15 * 1.6 when the
// state has no font yet. The paint overlay and the click target share it so
// a click lands on the triangle at every zoom level.
func runGlyphLineHeight(t *tab) float32 {
	if t == nil || t.st == nil {
		return 15 * 1.6
	}
	size := t.st.Font.Size
	if size <= 0 {
		size = float32(setFontSize.Peek())
	}
	mult := t.st.LineHeight
	if mult <= 0 {
		m := float32(setLineHeight.Peek())
		if m <= 0 {
			m = 1.6
		}
		mult = m
	}
	lh := size * mult
	if lh < 14 {
		lh = 14
	}
	return lh
}

// runGlyphOverlay paints a small green play triangle in the gutter of line
// 0 when the file is directly runnable. It returns true when the glyph is
// shown. The triangle is drawn in the editor's content box: x in [3, 3+w],
// vertically centred on the first row.
func runGlyphOverlay(p *ui.Painter, r ui.Rect, t *tab, projectRoot string) bool {
	if t == nil || t.st == nil {
		return false
	}
	if _, _, ok := fileRunEntry(t, projectRoot); !ok {
		return false
	}
	gw := t.st.GutterWidth()
	if gw <= 0 {
		return false
	}
	lh := runGlyphLineHeight(t)
	x, y, w, h, _, visible := runGlyphGeometry(r, t.st.ScrollY(), lh, gw)
	if !visible {
		return true
	}
	var path ui.Path
	path.MoveTo(x, y).LineTo(x+w, y+h/2).LineTo(x, y+h).Close()
	p.FillPath(&path, cSuccess)
	return true
}

// runGlyphHit reports whether an editor-local pointer press (ev.X/ev.Y are
// DIPs from the top-left corner of the editor element) landed on the run
// glyph painted in the gutter of line 0. It uses the same row geometry as
// runGlyphOverlay, so the click target follows scrolling, font size and line
// height.
func runGlyphHit(ev editor.InputEvent, t *tab) bool {
	if t == nil || t.st == nil || ev.Button != 0 || ev.Clicks > 1 {
		return false
	}
	if ev.X < 0 || ev.Y < 0 {
		return false
	}
	lh := runGlyphLineHeight(t)
	gw := t.st.GutterWidth()
	_, _, w, _, top, _ := runGlyphGeometry(ui.Rect{}, t.st.ScrollY(), lh, gw)
	// A generous hit rect around the triangle, clamped to the gutter so a
	// click in the text area never runs the file.
	hitX0 := float32(4) - 2
	hitX1 := float32(4) + w + 4
	if gw > 0 {
		if lim := gw + 4; lim < hitX1 {
			hitX1 = lim
		}
	}
	// Line 0 starts at -scrollY; use the row's full height (not the
	// triangle's), padded a couple of DIPs for easy clicking.
	return ev.X >= hitX0 && ev.X <= hitX1 && ev.Y >= top-2 && ev.Y <= top+lh+2
}

// runGutterHandler intercepts clicks on the run glyph before the editor's
// normal gutter line selection. It returns true when the click was consumed.
func (a *App) runGutterHandler(t *tab, ev editor.InputEvent) bool {
	if ev.Kind != editor.InputPointerDown {
		return false
	}
	if !runGlyphHit(ev, t) {
		return false
	}
	if _, _, ok := fileRunEntry(t, a.currentProjectRoot()); !ok {
		return false
	}
	a.runEntryForTab(t)
	return true
}

func (a *App) currentProjectRoot() string {
	if p := a.project.Peek(); p != nil {
		return p.Root
	}
	return ""
}

// runEntryForTab saves the tab and runs its file-specific command, or the
// project run config when the file has no direct runner.
func (a *App) runEntryForTab(t *tab) {
	if t == nil {
		a.run()
		return
	}
	entry, dir, ok := fileRunEntry(t, a.currentProjectRoot())
	if !ok {
		a.run()
		return
	}
	if t.buf != nil && t.buf.Modified() {
		a.saveTab(t)
		if t.buf.Modified() {
			return
		}
	}
	a.runWithDir(entry.Command, entry.Target, dir)
}

// saveTab saves one specific tab (used when running a file that is not the
// active one, or before starting a run).
func (a *App) saveTab(t *tab) {
	if t == nil || t.buf == nil {
		return
	}
	if setFormatOnSave.Peek() {
		a.formatSync(t)
	}
	a.applySaveCleanups(t)
	if err := a.svc.SaveFileEncoded(t.path, t.buf.String(), tabEncoding(t)); err != nil {
		a.errorToast(err)
		return
	}
	t.buf.MarkSaved()
	a.bump()
	a.lspDidSave(t)
	a.applyLight(a.svc.Refresh())
	a.loadDiagnostics(t.path)
	a.refreshDiffBases()
}
