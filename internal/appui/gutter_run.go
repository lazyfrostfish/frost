package appui

import (
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var (
	reGoMain       = regexp.MustCompile(`^\s*func\s+main\s*\(`)
	rePyDunderMain = regexp.MustCompile(`^\s*if\s+__name__\s*==\s*['"]__main__['"]\s*:`)
	rePyDefMain    = regexp.MustCompile(`^\s*(async\s+)?def\s+main\s*\(`)
	reRsMain       = regexp.MustCompile(`^\s*(pub(\([^)]*\))?\s+)?(async\s+)?fn\s+main\s*\(`)
	reCMain        = regexp.MustCompile(`^\s*(?:[A-Za-z_][\w:<>,*&\s]*\s+)?main\s*\(`)
	reJavaMain     = regexp.MustCompile(`^\s*(?:public\s+)?static\s+void\s+main\s*\(`)
	reKotlinMain   = regexp.MustCompile(`^\s*(?:public\s+)?fun\s+main\s*\(`)
	reCSharpMain   = regexp.MustCompile(`^\s*(?:public\s+|private\s+|internal\s+)?static\s+(?:async\s+)?(?:void|int|Task(?:<int>)?)\s+Main\s*\(`)
	reDartMain     = regexp.MustCompile(`^\s*(?:void\s+|Future<void>\s+)?main\s*\(`)
	reSwiftMain    = regexp.MustCompile(`^\s*(?:@main\b|(?:static\s+)?func\s+main\s*\()`)
	reJSFuncMain   = regexp.MustCompile(`^\s*(?:export\s+)?(?:async\s+)?function\s+main\s*\(`)
	reJSMainConst  = regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+main\s*=`)
	reZigMain      = regexp.MustCompile(`^\s*(?:pub\s+)?fn\s+main\s*\(`)
	reScalaMain    = regexp.MustCompile(`^\s*def\s+main\s*\(`)
	reHaskellMain  = regexp.MustCompile(`^\s*main\s*(?:::|=\s)`)
	rePerlMain     = regexp.MustCompile(`^\s*sub\s+main\b`)
	rePHPFuncMain  = regexp.MustCompile(`^\s*(?:public\s+|static\s+)*function\s+main\s*\(`)
	reRubyDefMain  = regexp.MustCompile(`^\s*def\s+(?:self\.)?main\b`)
	reLuaMain      = regexp.MustCompile(`^\s*(?:local\s+)?function\s+main\s*\(`)
	reGDScriptMain = regexp.MustCompile(`^\s*func\s+(_ready|_process|_physics_process)\s*\(`)
)

// findMainLine returns the 0-based line index of the program entry point
// (the main function/method) in lines, or -1 when none is found. Comment
// lines are skipped so a commented-out main is not mistaken for the entry.
func findMainLine(lines []string, patterns ...*regexp.Regexp) int {
	limit := len(lines)
	if limit > 20000 {
		limit = 20000
	}
	for pass, re := range patterns {
		for i := 0; i < limit; i++ {
			trim := strings.TrimSpace(lines[i])
			if trim == "" {
				continue
			}
			if pass == 0 && (strings.HasPrefix(trim, "//") || strings.HasPrefix(trim, "#") ||
				strings.HasPrefix(trim, "*") || strings.HasPrefix(trim, "/*")) {
				continue
			}
			if re.MatchString(lines[i]) {
				return i
			}
		}
	}
	return -1
}

// runSourceText returns the tab's current buffer text (empty when no
// buffer is attached, as in geometry unit tests).
func runSourceText(t *tab) string {
	if t == nil {
		return ""
	}
	if t.buf != nil {
		return t.buf.String()
	}
	if t.st != nil && t.st.Buffer != nil {
		return t.st.Buffer.String()
	}
	return ""
}

// runGutterLine returns the 0-based line the run glyph attaches to: next to
// the main function/method for every supported language, or line 0 for
// top-level scripts that have no explicit main (and as a fallback when no
// main is found).
func runGutterLine(t *tab) int {
	if t == nil {
		return 0
	}
	text := runSourceText(t)
	if text == "" {
		return 0
	}
	lines := strings.Split(text, "\n")
	var idx int
	switch strings.ToLower(fileExt(t.name)) {
	case ".go":
		idx = findMainLine(lines, reGoMain)
	case ".py", ".pyw":
		idx = findMainLine(lines, rePyDunderMain, rePyDefMain)
	case ".rs":
		idx = findMainLine(lines, reRsMain)
	case ".c", ".h", ".cc", ".cpp", ".cxx", ".hpp", ".hh", ".m", ".mm":
		idx = findMainLine(lines, reCMain)
	case ".java":
		idx = findMainLine(lines, reJavaMain)
	case ".kt", ".kts":
		idx = findMainLine(lines, reKotlinMain)
	case ".cs":
		idx = findMainLine(lines, reCSharpMain)
	case ".dart":
		idx = findMainLine(lines, reDartMain)
	case ".swift":
		idx = findMainLine(lines, reSwiftMain)
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx":
		idx = findMainLine(lines, reJSFuncMain, reJSMainConst)
	case ".zig":
		idx = findMainLine(lines, reZigMain)
	case ".scala":
		idx = findMainLine(lines, reScalaMain)
	case ".hs":
		idx = findMainLine(lines, reHaskellMain)
	case ".pl", ".pm":
		idx = findMainLine(lines, rePerlMain)
	case ".php":
		idx = findMainLine(lines, rePHPFuncMain)
	case ".rb":
		idx = findMainLine(lines, reRubyDefMain)
	case ".lua":
		idx = findMainLine(lines, reLuaMain)
	case ".gd":
		idx = findMainLine(lines, reGDScriptMain)
	default:
		idx = -1
	}
	if idx < 0 {
		return 0
	}
	return idx
}

// runGlyphLineTop returns the editor-local Y of the top of the line the run
// glyph is attached to, applying the current scroll offset.
func runGlyphLineTop(t *tab) float64 {
	if t == nil || t.st == nil {
		return 0
	}
	line := runGutterLine(t)
	if line < 0 {
		line = 0
	}
	top := t.st.LineTop(line)
	// Guard against a stale/out-of-range line (the buffer may have changed
	// between the glyph scan and this call).
	if top < 0 || top > 1e9 {
		top = 0
	}
	return top - t.st.ScrollY()
}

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
// gutter, vertically centred on the entry line's row (lineTop is that row's
// top in content coordinates; the scroll offset is applied here). lh is the
// actual row height, visible reports whether the glyph's row intersects r.
func runGlyphGeometry(r ui.Rect, lineTop, scrollY float64, lh, gutterW float32) (x, y, w, h, top float32, visible bool) {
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
	top = r.Y + float32(lineTop-scrollY)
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

// runGlyphOverlay paints a small green play triangle in the gutter next to
// the main entry point (line 0 for top-level scripts) when the file is
// directly runnable. It returns true when the glyph is shown.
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
	x, y, w, h, _, visible := runGlyphGeometry(r, runGlyphLineTop(t), 0, lh, gw)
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
// glyph painted next to the main entry line. It uses the same row geometry
// as runGlyphOverlay, so the click target follows the entry line, scrolling,
// font size and line height.
func runGlyphHit(ev editor.InputEvent, t *tab) bool {
	if t == nil || t.st == nil || ev.Button != 0 || ev.Clicks > 1 {
		return false
	}
	if ev.X < 0 || ev.Y < 0 {
		return false
	}
	lh := runGlyphLineHeight(t)
	gw := t.st.GutterWidth()
	_, _, w, _, top, _ := runGlyphGeometry(ui.Rect{}, runGlyphLineTop(t), 0, lh, gw)
	// A generous hit rect around the triangle, clamped to the gutter so a
	// click in the text area never runs the file.
	hitX0 := float32(4) - 2
	hitX1 := float32(4) + w + 4
	if gw > 0 {
		if lim := gw + 4; lim < hitX1 {
			hitX1 = lim
		}
	}
	// The entry row starts at top; pad a couple of DIPs for easy clicking.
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
