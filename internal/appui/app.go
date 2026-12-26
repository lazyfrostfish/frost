package appui

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"orbit/assets"
	"orbit/internal/core"
	"orbit/internal/orbit"
	"orbit/internal/textenc"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// tab is one open file: its buffer and the editor state that shows it.
type tab struct {
	path      string
	rel       string
	name      string
	lang      string
	large     bool
	truncated bool
	buf       *editor.Buffer
	st        *editor.State
	off       func()
	vim       *vimState
	helix     *helixState

	// encoding is the file encoding used for saving; indentSize/indentTabs
	// are optional per-tab overrides of the language indentation defaults.
	encoding   string
	indentSize int
	indentTabs bool

	// language-server sync state (editor_lsp.go)
	lspMu     sync.Mutex
	lspOpened bool
	lspClosed bool
	lspTimer  *time.Timer

	// signature help / inlay hints state (UI thread)
	sigActive bool
	sigSeq    int
	sigTimer  *time.Timer
	inlaySeq  int
}

// appCtx is the window's UI context, captured in view for goroutines that
// need to run a callback on the main thread (postUI).
var (
	appCtx    *ui.Context
	postMu    sync.Mutex
	postQueue []func()
)

// safePost wraps a callback handed to ctx.Post so a panic in a UI callback
// runs into the error log instead of the window's event loop.
func safePost(fn func()) func() {
	return func() {
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic("appui post", r)
			}
		}()
		fn()
	}
}

// postUI runs fn on the main thread from any goroutine, as soon as the
// window can handle it. A panic in fn is logged and never reaches the UI
// loop or crashes the process.
func postUI(fn func()) {
	if fn == nil {
		return
	}
	wrapped := safePost(fn)
	postMu.Lock()
	ctx := appCtx
	if ctx == nil {
		// The view has not been built yet: hold the work until it is, so a
		// background loader never touches signals from its own goroutine.
		postQueue = append(postQueue, wrapped)
		postMu.Unlock()
		return
	}
	postMu.Unlock()
	ctx.Post(wrapped)
}

// setAppCtx records the view's context and flushes work queued before the
// first view build (see postUI).
func setAppCtx(ctx *ui.Context) {
	postMu.Lock()
	appCtx = ctx
	queued := postQueue
	postQueue = nil
	postMu.Unlock()
	if ctx == nil {
		// No window to flush into: keep the work queued for the next build.
		postMu.Lock()
		postQueue = append(queued, postQueue...)
		postMu.Unlock()
		return
	}
	for _, fn := range queued {
		ctx.Post(fn)
	}
}

// App is the state of the window: what the panels show and what the user
// is working on.
type App struct {
	svc *orbit.Service
	win *mygo.Window

	// project data
	recent  *ui.Signal[[]orbit.Recent]
	project *ui.Signal[*orbit.Project]
	tree    *ui.Signal[[]orbit.TreeEntry]
	git     *ui.Signal[orbit.GitInfo]
	gitDet  *ui.Signal[orbit.GitDetailed]
	gitMsg  *ui.Signal[string]
	gitBusy *ui.Signal[bool]
	home    string
	version string

	// workspace
	tabs          *ui.Signal[[]*tab]
	active        *ui.Signal[int]
	split         *ui.Signal[bool]
	splitDir      *ui.Signal[string] // right | down
	splitSize     *ui.Signal[float32]
	splitActive   *ui.Signal[int]
	tick          *ui.Signal[int]
	tabDragPath   *ui.Signal[string]
	tabDropPath   *ui.Signal[string]
	treeTick      *ui.Signal[int]
	expanded      *ui.Set[string]
	selected      *ui.Signal[string]
	selectedPaths *ui.Signal[[]string]

	// layout
	leftSize   *ui.Signal[float32]
	leftOpen   *ui.Signal[bool]
	leftTool   *ui.Signal[string]
	rightSize  *ui.Signal[float32]
	rightOpen  *ui.Signal[bool]
	rightTool  *ui.Signal[string]
	bottomSize *ui.Signal[float32]
	bottomOpen *ui.Signal[bool]
	bottomTool *ui.Signal[string]

	// welcome
	page          *ui.Signal[string] // projects | customize
	recentQuery   *ui.Signal[string]
	themeMoreOpen *ui.Signal[bool]
	// settings dialog
	settingsOpen    *ui.Signal[bool]
	settingsTab     *ui.Signal[string]
	settingsQuery   *ui.Signal[string]
	settingsRefresh *ui.Signal[int]

	// search
	searchQuery *ui.Signal[string]
	searchCase  *ui.Signal[bool]
	searchWord  *ui.Signal[bool]
	searchRegex *ui.Signal[bool]
	searchHits  *ui.Signal[[]orbit.SearchHit]

	// find references
	refs *ui.Signal[[]refItem]

	// git extras
	gitBranches *ui.Signal[[]string]
	gitLog      *ui.Signal[[]orbit.GitCommitInfo]
	gitTab      *ui.Signal[string]
	gitShowLog  *ui.Signal[bool]

	// diff / blame dialogs
	diffOpen  *ui.Signal[bool]
	diffSnap  *ui.Signal[*diffSnapshot]
	blameOpen *ui.Signal[bool]
	blameSnap *ui.Signal[*blameSnapshot]

	// appearance / menus
	viewMode    *ui.Signal[string]
	keymap      *ui.Signal[string]
	hiddenTools *ui.Signal[int]

	// problems and run
	problems    *ui.Signal[[]orbit.IssueInfo]
	lspProgress *ui.Signal[[]orbit.LSPProgressInfo]
	runConfig   *ui.Signal[string]
	runVersion  *ui.Signal[int]
	running     *ui.Signal[bool]
	runExit     *ui.Signal[int]
	runInput    *ui.Signal[string]
	runMu       sync.Mutex
	output      []orbit.RunLine
	runCancel   context.CancelFunc
	runStdin    io.WriteCloser
	runSeq      uint64

	// HTTP client tool
	httpMethod  *ui.Signal[string]
	httpURL     *ui.Signal[string]
	httpHeaders *ui.Signal[string]
	httpBody    *ui.Signal[string]
	httpResp    *ui.Signal[*orbit.HTTPResponse]
	httpBusy    *ui.Signal[bool]
	httpHistory *ui.Signal[[]httpHistoryItem]

	// database tool
	dbKind   *ui.Signal[string]
	dbTarget *ui.Signal[string]
	dbSQL    *ui.Signal[string]
	dbOutput *ui.Signal[*orbit.DBResult]
	dbBusy   *ui.Signal[bool]

	// debugger (DAP)
	debugRunning     *ui.Signal[bool]
	debugStopped     *ui.Signal[bool]
	debugStatus      *ui.Signal[string]
	debugFrames      *ui.Signal[[]orbit.DAPStackFrame]
	debugVars        *ui.Signal[[]orbit.DAPVariable]
	debugOutput      *ui.Signal[[]string]
	debugThread      *ui.Signal[int]
	debugMu          sync.Mutex
	debugBreakpoints map[string][]int
	debugSess        *debugSession

	// update checker
	updateInfo   *ui.Signal[*orbit.UpdateInfo]
	updateBusy   *ui.Signal[bool]
	updateOpen   *ui.Signal[bool]
	updateStatus *ui.Signal[string]
	updatePath   *ui.Signal[string]

	// dialogs
	newFileOpen    *ui.Signal[bool]
	newFolderOpen  *ui.Signal[bool]
	renameOpen     *ui.Signal[bool]
	renameSymOpen  *ui.Signal[bool]
	newBranchOpen  *ui.Signal[bool]
	sshOpen        *ui.Signal[bool]
	remoteOpen     *ui.Signal[bool]
	remoteInput    *ui.Signal[string]
	remoteWSL      *ui.Signal[[]string]
	remoteSSH      *ui.Signal[[]string]
	deleteOpen     *ui.Signal[bool]
	gotoOpen       *ui.Signal[bool]
	newProjectOpen *ui.Signal[bool]
	dlgInput       *ui.Signal[string]
	dlgTarget      *ui.Signal[string]
	dlgDeleteLabel *ui.Signal[string]
	dlgGitInit     *ui.Signal[bool]

	// new-project page state
	newProjectType   *ui.Signal[string]
	newProjectModule *ui.Signal[string]
	newProjectQuery  *ui.Signal[string]
	newProjectSample *ui.Signal[bool]

	// scanning state for the welcome page
	loading *ui.Signal[bool]
	// projectLoading is true while a project's tree and git state load in
	// the background after its window chrome is already on screen.
	projectLoading *ui.Signal[bool]
	// fullShell flips to true after the first frame is on screen; before that
	// the view draws a text-free skeleton so window creation is never blocked
	// by building the whole workbench.
	fullShell *ui.Signal[bool]
	// gitGen tags async git refreshes so stale results are dropped.
	gitGen atomic.Uint64

	// toasts requested from background goroutines: the message is parked
	// under toastMu and toastSeq wakes the UI-thread effect mounted in view
	toastMu   sync.Mutex
	toastText string
	toastSeq  *ui.Signal[int]
}

// New builds the app state from the service's bootstrap state.
func New(svc *orbit.Service) *App {
	st := svc.Bootstrap()
	a := &App{
		svc:     svc,
		recent:  sliceSignal(st.Recent),
		project: ui.NewSignal(st.Project),
		tree:    sliceSignal(st.Tree),
		git: ui.NewSignalFunc(svc.Git(), func(a, b orbit.GitInfo) bool {
			return a.Branch == b.Branch && a.IsGit == b.IsGit && len(a.Changed) == len(b.Changed)
		}),
		gitDet:        ui.NewSignalFunc(svc.GitStatusDetailed(), gitDetailedEqual),
		gitMsg:        ui.NewSignal(""),
		gitBusy:       ui.NewSignal(false),
		home:          st.Home,
		version:       st.Version,
		tabs:          sliceSignal([]*tab{}),
		active:        ui.NewSignal(-1),
		split:         ui.NewSignal(false),
		splitDir:      ui.NewSignal("right"),
		splitSize:     ui.NewSignal[float32](520),
		splitActive:   ui.NewSignal(-1),
		tick:          ui.NewSignal(0),
		tabDragPath:   ui.NewSignal(""),
		tabDropPath:   ui.NewSignal(""),
		treeTick:      ui.NewSignal(0),
		expanded:      ui.NewSet[string](),
		selected:      ui.NewSignal(""),
		selectedPaths: sliceSignal([]string{}),

		leftSize:   ui.NewSignal[float32](268),
		leftOpen:   ui.NewSignal(true),
		leftTool:   ui.NewSignal("project"),
		rightSize:  ui.NewSignal[float32](300),
		rightOpen:  ui.NewSignal(false),
		rightTool:  ui.NewSignal("notifications"),
		bottomSize: ui.NewSignal[float32](240),
		bottomOpen: ui.NewSignal(false),
		bottomTool: ui.NewSignal("run"),

		fullShell:       ui.NewSignal(false),
		page:            ui.NewSignal("projects"),
		recentQuery:     ui.NewSignal(""),
		themeMoreOpen:   ui.NewSignal(false),
		settingsOpen:    ui.NewSignal(false),
		settingsTab:     ui.NewSignal("appearance"),
		settingsQuery:   ui.NewSignal(""),
		settingsRefresh: ui.NewSignal(0),

		searchQuery: ui.NewSignal(""),
		searchCase:  ui.NewSignal(false),
		searchWord:  ui.NewSignal(false),
		searchRegex: ui.NewSignal(false),
		searchHits:  sliceSignal([]orbit.SearchHit{}),

		refs:        sliceSignal([]refItem{}),
		gitBranches: sliceSignal([]string{}),
		gitLog:      sliceSignal([]orbit.GitCommitInfo{}),
		gitTab:      ui.NewSignal("commit"),
		gitShowLog:  ui.NewSignal(true),
		diffOpen:    ui.NewSignal(false),
		diffSnap:    ui.NewSignal((*diffSnapshot)(nil)),
		blameOpen:   ui.NewSignal(false),
		blameSnap:   ui.NewSignal((*blameSnapshot)(nil)),

		viewMode:    ui.NewSignal("standard"),
		keymap:      ui.NewSignal("default"),
		hiddenTools: ui.NewSignal(0),

		problems:    sliceSignal([]orbit.IssueInfo{}),
		lspProgress: sliceSignal([]orbit.LSPProgressInfo{}),
		runConfig:   ui.NewSignal(""),
		runVersion:  ui.NewSignal(0),
		running:     ui.NewSignal(false),
		runExit:     ui.NewSignal(0),
		runInput:    ui.NewSignal(""),

		httpMethod:  ui.NewSignal("GET"),
		httpURL:     ui.NewSignal(""),
		httpHeaders: ui.NewSignal(""),
		httpBody:    ui.NewSignal(""),
		httpResp:    ui.NewSignal((*orbit.HTTPResponse)(nil)),
		httpBusy:    ui.NewSignal(false),
		httpHistory: sliceSignal([]httpHistoryItem{}),

		debugRunning:     ui.NewSignal(false),
		debugStopped:     ui.NewSignal(false),
		debugStatus:      ui.NewSignal("未启动"),
		debugFrames:      sliceSignal([]orbit.DAPStackFrame{}),
		debugVars:        sliceSignal([]orbit.DAPVariable{}),
		debugOutput:      sliceSignal([]string{}),
		debugThread:      ui.NewSignal(1),
		debugBreakpoints: map[string][]int{},

		updateInfo:   ui.NewSignal((*orbit.UpdateInfo)(nil)),
		updateBusy:   ui.NewSignal(false),
		updateOpen:   ui.NewSignal(false),
		updateStatus: ui.NewSignal(""),
		updatePath:   ui.NewSignal(""),

		newFileOpen:      ui.NewSignal(false),
		newFolderOpen:    ui.NewSignal(false),
		renameOpen:       ui.NewSignal(false),
		renameSymOpen:    ui.NewSignal(false),
		newBranchOpen:    ui.NewSignal(false),
		sshOpen:          ui.NewSignal(false),
		remoteOpen:       ui.NewSignal(false),
		remoteInput:      ui.NewSignal(""),
		remoteWSL:        sliceSignal([]string{}),
		remoteSSH:        sliceSignal([]string{}),
		deleteOpen:       ui.NewSignal(false),
		gotoOpen:         ui.NewSignal(false),
		newProjectOpen:   ui.NewSignal(false),
		dlgInput:         ui.NewSignal(""),
		dlgTarget:        ui.NewSignal(""),
		dlgDeleteLabel:   ui.NewSignal(""),
		dlgGitInit:       ui.NewSignal(true),
		newProjectType:   ui.NewSignal("go"),
		newProjectModule: ui.NewSignal(""),
		newProjectQuery:  ui.NewSignal(""),
		newProjectSample: ui.NewSignal(true),

		loading:        ui.NewSignal(false),
		projectLoading: ui.NewSignal(false),
		toastSeq:       ui.NewSignal(0),
	}
	svc.SetLSPProgressHandler(func() {
		postUI(func() {
			if a.lspProgress != nil {
				a.lspProgress.Set(a.svc.LSPProgress())
			}
		})
	})
	svc.SetLSPDiagnosticsHandler(func(lang, path string) {
		postUI(func() {
			for _, t := range a.tabs.Peek() {
				if samePath(t.path, path) && t.buf != nil && t.st != nil {
					snap := t.buf.Snapshot()
					a.fetchLSPDiagnostics(t, snap.String(), snap.Version())
				}
			}
			a.loadDiagnostics(path)
		})
	})
	if st.Project != nil {
		a.expanded.Add(st.Project.Root)
		a.runConfig.Set(a.detectRunConfig())
	}
	return a
}

// Run opens the window and runs the app until the window closes.
// hugeFileBufferLimit caps the text handed to the rich editor for very large
// files. A 100 MB log opens within the Phase 0 budget by showing a read-only
// head preview; the full file stays untouched on disk.
const hugeFileBufferLimit = 16 << 20

func largeFileText(text string) (string, bool) {
	if len(text) <= hugeFileBufferLimit {
		return text, false
	}
	cut := hugeFileBufferLimit
	if i := strings.LastIndexByte(text[:cut], '\n'); i > cut/2 {
		cut = i + 1
	}
	kept := text[:cut]
	return kept + fmt.Sprintf("\n\n…… 文件较大（%d MB），已截断为前 %d MB 只读预览 ……\n", (len(text)+(1<<20)-1)>>20, cut>>20), true
}

func applyAppIcon(w *mygo.Window) error {
	png, err := assets.FS.ReadFile("icons/app.png")
	if err != nil {
		return err
	}
	if err := w.SetIcon(png); err != nil {
		return err
	}
	// macOS windows do not carry their own taskbar icon; the Dock icon is
	// the equivalent there, and the same PNG keeps it consistent with the
	// Windows/Linux taskbar icon.
	_ = mygo.App.Dock.SetIcon(png)
	return nil
}

func Run(svc *orbit.Service, root string) error {
	trace("Run start")
	// No font registration runs before the first frame: parsing even the two
	// regular faces steals CPU from window creation and first paint on a slow
	// CPU. The first frame is a text-free skeleton, so both regular and extra
	// weights load right after OnReadyToShow (see OnReadyToShow).
	a := New(svc)
	trace("New(svc) done")
	// Welcome has no skeleton stage (it renders text immediately), so its
	// fonts are needed before the window. A project window starts with the
	// text-free bootShell and loads fonts after OnReadyToShow instead.
	if root == "" {
		registerThemeFonts()
	}
	a.loadSettings()
	mygo.App.SetLanguages("zh-Hans", "en")
	applyAppLanguage(setLanguage.Peek())
	if !applyThemeVars(setThemeName.Peek()) {
		applyThemeVars("orbit-dark")
	}
	windowBg := frameHex(themePalettes[appliedThemeName])
	trace("loadSettings done")
	mygo.App.SetName("Orbit")
	mygo.App.SetVersion("1.0.0")
	mygo.App.WhenReady(func() {
		trace("WhenReady")
		absRoot := ""
		if root != "" {
			if abs, err := filepath.Abs(strings.TrimSpace(root)); err == nil {
				absRoot = abs
			}
		}
		// Paint the window chrome (title bar, stripes, islands) with a
		// light-weight project shell first. Scanning the tree and asking
		// git for the status are slow child processes; they run after
		// the first frame is on screen (see OnReadyToShow), the same way
		// GPUI apps render first and fill panels as data arrives.
		if absRoot != "" {
			a.showProjectShell(absRoot)
		}
		trace("shell ready")
		w, h := initialSize()
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:             "Orbit",
			Width:             w,
			Height:            h,
			MinWidth:          900,
			MinHeight:         560,
			StateKey:          "orbit-main",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			BackgroundColor:   windowBg,
			Content:           ui.View(a.view),
		})
		windowMaximized.Set(a.win.IsMaximized())
		trace("NewWindow done")
		if err := applyAppIcon(a.win); err != nil {
			trace("SetIcon: %s", err.Error())
		}
		a.win.OnReadyToShow(func() {
			trace("OnReadyToShow")
			// The first frame (a lightweight, text-free skeleton) is now on
			// screen. Start slow project/git work only now, and build the real
			// workbench once the base fonts are registered. Heavier weights
			// follow in the background after the workbench is on screen.
			if absRoot != "" {
				a.loadProject(absRoot)
			}
			safeGo("appui goroutine", func() {
				registerThemeFonts()
				postUI(func() {
					a.fullShell.Set(true)
					ui.Current().After(120*time.Millisecond, func() { shellMotionReady.Set(true) })
					go registerExtraThemeFonts()
				})
			})
		})
	})
	return mygo.App.Run()
}

// initialSize fits the window to the display's work area, so that it
// opens comfortably on a laptop screen instead of overflowing it.
func initialSize() (int, int) {
	w, h := 1360, 860
	if d := mygo.Screen.PrimaryDisplay(); d.WorkArea.Width > 0 && d.WorkArea.Height > 0 {
		maxW := int(float64(d.WorkArea.Width) * 0.86)
		maxH := int(float64(d.WorkArea.Height) * 0.88)
		if w > maxW {
			w = maxW
		}
		if h > maxH {
			h = maxH
		}
	}
	if w < 900 {
		w = 900
	}
	if h < 560 {
		h = 560
	}
	return w, h
}

var viewTraceOnce sync.Once

func (a *App) view() {
	viewStart := time.Now()
	defer func() {
		d := time.Since(viewStart)
		viewTraceOnce.Do(func() { trace("first view built in %.1fms", float64(d.Microseconds())/1000) })
		if d > 16*time.Millisecond {
			trace("slow view build %.1fms", float64(d.Microseconds())/1000)
		}
	}()
	t0 := time.Now()
	initTheme()
	trace("view initTheme %.1fms", float64(time.Since(t0).Microseconds())/1000)
	t1 := time.Now()
	setAppCtx(ui.Current())
	a.initPalette()
	trace("view initPalette %.1fms", float64(time.Since(t1).Microseconds())/1000)
	t2 := time.Now()
	a.settingsEffects()
	trace("view settingsEffects %.1fms", float64(time.Since(t2).Microseconds())/1000)
	t3 := time.Now()
	ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative),
			s.Dynamic(func() s.Attr {
				if setBackgroundImage.Get() != "" {
					return s.Background(s.Transparent)
				}
				return s.Background(cFrame)
			}),
			s.Dynamic(func() s.Attr {
				f := setUIFont.Get()
				if f == "" {
					f = "Inter"
				}
				return s.Font(f)
			})).
		OnKey(func(k ui.KeyEvent) bool { return handleDoubleShift(k) }).
		Children(func() {
			a.backgroundLayer("window")
			tShow := time.Now()
			ui.Show(func() bool { return a.project.Get() == nil }, func() {
				ui.Dynamic(func() {
					themeVersion.Get()
					a.welcome()
				})
			}, func() {
				ui.Dynamic(func() {
					chromeThemeTick.Get()
					if !a.fullShell.Get() {
						a.bootShell()
						return
					}
					a.workbench()
				})
			})
			trace("view children show %.1fms", float64(time.Since(tShow).Microseconds())/1000)
			tDialogs := time.Now()
			a.dialogs()
			trace("view children dialogs %.1fms", float64(time.Since(tDialogs).Microseconds())/1000)
			tPalette := time.Now()
			a.mountPalette()
			a.mountGlobalSearch()
			trace("view children palette %.1fms", float64(time.Since(tPalette).Microseconds())/1000)
			safeEffect(func() {
				a.toastSeq.Get()
				a.toastMu.Lock()
				msg := a.toastText
				a.toastText = ""
				a.toastMu.Unlock()
				if msg != "" {
					ctx := currentUIContext()
					if ctx != nil {
						ctx.Toast(msg)
					} else {
						// Requeue: a toast can be raised by the view's first
						// build; show it once the context is available.
						a.toastMu.Lock()
						if a.toastText == "" {
							a.toastText = msg
						}
						a.toastMu.Unlock()
					}
				}
			})
			ui.ToastViewport(func(v ui.Element) {
				v.Style(s.Position(s.Absolute), s.Bottom(14), s.Left(0), s.Right(0), s.AlignSelf(s.Center))
			})
		})
	trace("view tree %.1fms", float64(time.Since(t3).Microseconds())/1000)
}

// ---- state helpers ----

func (a *App) toast(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	// Toast needs a window; a toast triggered from startup code or a headless
	// path must not panic the process.
	if ctx := currentUIContext(); ctx != nil {
		ctx.Toast(msg)
		return
	}
	a.notifyToast(msg)
}

func (a *App) errorToast(err error) {
	if err == nil {
		return
	}
	if ctx := currentUIContext(); ctx != nil {
		ctx.AddToast(ui.Toast{Title: err.Error(), Type: "error", Timeout: 6000})
		return
	}
	a.notifyToast(err.Error())
}

// notifyToast shows a toast from a background goroutine. The message is
// parked and a signal wakes the UI-thread effect in view that shows it,
// since ui.Current() is only valid on the main thread. Before the window's
// view exists the toast is parked and the effect shows it on first build.
func (a *App) notifyToast(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	postUI(func() {
		a.toastMu.Lock()
		a.toastText = msg
		a.toastMu.Unlock()
		ui.Current().Toast(msg)
	})
}

// notifyError reports err as a toast from a background goroutine.
func (a *App) notifyError(err error) {
	if err != nil {
		a.notifyToast(err.Error())
	}
}

func (a *App) bump() { a.tick.Update(func(v int) int { return v + 1 }) }

// treeBump refreshes the explorer without rebuilding it on every editor
// keystroke, which kept typing and selection from feeling light.
func (a *App) treeBump() { a.treeTick.Update(func(v int) int { return v + 1 }) }

func (a *App) activeTab() *tab {
	tabs := a.tabs.Peek()
	i := a.active.Peek()
	if i < 0 || i >= len(tabs) {
		return nil
	}
	return tabs[i]
}

func (a *App) tabFor(path string) (int, *tab) {
	for i, t := range a.tabs.Peek() {
		if t.path == path {
			return i, t
		}
	}
	return -1, nil
}

func (a *App) applyState(st orbit.State) {
	trace("applyState")
	prev := a.project.Peek()
	a.recent.Set(st.Recent)
	a.project.Set(st.Project)
	a.tree.Set(st.Tree)
	if st.Project != nil && (prev == nil || prev.Root != st.Project.Root) {
		a.closeAllTabs()
		a.expanded.Clear()
		a.expanded.Add(st.Project.Root)
		a.selected.Set(st.Project.Root)
		a.selectedPaths.Set(nil)
		a.searchHits.Set(nil)
		a.runConfig.Set(a.detectRunConfig())
		a.bottomOpen.Set(false)
	}
	if st.Project == nil {
		a.closeAllTabs()
		a.expanded.Clear()
	}
	a.projectLoading.Set(false)
	a.refreshGit()
}

// applyLight updates only the tree and git badge, keeping tabs open.
func (a *App) applyLight(st orbit.State) {
	a.tree.Set(st.Tree)
	a.refreshGit()
}

// ---- project ----

// showProjectShell puts a light-weight placeholder project on screen
// immediately: root, name and layout, without scanning files or running
// git. The full state arrives soon after from loadProject.
func (a *App) showProjectShell(abs string) {
	name := filepath.Base(abs)
	if name == "." || name == string(filepath.Separator) || name == "" {
		name = abs
	}
	prev := a.project.Peek()
	if prev == nil || prev.Root != abs {
		a.closeAllTabs()
		a.expanded.Clear()
		a.searchHits.Set(nil)
		a.bottomOpen.Set(false)
	}
	a.project.Set(&orbit.Project{Root: abs, Name: name})
	a.tree.Set(nil)
	a.expanded.Add(abs)
	a.selected.Set(abs)
	a.selectedPaths.Set(nil)
	a.git.Set(orbit.GitInfo{})
	a.gitDet.Set(orbit.GitDetailed{})
	a.gitBranches.Set(nil)
	a.gitLog.Set(nil)
	a.gitBusy.Set(false)
	a.runConfig.Set("")
	// Detecting the run configuration touches the file system; do it off
	// the first-frame path and fill the toolbar when it is ready.
	safeGo("appui goroutine", func() {
		cfg := detectRunConfigAt(abs)
		postUI(func() {
			if p := a.project.Peek(); p != nil && p.Root == abs {
				a.runConfig.Set(cfg)
			}
		})
	})
	a.projectLoading.Set(true)
}

// frameHex formats the window frame color for the native window background,
// so the first frame arrives without a white or mismatched flash.
func frameHex(p palette) string {
	c := p.frame
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// loadProject opens root in the background and publishes its full state
// on the UI thread. Stale results are dropped when the user switched
// projects in the meantime.
func (a *App) loadProject(abs string) {
	trace("loadProject start %s", abs)
	safeGo("appui goroutine", func() {
		st, err := a.svc.OpenProject(abs)
		postUI(func() {
			p := a.project.Peek()
			if p == nil || p.Root != abs {
				return
			}
			if err != nil {
				a.projectLoading.Set(false)
				a.errorToast(err)
				return
			}
			a.applyState(st)
			a.page.Set("projects")
		})
	})
}

func (a *App) openProject(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		a.errorToast(err)
		return
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		if err != nil {
			a.errorToast(fmt.Errorf("无法打开 %s: %w", abs, err))
		} else {
			a.toast(abs + " 不是文件夹")
		}
		return
	}
	a.showProjectShell(abs)
	a.page.Set("projects")
	a.loadProject(abs)
}

func (a *App) pickProject() {
	safeGo("appui goroutine", func() {
		path, err := a.svc.PickProject(context.Background())
		if err != nil {
			postUI(func() { a.errorToast(err) })
			return
		}
		if path == "" {
			return
		}
		postUI(func() { a.openProject(path) })
	})
}

func (a *App) closeProject() {
	st := a.svc.CloseProject()
	a.applyState(st)
	a.page.Set("projects")
}

func (a *App) refreshProject() {
	p := a.project.Peek()
	if p == nil {
		return
	}
	root := p.Root
	a.projectLoading.Set(true)
	safeGo("appui goroutine", func() {
		st := a.svc.Refresh()
		postUI(func() {
			cur := a.project.Peek()
			if cur == nil || cur.Root != root {
				return
			}
			a.projectLoading.Set(false)
			a.tree.Set(st.Tree)
			a.recent.Set(st.Recent)
			a.refreshGit()
		})
	})
}

func (a *App) createProject(parent, name string, gitInit bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		a.toast("请输入项目名称")
		return
	}
	safeGo("appui goroutine", func() {
		st, err := a.svc.CreateProject(context.Background(), parent, name, gitInit)
		postUI(func() {
			if err != nil {
				a.errorToast(err)
				return
			}
			a.applyState(st)
			a.page.Set("projects")
		})
	})
}

// ---- files and tabs ----

func (a *App) openFile(path string) {
	if i, _ := a.tabFor(path); i >= 0 {
		a.setPaneActive(a.active, i)
		return
	}
	// Binary images, PDF documents and binary artifacts (dll, exe, archives,
	// fonts, media...) open in the preview dialog; they have no text buffer.
	// Unknown extensions are sniffed so a bare PNG or ELF still previews.
	if t := previewKindForFile(path); t == "image" || t == "svg" || t == "pdf" || t == "binary" {
		a.openPreviewAs(path, t)
		return
	}
	info, err := a.svc.ReadFile(path)
	if err != nil {
		// An unknown extension may still be binary (e.g. .dill, .pyd, .node):
		// fall back to the hex preview instead of failing with an error toast.
		if strings.Contains(strings.ToLower(err.Error()), "binary") {
			a.openPreviewAs(path, "binary")
			return
		}
		a.errorToast(err)
		return
	}
	displayText := info.Text
	truncated := false
	if info.Large {
		displayText, truncated = largeFileText(info.Text)
	}
	buf := editor.NewBuffer(displayText)
	enc := info.Encoding
	if enc == "" {
		enc = textenc.UTF8
	}
	t := &tab{path: info.Path, rel: info.Rel, name: info.Name, lang: info.Lang, large: info.Large, truncated: truncated, buf: buf, encoding: enc}
	if !t.large {
		buf.SetLanguage(languageForFile(info.Name, info.Text))
	}
	t.st = a.newEditorState(buf)
	a.applyEditorSettings(t)
	if t.large {
		// Keep interactions responsive: no syntax tree, edits, LSP or git
		// diff on very large files. Copy/selection still work.
		t.st.ReadOnly = true
		t.st.NoAutoClose = true
		t.st.NoFolding = true
		t.st.NoIndentGuides = true
		t.st.DiffBase = nil
		t.st.ChangeColumn = false
		t.st.Refresh()
		if truncated {
			a.toast(fmt.Sprintf("大文件（%d MB）仅加载前 %d MB 预览，只读且不启用高亮/语言服务", len(info.Text)>>20, len(displayText)>>20))
		} else {
			a.toast(fmt.Sprintf("大文件已以只读模式打开（%d MB），已关闭高亮与语言服务", len(info.Text)>>20))
		}
	} else {
		t.off = buf.OnEdit(func(oldSnap, newSnap editor.Snapshot, changes []editor.Change) {
			a.bump()
			a.editorChanged(t, newSnap)
			a.scheduleAutoSave()
		})
		a.wireEditor(t)
		a.lspDidOpen(t)
	}
	tabs := appendCopy(a.tabs.Peek(), t)
	a.tabs.Set(tabs)
	a.active.Set(len(tabs) - 1)
	a.normalizeSplit()
	a.selectOnly(path)
	if !t.large {
		a.refreshDiffBases()
	}
	// reveal the directories above the file
	dir := filepath.Dir(path)
	root := ""
	if p := a.project.Peek(); p != nil {
		root = p.Root
	}
	for dir != "" && strings.HasPrefix(dir, root) && dir != root {
		a.expanded.Add(dir)
		dir = filepath.Dir(dir)
	}
	if !t.large {
		a.loadDiagnostics(path)
	}
}

func (a *App) closeTab(i int) {
	tabs := a.tabs.Peek()
	if i < 0 || i >= len(tabs) {
		return
	}
	t := tabs[i]
	if t.off != nil {
		t.off()
	}
	a.closeEditorLSP(t)
	next := make([]*tab, 0, len(tabs)-1)
	next = append(next, tabs[:i]...)
	next = append(next, tabs[i+1:]...)
	a.tabs.Set(next)
	active := a.active.Peek()
	if active >= len(next) {
		active = len(next) - 1
	}
	if i < active {
		active--
	}
	a.active.Set(active)
	sa := a.splitActive.Peek()
	if sa >= 0 {
		if i == sa {
			sa = -1
		} else if i < sa {
			sa--
		}
		a.splitActive.Set(sa)
	}
	a.normalizeSplit()
	a.bump()
}

func (a *App) closeAllTabs() {
	for _, t := range a.tabs.Peek() {
		if t.off != nil {
			t.off()
		}
		a.closeEditorLSP(t)
	}
	a.tabs.Set(nil)
	a.active.Set(-1)
	a.splitActive.Set(-1)
	a.split.Set(false)
	a.bump()
}

// tabIndex returns the index of t in tabs, or -1.
func tabIndex(tabs []*tab, t *tab) int {
	if t == nil {
		return -1
	}
	for i, x := range tabs {
		if x == t {
			return i
		}
	}
	return -1
}

// reorderTab moves the tab at index from to index to, keeping the active
// and split panes on the same tabs where possible.
func (a *App) reorderTab(from, to int) {
	tabs := a.tabs.Peek()
	if from < 0 || from >= len(tabs) || to < 0 || to >= len(tabs) || from == to {
		return
	}
	activeT := a.activeTab()
	var splitT *tab
	if sa := a.splitActive.Peek(); sa >= 0 && sa < len(tabs) {
		splitT = tabs[sa]
	}
	moved := tabs[from]
	next := make([]*tab, 0, len(tabs))
	for i, t := range tabs {
		switch {
		case i == from:
			continue
		case i == to && from > to:
			next = append(next, moved, t)
		case i == to && from < to:
			next = append(next, t, moved)
		default:
			next = append(next, t)
		}
	}
	a.tabs.Set(next)
	if i := tabIndex(next, activeT); i >= 0 {
		a.active.Set(i)
	}
	if i := tabIndex(next, splitT); i >= 0 {
		a.splitActive.Set(i)
	} else {
		a.splitActive.Set(-1)
	}
	a.normalizeSplit()
	a.bump()
}

// closeTabsWhere closes the tabs for which shouldClose reports true, keeping
// the active and split tabs on their files; activeFallback is chosen when the
// active tab itself is closed.
func (a *App) closeTabsWhere(shouldClose func(i int, t *tab) bool, activeFallback *tab) {
	tabs := a.tabs.Peek()
	if len(tabs) == 0 {
		return
	}
	activeT := a.activeTab()
	var splitT *tab
	if sa := a.splitActive.Peek(); sa >= 0 && sa < len(tabs) {
		splitT = tabs[sa]
	}
	keep := make([]*tab, 0, len(tabs))
	closed := false
	for i, t := range tabs {
		if !shouldClose(i, t) {
			keep = append(keep, t)
			continue
		}
		closed = true
		if t.off != nil {
			t.off()
		}
		a.closeEditorLSP(t)
	}
	if !closed {
		return
	}
	a.tabs.Set(keep)
	if i := tabIndex(keep, activeT); i >= 0 {
		a.active.Set(i)
	} else if i := tabIndex(keep, activeFallback); i >= 0 {
		a.active.Set(i)
	} else {
		a.active.Set(-1)
	}
	if i := tabIndex(keep, splitT); i >= 0 {
		a.splitActive.Set(i)
	} else {
		a.splitActive.Set(-1)
	}
	if len(keep) == 0 {
		a.split.Set(false)
	}
	a.normalizeSplit()
	a.bump()
}

// closeSavedTabs closes every unmodified tab except the active tab and keep.
func (a *App) closeSavedTabs(keep int) {
	tabs := a.tabs.Peek()
	if keep < 0 || keep >= len(tabs) {
		return
	}
	keepTab := tabs[keep]
	activeT := a.activeTab()
	a.closeTabsWhere(func(_ int, t *tab) bool {
		return t != keepTab && t != activeT && !t.buf.Modified()
	}, keepTab)
}

// closeTabsLeft closes every tab left of i.
func (a *App) closeTabsLeft(i int) {
	tabs := a.tabs.Peek()
	if i <= 0 || i >= len(tabs) {
		return
	}
	fallback := tabs[i]
	a.closeTabsWhere(func(j int, _ *tab) bool { return j < i }, fallback)
}

// closeTabsRight closes every tab right of i.
func (a *App) closeTabsRight(i int) {
	tabs := a.tabs.Peek()
	if i < 0 || i >= len(tabs)-1 {
		return
	}
	fallback := tabs[i]
	a.closeTabsWhere(func(j int, _ *tab) bool { return j > i }, fallback)
}

func (a *App) closeOtherTabs(keep int) {
	tabs := a.tabs.Peek()
	if keep < 0 || keep >= len(tabs) {
		return
	}
	k := tabs[keep]
	for i, t := range tabs {
		if i == keep {
			continue
		}
		if t.off != nil {
			t.off()
		}
		a.closeEditorLSP(t)
	}
	a.tabs.Set([]*tab{k})
	a.active.Set(0)
	a.splitActive.Set(-1)
	if a.split.Peek() {
		a.split.Set(false)
	}
	a.bump()
}

// setPaneActive activates a tab in one editor pane, swapping with the other
// pane when both would otherwise show the same state.
func (a *App) setPaneActive(pane *ui.Signal[int], i int) {
	tabs := a.tabs.Peek()
	if i < 0 || i >= len(tabs) {
		return
	}
	if a.split.Peek() {
		if pane == a.active {
			if a.splitActive.Peek() == i {
				a.splitActive.Set(a.active.Peek())
			}
		} else if a.active.Peek() == i {
			a.active.Set(a.splitActive.Peek())
		}
	}
	pane.Set(i)
	a.bump()
	if t := tabs[i]; t != nil {
		a.loadDiagnostics(t.path)
		if t.vim != nil {
			vimModeSig.Set(t.vim.modeName())
		} else {
			vimModeSig.Set("NORMAL")
		}
		if t.helix != nil {
			helixModeSig.Set(t.helix.modeName())
		} else {
			helixModeSig.Set("NORMAL")
		}
	}
}

// toggleSplit enables or disables a second editor pane.
func (a *App) toggleSplit(dir string) {
	if a.split.Peek() && a.splitDir.Peek() == dir {
		a.split.Set(false)
		return
	}
	a.splitDir.Set(dir)
	a.split.Set(true)
	a.normalizeSplit()
	a.bump()
}

// splitTab opens the given tab in the split pane on the chosen side.
func (a *App) splitTab(i int, dir string) {
	tabs := a.tabs.Peek()
	if i < 0 || i >= len(tabs) {
		return
	}
	a.splitDir.Set(dir)
	a.split.Set(true)
	if a.active.Peek() == i {
		other := -1
		for j := range tabs {
			if j != i {
				other = j
				break
			}
		}
		if other >= 0 {
			a.active.Set(other)
		}
	}
	a.splitActive.Set(i)
	a.normalizeSplit()
	a.bump()
}

// normalizeSplit keeps both pane indices valid and shows different files.
func (a *App) normalizeSplit() {
	n := len(a.tabs.Peek())
	if n == 0 {
		a.active.Set(-1)
		a.splitActive.Set(-1)
		return
	}
	ai := a.active.Peek()
	if ai < 0 || ai >= n {
		ai = n - 1
		a.active.Set(ai)
	}
	if !a.split.Peek() {
		return
	}
	if n < 2 {
		a.splitActive.Set(-1)
		return
	}
	si := a.splitActive.Peek()
	if si < 0 || si >= n || si == ai {
		for j := 0; j < n; j++ {
			if j != ai {
				a.splitActive.Set(j)
				break
			}
		}
	}
}

func (a *App) saveActive() {
	t := a.activeTab()
	if t == nil {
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

func (a *App) saveAll() {
	for _, t := range a.tabs.Peek() {
		t := t
		if !t.buf.Modified() {
			continue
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
		a.lspDidSave(t)
	}
	a.bump()
	a.applyLight(a.svc.Refresh())
	a.refreshDiffBases()
}

func (a *App) newFile(dir, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		a.toast("请输入文件名")
		return
	}
	st, err := a.svc.CreateFile(dir, name)
	if err != nil {
		a.errorToast(err)
		return
	}
	a.applyLight(st)
	a.expanded.Add(dir)
	a.openFile(filepath.Join(dir, name))
}

func (a *App) newFolder(dir, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		a.toast("请输入文件夹名")
		return
	}
	st, err := a.svc.CreateDir(dir, name)
	if err != nil {
		a.errorToast(err)
		return
	}
	a.applyLight(st)
	a.expanded.Add(dir)
}

func (a *App) rename(path, name string) {
	name = strings.TrimSpace(name)
	if name == "" || path == "" {
		return
	}
	st, err := a.svc.Rename(path, filepath.Join(filepath.Dir(path), name))
	if err != nil {
		a.errorToast(err)
		return
	}
	a.applyLight(st)
}

func (a *App) remove(path string) {
	st, err := a.svc.Delete(path)
	if err != nil {
		a.errorToast(err)
		return
	}
	a.applyLight(st)
	a.closeTabsUnder([]string{path})
	if a.isSelected(path) {
		a.clearSelection()
	}
}

// closeTabsUnder closes every open tab whose path is one of paths or
// lies inside one of them.
func (a *App) closeTabsUnder(paths []string) {
	if len(paths) == 0 {
		return
	}
	a.closeTabsWhere(func(_ int, t *tab) bool {
		for _, p := range paths {
			if pathIsUnder(t.path, p) {
				return true
			}
		}
		return false
	}, nil)
}

func pathIsUnder(path, base string) bool {
	if path == "" || base == "" {
		return false
	}
	lp, lb := strings.ToLower(path), strings.ToLower(base)
	return lp == lb || strings.HasPrefix(lp, lb+string(os.PathSeparator))
}

// ---- explorer selection ----

// selectionPaths returns the current explorer selection, falling back to
// the single selected path for states that set only that.
func (a *App) selectionPaths() []string {
	if sel := a.selectedPaths.Peek(); len(sel) > 0 {
		return sel
	}
	if p := a.selected.Peek(); p != "" {
		return []string{p}
	}
	return nil
}

func (a *App) isSelected(path string) bool {
	sel := a.selectedPaths.Get()
	if len(sel) == 0 {
		return a.selected.Get() == path
	}
	for _, p := range sel {
		if p == path {
			return true
		}
	}
	return false
}

func (a *App) selectOnly(path string) {
	a.selected.Set(path)
	a.selectedPaths.Set([]string{path})
}

func (a *App) clearSelection() {
	a.selected.Set("")
	a.selectedPaths.Set(nil)
}

// togglePathSelection adds or removes path from the multi-selection, as
// Control-click does in the explorer.
func (a *App) togglePathSelection(path string) {
	cur := append([]string(nil), a.selectedPaths.Peek()...)
	if len(cur) == 0 && a.selected.Peek() != "" {
		cur = []string{a.selected.Peek()}
	}
	out := make([]string, 0, len(cur)+1)
	found := false
	for _, p := range cur {
		if p == path {
			found = true
			continue
		}
		out = append(out, p)
	}
	if !found {
		out = append(out, path)
		a.selected.Set(path)
	} else if len(out) > 0 {
		a.selected.Set(out[len(out)-1])
	} else {
		a.selected.Set("")
	}
	a.selectedPaths.Set(out)
}

// deleteSelected removes every explorer-selected file or folder at once,
// as Delete does. A selected folder takes its selected children with it.
func (a *App) deleteSelected() {
	paths := append([]string(nil), a.selectionPaths()...)
	if len(paths) == 0 {
		return
	}
	root := ""
	if p := a.project.Peek(); p != nil {
		root = p.Root
	}
	targets := make([]string, 0, len(paths))
	for _, p := range paths {
		if p == "" || (root != "" && pathIsUnder(root, p)) {
			continue
		}
		covered := false
		for _, q := range paths {
			if q != p && pathIsUnder(p, q) {
				covered = true
				break
			}
		}
		if covered {
			continue
		}
		dup := false
		for _, q := range targets {
			if q == p {
				dup = true
				break
			}
		}
		if !dup {
			targets = append(targets, p)
		}
	}
	if len(targets) == 0 {
		return
	}
	var st orbit.State
	deleted := make([]string, 0, len(targets))
	for _, p := range targets {
		next, err := a.svc.Delete(p)
		if err != nil {
			a.errorToast(err)
			continue
		}
		st = next
		deleted = append(deleted, p)
	}
	if len(deleted) == 0 {
		return
	}
	a.applyLight(st)
	a.closeTabsUnder(deleted)
	a.clearSelection()
	a.treeBump()
}

func (a *App) loadDiagnostics(path string) {
	text := ""
	for _, t := range a.tabs.Peek() {
		if t.large {
			return
		}
		if samePath(t.path, path) && t.buf != nil {
			text = t.buf.String()
			break
		}
	}
	if text == "" {
		if b, err := os.ReadFile(path); err == nil {
			text = string(b)
		}
	}
	safeGo("appui goroutine", func() {
		issues := a.svc.Diagnostics(path, text)
		postUI(func() { a.problems.Set(issues) })
	})
}

func (a *App) detectRunConfig() string {
	p := a.project.Peek()
	if p == nil {
		return ""
	}
	if tasks := a.svc.RunTasks(); len(tasks) > 0 {
		return tasks[0].Name
	}
	root := p.Root
	if exists(filepath.Join(root, "go.mod")) {
		return "go run ."
	}
	if exists(filepath.Join(root, "Cargo.toml")) {
		return "cargo run"
	}
	if exists(filepath.Join(root, "package.json")) {
		return "npm run dev"
	}
	if exists(filepath.Join(root, "pyproject.toml")) || exists(filepath.Join(root, "main.py")) {
		return "python main.py"
	}
	return ""
}

// detectRunConfigAt picks a default run command from the project type,
// without needing the project to be open in the service yet.
func detectRunConfigAt(root string) string {
	if root == "" {
		return ""
	}
	if exists(filepath.Join(root, "go.mod")) {
		return "go run ."
	}
	if exists(filepath.Join(root, "Cargo.toml")) {
		return "cargo run"
	}
	if exists(filepath.Join(root, "package.json")) {
		return "npm run dev"
	}
	if exists(filepath.Join(root, "pyproject.toml")) || exists(filepath.Join(root, "main.py")) {
		return "python main.py"
	}
	return ""
}

func exists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// ---- search ----

func (a *App) search() {
	q := a.searchQuery.Peek()
	if strings.TrimSpace(q) == "" {
		a.searchHits.Set(nil)
		return
	}
	opts := orbit.SearchOptions{
		CaseSensitive: a.searchCase.Peek(),
		WholeWord:     a.searchWord.Peek(),
		Regex:         a.searchRegex.Peek(),
	}
	safeGo("appui goroutine", func() {
		postUI(func() { a.searchHits.Set(a.svc.SearchWith(q, opts)) })
	})
}

// ---- run ----

func (a *App) runLines() []orbit.RunLine {
	a.runMu.Lock()
	defer a.runMu.Unlock()
	out := make([]orbit.RunLine, len(a.output))
	copy(out, a.output)
	return out
}

func (a *App) addRunLine(l orbit.RunLine) {
	a.runMu.Lock()
	a.output = append(a.output, l)
	a.runMu.Unlock()
	a.runVersion.Update(func(v int) int { return v + 1 })
}

// addRunLineSeq appends a line only if seq is still the active run, so a
// previous process finishing after Restart/Run cannot pollute the new output.
func (a *App) addRunLineSeq(seq uint64, l orbit.RunLine) {
	a.runMu.Lock()
	if a.runSeq != seq {
		a.runMu.Unlock()
		return
	}
	a.output = append(a.output, l)
	a.runMu.Unlock()
	a.runVersion.Update(func(v int) int { return v + 1 })
}

// run saves any modified editor and starts (or restarts) the active run
// configuration. Starting a new run stops the previous process tree first.
func (a *App) run() {
	// Run what is in the editor: unsaved edits would otherwise be ignored by
	// go run / cargo / python, which is why a re-run seemed to print old code.
	if t := a.activeTab(); t != nil && t.buf != nil && t.buf.Modified() {
		a.saveActive()
		if t.buf.Modified() {
			return
		}
	}
	cfg := strings.TrimSpace(a.runConfig.Peek())
	if cfg == "" {
		cfg = strings.TrimSpace(a.detectRunConfig())
		if cfg == "" {
			a.toast("还没有配置运行命令")
			return
		}
		a.runConfig.Set(cfg)
	}
	command := cfg
	dir := ""
	if task, ok := a.svc.RunTaskByName(cfg); ok {
		command = task.Command
		dir = task.Cwd
	}
	a.runWithDir(command, cfg, dir)
}

// runWithDir starts command in dir (the project root when empty) and
// streams its output into the Run panel. label is the display name of the
// run target (run configuration name or file name).
func (a *App) runWithDir(command, label, dir string) {
	// Stop the previous run, if any, before replacing the output.
	a.runMu.Lock()
	if a.runCancel != nil {
		a.runCancel()
		a.runCancel = nil
	}
	if a.runStdin != nil {
		_ = a.runStdin.Close()
		a.runStdin = nil
	}
	a.runSeq++
	seq := a.runSeq
	a.output = nil
	a.runMu.Unlock()
	a.endRunConsole(seq - 1)
	a.runVersion.Update(func(v int) int { return v + 1 })
	a.running.Set(true)
	a.runExit.Set(0)
	a.bottomOpen.Set(true)
	a.bottomTool.Set("run")

	// Preferred path: run the command in a real pseudo terminal, so the Run
	// panel shows a live interactive console and typing goes straight into
	// the program by clicking it.
	if sess := a.startRunConsole(seq); sess != nil {
		exeDir := dir
		if exeDir == "" {
			exeDir = a.currentProjectRoot()
		}
		if err := startRunPty(sess, exeDir, command, func(code int) {
			postUI(func() {
				a.runMu.Lock()
				current := a.runSeq == seq
				a.runMu.Unlock()
				if !current {
					return
				}
				if code != 0 {
					a.runExit.Set(code)
				}
				a.running.Set(false)
			})
		}); err == nil {
			return
		}
		a.endRunConsole(seq)
	}

	ctx, cancel := context.WithCancel(context.Background())
	stdinR, stdinW := io.Pipe()
	a.runMu.Lock()
	a.runCancel = cancel
	a.runStdin = stdinW
	a.runMu.Unlock()
	safeGo("appui goroutine", func() {
		start := nowStamp()
		text := command
		if label != "" && label != command {
			text = label + "  (" + command + ")"
		}
		postUI(func() { a.addRunLineSeq(seq, orbit.RunLine{Stream: "system", Text: "> " + text}) })
		err := a.svc.RunFuncInput(ctx, dir, command, stdinR, func(l orbit.RunLine) {
			postUI(func() { a.addRunLineSeq(seq, l) })
		})
		_ = stdinR.Close()
		_ = stdinW.Close()
		postUI(func() {
			a.runMu.Lock()
			if a.runSeq != seq {
				a.runMu.Unlock()
				return
			}
			if a.runStdin == stdinW {
				a.runStdin = nil
				a.runCancel = nil
			}
			stopped := ctx.Err() != nil
			a.runMu.Unlock()
			cancel()
			if err != nil && !stopped {
				a.runExit.Set(1)
				a.addRunLine(orbit.RunLine{Stream: "stderr", Text: err.Error()})
			}
			if stopped {
				a.addRunLine(orbit.RunLine{Stream: "system", Text: "已停止 " + start})
			} else {
				a.addRunLine(orbit.RunLine{Stream: "system", Text: "进程已结束 " + start})
			}
			a.running.Set(false)
		})
	})
}

func (a *App) stopRun() {
	a.runMu.Lock()
	cancel := a.runCancel
	a.runCancel = nil
	w := a.runStdin
	a.runStdin = nil
	seq := a.runSeq
	a.runMu.Unlock()
	if cancel != nil {
		cancel()
	}
	if w != nil {
		_ = w.Close()
	}
	if sess := a.currentRunConsole(); sess != nil && sess.seq == seq {
		a.endRunConsole(seq)
	}
}

// sendRunInput writes the Run panel's fallback input line to the running
// process: into its pseudo terminal when the console is live, otherwise
// into the line pipe.
func (a *App) sendRunInput() {
	if !a.running.Peek() {
		a.toast("程序未运行")
		return
	}
	text := a.runInput.Peek()
	a.runMu.Lock()
	w := a.runStdin
	seq := a.runSeq
	a.runMu.Unlock()
	if sess := a.currentRunConsole(); sess != nil && sess.seq == seq && sess.widget != nil {
		if err := sess.writeInput(text); err != nil {
			a.errorToast(err)
			return
		}
		a.runInput.Set("")
		return
	}
	if w == nil {
		return
	}
	if _, err := io.WriteString(w, text+"\n"); err != nil {
		a.errorToast(err)
		return
	}
	a.runInput.Set("")
	a.addRunLineSeq(seq, orbit.RunLine{Stream: "input", Text: text})
}

// copyRunOutput puts the whole run output on the clipboard: the live
// terminal screen for a PTY console, or the collected lines of the
// line-buffered fallback.
func (a *App) copyRunOutput() {
	if sess := a.currentRunConsole(); sess != nil {
		sess.mu.Lock()
		w := sess.widget
		sess.mu.Unlock()
		if w != nil {
			text := strings.TrimRight(w.Screen().Text(), " \n")
			for strings.HasSuffix(text, "\n") || strings.HasSuffix(text, " \n") {
				text = strings.TrimRight(strings.TrimRight(text, "\n"), " ")
			}
			if text != "" {
				copyText(text)
				a.toast("已复制运行输出")
			} else {
				a.toast("运行控制台暂无输出")
			}
			return
		}
	}
	lines := a.runLines()
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l.Text)
		b.WriteByte('\n')
	}
	if b.Len() == 0 {
		a.toast("运行控制台暂无输出")
		return
	}
	copyText(strings.TrimRight(b.String(), "\n"))
	a.toast("已复制运行输出")
}

// ---- menus and commands ----

func (a *App) toggleLeft(tool string) {
	if a.leftOpen.Peek() && a.leftTool.Peek() == tool {
		a.leftOpen.Set(false)
		return
	}
	a.leftTool.Set(tool)
	a.leftOpen.Set(true)
}

func (a *App) showLeft(tool string) {
	a.leftTool.Set(tool)
	a.leftOpen.Set(true)
	if tool == "git" {
		a.refreshGit()
	}
}

func (a *App) toggleRight(tool string) {
	if a.rightOpen.Peek() && a.rightTool.Peek() == tool {
		a.rightOpen.Set(false)
		return
	}
	a.rightTool.Set(tool)
	a.rightOpen.Set(true)
}

func (a *App) toggleBottom(tool string) {
	if a.bottomOpen.Peek() && a.bottomTool.Peek() == tool {
		a.bottomOpen.Set(false)
		return
	}
	a.bottomTool.Set(tool)
	a.bottomOpen.Set(true)
}

func (a *App) openSettings(tab string) {
	a.settingsQuery.Set("")
	if tab != "" {
		a.settingsTab.Set(tab)
	}
	settingsOpenSig = a.settingsOpen
	settingsViewApp = a
	beginSettingsLoad()
	a.settingsOpen.Set(true)
	// The language-server scan stats every tool binary; it runs in the
	// background so opening the dialog never waits on it.
	safeGo("appui goroutine", func() { postUI(a.syncSettingsWork) })
	safeGo("appui goroutine", func() { postUI(a.warmSettingsFonts) })
}

// warmSettingsFonts loads the installed font list in the background while
// the settings dialog opens (the font pickers read the cached list), so
// the first click on a font picker opens at once.
func (a *App) warmSettingsFonts() {
	loadFontFamilies()
}

// beginSettingsLoad arms the shimmering placeholder of the settings dialog.
// The first frame sizes and binds the rows; the placeholder covers that
// frame so the panel never shows half-built content, then reveals the real
// rows.
func beginSettingsLoad() {
	settingsLoadingMu.Lock()
	settingsLoadEpoch++
	epoch := settingsLoadEpoch
	settingsLoadingMu.Unlock()
	settingsLoading.Set(true)
	safeGo("appui goroutine", func() {
		time.Sleep(90 * time.Millisecond)
		postUI(func() {
			settingsLoadingMu.Lock()
			still := epoch == settingsLoadEpoch
			settingsLoadingMu.Unlock()
			if still {
				settingsLoading.Set(false)
			}
		})
	})
}

// syncSettingsWork runs the deferred part of opening settings: the
// language server scan, once per session or after a rescan request, off the
// UI thread.
func (a *App) syncSettingsWork() {
	settingsLoadingMu.Lock()
	if settingsLspBusy || settingsLspSynced {
		settingsLoadingMu.Unlock()
		return
	}
	settingsLspBusy = true
	settingsLoadingMu.Unlock()
	safeGo("appui goroutine", func() {
		list := a.svc.LSPTools()
		postUI(func() {
			langToolList.Set(&list)
			settingsLoadingMu.Lock()
			settingsLspSynced = true
			settingsLspBusy = false
			settingsLoadingMu.Unlock()
		})
	})
}

// closeSettings is called once the dialog has left the screen.
func (a *App) closeSettings() {
	settingsViewActive.Set(false)
	settingsLoading.Set(false)
	settingsViewApp = nil
}

// commandMenu builds the main menu of the window.
func (a *App) commandMenu(m *ui.Menu) {
	m.Item(tr("新建项目…", "New Project…")).OnClick(a.openNewProjectDialog)
	m.Item(tr("打开文件夹…", "Open Folder…")).Shortcut(ui.Cmd, ui.KeyO).OnClick(a.pickProject)
	m.Submenu(tr("最近项目", "Recent Projects"), func(m *ui.Menu) {
		recent := a.recent.Peek()
		if len(recent) == 0 {
			m.Item(tr("没有最近的项目", "No recent projects")).Disabled(true)
			return
		}
		for _, r := range recent {
			r := r
			m.Item(r.Name).Subtitle(r.Path).OnClick(func() { a.openProject(r.Path) })
		}
	})
	m.Separator()
	m.Item(tr("保存", "Save")).Shortcut(ui.Cmd, ui.KeyS).Disabled(a.activeTab() == nil).OnClick(a.saveActive)
	m.Item(tr("全部保存", "Save All")).Disabled(a.activeTab() == nil).OnClick(a.saveAll)
	m.Separator()
	project := a.project.Peek()
	m.Item(tr("关闭项目", "Close Project")).Disabled(project == nil).OnClick(a.closeProject)
	m.Item(tr("设置…", "Settings…")).Shortcut(ui.Cmd, ui.KeyComma).OnClick(func() { a.openSettings("") })
	m.Separator()
	m.Item(tr("退出", "Quit")).OnClick(func() {
		if a.win != nil {
			a.win.Close()
		}
	})
}

// mainSettingsMenu is the gear menu of the title bar: run status, settings,
// themes with hover preview, keymap, view mode and toolbar customization.
func (a *App) mainSettingsMenu(m *ui.Menu) {
	m.Item(tr("运行中的内容…", "Running Tasks…")).OnClick(func() {
		a.bottomTool.Set("run")
		a.bottomOpen.Set(true)
	})
	m.Item(tr("设置…", "Settings…")).Shortcut(ui.Cmd, ui.KeyComma).OnClick(func() { a.openSettings("") })
	m.Separator()
	m.Submenu(tr("主题", "Theme"), a.themeMenu)
	m.Submenu(tr("按键映射", "Keymap"), a.keymapMenu)
	m.Submenu(tr("视图模式", "View Mode"), a.viewModeMenu)
	m.Submenu(tr("自定义主工具栏", "Customize Main Toolbar"), a.toolbarMenu)
	m.Separator()
	m.Item(tr("检查更新…", "Check for Updates…")).OnClick(func() {
		ver := a.version
		if ver == "" {
			ver = "dev"
		}
		a.toast("Orbit v" + ver + " 已是最新版本")
	})
}

// themeMenu lists the built-in themes; hovering one previews it live and
// clicking commits the choice.
func (a *App) themeMenu(m *ui.Menu) {
	saved := setThemeName.Get()
	for _, name := range themeOrder {
		p := themePalettes[name]
		name := name
		m.Item(p.label).
			Checked(name == saved).
			OnHighlight(func(on bool) {
				if on {
					a.previewTheme(name)
				} else {
					a.unpreviewTheme(name)
				}
			}).
			OnClick(func() {
				a.setThemeSaved(name)
			})
	}
	m.Separator()
	m.Item(tr("外观…", "Appearance…")).OnClick(func() {
		a.restoreTheme()
		a.openSettings("appearance")
	})
}

func (a *App) keymapMenu(m *ui.Menu) {
	cur := setKeymap.Get()
	items := [][2]string{{"default", "默认"}, {"vscode", "VSCode"}, {"idea", "IntelliJ IDEA"}, {"vim", "Vim"}, {"neovim", "Neovim"}, {"helix", "Helix"}}
	for _, it := range items {
		name, label := it[0], it[1]
		m.Item(label).Checked(name == cur).OnClick(func() {
			setKeymap.Set(name)
			a.toast("按键映射已切换为 " + keymapLabel(name))
		})
	}
	for _, km := range customKeymapMenuItems() {
		name, label := km.Name, km.Label
		m.Item(label + " (自定义)").Checked(name == cur).OnClick(func() {
			setKeymap.Set(name)
			a.toast("按键映射已切换为 " + label)
		})
	}
	m.Separator()
	m.Item("自定义快捷键…").OnClick(func() { a.openSettings("shortcuts") })
}

func (a *App) viewModeMenu(m *ui.Menu) {
	cur := a.viewMode.Get()
	m.Item("标准").Checked(cur == "standard").OnClick(func() {
		a.viewMode.Set("standard")
		a.toast("已切换到标准视图")
	})
	m.Item("专注模式").Checked(cur == "focus").OnClick(func() {
		a.viewMode.Set("focus")
		a.leftOpen.Set(false)
		a.rightOpen.Set(false)
		a.bottomOpen.Set(false)
		a.toast("已进入专注模式")
	})
	m.Separator()
	full := false
	if a.win != nil {
		full = a.win.IsFullScreen()
	}
	m.Item("全屏").Checked(full).OnClick(func() {
		if a.win != nil {
			a.win.ToggleFullScreen()
		}
	})
}

// tool bits of the left stripe, used by the toolbar customization menu.
const (
	bitProject = 1 << iota
	bitGit
	bitStructure
	bitRun
	bitTerminal
	bitProblems
	bitDebug
	bitGitBottom
)

func (a *App) toolbarMenu(m *ui.Menu) {
	mask := a.hiddenTools.Get()
	toggle := func(bit int) {
		a.hiddenTools.Update(func(v int) int { return v ^ bit })
	}
	items := []struct {
		bit   int
		label string
	}{
		{bitProject, "项目"},
		{bitGit, "版本控制"},
		{bitStructure, "结构"},
		{bitRun, "运行"},
		{bitTerminal, "终端"},
		{bitProblems, "问题"},
		{bitDebug, "调试"},
		{bitGitBottom, "Git"},
	}
	for _, it := range items {
		it := it
		m.Item(it.label).Checked(mask&it.bit == 0).OnClick(func() { toggle(it.bit) })
	}
}

// projectMenu builds the menu of the project widget in the title bar.
func (a *App) projectMenu(m *ui.Menu) {
	p := a.project.Peek()
	if p == nil {
		return
	}
	m.Item(p.Name).Subtitle(p.Root).Disabled(true)
	m.Separator()
	m.Item("打开文件夹…").OnClick(a.pickProject)
	m.Submenu("最近项目", func(m *ui.Menu) {
		for _, r := range a.recent.Peek() {
			r := r
			m.Item(r.Name).Subtitle(r.Path).OnClick(func() { a.openProject(r.Path) })
		}
	})
	m.Separator()
	m.Item("在资源管理器中显示").OnClick(func() { reveal(p.Root) })
	m.Item("复制路径").OnClick(func() { copyText(p.Root) })
	m.Separator()
	m.Item("关闭项目").OnClick(a.closeProject)
}

// treeMenu is the context menu of a project tree row.
func (a *App) treeMenu(m *ui.Menu, e orbit.TreeEntry) {
	dir := e.Path
	if !e.Dir {
		dir = filepath.Dir(e.Path)
	}
	if e.Dir {
		m.Item("打开").OnClick(func() { a.openFile(e.Path) })
	} else {
		m.Item("打开").OnClick(func() { a.openFile(e.Path) })
		if canPreview(e.Path) {
			m.Item("预览").OnClick(func() { a.openPreview(e.Path) })
		}
	}
	m.Separator()
	m.Item("新建文件…").OnClick(func() {
		a.dlgTarget.Set(dir)
		a.dlgInput.Set("")
		a.newFileOpen.Set(true)
	})
	m.Item("新建文件夹…").OnClick(func() {
		a.dlgTarget.Set(dir)
		a.dlgInput.Set("")
		a.newFolderOpen.Set(true)
	})
	m.Separator()
	m.Item("重命名…").OnClick(func() {
		a.dlgTarget.Set(e.Path)
		a.dlgInput.Set(e.Name)
		a.renameOpen.Set(true)
	})
	m.Item("删除…").Danger().OnClick(func() {
		a.dlgTarget.Set(e.Path)
		a.dlgDeleteLabel.Set(e.Name)
		a.deleteOpen.Set(true)
	})
	m.Separator()
	m.Item("复制路径").OnClick(func() { copyText(e.Path) })
	m.Item("在资源管理器中显示").OnClick(func() { reveal(e.Path) })
	m.Separator()
	m.Item("刷新").OnClick(a.refreshProject)
	m.Item("全部折叠").OnClick(func() {
		if p := a.project.Peek(); p != nil {
			a.expanded.Clear()
			a.expanded.Add(p.Root)
		}
	})
}

// tabMenu is the context menu of an editor tab.
func (a *App) tabMenu(m *ui.Menu, i int) {
	tabs := a.tabs.Peek()
	if i < 0 || i >= len(tabs) {
		return
	}
	t := tabs[i]
	activeT := a.activeTab()
	canCloseSaved := false
	for _, x := range tabs {
		if x != t && x != activeT && !x.buf.Modified() {
			canCloseSaved = true
			break
		}
	}
	m.Item("关闭").Shortcut(ui.Cmd, ui.KeyW).OnClick(func() { a.closeTab(i) })
	m.Item("关闭其他").Disabled(len(tabs) < 2).OnClick(func() { a.closeOtherTabs(i) })
	m.Item("关闭已保存").Disabled(!canCloseSaved).OnClick(func() { a.closeSavedTabs(i) })
	m.Item("关闭左侧").Disabled(i <= 0).OnClick(func() { a.closeTabsLeft(i) })
	m.Item("关闭右侧").Disabled(i >= len(tabs)-1).OnClick(func() { a.closeTabsRight(i) })
	m.Item("全部关闭").OnClick(a.closeAllTabs)
	m.Separator()
	m.Item("在右侧拆分显示").OnClick(func() { a.splitTab(i, "right") })
	m.Item("在下方拆分显示").OnClick(func() { a.splitTab(i, "down") })
	if a.split.Peek() {
		m.Item("取消拆分").OnClick(func() { a.split.Set(false) })
	}
	m.Separator()
	m.Item("复制路径").OnClick(func() { copyText(t.path) })
	m.Item("在资源管理器中显示").OnClick(func() { reveal(t.path) })
	m.Separator()
	m.Item("重新加载").OnClick(func() {
		info, err := a.svc.ReadFile(t.path)
		if err != nil {
			a.errorToast(err)
			return
		}
		t.buf.Reset(info.Text)
		a.bump()
		a.refreshDiffBases()
	})
}

// editorMenu adds Orbit's items after the editor's own context menu.
func (a *App) editorMenu(m *ui.Menu) {
	m.Item(tr("代码操作…", "Code Actions…")).Shortcut(ui.Cmd, ui.KeyPeriod).OnClick(a.openCodeActions)
	m.Item(tr("重命名符号", "Rename Symbol")).Shortcut(0, ui.KeyF2).OnClick(a.beginRename)
	m.Item(tr("查找引用", "Find References")).Shortcut(ui.Shift, ui.KeyF12).OnClick(a.findReferences)
	m.Item(tr("转到工作区符号…", "Go to Workspace Symbol…")).Shortcut(ui.Cmd, ui.KeyT).OnClick(a.openWorkspaceSymbols)
	m.Item(tr("格式化文档", "Format Document")).Shortcut(ui.Cmd|ui.Alt, ui.KeyL).OnClick(a.formatActiveSync)
	m.Separator()
	m.Separator()
	m.Item(tr("转到行…", "Go to Line…")).Shortcut(ui.Cmd, ui.KeyL).OnClick(func() {
		a.dlgInput.Set("")
		a.gotoOpen.Set(true)
	})
}

func (a *App) gotoLine() {
	t := a.activeTab()
	if t == nil {
		return
	}
	var line int
	_, err := fmt.Sscanf(strings.TrimSpace(a.dlgInput.Peek()), "%d", &line)
	if err != nil || line < 1 {
		return
	}
	t.st.GoTo(editor.Pos{Line: line - 1})
	t.st.Refresh()
}

// sortedTree returns the tree entries with directories first, by name.
func sortedTree(entries []orbit.TreeEntry) []orbit.TreeEntry {
	out := make([]orbit.TreeEntry, len(entries))
	copy(out, entries)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}
