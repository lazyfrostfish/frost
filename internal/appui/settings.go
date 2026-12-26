package appui

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"orbit/internal/core/lsp"
	"orbit/internal/orbit"
	"orbit/internal/textenc"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// persistedSettings is the JSON shape of settings.json in the user data
// directory. Missing keys keep their default.
type persistedSettings struct {
	LspOverrides    map[string]lspServerOverride `json:"lspOverrides,omitempty"`
	FontSize        float64                      `json:"fontSize"`
	LineHeight      float64                      `json:"lineHeight"`
	TabSize         float64                      `json:"tabSize"`
	SoftWrap        bool                         `json:"softWrap"`
	LineNumbers     string                       `json:"lineNumbers"`
	Minimap         bool                         `json:"minimap"`
	StickyScroll    bool                         `json:"stickyScroll"`
	GitGutter       bool                         `json:"gitGutter"`
	AutoSave        bool                         `json:"autoSave"`
	AutoSaveDelay   float64                      `json:"autoSaveDelay,omitempty"`
	FormatOnSave    bool                         `json:"formatOnSave"`
	AutoClose       bool                         `json:"autoClose"`
	Ligatures       bool                         `json:"ligatures"`
	BracketColors   bool                         `json:"bracketColors"`
	InlayHints      bool                         `json:"inlayHints"`
	SignatureHelp   bool                         `json:"signatureHelp"`
	ReduceMotion    bool                         `json:"reduceMotion"`
	HighContrast    bool                         `json:"highContrast"`
	Theme           string                       `json:"theme"`
	SyncWithOS      bool                         `json:"syncWithOs"`
	Keymap          string                       `json:"keymap"`
	UIScale         float64                      `json:"uiScale"`
	UIFont          string                       `json:"uiFont"`
	UIFontSize      float64                      `json:"uiFontSize"`
	Language        string                       `json:"language,omitempty"`
	Accent          string                       `json:"accentColor,omitempty"`
	Density         string                       `json:"density,omitempty"`
	EditorFont      string                       `json:"editorFont"`
	FallbackFont    string                       `json:"fallbackFont,omitempty"`
	Breadcrumbs     bool                         `json:"breadcrumbs"`
	ShowStatusBar   bool                         `json:"showStatusBar"`
	ShowStripe      bool                         `json:"showToolWindowStripe"`
	TerminalFont    string                       `json:"terminalFont"`
	TerminalSize    float64                      `json:"terminalFontSize"`
	DefaultShell    string                       `json:"defaultShell"`
	CursorStyle     string                       `json:"cursorStyle"`
	SmoothCaret     bool                         `json:"smoothCaret"`
	Whitespace      string                       `json:"whitespace"`
	IndentMode      string                       `json:"indentMode"`
	WrapIndent      string                       `json:"wrapIndent"`
	IndentGuides    bool                         `json:"indentGuides"`
	HighlightLine   bool                         `json:"highlightCurrentLine"`
	CodeFolding     bool                         `json:"codeFolding"`
	KeepFoldMarkers bool                         `json:"keepFoldMarkers"`
	ScrollPastEnd   bool                         `json:"scrollPastEnd"`
	TrimOnSave      bool                         `json:"trimTrailingWhitespace"`
	FinalNewline    bool                         `json:"insertFinalNewline"`

	// Editor typography and behavior
	FontWeight           float64        `json:"fontWeight,omitempty"`
	ItalicComments       bool           `json:"italicComments"`
	AutoCloseBrackets    bool           `json:"autoCloseBrackets"`
	AutoCloseQuotes      bool           `json:"autoCloseQuotes"`
	AutoCloseChinese     bool           `json:"autoCloseChinese"`
	HoverEnabled         bool           `json:"hoverEnabled"`
	HoverDelay           float64        `json:"hoverDelay,omitempty"`
	QuickDocPopup        bool           `json:"quickDocPopup,omitempty"`
	InlineDiagnostics    bool           `json:"inlineDiagnostics"`
	HoverCardAbove       bool           `json:"hoverCardAbove"`
	HoverImagePreview    bool           `json:"hoverImagePreview"`
	SemanticHighlighting bool           `json:"semanticHighlighting"`
	InactiveCodeDim      bool           `json:"inactiveCodeDim,omitempty"`
	WheelZoom            bool           `json:"wheelZoom"`
	DragDrop             bool           `json:"dragDrop"`
	SoftWrapPatterns     string         `json:"softWrapPatterns,omitempty"`
	VirtualSpaceBottom   bool           `json:"virtualSpaceBottom,omitempty"`
	MarkdownImageFolder  string         `json:"markdownImageFolder,omitempty"`
	MarkdownImageName    string         `json:"markdownImageName,omitempty"`
	TemplateTabExpand    bool           `json:"templateTabExpand"`
	TemplateInCompletion bool           `json:"templateInCompletion"`
	LiveTemplates        []liveTemplate `json:"liveTemplates,omitempty"`

	// Markdown appearance and rendering
	MarkdownFont           string  `json:"markdownFont,omitempty"`
	MarkdownFontSize       float64 `json:"markdownFontSize,omitempty"`
	MarkdownWidth          string  `json:"markdownWidth,omitempty"`
	MarkdownTableWrap      bool    `json:"markdownTableWrap,omitempty"`
	MarkdownSplitPos       string  `json:"markdownSplitPosition,omitempty"`
	MarkdownStrictNewline  bool    `json:"markdownStrictNewline,omitempty"`
	MarkdownFrontMatter    bool    `json:"markdownFrontMatter"`
	MarkdownHeadingNumbers bool    `json:"markdownHeadingNumbers,omitempty"`
	MarkdownNetworkImages  bool    `json:"markdownNetworkImages"`
	MarkdownLineNumbers    bool    `json:"markdownLineNumbers,omitempty"`
	MarkdownTOC            bool    `json:"markdownTableOfContents"`
	MarkdownFocusDim       bool    `json:"markdownFocusDim,omitempty"`
	MarkdownTypewriter     bool    `json:"markdownTypewriter,omitempty"`
	MarkdownFormatToolbar  bool    `json:"markdownFormatToolbar"`
	MarkdownPasteFolder    string  `json:"markdownPasteFolder,omitempty"`
	MarkdownPasteName      string  `json:"markdownPasteName,omitempty"`

	// Language server behavior
	ProblemsPanel bool    `json:"problemsPanel"`
	LspStartAll   bool    `json:"lspStartAll,omitempty"`
	LspTimeout    float64 `json:"lspTimeout,omitempty"`

	// Terminal console colors
	ConsoleTheme string `json:"consoleTheme,omitempty"`

	// Background image and glass surfaces
	BackgroundImage      string  `json:"backgroundImage,omitempty"`
	BackgroundOpacity    float64 `json:"backgroundOpacity,omitempty"`
	BackgroundFill       string  `json:"backgroundFill,omitempty"`
	BackgroundPosition   string  `json:"backgroundPosition,omitempty"`
	BackgroundScope      string  `json:"backgroundScope,omitempty"`
	GlassSurface         bool    `json:"glassSurface,omitempty"`
	SurfaceOpacity       float64 `json:"surfaceOpacity,omitempty"`
	PopupOpacity         float64 `json:"popupOpacity,omitempty"`
	BackgroundBlur       float64 `json:"backgroundBlur,omitempty"`
	BackgroundSaturation float64 `json:"backgroundSaturation,omitempty"`

	// File encodings
	FileEncoding           string `json:"fileEncoding,omitempty"`
	ProjectEncoding        string `json:"projectEncoding,omitempty"`
	PropertiesEncoding     string `json:"propertiesEncoding,omitempty"`
	TransparentNativeAscii bool   `json:"transparentNativeAscii,omitempty"`
	Utf8Bom                bool   `json:"utf8Bom,omitempty"`

	Shortcuts map[string]string `json:"shortcuts,omitempty"`
	Layout    *persistedLayout  `json:"layout,omitempty"`
	SettingsW float32           `json:"settingsWidth,omitempty"`
	SettingsH float32           `json:"settingsHeight,omitempty"`
}

// persistedLayout is the workspace layout saved in settings.json.
type persistedLayout struct {
	LeftSize    float32 `json:"leftSize,omitempty"`
	RightSize   float32 `json:"rightSize,omitempty"`
	BottomSize  float32 `json:"bottomSize,omitempty"`
	LeftOpen    *bool   `json:"leftOpen,omitempty"`
	RightOpen   *bool   `json:"rightOpen,omitempty"`
	BottomOpen  *bool   `json:"bottomOpen,omitempty"`
	LeftTool    string  `json:"leftTool,omitempty"`
	RightTool   string  `json:"rightTool,omitempty"`
	BottomTool  string  `json:"bottomTool,omitempty"`
	HiddenTools int     `json:"hiddenTools,omitempty"`
	ViewMode    string  `json:"viewMode,omitempty"`
}

var (
	setFontSize             = ui.NewSignal(13.0)
	setLineHeight           = ui.NewSignal(1.6)
	setTabSize              = ui.NewSignal(4.0)
	setSoftWrap             = ui.NewSignal(false)
	setLineNumbers          = ui.NewSignal("开")
	setMinimap              = ui.NewSignal(true)
	setStickyScroll         = ui.NewSignal(true)
	setGitGutter            = ui.NewSignal(true)
	setAutoSave             = ui.NewSignal(false)
	setAutoSaveDelay        = ui.NewSignal(0.8)
	setFormatOnSave         = ui.NewSignal(false)
	setAutoClose            = ui.NewSignal(true)
	setLigatures            = ui.NewSignal(true)
	setBracketColors        = ui.NewSignal(true)
	setInlayHints           = ui.NewSignal(true)
	setSignatureHelp        = ui.NewSignal(true)
	setReduceMotion         = ui.NewSignal(false)
	setHighContrast         = ui.NewSignal(false)
	setSyncWithOS           = ui.NewSignal(false)
	setUIScale              = ui.NewSignal(100.0)
	setUIFont               = ui.NewSignal("Inter")
	setUIFontSize           = ui.NewSignal(13.0)
	setLanguage             = ui.NewSignal("zh")
	setAccentColor          = ui.NewSignal("")
	setDensity              = ui.NewSignal("comfortable")
	setEditorFont           = ui.NewSignal("JetBrains Mono")
	setFallbackFont         = ui.NewSignal("")
	setBreadcrumbs          = ui.NewSignal(true)
	setShowStatusBar        = ui.NewSignal(true)
	setShowStripe           = ui.NewSignal(true)
	setTerminalFont         = ui.NewSignal("JetBrainsMono Nerd Font")
	setTerminalSize         = ui.NewSignal(12.5)
	setDefaultShell         = ui.NewSignal("powershell")
	setCursorStyle          = ui.NewSignal("bar")
	setSmoothCaret          = ui.NewSignal(false)
	setWhitespace           = ui.NewSignal("selection")
	setIndentMode           = ui.NewSignal("auto")
	setWrapIndent           = ui.NewSignal("same")
	setIndentGuides         = ui.NewSignal(true)
	setHighlightLine        = ui.NewSignal(true)
	setCodeFolding          = ui.NewSignal(true)
	setKeepFoldMarkers      = ui.NewSignal(false)
	setScrollPastEnd        = ui.NewSignal(true)
	setTrimOnSave           = ui.NewSignal(false)
	setFinalNewline         = ui.NewSignal(false)
	setFontWeight           = ui.NewSignal(400.0)
	setItalicComments       = ui.NewSignal(true)
	setAutoCloseBrackets    = ui.NewSignal(true)
	setAutoCloseQuotes      = ui.NewSignal(true)
	setAutoCloseChinese     = ui.NewSignal(true)
	setHoverEnabled         = ui.NewSignal(true)
	setHoverDelay           = ui.NewSignal(500.0)
	setQuickDocPopup        = ui.NewSignal(false)
	setInlineDiagnostics    = ui.NewSignal(true)
	setHoverCardAbove       = ui.NewSignal(true)
	setHoverImagePreview    = ui.NewSignal(true)
	setSemanticHighlighting = ui.NewSignal(true)
	setInactiveCodeDim      = ui.NewSignal(false)
	setWheelZoom            = ui.NewSignal(true)
	setDragDrop             = ui.NewSignal(true)
	setSoftWrapPatterns     = ui.NewSignal("*.md;*.txt;*.rst;*.adoc")
	setVirtualSpaceBottom   = ui.NewSignal(false)
	setMarkdownImageFolder  = ui.NewSignal("assets")
	setMarkdownImageName    = ui.NewSignal("image-{timestamp}")
	setMarkdownFont         = ui.NewSignal("")
	setMarkdownFontSize     = ui.NewSignal(14.0)
	setMarkdownWidth        = ui.NewSignal("standard")
	setMarkdownTableWrap    = ui.NewSignal(false)
	setMarkdownSplitPos     = ui.NewSignal("right")
	setMarkdownStrictNL     = ui.NewSignal(false)
	setMarkdownFrontMatter  = ui.NewSignal(true)
	setMarkdownHeadingNums  = ui.NewSignal(false)
	setMarkdownNetImages    = ui.NewSignal(true)
	setMarkdownLineNumbers  = ui.NewSignal(false)
	setMarkdownTOC          = ui.NewSignal(true)
	setMarkdownFocusDim     = ui.NewSignal(false)
	setMarkdownTypewriter   = ui.NewSignal(false)
	setMarkdownToolbar      = ui.NewSignal(true)
	setMarkdownPasteFolder  = ui.NewSignal("assets")
	setMarkdownPasteName    = ui.NewSignal("image-{timestamp}")
	setConsoleTheme         = ui.NewSignal("theme")
	setProblemsPanel        = ui.NewSignal(true)
	setLspStartAll          = ui.NewSignal(false)
	setLspTimeout           = ui.NewSignal(120.0)
	setBackgroundImage      = ui.NewSignal("")
	setBackgroundOpacity    = ui.NewSignal(100.0)
	setBackgroundFill       = ui.NewSignal("cover")
	setBackgroundPosition   = ui.NewSignal("center")
	setBackgroundScope      = ui.NewSignal("all")
	setGlassSurface         = ui.NewSignal(false)
	setSurfaceOpacity       = ui.NewSignal(85.0)
	setPopupOpacity         = ui.NewSignal(95.0)
	setBackgroundBlur       = ui.NewSignal(0.0)
	setBackgroundSaturation = ui.NewSignal(100.0)
	setFileEncoding         = ui.NewSignal("UTF-8")
	setProjectEncoding      = ui.NewSignal("UTF-8")
	setPropertiesEncoding   = ui.NewSignal("ISO-8859-1")
	setTransparentNativeAsc = ui.NewSignal(false)
	setUtf8Bom              = ui.NewSignal(false)
	settingsW               = ui.NewSignal[float32](1000)
	settingsH               = ui.NewSignal[float32](620)
	// settingsViewActive reports whether the settings dialog is on screen;
	// the expensive effects and background scans only run while it is.
	settingsViewActive = ui.NewSignal(false)
	// settingsOpenSig mirrors the App's settingsOpen signal so code without
	// an App (tests, helpers) can ask whether the dialog is on screen.
	settingsOpenSig *ui.Signal[bool]
	// settingsLoading keeps the shimmering placeholder on screen until the
	// first frame of the settings work settles, so the panel never flashes
	// half-built rows.
	settingsLoading = ui.NewSignal(true)

	settingsViewApp   *App
	settingsLspSynced bool
	settingsLspBusy   bool
	settingsLoadingMu sync.Mutex
	settingsLoadEpoch int

	settingsFileMu sync.Mutex
	settingsFile   string

	autoSaveMu    sync.Mutex
	autoSaveTimer *time.Timer

	appliedUIScale      = 100.0
	appliedReduceMotion = false
	appliedAccent       = ""
	appliedDensity      = "comfortable"
	appliedUIFont       = "Inter"
	appliedUIFontSize   = 13.0
)

func settingsDefaults() persistedSettings {
	return persistedSettings{
		FontSize:              13,
		LineHeight:            1.6,
		TabSize:               4,
		SoftWrap:              false,
		LineNumbers:           "开",
		Minimap:               true,
		StickyScroll:          true,
		GitGutter:             true,
		AutoSave:              false,
		AutoSaveDelay:         0.8,
		FormatOnSave:          false,
		AutoClose:             true,
		Ligatures:             true,
		BracketColors:         true,
		InlayHints:            true,
		SignatureHelp:         true,
		ReduceMotion:          false,
		HighContrast:          false,
		Theme:                 "orbit-dark",
		SyncWithOS:            false,
		Keymap:                "default",
		UIScale:               100,
		UIFont:                "Inter",
		UIFontSize:            13,
		Language:              "zh",
		Accent:                "",
		Density:               "comfortable",
		EditorFont:            "JetBrains Mono",
		FallbackFont:          "",
		Breadcrumbs:           true,
		ShowStatusBar:         true,
		ShowStripe:            true,
		TerminalFont:          "JetBrainsMono Nerd Font",
		TerminalSize:          12.5,
		DefaultShell:          "powershell",
		CursorStyle:           "bar",
		SmoothCaret:           false,
		Whitespace:            "selection",
		IndentMode:            "auto",
		WrapIndent:            "same",
		IndentGuides:          true,
		HighlightLine:         true,
		CodeFolding:           true,
		KeepFoldMarkers:       false,
		ScrollPastEnd:         true,
		TrimOnSave:            false,
		FinalNewline:          false,
		FontWeight:            400,
		ItalicComments:        true,
		AutoCloseBrackets:     true,
		AutoCloseQuotes:       true,
		AutoCloseChinese:      true,
		HoverEnabled:          true,
		HoverDelay:            500,
		InlineDiagnostics:     true,
		HoverCardAbove:        true,
		HoverImagePreview:     true,
		SemanticHighlighting:  true,
		WheelZoom:             true,
		DragDrop:              true,
		SoftWrapPatterns:      "*.md;*.txt;*.rst;*.adoc",
		TemplateTabExpand:     true,
		TemplateInCompletion:  true,
		MarkdownImageFolder:   "assets",
		MarkdownImageName:     "image-{timestamp}",
		MarkdownFontSize:      14,
		MarkdownWidth:         "standard",
		MarkdownSplitPos:      "right",
		MarkdownFrontMatter:   true,
		MarkdownNetworkImages: true,
		MarkdownTOC:           true,
		MarkdownFormatToolbar: true,
		MarkdownPasteFolder:   "assets",
		MarkdownPasteName:     "image-{timestamp}",
		ConsoleTheme:          "theme",
		ProblemsPanel:         true,
		LspStartAll:           false,
		LspTimeout:            120,
		BackgroundOpacity:     100,
		BackgroundFill:        "cover",
		BackgroundPosition:    "center",
		BackgroundScope:       "all",
		SurfaceOpacity:        85,
		PopupOpacity:          95,
		BackgroundBlur:        0,
		BackgroundSaturation:  100,
		FileEncoding:          "UTF-8",
		ProjectEncoding:       "UTF-8",
		PropertiesEncoding:    "ISO-8859-1",
		SettingsW:             1000,
		SettingsH:             620,
	}
}

func clampSettings(p persistedSettings) persistedSettings {
	if p.FontSize < 10 || p.FontSize > 26 {
		p.FontSize = 13
	}
	if p.LineHeight < 1.2 || p.LineHeight > 2.4 {
		p.LineHeight = 1.6
	}
	if p.TabSize < 2 || p.TabSize > 8 {
		p.TabSize = 4
	}
	if p.UIScale < 75 || p.UIScale > 150 {
		p.UIScale = 100
	}
	if p.Density != "compact" && p.Density != "spacious" {
		p.Density = "comfortable"
	}
	if p.Accent != "" && !validAccentPreset(p.Accent) {
		p.Accent = ""
	}
	if p.SettingsW < 760 || p.SettingsW > 1160 {
		p.SettingsW = 1000
	}
	if p.SettingsH < 520 || p.SettingsH > 680 {
		p.SettingsH = 620
	}
	switch p.LineNumbers {
	case "开", "相对", "关":
	default:
		p.LineNumbers = "开"
	}
	if _, ok := themePalettes[p.Theme]; !ok {
		p.Theme = "orbit-dark"
	}
	switch {
	case isModalKeymap(p.Keymap), validBuiltInKeymap(p.Keymap):
	default:
		p.Keymap = "default"
	}
	if p.TerminalSize < 9 || p.TerminalSize > 20 {
		p.TerminalSize = 12.5
	}
	if p.UIFontSize < 10 || p.UIFontSize > 20 {
		p.UIFontSize = 13
	}
	if p.Language != "en" {
		p.Language = "zh"
	}
	if p.AutoSaveDelay < 0.2 || p.AutoSaveDelay > 10 {
		p.AutoSaveDelay = 0.8
	}
	if p.FallbackFont == "" {
		p.FallbackFont = ""
	}
	switch p.DefaultShell {
	case "powershell", "cmd", "wsl":
	default:
		p.DefaultShell = "powershell"
	}
	switch p.CursorStyle {
	case "bar", "block", "underline":
	default:
		p.CursorStyle = "bar"
	}
	switch p.Whitespace {
	case "none", "selection", "all", "trailing", "boundary":
	default:
		p.Whitespace = "selection"
	}
	switch p.IndentMode {
	case "auto", "spaces", "tabs":
	default:
		p.IndentMode = "auto"
	}
	switch p.WrapIndent {
	case "same", "none", "deeper":
	default:
		p.WrapIndent = "same"
	}
	if p.UIFont == "" {
		p.UIFont = "Inter"
	}
	if p.EditorFont == "" {
		p.EditorFont = "JetBrains Mono"
	}
	if p.TerminalFont == "" {
		p.TerminalFont = "JetBrainsMono Nerd Font"
	}
	if p.FontWeight < 100 || p.FontWeight > 900 || p.FontWeight == 0 {
		p.FontWeight = 400
	}
	if p.HoverDelay < 0 || p.HoverDelay > 3000 {
		p.HoverDelay = 500
	}
	if p.MarkdownFontSize < 10 || p.MarkdownFontSize > 32 {
		p.MarkdownFontSize = 14
	}
	switch p.MarkdownWidth {
	case "standard", "wide", "full":
	default:
		p.MarkdownWidth = "standard"
	}
	switch p.MarkdownSplitPos {
	case "right", "left":
	default:
		p.MarkdownSplitPos = "right"
	}
	switch p.ConsoleTheme {
	case "theme", "godot", "github", "one-dark", "solarized":
	default:
		p.ConsoleTheme = "theme"
	}
	if p.LspTimeout < 5 || p.LspTimeout > 120 {
		p.LspTimeout = 120
	}
	if p.BackgroundOpacity < 0 || p.BackgroundOpacity > 100 {
		p.BackgroundOpacity = 100
	}
	if p.BackgroundBlur < 0 || p.BackgroundBlur > 80 {
		p.BackgroundBlur = 0
	}
	if p.BackgroundSaturation < 0 || p.BackgroundSaturation > 200 {
		p.BackgroundSaturation = 100
	}
	if p.SurfaceOpacity < 10 || p.SurfaceOpacity > 100 {
		p.SurfaceOpacity = 85
	}
	if p.PopupOpacity < 10 || p.PopupOpacity > 100 {
		p.PopupOpacity = 95
	}
	switch p.BackgroundFill {
	case "cover", "contain", "stretch":
	default:
		p.BackgroundFill = "cover"
	}
	switch p.BackgroundPosition {
	case "center", "top", "bottom", "left", "right", "top-left", "top-right", "bottom-left", "bottom-right":
	default:
		p.BackgroundPosition = "center"
	}
	switch p.BackgroundScope {
	case "all", "editor", "tools":
	default:
		p.BackgroundScope = "all"
	}
	if !textencSupported(p.FileEncoding) {
		p.FileEncoding = "UTF-8"
	}
	if !textencSupported(p.ProjectEncoding) {
		p.ProjectEncoding = "UTF-8"
	}
	if p.PropertiesEncoding == "" {
		p.PropertiesEncoding = "ISO-8859-1"
	}
	return p
}

func textencSupported(enc string) bool {
	if enc == "" {
		return false
	}
	return textenc.Supported(enc)
}

func currentSettings() persistedSettings {
	return persistedSettings{
		LspOverrides:           lspOverridesCopy(),
		FontSize:               setFontSize.Peek(),
		LineHeight:             setLineHeight.Peek(),
		TabSize:                setTabSize.Peek(),
		SoftWrap:               setSoftWrap.Peek(),
		LineNumbers:            setLineNumbers.Peek(),
		Minimap:                setMinimap.Peek(),
		StickyScroll:           setStickyScroll.Peek(),
		GitGutter:              setGitGutter.Peek(),
		AutoSave:               setAutoSave.Peek(),
		FormatOnSave:           setFormatOnSave.Peek(),
		AutoClose:              setAutoClose.Peek(),
		AutoSaveDelay:          setAutoSaveDelay.Peek(),
		Ligatures:              setLigatures.Peek(),
		BracketColors:          setBracketColors.Peek(),
		InlayHints:             setInlayHints.Peek(),
		SignatureHelp:          setSignatureHelp.Peek(),
		ReduceMotion:           setReduceMotion.Peek(),
		HighContrast:           setHighContrast.Peek(),
		Theme:                  setThemeName.Peek(),
		SyncWithOS:             setSyncWithOS.Peek(),
		Keymap:                 setKeymap.Peek(),
		UIScale:                setUIScale.Peek(),
		UIFont:                 setUIFont.Peek(),
		UIFontSize:             setUIFontSize.Peek(),
		Language:               setLanguage.Peek(),
		Accent:                 setAccentColor.Peek(),
		Density:                setDensity.Peek(),
		EditorFont:             setEditorFont.Peek(),
		FallbackFont:           setFallbackFont.Peek(),
		Breadcrumbs:            setBreadcrumbs.Peek(),
		ShowStatusBar:          setShowStatusBar.Peek(),
		ShowStripe:             setShowStripe.Peek(),
		TerminalFont:           setTerminalFont.Peek(),
		TerminalSize:           setTerminalSize.Peek(),
		DefaultShell:           setDefaultShell.Peek(),
		CursorStyle:            setCursorStyle.Peek(),
		SmoothCaret:            setSmoothCaret.Peek(),
		Whitespace:             setWhitespace.Peek(),
		IndentMode:             setIndentMode.Peek(),
		WrapIndent:             setWrapIndent.Peek(),
		IndentGuides:           setIndentGuides.Peek(),
		HighlightLine:          setHighlightLine.Peek(),
		CodeFolding:            setCodeFolding.Peek(),
		KeepFoldMarkers:        setKeepFoldMarkers.Peek(),
		ScrollPastEnd:          setScrollPastEnd.Peek(),
		TrimOnSave:             setTrimOnSave.Peek(),
		FinalNewline:           setFinalNewline.Peek(),
		FontWeight:             setFontWeight.Peek(),
		ItalicComments:         setItalicComments.Peek(),
		AutoCloseBrackets:      setAutoCloseBrackets.Peek(),
		AutoCloseQuotes:        setAutoCloseQuotes.Peek(),
		AutoCloseChinese:       setAutoCloseChinese.Peek(),
		HoverEnabled:           setHoverEnabled.Peek(),
		HoverDelay:             setHoverDelay.Peek(),
		QuickDocPopup:          setQuickDocPopup.Peek(),
		InlineDiagnostics:      setInlineDiagnostics.Peek(),
		HoverCardAbove:         setHoverCardAbove.Peek(),
		HoverImagePreview:      setHoverImagePreview.Peek(),
		SemanticHighlighting:   setSemanticHighlighting.Peek(),
		InactiveCodeDim:        setInactiveCodeDim.Peek(),
		WheelZoom:              setWheelZoom.Peek(),
		DragDrop:               setDragDrop.Peek(),
		SoftWrapPatterns:       setSoftWrapPatterns.Peek(),
		VirtualSpaceBottom:     setVirtualSpaceBottom.Peek(),
		MarkdownImageFolder:    setMarkdownImageFolder.Peek(),
		MarkdownImageName:      setMarkdownImageName.Peek(),
		TemplateTabExpand:      setTemplateTabExpand.Peek(),
		TemplateInCompletion:   setTemplateInCompletion.Peek(),
		LiveTemplates:          setTemplatesCopy(),
		MarkdownFont:           setMarkdownFont.Peek(),
		MarkdownFontSize:       setMarkdownFontSize.Peek(),
		MarkdownWidth:          setMarkdownWidth.Peek(),
		MarkdownTableWrap:      setMarkdownTableWrap.Peek(),
		MarkdownSplitPos:       setMarkdownSplitPos.Peek(),
		MarkdownStrictNewline:  setMarkdownStrictNL.Peek(),
		MarkdownFrontMatter:    setMarkdownFrontMatter.Peek(),
		MarkdownHeadingNumbers: setMarkdownHeadingNums.Peek(),
		MarkdownNetworkImages:  setMarkdownNetImages.Peek(),
		MarkdownLineNumbers:    setMarkdownLineNumbers.Peek(),
		MarkdownTOC:            setMarkdownTOC.Peek(),
		MarkdownFocusDim:       setMarkdownFocusDim.Peek(),
		MarkdownTypewriter:     setMarkdownTypewriter.Peek(),
		MarkdownFormatToolbar:  setMarkdownToolbar.Peek(),
		MarkdownPasteFolder:    setMarkdownPasteFolder.Peek(),
		MarkdownPasteName:      setMarkdownPasteName.Peek(),
		ConsoleTheme:           setConsoleTheme.Peek(),
		ProblemsPanel:          setProblemsPanel.Peek(),
		LspStartAll:            setLspStartAll.Peek(),
		LspTimeout:             setLspTimeout.Peek(),
		BackgroundImage:        setBackgroundImage.Peek(),
		BackgroundOpacity:      setBackgroundOpacity.Peek(),
		BackgroundFill:         setBackgroundFill.Peek(),
		BackgroundPosition:     setBackgroundPosition.Peek(),
		BackgroundScope:        setBackgroundScope.Peek(),
		GlassSurface:           setGlassSurface.Peek(),
		SurfaceOpacity:         setSurfaceOpacity.Peek(),
		PopupOpacity:           setPopupOpacity.Peek(),
		BackgroundBlur:         setBackgroundBlur.Peek(),
		BackgroundSaturation:   setBackgroundSaturation.Peek(),
		FileEncoding:           setFileEncoding.Peek(),
		ProjectEncoding:        setProjectEncoding.Peek(),
		PropertiesEncoding:     setPropertiesEncoding.Peek(),
		TransparentNativeAscii: setTransparentNativeAsc.Peek(),
		Utf8Bom:                setUtf8Bom.Peek(),
		SettingsW:              settingsW.Peek(),
		SettingsH:              settingsH.Peek(),
	}
}

// loadSettings reads settings.json into the settings signals; a missing or
// broken file leaves the defaults in place.
func (a *App) loadSettings() {
	path := a.svc.SettingsPath()
	settingsFileMu.Lock()
	settingsFile = path
	settingsFileMu.Unlock()
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	p := settingsDefaults()
	if err := json.Unmarshal(data, &p); err != nil {
		return
	}
	p = clampSettings(p)
	setFontSize.Set(p.FontSize)
	setLineHeight.Set(p.LineHeight)
	setTabSize.Set(p.TabSize)
	setSoftWrap.Set(p.SoftWrap)
	setLineNumbers.Set(p.LineNumbers)
	setMinimap.Set(p.Minimap)
	setStickyScroll.Set(p.StickyScroll)
	setGitGutter.Set(p.GitGutter)
	setAutoSave.Set(p.AutoSave)
	setFormatOnSave.Set(p.FormatOnSave)
	setAutoClose.Set(p.AutoClose)
	setAutoSaveDelay.Set(p.AutoSaveDelay)
	setLigatures.Set(p.Ligatures)
	setBracketColors.Set(p.BracketColors)
	setInlayHints.Set(p.InlayHints)
	setSignatureHelp.Set(p.SignatureHelp)
	setReduceMotion.Set(p.ReduceMotion)
	setHighContrast.Set(p.HighContrast)
	setSyncWithOS.Set(p.SyncWithOS)
	setThemeName.Set(p.Theme)
	setKeymap.Set(p.Keymap)
	setUIScale.Set(p.UIScale)
	setUIFont.Set(p.UIFont)
	setUIFontSize.Set(p.UIFontSize)
	setLanguage.Set(p.Language)
	setAccentColor.Set(p.Accent)
	setDensity.Set(p.Density)
	applyDensityVars(p.Density)
	setEditorFont.Set(p.EditorFont)
	setFallbackFont.Set(p.FallbackFont)
	setBreadcrumbs.Set(p.Breadcrumbs)
	setShowStatusBar.Set(p.ShowStatusBar)
	setShowStripe.Set(p.ShowStripe)
	setTerminalFont.Set(p.TerminalFont)
	setTerminalSize.Set(p.TerminalSize)
	setDefaultShell.Set(p.DefaultShell)
	setCursorStyle.Set(p.CursorStyle)
	setSmoothCaret.Set(p.SmoothCaret)
	setWhitespace.Set(p.Whitespace)
	setIndentMode.Set(p.IndentMode)
	setWrapIndent.Set(p.WrapIndent)
	setIndentGuides.Set(p.IndentGuides)
	setHighlightLine.Set(p.HighlightLine)
	setCodeFolding.Set(p.CodeFolding)
	setKeepFoldMarkers.Set(p.KeepFoldMarkers)
	setScrollPastEnd.Set(p.ScrollPastEnd)
	setTrimOnSave.Set(p.TrimOnSave)
	setFinalNewline.Set(p.FinalNewline)
	setFontWeight.Set(p.FontWeight)
	setItalicComments.Set(p.ItalicComments)
	setAutoCloseBrackets.Set(p.AutoCloseBrackets)
	setAutoCloseQuotes.Set(p.AutoCloseQuotes)
	setAutoCloseChinese.Set(p.AutoCloseChinese)
	setHoverEnabled.Set(p.HoverEnabled)
	setHoverDelay.Set(p.HoverDelay)
	setQuickDocPopup.Set(p.QuickDocPopup)
	setInlineDiagnostics.Set(p.InlineDiagnostics)
	setHoverCardAbove.Set(p.HoverCardAbove)
	setHoverImagePreview.Set(p.HoverImagePreview)
	setSemanticHighlighting.Set(p.SemanticHighlighting)
	setInactiveCodeDim.Set(p.InactiveCodeDim)
	setWheelZoom.Set(p.WheelZoom)
	setDragDrop.Set(p.DragDrop)
	setSoftWrapPatterns.Set(p.SoftWrapPatterns)
	setVirtualSpaceBottom.Set(p.VirtualSpaceBottom)
	setMarkdownImageFolder.Set(p.MarkdownImageFolder)
	setMarkdownImageName.Set(p.MarkdownImageName)
	setTemplateTabExpand.Set(p.TemplateTabExpand)
	setTemplateInCompletion.Set(p.TemplateInCompletion)
	liveTemplatesSig.Set(append([]liveTemplate(nil), p.LiveTemplates...))
	setMarkdownFont.Set(p.MarkdownFont)
	setMarkdownFontSize.Set(p.MarkdownFontSize)
	setMarkdownWidth.Set(p.MarkdownWidth)
	setMarkdownTableWrap.Set(p.MarkdownTableWrap)
	setMarkdownSplitPos.Set(p.MarkdownSplitPos)
	setMarkdownStrictNL.Set(p.MarkdownStrictNewline)
	setMarkdownFrontMatter.Set(p.MarkdownFrontMatter)
	setMarkdownHeadingNums.Set(p.MarkdownHeadingNumbers)
	setMarkdownNetImages.Set(p.MarkdownNetworkImages)
	setMarkdownLineNumbers.Set(p.MarkdownLineNumbers)
	setMarkdownTOC.Set(p.MarkdownTOC)
	setMarkdownFocusDim.Set(p.MarkdownFocusDim)
	setMarkdownTypewriter.Set(p.MarkdownTypewriter)
	setMarkdownToolbar.Set(p.MarkdownFormatToolbar)
	setMarkdownPasteFolder.Set(p.MarkdownPasteFolder)
	setMarkdownPasteName.Set(p.MarkdownPasteName)
	setConsoleTheme.Set(p.ConsoleTheme)
	setProblemsPanel.Set(p.ProblemsPanel)
	setLspStartAll.Set(p.LspStartAll)
	setLspTimeout.Set(p.LspTimeout)
	setBackgroundImage.Set(p.BackgroundImage)
	setBackgroundOpacity.Set(p.BackgroundOpacity)
	setBackgroundFill.Set(p.BackgroundFill)
	setBackgroundPosition.Set(p.BackgroundPosition)
	setBackgroundScope.Set(p.BackgroundScope)
	setGlassSurface.Set(p.GlassSurface)
	setSurfaceOpacity.Set(p.SurfaceOpacity)
	setPopupOpacity.Set(p.PopupOpacity)
	setBackgroundBlur.Set(p.BackgroundBlur)
	setBackgroundSaturation.Set(p.BackgroundSaturation)
	setFileEncoding.Set(p.FileEncoding)
	setProjectEncoding.Set(p.ProjectEncoding)
	setPropertiesEncoding.Set(p.PropertiesEncoding)
	setTransparentNativeAsc.Set(p.TransparentNativeAscii)
	setUtf8Bom.Set(p.Utf8Bom)
	settingsW.Set(p.SettingsW)
	settingsH.Set(p.SettingsH)
	applyShortcutOverrides(p.Shortcuts)
	lspOverridesSig.Set(cloneLspOverrides(p.LspOverrides))
	a.applyLayout(p.Layout)
	// Apply the loaded settings once: the signal effect that watches them
	// only runs while the settings dialog is open.
	a.applySettingsEffect()
}

// layoutPersistTimer debounces layout writes while a splitter is dragged.
var (
	layoutPersistMu    sync.Mutex
	layoutPersistTimer *time.Timer
)

func (a *App) scheduleLayoutPersist() {
	layoutPersistMu.Lock()
	if layoutPersistTimer != nil {
		layoutPersistTimer.Stop()
	}
	layoutPersistTimer = time.AfterFunc(220*time.Millisecond, func() { a.persistSettings() })
	layoutPersistMu.Unlock()
}

// currentLayoutSettings snapshots the live layout signals.
func (a *App) currentLayoutSettings() *persistedLayout {
	trueV, falseV := true, false
	open := func(v bool) *bool {
		if v {
			return &trueV
		}
		return &falseV
	}
	return &persistedLayout{
		LeftSize:    a.leftSize.Peek(),
		RightSize:   a.rightSize.Peek(),
		BottomSize:  a.bottomSize.Peek(),
		LeftOpen:    open(a.leftOpen.Peek()),
		RightOpen:   open(a.rightOpen.Peek()),
		BottomOpen:  open(a.bottomOpen.Peek()),
		LeftTool:    a.leftTool.Peek(),
		RightTool:   a.rightTool.Peek(),
		BottomTool:  a.bottomTool.Peek(),
		HiddenTools: a.hiddenTools.Peek(),
		ViewMode:    a.viewMode.Peek(),
	}
}

// applyLayout restores a saved workspace layout, clamping sizes and
// ignoring unknown tool names.
func (a *App) applyLayout(l *persistedLayout) {
	if l == nil {
		return
	}
	clamp := func(v, lo, hi float32) float32 {
		if v < lo || v > hi {
			return 0
		}
		return v
	}
	if v := clamp(l.LeftSize, 200, 560); v > 0 {
		a.leftSize.Set(v)
	}
	if v := clamp(l.RightSize, 220, 520); v > 0 {
		a.rightSize.Set(v)
	}
	if v := clamp(l.BottomSize, 120, 560); v > 0 {
		a.bottomSize.Set(v)
	}
	if l.LeftOpen != nil {
		a.leftOpen.Set(*l.LeftOpen)
	}
	if l.RightOpen != nil {
		a.rightOpen.Set(*l.RightOpen)
	}
	if l.BottomOpen != nil {
		a.bottomOpen.Set(*l.BottomOpen)
	}
	switch l.LeftTool {
	case "project", "git", "structure", "search":
		a.leftTool.Set(l.LeftTool)
	}
	switch l.RightTool {
	case "notifications", "ai":
		a.rightTool.Set(l.RightTool)
	}
	switch l.BottomTool {
	case "run", "terminal", "problems", "todos", "git":
		a.bottomTool.Set(l.BottomTool)
	}
	if l.HiddenTools >= 0 {
		a.hiddenTools.Set(l.HiddenTools)
	}
	switch l.ViewMode {
	case "standard", "focus":
		a.viewMode.Set(l.ViewMode)
	}
}

// persistSettings writes the current settings to settings.json in the
// background.
func (a *App) persistSettings() {
	settingsFileMu.Lock()
	path := settingsFile
	settingsFileMu.Unlock()
	if path == "" {
		return
	}
	st := currentSettings()
	st.Layout = a.currentLayoutSettings()
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}
	safeGo("appui goroutine", func() {
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		_ = os.WriteFile(path, data, 0o644)
	})
}

// Previous values of the settings whose changes trigger a follow-up action
// (theme rebuild, diff base refresh, inlay refresh), kept across calls of the
// lazy settings effect.
var (
	settingsWasInit   bool
	settingsGutterWas bool
	settingsInlayWas  bool
	settingsHighWas   bool
	settingsItalicWas bool
)

// settingsEffects subscribes the UI to every setting: each change is
// applied to the open editors and persisted.
// applySettingsEffect reads every setting and applies the ones that
// changed: editor state, fonts, themes and layout, then persists. It runs
// from settingsEffects while the settings dialog is open (the only place
// that changes settings) and once from loadSettings at startup.
func (a *App) applySettingsEffect() {
	if !settingsWasInit {
		settingsWasInit = true
		settingsGutterWas = setGitGutter.Peek()
		settingsInlayWas = setInlayHints.Peek()
		settingsHighWas = setHighContrast.Peek()
		settingsItalicWas = setItalicComments.Peek()
	}
	{
		setFontSize.Get()
		setLineHeight.Get()
		setTabSize.Get()
		setSoftWrap.Get()
		setLineNumbers.Get()
		setMinimap.Get()
		setStickyScroll.Get()
		setGitGutter.Get()
		setAutoSave.Get()
		setFormatOnSave.Get()
		setAutoClose.Get()
		setAutoSaveDelay.Get()
		setLigatures.Get()
		setBracketColors.Get()
		setInlayHints.Get()
		setSignatureHelp.Get()
		setReduceMotion.Get()
		setHighContrast.Get()
		setSyncWithOS.Get()
		setUIFont.Get()
		setUIFontSize.Get()
		setLanguage.Get()
		setBackgroundImage.Get()
		setBackgroundOpacity.Get()
		setBackgroundBlur.Get()
		setBackgroundSaturation.Get()
		setGlassSurface.Get()
		setSurfaceOpacity.Get()
		setPopupOpacity.Get()
		setAccentColor.Get()
		setDensity.Get()
		setEditorFont.Get()
		setFallbackFont.Get()
		setBreadcrumbs.Get()
		setShowStatusBar.Get()
		setShowStripe.Get()
		setTerminalFont.Get()
		setTerminalSize.Get()
		setDefaultShell.Get()
		setCursorStyle.Get()
		setSmoothCaret.Get()
		setWhitespace.Get()
		setIndentMode.Get()
		setWrapIndent.Get()
		setIndentGuides.Get()
		setHighlightLine.Get()
		setCodeFolding.Get()
		setKeepFoldMarkers.Get()
		setScrollPastEnd.Get()
		setTrimOnSave.Get()
		setFinalNewline.Get()
		setFontWeight.Get()
		setItalicComments.Get()
		setAutoCloseBrackets.Get()
		setAutoCloseQuotes.Get()
		setAutoCloseChinese.Get()
		setHoverEnabled.Get()
		setHoverDelay.Get()
		setQuickDocPopup.Get()
		setInlineDiagnostics.Get()
		setHoverCardAbove.Get()
		setHoverImagePreview.Get()
		setSemanticHighlighting.Get()
		setInactiveCodeDim.Get()
		setWheelZoom.Get()
		setDragDrop.Get()
		setSoftWrapPatterns.Get()
		setVirtualSpaceBottom.Get()
		setMarkdownImageFolder.Get()
		setMarkdownImageName.Get()
		setTemplateTabExpand.Get()
		setTemplateInCompletion.Get()
		liveTemplatesSig.Get()
		setMarkdownFont.Get()
		setMarkdownFontSize.Get()
		setMarkdownWidth.Get()
		setMarkdownTableWrap.Get()
		setMarkdownSplitPos.Get()
		setMarkdownStrictNL.Get()
		setMarkdownFrontMatter.Get()
		setMarkdownHeadingNums.Get()
		setMarkdownNetImages.Get()
		setMarkdownLineNumbers.Get()
		setMarkdownTOC.Get()
		setMarkdownFocusDim.Get()
		setMarkdownTypewriter.Get()
		setMarkdownToolbar.Get()
		setMarkdownPasteFolder.Get()
		setMarkdownPasteName.Get()
		setConsoleTheme.Get()
		setProblemsPanel.Get()
		setLspStartAll.Get()
		setLspTimeout.Get()
		a.svc.SetLSPInitTimeout(setLspTimeout.Peek())
		setBackgroundImage.Get()
		setBackgroundOpacity.Get()
		setBackgroundFill.Get()
		setBackgroundPosition.Get()
		setBackgroundScope.Get()
		setGlassSurface.Get()
		setSurfaceOpacity.Get()
		setPopupOpacity.Get()
		setBackgroundBlur.Get()
		setBackgroundSaturation.Get()
		setFileEncoding.Get()
		setProjectEncoding.Get()
		setPropertiesEncoding.Get()
		setTransparentNativeAsc.Get()
		setUtf8Bom.Get()
		lspOverridesSig.Get()
		a.applyLSPOverrides()
		if f := setUIFont.Peek(); f != "" && f != fontUI {
			fontUI = f
		}
		if lang := setLanguage.Get(); lang != appLang.Peek() {
			applyAppLanguage(lang)
			chromeThemeTick.Update(func(v int) int { return v + 1 })
			themeVersion.Update(func(v int) int { return v + 1 })
			a.settingsRefresh.Update(func(v int) int { return v + 1 })
		}
		if f := setEditorFont.Peek(); f != "" && f != fontMono {
			fontMono = f
		}
		if setSyncWithOS.Peek() {
			a.applySystemTheme()
		}
		if f := setUIFont.Peek(); f != "" && f != appliedUIFont {
			appliedUIFont = f
			if cur := currentUIContext(); cur != nil {
				installUITheme()
				chromeThemeTick.Update(func(v int) int { return v + 1 })
				themeVersion.Update(func(v int) int { return v + 1 })
			}
		}
		if sz := setUIFontSize.Peek(); sz != appliedUIFontSize {
			appliedUIFontSize = sz
			if cur := currentUIContext(); cur != nil {
				installUITheme()
				chromeThemeTick.Update(func(v int) int { return v + 1 })
				themeVersion.Update(func(v int) int { return v + 1 })
			}
		}
		theme := setThemeName.Get()
		if theme != appliedThemeName {
			a.applyThemeNow(theme)
		}
		if high := setHighContrast.Get(); high != settingsHighWas {
			settingsHighWas = high
			a.applyThemeNow(appliedThemeName)
		}
		if italic := setItalicComments.Get(); italic != settingsItalicWas {
			settingsItalicWas = italic
			cachedEditorTheme = nil
			a.applyThemeNow(appliedThemeName)
		}
		reduce := setReduceMotion.Get()
		if reduce != appliedReduceMotion {
			appliedReduceMotion = reduce
			if cur := currentUIContext(); cur != nil {
				if reduce {
					cur.SetMotion(ui.MotionReduced)
				} else {
					cur.SetMotion(ui.MotionSystem)
				}
			}
		}
		setKeymap.Get()
		scale := setUIScale.Get()
		if scale != appliedUIScale {
			appliedUIScale = scale
			if cur := currentUIContext(); cur != nil {
				cur.SetZoom(float32(scale) / 100)
			}
		}

		a.syncBackgroundSettings()
		for _, t := range a.tabs.Peek() {
			a.applyEditorSettings(t)
		}
		if g := setGitGutter.Peek(); g && !settingsGutterWas {
			a.refreshDiffBases()
		}
		settingsGutterWas = setGitGutter.Peek()
		if settingsInlayWas != setInlayHints.Peek() {
			settingsInlayWas = setInlayHints.Peek()
			a.refreshAllInlays()
		}
		if !setSignatureHelp.Peek() {
			for _, t := range a.tabs.Peek() {
				a.clearSignature(t)
			}
		}
		a.persistSettings()
	}
}

// settingsEffects subscribes the UI to every setting: while the settings
// dialog is open each change is applied to the editors and persisted once
// the signal effects settle. While it is closed nothing reads the setting
// signals, so an invisible dialog costs nothing per keystroke.
func (a *App) settingsEffects() {
	safeEffect(func() {
		if !settingsViewActive.Get() {
			return
		}
		a.applySettingsEffect()
	})
	// Layout changes (split sizes, open tool windows, active tools) are
	// saved separately and debounced so dragging a splitter stays smooth.
	safeEffect(func() {
		a.leftSize.Get()
		a.rightSize.Get()
		a.bottomSize.Get()
		a.leftOpen.Get()
		a.rightOpen.Get()
		a.bottomOpen.Get()
		a.leftTool.Get()
		a.rightTool.Get()
		a.bottomTool.Get()
		a.hiddenTools.Get()
		a.viewMode.Get()
		a.scheduleLayoutPersist()
	})
}

// applyEditorSettings copies the settings signals onto one editor State.
func (a *App) applyEditorSettings(t *tab) {
	if t == nil || t.st == nil {
		return
	}
	st := t.st
	family := fontMono
	if fb := strings.TrimSpace(setFallbackFont.Peek()); fb != "" && fb != fontMono {
		// The text engine follows a comma-separated family list: the
		// primary family first, then the user's fallback for missing glyphs.
		family += ", " + fb
	}
	weight := int(setFontWeight.Peek())
	if weight < 100 || weight > 900 {
		weight = 400
	}
	st.Font = editor.Font{Family: family, Size: float32(setFontSize.Peek()), Weight: weight}
	st.RenderCompletions = orbitCompletions
	if setLigatures.Peek() {
		st.Font.Features = ""
	} else {
		st.Font.Features = "liga=0, calt=0"
	}
	st.LineHeight = float32(setLineHeight.Peek())
	st.TabSize = int(setTabSize.Peek() + 0.5)
	// Per-language soft wrap patterns extend the master soft wrap switch.
	st.SoftWrap = setSoftWrap.Peek() || matchesSoftWrapPatterns(t.name, setSoftWrapPatterns.Peek())
	st.HoverDelay = time.Duration(setHoverDelay.Peek()) * time.Millisecond
	if setHoverDelay.Peek() <= 0 {
		st.HoverDelay = 500 * time.Millisecond
	}
	st.NoPointerHover = !setHoverEnabled.Peek()
	st.NoAutoClose = !(setAutoClose.Peek() && (setAutoCloseBrackets.Peek() || setAutoCloseQuotes.Peek() || setAutoCloseChinese.Peek()))
	switch setWhitespace.Peek() {
	case "none":
		st.Whitespace = editor.WhitespaceNone
	case "all":
		st.Whitespace = editor.WhitespaceAll
	case "trailing":
		st.Whitespace = editor.WhitespaceTrailing
	case "boundary":
		st.Whitespace = editor.WhitespaceBoundary
	default:
		st.Whitespace = editor.WhitespaceSelection
	}
	switch setIndentMode.Peek() {
	case "spaces":
		st.Indent = editor.IndentSpaces
	case "tabs":
		st.Indent = editor.IndentTabs
	default:
		st.Indent = editor.IndentAuto
	}
	switch setWrapIndent.Peek() {
	case "none":
		st.WrapIndent = editor.WrapIndentNone
	case "deeper":
		st.WrapIndent = editor.WrapIndentDeeper
	default:
		st.WrapIndent = editor.WrapIndentSame
	}
	st.CursorShape = cursorShapeFor(setCursorStyle.Peek(), setKeymap.Peek(), t.vim, t.helix)
	st.SmoothCaret = setSmoothCaret.Peek()
	st.NoIndentGuides = !setIndentGuides.Peek()
	st.NoActiveLine = !setHighlightLine.Peek()
	st.NoFolding = !setCodeFolding.Peek()
	st.KeepFoldMarkers = setKeepFoldMarkers.Peek() && setCodeFolding.Peek()
	st.NoScrollPastEnd = !setScrollPastEnd.Peek()
	switch setLineNumbers.Peek() {
	case "关":
		st.LineNumbers = editor.LineNumbersOff
	case "相对":
		st.LineNumbers = editor.LineNumbersRelative
	default:
		st.LineNumbers = editor.LineNumbersOn
	}
	st.NoStickyScroll = !setStickyScroll.Peek()
	st.NoAutoClose = !setAutoClose.Peek()
	st.BracketColors = setBracketColors.Peek()
	st.ChangeColumn = setGitGutter.Peek()
	if !st.ChangeColumn {
		st.DiffBase = nil
	}
	st.Bindings = editorBindingsFor(setKeymap.Peek())
	var modal modalInput
	keymap := setKeymap.Peek()
	switch keymap {
	case "vim", "neovim":
		v := vimStateFor(t)
		if keymap == "neovim" {
			v.profile = vimProfileNeovim
		} else {
			v.profile = vimProfileVim
		}
		v.app = a
		modal = v
	case "helix":
		h := helixStateFor(t)
		h.app = a
		modal = h
	}
	if keymap != "vim" && keymap != "neovim" && t.vim != nil {
		t.vim.mode = vimNormal
		t.vim.pending = ""
		t.vim.register = 0
		t.vim.regPrefix = false
	}
	if keymap != "helix" && t.helix != nil {
		t.helix.mode = helixNormal
		t.helix.pending = ""
	}
	st.OnInput = a.editorInputHandler(t, modal)
	applyTabIndent(t)
	// Green run glyph in the gutter of executable files.
	if t.path != "" {
		st.GutterMarks = runGutterMarksFor(t, a.currentProjectRoot())
	}
	st.Refresh()
}

// matchesSoftWrapPatterns reports whether a file name matches one of the
// semicolon/comma separated glob patterns of the soft-wrap files setting.
func matchesSoftWrapPatterns(name, patterns string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" || strings.TrimSpace(patterns) == "" {
		return false
	}
	for _, pat := range strings.FieldsFunc(patterns, func(r rune) bool { return r == ';' || r == ',' }) {
		pat = strings.ToLower(strings.TrimSpace(pat))
		if pat == "" {
			continue
		}
		if ok, _ := filepath.Match(pat, name); ok {
			return true
		}
	}
	return false
}

// tabIndent returns the effective indentation of a tab: its per-tab override
// when set, otherwise the language default.
func tabIndent(t *tab) (int, bool) {
	if t == nil {
		return 4, false
	}
	if t.indentSize > 0 {
		return t.indentSize, t.indentTabs
	}
	return indentInfo(t.lang)
}

// applyTabIndent applies a per-tab indentation override to the editor state.
func applyTabIndent(t *tab) {
	if t == nil || t.st == nil || t.indentSize <= 0 {
		return
	}
	t.st.TabSize = t.indentSize
	if t.indentTabs {
		t.st.Indent = editor.IndentTabs
	} else {
		t.st.Indent = editor.IndentSpaces
	}
}

// refreshDiffBases reloads the HEAD version of every open tab in the
// background and installs it as the editor's DiffBase for the change
// gutter.
func (a *App) refreshDiffBases() {
	tabs := append([]*tab(nil), a.tabs.Peek()...)
	if len(tabs) == 0 {
		return
	}
	type result struct {
		t    *tab
		head string
		ok   bool
	}
	gutter := setGitGutter.Peek()
	safeGo("appui goroutine", func() {
		out := make([]result, 0, len(tabs))
		for _, t := range tabs {
			if !gutter || t.large {
				out = append(out, result{t: t})
				continue
			}
			head, ok := a.svc.GitHeadFile(t.rel)
			out = append(out, result{t: t, head: head, ok: ok})
		}
		postUI(func() {
			enabled := setGitGutter.Peek()
			for _, r := range out {
				if !a.tabOpen(r.t) || r.t.st == nil {
					continue
				}
				st := r.t.st
				st.ChangeColumn = enabled
				if !enabled || !r.ok {
					st.DiffBase = nil
				} else {
					b := editor.NewBuffer(r.head)
					b.SetLanguage(languageForFile(r.t.name, r.head))
					st.DiffBase = b
				}
				st.Refresh()
			}
		})
	})
}

// tabOpen reports whether t is still one of the open tabs.
func (a *App) tabOpen(t *tab) bool {
	for _, cur := range a.tabs.Peek() {
		if cur == t {
			return true
		}
	}
	return false
}

// scheduleAutoSave writes the active tab a moment after the last edit.
func (a *App) scheduleAutoSave() {
	if !setAutoSave.Peek() {
		return
	}
	delay := setAutoSaveDelay.Peek()
	if delay < 0.2 || delay > 10 {
		delay = 0.8
	}
	autoSaveMu.Lock()
	if autoSaveTimer != nil {
		autoSaveTimer.Stop()
	}
	autoSaveTimer = time.AfterFunc(time.Duration(delay*float64(time.Second)), func() {
		postUI(func() {
			if !setAutoSave.Peek() {
				return
			}
			if t := a.activeTab(); t != nil && t.buf.Modified() {
				a.saveActive()
			}
		})
	})
	autoSaveMu.Unlock()
}

// zoomActive steps the editor font size by delta (clamped 10..26), or
// resets it to the default when delta is 0.
func (a *App) zoomActive(delta float64) {
	if delta == 0 {
		setFontSize.Set(13)
		a.toast("字号已重置为 13")
		return
	}
	prev := setFontSize.Peek()
	next := prev + delta
	if next < 10 {
		next = 10
	}
	if next > 26 {
		next = 26
	}
	setFontSize.Set(next)
	a.toast("字号 " + formatSize(next))
}

func formatSize(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// applyLSPEdits applies a batch of LSP TextEdits (1-based line/col,
// UTF-16 columns) to buf in one transaction. Edits are applied back to
// front so earlier offsets stay valid.
func applyLSPEdits(buf *editor.Buffer, edits []lsp.TextEdit) int {
	if len(edits) == 0 {
		return 0
	}
	type span struct {
		start, end int
		text       string
	}
	spans := make([]span, 0, len(edits))
	for _, e := range edits {
		start := lspOffsetFor(buf, e.Line, e.Col)
		end := lspOffsetFor(buf, e.EndLine, e.EndCol)
		if start > end {
			start, end = end, start
		}
		spans = append(spans, span{start: start, end: end, text: e.NewText})
	}
	// Stable insertion order from the back.
	for i := 0; i < len(spans); i++ {
		for j := i + 1; j < len(spans); j++ {
			if spans[j].start > spans[i].start {
				spans[i], spans[j] = spans[j], spans[i]
			}
		}
	}
	buf.Transact(func() {
		for _, sp := range spans {
			buf.Edit(editor.Edit{Start: sp.start, End: sp.end, Text: sp.text})
		}
	})
	return len(spans)
}

// lspOffsetFor converts a 1-based LSP line and UTF-16 column into a byte
// offset in buf.
func lspOffsetFor(buf *editor.Buffer, line, col int) int {
	text := buf.Snapshot().String()
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	off := 0
	for l := 1; l < line; l++ {
		i := strings.IndexByte(text[off:], '\n')
		if i < 0 {
			return len(text)
		}
		off += i + 1
	}
	lineEnd := len(text)
	if i := strings.IndexByte(text[off:], '\n'); i >= 0 {
		lineEnd = off + i
	}
	units := col - 1
	pos := off
	for pos < lineEnd && units > 0 {
		r, sz := utf8.DecodeRuneInString(text[pos:lineEnd])
		units -= utf16.RuneLen(r)
		pos += sz
	}
	if pos > lineEnd {
		pos = lineEnd
	}
	return pos
}

// formatSync formats a tab through its language server before saving.
func (a *App) formatSync(t *tab) {
	if t == nil || lspLangKey(t.lang) == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	edits, err := a.svc.LSPFormat(ctx, t.path)
	if err != nil || len(edits) == 0 {
		return
	}
	applyLSPEdits(t.buf, edits)
}

// defaultShell returns the shell used when the user starts a terminal without
// choosing one explicitly.
func defaultShell() string {
	if v := setDefaultShell.Peek(); v != "" {
		return v
	}
	return "powershell"
}

// terminalFont resolves the terminal's monospace family.
func terminalFont() string {
	if v := setTerminalFont.Peek(); v != "" {
		return v
	}
	return fontTerm
}

// applySaveCleanups applies the optional save-time whitespace rules to one
// tab before its text is written to disk.
func (a *App) applySaveCleanups(t *tab) {
	if t == nil || t.buf == nil {
		return
	}
	if !setTrimOnSave.Peek() && !setFinalNewline.Peek() {
		return
	}
	old := t.buf.String()
	text := old
	if setTrimOnSave.Peek() {
		lines := strings.Split(text, "\n")
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " \t\r")
		}
		text = strings.Join(lines, "\n")
	}
	if setFinalNewline.Peek() && text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if text != old {
		t.buf.Transact(func() {
			t.buf.Edit(editor.Edit{Start: 0, End: len(old), Text: text})
		})
	}
}

// ---- settings dialog ----

func (a *App) settingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		// The setting effect and the background scans only run while the
		// dialog is on screen; this one runs as it opens and as it closes.
		settingsOpenSig = a.settingsOpen
		ui.Watch(a.settingsOpen.Get, func(open, _ bool) {
			if open {
				settingsViewActive.Set(true)
				pulseSettingsShimmer()
				return
			}
			a.closeSettings()
		})
		panel.Style(s.Width(settingsW), s.Height(settingsH),
			s.MinWidth(760), s.MinHeight(520), s.MaxWidth(1160), s.MaxHeight(680),
			s.Padding(0), s.Gap(0), s.Radius(14), s.Background(cIsland), s.BorderWidth(1),
			s.BorderColor(cBorder), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 24, Blur: 64, Spread: -12, Color: s.RGBA(0, 0, 0, 0.55)}),
			dialogMotion, s.Enter(s.Opacity(0), s.Y(12), s.Scale(0.975)), s.Exit(s.Opacity(0), s.Y(4), s.Scale(0.965)))
		ui.Dynamic(func() {
			a.settingsRefresh.Get()
			// A thin accent line under the title bar, bright while the
			// settings work settles, so opening always reads as deliberate.
			ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
				ui.Row().
					Style(s.Height(56), s.Width(s.Fill), s.PaddingLeft(22), s.PaddingRight(20), s.Gap(11), s.Align(s.Center)).
					Children(func() {
						ui.Box().
							Style(s.Width(26), s.Height(26), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
								s.Background(cAccent.Alpha(0.14))).
							Children(func() { iconEl("settings", 15, cAccent) })
						ui.Column().Style(s.Gap(1)).Children(func() {
							ui.Text(tr("设置", "Settings")).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
							ui.Text(tr("更改会自动保存", "Changes are saved automatically")).Style(s.FontSize(10.5), s.TextColor(cTextFaint))
						})
						ui.Spacer().Style(s.Grow(1))
						ui.Button(tr("完成", "Done")).OnClick(func() { a.settingsOpen.Set(false) })
					})
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorder))
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Dynamic(func() s.Attr {
					// Fades out once the loading pulse ends, leaving the
					// divider clean.
					return s.Background(cAccent.Alpha(float32(settingsShimmer.Get()) * 0.8))
				}))
			})
			ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().
					Style(s.Width(216), s.Height(s.Fill), s.PaddingLeft(12), s.PaddingRight(10), s.PaddingTop(12), s.PaddingBottom(12),
						s.Gap(2), s.Background(cFrame)).
					Children(func() {
						ui.Text("首选项").
							Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(cTextFaint), s.LetterSpacing(0.5),
								s.PaddingLeft(10), s.PaddingTop(2), s.PaddingBottom(8))
						ui.Row().
							Style(s.Height(30), s.Width(s.Fill), s.Radius(7), s.PaddingX(9), s.Gap(7), s.Align(s.Center),
								s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.MarginBottom(10)).
							Children(func() {
								iconEl("search", 13, cTextFaint)
								ui.TextInputBase(a.settingsQuery).
									Placeholder("搜索设置").
									Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(20), s.Padding(0),
										s.FontSize(12), s.TextColor(cText), s.Background(s.Transparent), s.BorderWidth(0))
								ui.Show(func() bool { return a.settingsQuery.Get() != "" }, func() {
									ui.Box().
										Style(s.Width(16), s.Height(16), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
											s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover))).
										OnClick(func() { a.settingsQuery.Set("") }).
										Children(func() { iconEl("x", 10, cTextMuted) })
								})
							})
						a.settingsNavItem("appearance", tr("外观", "Appearance"), "lightbulb")
						a.settingsNavItem("editor", tr("编辑器", "Editor"), "pencil")
						a.settingsNavItem("markdown", "Markdown", "file-text")
						a.settingsNavItem("templates", tr("代码模板", "Templates"), "copy")
						a.settingsNavItem("features", tr("功能", "Features"), "braces")
						a.settingsNavItem("terminal", tr("终端", "Terminal"), "square-terminal")
						a.settingsNavItem("servers", tr("语言服务器", "Language Servers"), "terminal")
						a.settingsNavItem("plugins", tr("插件", "Plugins"), "package")
						a.settingsNavItem("integration", tr("系统集成", "System Integration"), "external-link")
						a.settingsNavItem("shortcuts", tr("快捷键", "Shortcuts"), "command")
					})
				ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(cBorder))
				ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
					ui.Column().
						Style(s.Width(s.Fill), s.PaddingLeft(30), s.PaddingRight(30), s.PaddingTop(20), s.PaddingBottom(14), s.Gap(4)).
						Children(func() {
							a.settingsHeaderBreadcrumb()
							ui.Text(func() string {
								if strings.TrimSpace(a.settingsQuery.Get()) != "" {
									return "搜索设置"
								}
								switch a.settingsTab.Get() {
								case "editor":
									return "编辑器"
								case "markdown":
									return "Markdown"
								case "templates":
									return "代码模板"
								case "features":
									return "功能"
								case "terminal":
									return "终端"
								case "servers":
									return "语言服务器"
								case "plugins":
									return "插件"
								case "integration":
									return "系统集成"
								case "shortcuts":
									return "快捷键"
								default:
									return "外观"
								}
							}).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
							ui.Text(func() string {
								if q := strings.TrimSpace(a.settingsQuery.Get()); q != "" {
									return fmt.Sprintf("找到 %d 项与「%s」匹配的设置", len(matchSettings(q)), q)
								}
								switch a.settingsTab.Get() {
								case "editor":
									return "字体、缩进、诊断与编辑行为"
								case "markdown":
									return "Markdown 字体、版式、渲染与分栏预览"
								case "templates":
									return "实时模板（Live Templates）：Tab 展开与补全片段"
								case "features":
									return "保存行为与工具"
								case "terminal":
									return "终端外观、控制台配色与默认 Shell"
								case "servers":
									return "按需启动的语言服务，支持一键安装与自动配置"
								case "plugins":
									return "管理本地插件及其贡献的命令"
								case "integration":
									return "资源管理器右键菜单、文件关联与默认应用"
								case "shortcuts":
									return "常用操作的键盘快捷键"
								default:
									return "界面与编辑器显示选项"
								}
							}).Style(s.FontSize(12.5), s.TextColor(cTextMuted))
						})
					ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorderSubtle), s.MarginLeft(30), s.MarginRight(30), s.MarginBottom(18))
					ui.ScrollView().
						Style(s.Grow(1), s.Width(s.Fill), s.PaddingLeft(30), s.PaddingRight(30), s.PaddingBottom(28)).
						Children(func() {
							ui.Loading(func() { settingsPageSkeleton() }, func() {
								ui.Dynamic(func() {
									q := a.settingsQuery.Get()
									if strings.TrimSpace(q) != "" {
										a.settingsSearchPage(q)
										return
									}
									key := a.settingsTab.Get()
									switch key {
									case "editor":
										a.settingsEditorPage()
									case "markdown":
										a.settingsMarkdownPage()
									case "templates":
										a.settingsTemplatesPage()
									case "features":
										a.settingsFeaturesPage()
									case "terminal":
										a.settingsTerminalPage()
									case "servers":
										a.lspSettingsView()
									case "plugins":
										a.settingsPluginsPage()
									case "integration":
										a.settingsIntegrationPage()
									case "shortcuts":
										a.settingsShortcutsPage()
									default:
										a.settingsAppearancePage()
									}
								})
							})
						})
				})
			})
		})
		// Drag handles: the panel can be resized from its right edge, bottom
		// edge and bottom-right grip, like a real IDE settings window.
		a.settingsResizeHandle("e")
		a.settingsResizeHandle("s")
		a.settingsResizeHandle("se")
	})
}

type settingsResizeState struct {
	edge           string
	startX, startY float32
	startW, startH float32
}

var settingsDrag settingsResizeState

func clampSettingsDialog(w, h float32) (float32, float32) {
	if w < 760 {
		w = 760
	}
	if w > 1160 {
		w = 1160
	}
	if h < 520 {
		h = 520
	}
	if h > 680 {
		h = 680
	}
	return w, h
}

func (a *App) settingsResizeHandle(edge string) {
	cursor := s.CursorResizeEW
	st := []s.Attr{s.Width(6), s.Height(s.Fill), s.Position(s.Absolute), s.Top(0), s.Right(0)}
	switch edge {
	case "s":
		cursor = s.CursorResizeNS
		st = []s.Attr{s.Height(6), s.Width(s.Fill), s.Position(s.Absolute), s.Left(0), s.Bottom(0)}
	case "se":
		cursor = s.CursorResizeNWSE
		st = []s.Attr{s.Width(18), s.Height(18), s.Position(s.Absolute), s.Right(0), s.Bottom(0)}
	}
	ui.Box().
		Style(append(st, s.Cursor(cursor), s.Background(s.Transparent), s.Hover(s.Background(cHover)))...).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				settingsDrag = settingsResizeState{edge: edge, startX: ev.Window.X, startY: ev.Window.Y,
					startW: settingsW.Peek(), startH: settingsH.Peek()}
			case ui.PointerMove:
				if settingsDrag.edge == "" {
					return
				}
				w, h := settingsDrag.startW, settingsDrag.startH
				if edge == "e" || edge == "se" {
					w += ev.Window.X - settingsDrag.startX
				}
				if edge == "s" || edge == "se" {
					h += ev.Window.Y - settingsDrag.startY
				}
				w, h = clampSettingsDialog(w, h)
				settingsW.Set(w)
				settingsH.Set(h)
			case ui.PointerRelease, ui.PointerCancel:
				if settingsDrag.edge != "" {
					settingsDrag.edge = ""
					a.persistSettings()
				}
			}
		})
	if edge == "se" {
		ui.Box().
			Style(s.Position(s.Absolute), s.Right(5), s.Bottom(5), s.Gap(2), s.Align(s.End)).
			Children(func() {
				for _, w := range []float32{6, 4, 2} {
					ui.Box().Style(s.Width(w), s.Height(1.5), s.Radius(1), s.Background(cTextFaint.Alpha(0.7)))
				}
			})
	}
}

// settingsHeaderBreadcrumb shows the open page as a small breadcrumb above
// the page title: "设置 / 编辑器", or "设置 / 搜索" while a query filters the
// pages. It is the visual anchor that ties the page to the sidebar entry.
func (a *App) settingsHeaderBreadcrumb() {
	label := func() string {
		if strings.TrimSpace(a.settingsQuery.Get()) != "" {
			return "搜索"
		}
		switch a.settingsTab.Get() {
		case "editor":
			return "编辑器"
		case "markdown":
			return "Markdown"
		case "templates":
			return "代码模板"
		case "features":
			return "功能"
		case "terminal":
			return "终端"
		case "servers":
			return "语言服务器"
		case "plugins":
			return "插件"
		case "integration":
			return "系统集成"
		case "shortcuts":
			return "快捷键"
		default:
			return "外观"
		}
	}
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MarginBottom(2)).Children(func() {
		ui.Text("设置").Style(s.FontSize(11), s.TextColor(cTextMuted))
		iconEl("chevron-right", 11, cTextMuted)
		ui.Text(label()).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(cAccent))
	})
}

// settingsNavItem is one entry of the settings sidebar: a quiet row that
// turns into a soft pill with an accent bar on its left while its page is
// open.
func (a *App) settingsNavItem(key, label, icon string) {
	ui.Row().
		Role(ui.RoleTab).Label(label).
		AccessSelected(func() bool { return a.settingsTab.Get() == key }).
		Focusable().FocusRing(false).
		OnKey(func(k ui.KeyEvent) bool {
			if (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) && k.Mods == 0 {
				a.settingsQuery.Set("")
				a.settingsTab.Set(key)
				return true
			}
			return false
		}).
		Style(s.Height(32), s.Width(s.Fill), s.Radius(7), s.Gap(9), s.Align(s.Center),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotionFast,
			s.Dynamic(func() s.Attr {
				if a.settingsTab.Get() == key {
					return s.Background(cAccent.Alpha(0.1))
				}
				return s.Background(s.Transparent)
			})).
		OnClick(func() {
			a.settingsQuery.Set("")
			a.settingsTab.Set(key)
		}).
		Children(func() {
			// The accent bar marks the open page without shouting.
			ui.Box().
				Style(s.Width(2.5), s.Height(14), s.Radius(1.5), s.Dynamic(func() s.Attr {
					if a.settingsTab.Get() == key {
						return s.Background(cAccent)
					}
					return s.Background(s.Transparent)
				}))
			ui.Box().
				Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					iconElDyn(icon, 15, func() s.Color {
						if a.settingsTab.Get() == key {
							return cAccent
						}
						return cTextMuted
					})
				})
			ui.Text(label).Style(s.FontSize(12.5),
				s.Dynamic(func() s.Attr {
					if a.settingsTab.Get() == key {
						return s.FontWeight(s.Semibold)
					}
					return s.FontWeight(s.Medium)
				}),
				s.Dynamic(func() s.Attr {
					if a.settingsTab.Get() == key {
						return s.TextColor(cAccent)
					}
					return s.TextColor(cTextSecond)
				}))
		})
}

func (a *App) settingsAppearancePage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("界面",
			settingsRowReset("界面语言", "切换菜单、设置与编辑器内置操作的显示语言（默认简体中文）", func() ui.Element {
				return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.SelectNamed(setLanguage, []string{"zh", "en"}, func(v string) string {
						if v == "en" {
							return "English"
						}
						return "简体中文"
					}).Style(s.Width(140))
				})
			}, func() bool { return setLanguage.Get() != "zh" }, func() {
				setLanguage.Set("zh")
			}),
			settingsRowReset("主题", "在齿轮菜单中悬停主题即可实时预览效果", func() ui.Element {
				return ui.Row().
					Style(s.Height(30), s.PaddingX(10), s.Radius(6), s.Gap(6), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.Hover(s.Background(cHover)), uiMotion).
					Menu(a.themeMenu).
					Children(func() {
						ui.Text(func() string {
							themeVersion.Get()
							if p, ok := themePalettes[setThemeName.Get()]; ok {
								return p.label
							}
							return "Orbit 暗色"
						}).Style(s.FontSize(12), s.TextColor(cText))
						iconEl("chevron-down", 12, cTextMuted)
					})
			}, func() bool { return setThemeName.Get() != "orbit-dark" }, func() {
				a.setThemeSaved("orbit-dark")
			}),
			settingsBoolRow("跟随系统主题", "随操作系统浅色/深色外观切换 Orbit 配色", setSyncWithOS, false),
			settingsRowReset("按键映射", "Orbit 默认、VSCode、IntelliJ IDEA、Vim、Neovim 或 Helix", func() ui.Element {
				return a.settingsKeymapSelect()
			}, func() bool { return setKeymap.Get() != "default" }, func() {
				setKeymap.Set("default")
			}),
			settingsNumberRow("界面缩放", "调整整个窗口界面的显示比例（75% – 150%）", setUIScale, 75, 150, 5, 100, 124),
			settingsRowReset("界面字体", "菜单、面板与对话框使用的字体，可从已安装字体中选择", func() ui.Element {
				return fontPicker(setUIFont, false, "Inter")
			}, func() bool { return setUIFont.Get() != "Inter" }, func() {
				setUIFont.Set("Inter")
			}),
			settingsNumberRow("界面字号", "菜单、面板与对话框的文字大小（10 – 20 px）", setUIFontSize, 10, 20, 1, 13, 100),
			settingsRowReset("强调色", "覆盖主题的强调色，按钮、选中态与焦点环同步变化", func() ui.Element {
				return a.settingsAccentControl()
			}, func() bool { return setAccentColor.Get() != "" }, func() {
				a.setAccentSaved("")
			}),
			settingsRowReset("界面密度", "紧凑、舒适或宽松的界面控件高度", func() ui.Element {
				return a.settingsDensityControl()
			}, func() bool { return setDensity.Get() != "comfortable" }, func() {
				a.setDensitySaved("comfortable")
			}),
			settingsBoolRow("显示状态栏", "在窗口底部显示状态栏", setShowStatusBar, true),
			settingsBoolRow("显示工具窗口竖条", "在窗口左右两侧显示工具窗口图标栏", setShowStripe, true),
			settingsRow("主题文件", "导入 JSON 主题、编辑当前配色，或导出主题到用户数据目录", func() ui.Element {
				return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Button("导入主题").OnClick(func() { a.importThemeFile() })
					ui.Button("打开主题编辑器").OnClick(func() { a.openThemeEditor() })
					ui.Button("导出当前主题").OnClick(func() { a.exportCurrentTheme() })
					ui.Button("打开主题目录").OnClick(func() { a.openThemeDir() })
				})
			}),
		)
		a.settingsThemePreviews()
		settingsCard("辅助功能",
			settingsBoolRow("减少动效", "关闭界面过渡与动画，仅保留瞬时状态变化", setReduceMotion, false),
			settingsBoolRow("高对比度", "增强边框与次要文字的对比度，提升可读性", setHighContrast, false),
		)
		settingsCard("编辑器",
			settingsBoolRow("小地图", "在编辑器右侧显示代码缩略图", setMinimap, true),
			settingsBoolRow("粘性滚动", "滚动时固定当前作用域的头部行", setStickyScroll, true),
			settingsBoolRow("面包屑导航", "在编辑器顶部显示文件路径导航", setBreadcrumbs, true),
			settingsBoolRow("括号着色", "为配对的括号使用不同的颜色", setBracketColors, true),
		)
		settingsCard("背景图片与毛玻璃",
			settingsRow("背景图片", "为整个或部分界面选择一张背景图片（PNG / JPG / WebP / BMP 等）", func() ui.Element {
				return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(func() string {
						p := setBackgroundImage.Get()
						if p == "" {
							return "未选择"
						}
						return filepath.Base(p)
					}).Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.MaxWidth(150), s.NoWrap(true), s.Ellipsis("…")).
						Tooltip(setBackgroundImage.Peek())
					ui.Button("选择图片…").OnClick(a.chooseBackgroundImage)
					ui.Show(func() bool { return setBackgroundImage.Get() != "" }, func() {
						ui.Button("清除").OnClick(func() {
							setBackgroundImage.Set("")
							a.refreshBackground()
						})
					})
				})
			}),
			settingsNumberRow("不透明度", "背景图片的显示强度（0–100%）", setBackgroundOpacity, 0, 100, 5, 100, 100),
			settingsSelectRow("填充方式", "背景图片如何适应窗口尺寸", setBackgroundFill, []string{"cover", "contain", "stretch"}, "cover", 124,
				map[string]string{"cover": "裁剪填充", "contain": "完整显示", "stretch": "拉伸填充"}),
			settingsSelectRow("位置", "背景图片在窗口中的对齐位置", setBackgroundPosition, []string{"center", "top", "bottom", "left", "right", "top-left", "top-right", "bottom-left", "bottom-right"}, "center", 124,
				map[string]string{"center": "居中", "top": "顶部", "bottom": "底部", "left": "左侧", "right": "右侧", "top-left": "左上", "top-right": "右上", "bottom-left": "左下", "bottom-right": "右下"}),
			settingsSelectRow("应用范围", "背景图片覆盖的界面区域", setBackgroundScope, []string{"all", "editor", "tools"}, "all", 124,
				map[string]string{"all": "整个窗口", "editor": "仅编辑器", "tools": "仅工具窗口与面板"}),
			settingsBoolRow("毛玻璃表面", "让面板与工具窗口半透明，透出背景图片并保留柔和对比", setGlassSurface, false),
			settingsNumberRow("表面不透明度", "毛玻璃模式下岛、面板与编辑器的背景透明度（10–100%）", setSurfaceOpacity, 10, 100, 5, 85, 100),
			settingsNumberRow("弹出层不透明度", "毛玻璃模式下菜单、对话框等浮层的背景透明度（10–100%）", setPopupOpacity, 10, 100, 5, 95, 100),
			settingsNumberRow("模糊", "对背景图片做高斯模糊的半径（0–80，越大越柔和）", setBackgroundBlur, 0, 80, 1, 0, 100),
			settingsNumberRow("饱和度", "背景图片的色彩饱和度（0–200%）", setBackgroundSaturation, 0, 200, 5, 100, 100),
		)
		settingsCard("版本控制",
			settingsBoolRow("Git 变更标记", "在行号槽显示相对 HEAD 的新增与修改", setGitGutter, true),
		)
	})
}

// settingsThemePreviews shows a few palettes as miniature editor cards; a
// click commits the theme.
func (a *App) settingsKeymapSelect() ui.Element {
	return ui.SelectNamed(setKeymap, keymapOptionIDs(), keymapLabel).Style(s.Width(160))
}

var accentPresetList = []struct {
	name string
	hex  string
}{
	{"主题默认", ""},
	{"经典蓝", "#3574F0"},
	{"雅致紫", "#8B5CF6"},
	{"翡翠绿", "#10B981"},
	{"琥珀橙", "#F59E0B"},
	{"玫瑰粉", "#EC4899"},
	{"海青", "#06B6D4"},
}

func validAccentPreset(hex string) bool {
	for _, p := range accentPresetList {
		if p.hex == hex {
			return true
		}
	}
	return false
}

func (a *App) settingsAccentControl() ui.Element {
	return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		for _, preset := range accentPresetList {
			hex, name := preset.hex, preset.name
			ui.Box().
				Role(ui.RoleButton).Label(name).Tooltip(name).
				AccessSelected(func() bool { return setAccentColor.Get() == hex }).
				Focusable().FocusRing(false).
				OnClick(func() { a.setAccentSaved(hex) }).
				Style(s.Width(22), s.Height(22), s.Radius(11), s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						if hex == "" {
							if isDarkTheme() {
								return s.Background(cTextFaint)
							}
							return s.Background(cTextMuted)
						}
						return s.Background(s.Hex(hex))
					}),
					s.BorderWidth(2),
					s.Dynamic(func() s.Attr {
						if setAccentColor.Get() == hex {
							return s.BorderColor(cTextStrong)
						}
						return s.BorderColor(s.Transparent)
					}),
					s.Hover(s.Scale(1.08)), uiMotionFast).
				Children(func() {
					if hex == "" {
						iconEl("droplet", 11, cWhite)
					}
				})
		}
	})
}

func (a *App) setAccentSaved(hex string) {
	setAccentColor.Set(hex)
	appliedAccent = hex
	a.applyThemeNow(appliedThemeName)
	chromeThemeTick.Update(func(v int) int { return v + 1 })
	a.settingsRefresh.Update(func(v int) int { return v + 1 })
}

func (a *App) settingsDensityControl() ui.Element {
	opts := []struct{ id, label string }{
		{"compact", "紧凑"},
		{"comfortable", "舒适"},
		{"spacious", "宽松"},
	}
	return ui.Row().Style(s.Height(30), s.Radius(7), s.Padding(2), s.Gap(2), s.Background(cInput),
		s.BorderWidth(1), s.BorderColor(cBorder)).Children(func() {
		for _, o := range opts {
			id, label := o.id, o.label
			ui.Box().
				Role(ui.RoleButton).Label(label).
				AccessSelected(func() bool { return setDensity.Get() == id }).
				Focusable().FocusRing(false).
				OnClick(func() { a.setDensitySaved(id) }).
				Style(s.Height(24), s.PaddingX(10), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), uiMotion,
					s.Dynamic(func() s.Attr {
						if setDensity.Get() == id {
							return s.Background(cSelected)
						}
						return s.Background(s.Transparent)
					}),
					s.Hover(s.Background(cHover))).
				Children(func() {
					ui.Text(label).Style(s.FontSize(11.5), s.Dynamic(func() s.Attr {
						if setDensity.Get() == id {
							return s.TextColor(cTextStrong)
						}
						return s.TextColor(cTextSecond)
					}))
				})
		}
	})
}

func (a *App) setDensitySaved(name string) {
	setDensity.Set(name)
	appliedDensity = name
	applyDensityVars(name)
	themeVersion.Update(func(v int) int { return v + 1 })
	chromeThemeTick.Update(func(v int) int { return v + 1 })
	a.treeTick.Update(func(v int) int { return v + 1 })
	a.settingsRefresh.Update(func(v int) int { return v + 1 })
}

func colorHex(c s.Color) string {
	if c.A >= 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// exportCurrentTheme writes the active palette and syntax tokens as a
// readable JSON file under <user data>/themes.
func (a *App) exportCurrentTheme() {
	p, ok := themePalettes[appliedThemeName]
	if !ok {
		return
	}
	dir := filepath.Join(filepath.Dir(a.svc.SettingsPath()), "themes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.errorToast(err)
		return
	}
	tokens := darkTokens()
	if p.light {
		tokens = lightTokens()
	}
	if p.token.keyword.IsSet() {
		tokens = p.token
	}
	doc := map[string]any{
		"name": appliedThemeName, "label": p.label, "light": p.light,
		"ui": map[string]string{
			"frame": colorHex(p.frame), "island": colorHex(p.island), "elevated": colorHex(p.elev),
			"popup": colorHex(p.popup), "input": colorHex(p.input), "accent": colorHex(p.accent),
			"border": colorHex(p.border), "text": colorHex(p.text), "textMuted": colorHex(p.textSecond),
		},
		"syntax": map[string]string{
			"keyword": colorHex(tokens.keyword), "type": colorHex(tokens.typ), "function": colorHex(tokens.function),
			"variable": colorHex(tokens.variable), "property": colorHex(tokens.property), "constant": colorHex(tokens.constant),
			"number": colorHex(tokens.number), "string": colorHex(tokens.str), "comment": colorHex(tokens.comment),
			"operator": colorHex(tokens.operator), "tag": colorHex(tokens.tag), "attribute": colorHex(tokens.attribute),
			"meta": colorHex(tokens.meta), "link": colorHex(tokens.link), "invalid": colorHex(tokens.invalid),
		},
		"note": "Orbit 主题导出文件；可将此目录中的主题配色用于备份或分享。",
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		a.errorToast(err)
		return
	}
	path := filepath.Join(dir, appliedThemeName+".json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		a.errorToast(err)
		return
	}
	a.toast("已导出主题：" + path)
}

func (a *App) openThemeDir() {
	dir := filepath.Join(filepath.Dir(a.svc.SettingsPath()), "themes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.errorToast(err)
		return
	}
	reveal(dir)
}

func (a *App) settingsThemePreviews() {
	names := []string{"orbit-dark", "orbit-light", "islands-dark", "github-dark", "one-dark-pro", "xcode-dark"}
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("主题预览").Style(s.Grow(1), s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextMuted), s.PaddingLeft(2))
			ui.Text(fmt.Sprintf("%d 套配色 · 代码高亮随主题切换", len(themeOrder))).Style(s.FontSize(11), s.TextColor(cTextFaint))
		})
		for row := 0; row < len(names); row += 2 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				for _, name := range names[row:min(row+2, len(names))] {
					p := themePalettes[name]
					nm := name
					ui.Column().
						Role(ui.RoleButton).Label(p.label).
						AccessSelected(func() bool { return setThemeName.Get() == nm }).
						Focusable().FocusRing(false).
						OnKey(func(k ui.KeyEvent) bool {
							if (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) && k.Mods == 0 {
								a.setThemeSaved(nm)
								return true
							}
							return false
						}).
						Style(s.Grow(1), s.Gap(8), s.Padding(9), s.Radius(10), s.Background(cElev),
							s.BorderWidth(1), s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)),
							s.Dynamic(func() s.Attr {
								if setThemeName.Peek() == nm {
									return s.BorderColor(cAccent)
								}
								return s.BorderColor(cBorder)
							}),
							uiMotion).
						OnClick(func() { a.setThemeSaved(nm) }).
						Children(func() {
							t := p.token
							ui.Column().
								Style(s.Width(s.Fill), s.Height(76), s.Radius(7), s.Background(p.frame),
									s.Padding(8), s.Gap(4), s.Overflow(s.Clip)).
								Children(func() {
									ui.Row().Style(s.Gap(3), s.Align(s.Center)).Children(func() {
										for _, col := range []s.Color{p.danger, p.warning, p.success} {
											ui.Box().Style(s.Width(4), s.Height(4), s.Radius(2), s.Background(col))
										}
									})
									line := func(indent float32, parts ...struct {
										w float32
										c s.Color
									}) {
										ui.Row().Style(s.PaddingLeft(indent), s.Gap(3), s.Align(s.Center)).Children(func() {
											for _, part := range parts {
												ui.Box().Style(s.Width(part.w), s.Height(4), s.Radius(2), s.Background(part.c))
											}
										})
									}
									seg := func(w float32, c s.Color) struct {
										w float32
										c s.Color
									} {
										return struct {
											w float32
											c s.Color
										}{w, c}
									}
									ui.Box().Style(s.Height(1))
									line(0, seg(20, t.keyword), seg(26, t.function), seg(5, t.punct))
									line(9, seg(16, t.typ), seg(24, t.variable), seg(18, t.str))
									line(9, seg(14, t.function), seg(5, t.punct), seg(28, t.number), seg(12, t.operator))
									line(0, seg(48, t.comment))
									line(9, seg(20, t.keyword), seg(32, t.str))
								})
							ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
								ui.Text(p.label).Style(s.Grow(1), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…"))
								ui.Show(func() bool { return setThemeName.Get() == nm }, func() {
									iconEl("check", 13, cAccent)
								})
							})
						})
				}
			})
		}
	})
}

func (a *App) settingsEditorPage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("字体",
			settingsRowReset("字体族", "编辑器与差异视图使用的等宽字体，可从已安装字体中选择（含内置 Maple Mono）", func() ui.Element {
				return fontPicker(setEditorFont, true, "JetBrains Mono")
			}, func() bool { return setEditorFont.Get() != "JetBrains Mono" }, func() {
				setEditorFont.Set("JetBrains Mono")
			}),
			settingsRowReset("回退字体", "主字体缺少字符时使用的回退字体，留空自动回退", func() ui.Element {
				return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					fontPicker(setFallbackFont, false, "自动")
					ui.Show(func() bool { return setFallbackFont.Get() != "" }, func() {
						iconButtonBase("清除回退字体", 24, 24, radiusXS, func() { setFallbackFont.Set("") }, func() {
							iconEl("x", 12, cTextMuted)
						})
					})
				})
			}, func() bool { return setFallbackFont.Get() != "" }, func() {
				setFallbackFont.Set("")
			}),
			settingsNumberRow("字号", "编辑器等宽字体的字号（10–26）", setFontSize, 10, 26, 0.5, 13, 100),
			settingsNumberRow("行高", "行高相对字号的倍数（1.2–2.4）", setLineHeight, 1.2, 2.4, 0.05, 1.6, 100),
			settingsNumberRow("字重", "编辑器文字的字重（100–900，常规 400，粗体 600/700）", setFontWeight, 100, 900, 100, 400, 100),
			settingsBoolRow("连字", "启用字体编程连字（如 =>、!==、->）", setLigatures, true),
			settingsBoolRow("斜体注释", "以斜体显示代码注释", setItalicComments, true),
			settingsNumberRow("制表符宽度", "Tab 与缩进占用的列数（2–8）", setTabSize, 2, 8, 1, 4, 100),
		)
		settingsCard("编辑",
			settingsSelectRow("缩进方式", "缩进插入空格、制表符，或跟随语言与文本", setIndentMode, []string{"auto", "spaces", "tabs"}, "auto", 112,
				map[string]string{"auto": "自动", "spaces": "空格", "tabs": "制表符"}),
			settingsBoolRow("自动换行", "长行在编辑器中折行显示", setSoftWrap, false),
			settingsTextRow("自动换行文件", "分号分隔的文件名模式（如 *.md;*.txt;*.rst），匹配的文件总是自动换行", setSoftWrapPatterns, "*.md;*.txt;*.rst;*.adoc"),
			settingsSelectRow("空白字符", "显示空格与制表符的位置", setWhitespace, []string{"selection", "all", "trailing", "boundary", "none"}, "selection", 112,
				map[string]string{"selection": "仅选区", "all": "全部", "trailing": "行尾", "boundary": "词边界", "none": "关闭"}),
			settingsSelectRow("换行缩进", "折行后第二行及之后的对齐方式", setWrapIndent, []string{"same", "none", "deeper"}, "same", 112,
				map[string]string{"same": "跟随行首", "none": "顶格", "deeper": "再缩进一级"}),
			settingsSelectRow("行号", "绝对行号、相对行号或隐藏", setLineNumbers, []string{"开", "相对", "关"}, "开", 100, nil),
			settingsSelectRow("光标样式", "编辑器的鼠标光标形状", setCursorStyle, []string{"bar", "block", "underline"}, "bar", 112,
				map[string]string{"bar": "竖线", "block": "方块", "underline": "下划线"}),
			settingsBoolRow("平滑光标", "光标短距离移动时平滑滑动", setSmoothCaret, false),
			settingsBoolRow("内嵌提示", "在代码中显示参数名与推断类型提示", setInlayHints, true),
			settingsBoolRow("签名帮助", "输入 ( 或 , 时在光标处显示函数签名", setSignatureHelp, true),
		)
		settingsCard("自动配对",
			settingsBoolRow("自动闭合", "输入左括号、引号等时自动补全右侧（总开关）", setAutoClose, true),
			settingsBoolRow("括号", "输入圆括号、方括号或花括号时补上另一半", setAutoCloseBrackets, true),
			settingsBoolRow("引号", "输入双引号、单引号或反引号时补上另一半", setAutoCloseQuotes, true),
			settingsBoolRow("中文括号和引号", "在 Markdown 中输入中文括号或引号时补上另一半", setAutoCloseChinese, true),
		)
		settingsCard("诊断与悬停",
			settingsBoolRow("悬停时显示快速文档", "鼠标停在标识符上时显示语言服务返回的快速文档与类型信息", setHoverEnabled, true),
			settingsNumberRow("工具提示延迟", "鼠标停驻多久后请求悬停文档（毫秒）", setHoverDelay, 0, 2000, 50, 500, 100),
			settingsBoolRow("在弹窗中打开快速文档", "使用独立弹窗展示完整快速文档（关闭则在悬停卡片中显示）", setQuickDocPopup, false),
			settingsBoolRow("行内诊断", "在错误与警告处显示波浪下划线，并在悬停卡片中显示诊断", setInlineDiagnostics, true),
			settingsBoolRow("悬停卡片显示在上方", "悬停说明、诊断卡片优先显示在所在行的上方，放不下时显示在下方", setHoverCardAbove, true),
			settingsBoolRow("悬停时预览图片", "鼠标停在图片路径上时显示本地或工作区图片的缩略预览", setHoverImagePreview, true),
		)
		settingsCard("显示",
			settingsBoolRow("缩进参考线", "在代码缩进层级处绘制竖直参考线", setIndentGuides, true),
			settingsBoolRow("高亮当前行", "突出显示插入光标所在的整行", setHighlightLine, true),
			settingsBoolRow("代码折叠", "在行号槽显示可折叠区域的标记", setCodeFolding, true),
			settingsBoolRow("常驻折叠标记", "鼠标离开行号槽时仍保留折叠区域标记", setKeepFoldMarkers, false),
			settingsBoolRow("滚动越过末尾", "允许把最后一行滚动到视口顶部", setScrollPastEnd, true),
			settingsBoolRow("滚轮缩放", "按住 Ctrl 并滚动鼠标滚轮调整编辑器字号", setWheelZoom, true),
			settingsBoolRow("在编辑器中启用拖放", "允许把文件拖放到编辑器打开或插入路径", setDragDrop, true),
			settingsBoolRow("底部虚拟空间", "在最后一行之后保留可滚动的空白区域", setVirtualSpaceBottom, false),
		)
		settingsCard("语言默认值",
			settingsBoolRow("语义高亮", "在语法着色之上使用语言服务器提供的语义标记（如参数、局部变量）", setSemanticHighlighting, true),
			settingsBoolRow("非活动预处理代码置灰", "将 #if / #ifdef 中当前未生效的分支淡化显示（C / C++）", setInactiveCodeDim, false),
			settingsBoolRow("彩虹括号", "按嵌套层级为配对的括号着色，使用错误色标记未匹配的括号", setBracketColors, true),
		)
		settingsCard("文件编码",
			settingsSelectRow("全局编码", "用于解码项目外非有效 UTF-8 的文件，例如打开的日志或配置", setFileEncoding, encodingOptions, "UTF-8", 190,
				encodingNames),
			settingsSelectRow("项目编码", "新文件的编码；也用于解码不是有效 UTF-8 且没有 BOM 的项目文件", setProjectEncoding, encodingOptions, "UTF-8", 190,
				encodingNames),
			settingsSelectRow("属性文件默认编码", "属性文件 (*.properties) 的默认编码", setPropertiesEncoding, []string{"ISO-8859-1", "UTF-8", "GBK", "GB18030"}, "ISO-8859-1", 190, nil),
			settingsBoolRow("透明的 native-to-ascii 转换", "读写属性文件时转义非 ASCII 字符", setTransparentNativeAsc, false),
			settingsBoolRow("创建 UTF-8 时带 BOM", "保存 UTF-8 文件时在文件开头写入 BOM", setUtf8Bom, false),
		)
		settingsCard("Markdown 粘贴图片",
			settingsTextRow("图片文件夹", "相对于 Markdown 文件所在目录，可用 ${filename} 代表文件名", setMarkdownImageFolder, "assets"),
			settingsTextRow("图片文件名称", "不含扩展名，可用 ${filename} 与 ${date} 占位", setMarkdownImageName, "image-{timestamp}"),
		)
	})
}

var encodingOptions = []string{"UTF-8", "UTF-8 with BOM", "UTF-16 LE", "UTF-16 BE", "GBK", "GB18030", "Big5", "ISO-8859-1", "Shift_JIS", "Windows-1252"}

var encodingNames = map[string]string{
	"UTF-8": "UTF-8", "UTF-8 with BOM": "UTF-8 with BOM", "UTF-16 LE": "UTF-16 LE",
	"UTF-16 BE": "UTF-16 BE", "GBK": "GBK", "GB18030": "GB18030", "Big5": "Big5",
	"ISO-8859-1": "ISO-8859-1", "Shift_JIS": "Shift_JIS", "Windows-1252": "Windows-1252",
}

// settingsTextRow is a settings line with a string input on the right.
func settingsTextRow(label, hint string, sig *ui.Signal[string], placeholder string) func() ui.Element {
	return settingsRowReset(label, hint, func() ui.Element {
		return ui.Row().
			Style(s.Width(200), s.Height(30), s.Radius(6), s.Background(cInput), s.BorderWidth(1),
				s.BorderColor(cBorder), s.PaddingX(8), s.Align(s.Center)).
			Children(func() {
				ui.TextInputBase(sig).
					Placeholder(placeholder).
					Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(24), s.Padding(0),
						s.FontSize(12), s.TextColor(cText), s.Background(s.Transparent), s.BorderWidth(0))
			})
	}, nil, nil)
}

func (a *App) settingsMarkdownPage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("字体",
			settingsRowReset("Markdown 字体", "Markdown 预览与渲染视图使用的字体，留空跟随界面字体", func() ui.Element {
				return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					fontPicker(setMarkdownFont, false, "跟随界面")
					ui.Show(func() bool { return setMarkdownFont.Get() != "" }, func() {
						iconButtonBase("清除字体", 24, 24, radiusXS, func() { setMarkdownFont.Set("") }, func() {
							iconEl("x", 12, cTextMuted)
						})
					})
				})
			}, func() bool { return setMarkdownFont.Get() != "" }, func() { setMarkdownFont.Set("") }),
			settingsNumberRow("Markdown 字号", "渲染预览使用的字号（10–32）", setMarkdownFontSize, 10, 32, 1, 14, 100),
		)
		settingsCard("版式",
			settingsSelectRow("正文宽度", "正文的最大宽度，在更宽的预览中居中显示", setMarkdownWidth, []string{"standard", "wide", "full"}, "standard", 112,
				map[string]string{"standard": "标准", "wide": "宽", "full": "铺满"}),
			settingsBoolRow("表格不超出正文宽度", "宽表格在正文宽度内折行，仍放不下的列在表格内横向滚动，不占用两侧留白", setMarkdownTableWrap, false),
			settingsSelectRow("分栏预览位置", "在编辑器旁分栏预览 Markdown 时预览放在左侧还是右侧", setMarkdownSplitPos, []string{"right", "left"}, "right", 112,
				map[string]string{"right": "右侧", "left": "左侧"}),
		)
		settingsCard("渲染",
			settingsBoolRow("严格换行", "段落和列表项中的单个换行按空格连接，行尾加两个空格或反斜杠才换行", setMarkdownStrictNL, false),
			settingsBoolRow("Front Matter 竖排", "在预览顶部展示 front matter 的键值，左侧对齐", setMarkdownFrontMatter, true),
			settingsBoolRow("标题编号", "在预览与标题目录中为标题显示 1、1.1、1.1.1 这样的编号，不改动原文", setMarkdownHeadingNums, false),
			settingsBoolRow("网络图片", "显示网络图片，关闭后显示替代文字", setMarkdownNetImages, true),
			settingsBoolRow("显示行号", "在编辑与分栏预览中显示行号", setMarkdownLineNumbers, false),
			settingsBoolRow("标题目录", "在预览左侧显示标题导航，鼠标停留时展开，点击跳转", setMarkdownTOC, true),
			settingsBoolRow("淡化当前段落以外的文字", "编辑 Markdown 时淡化当前段落以外的文字", setMarkdownFocusDim, false),
			settingsBoolRow("打字机模式", "编辑 Markdown 时当前行保持在视口中间", setMarkdownTypewriter, false),
			settingsBoolRow("格式工具栏", "在 Markdown 编辑区顶部显示粗体、斜体、标题、列表等格式按钮", setMarkdownToolbar, true),
		)
		settingsCard("粘贴图片",
			settingsTextRow("保存目录", "相对于 Markdown 文件所在的目录，可用 ${filename} 代表文件名", setMarkdownPasteFolder, "assets"),
			settingsTextRow("文件名", "不含扩展名，可用 ${filename} 代表文件名、${date} 代表粘贴时间", setMarkdownPasteName, "image-{timestamp}"),
		)
	})
}

func (a *App) settingsFeaturesPage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("保存",
			settingsBoolRow("自动保存", "停止输入后自动保存当前文件", setAutoSave, false),
			settingsNumberRow("自动保存延迟", "停止输入后等待多久自动保存（0.2–10 秒）", setAutoSaveDelay, 0.2, 10, 0.2, 0.8, 100),
			settingsBoolRow("保存时格式化", "保存文件时自动运行语言服务器格式化", setFormatOnSave, false),
			settingsBoolRow("去除行尾空白", "保存时删除每行末尾多余的空格与制表符", setTrimOnSave, false),
			settingsBoolRow("补末尾换行", "保存时在文件末尾补一个换行符", setFinalNewline, false),
		)
		a.languageServiceSummaryCard()
	})
}

func (a *App) settingsTerminalPage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("终端",
			settingsSelectRow("默认 Shell", "新建终端时默认启动的命令行", setDefaultShell, []string{"powershell", "cmd", "wsl"}, "powershell", 140,
				map[string]string{"powershell": "PowerShell", "cmd": "CMD", "wsl": "WSL"}),
			settingsRowReset("终端字体", "终端网格使用的等宽字体，可从已安装字体中选择", func() ui.Element {
				return fontPicker(setTerminalFont, true, fontTerm)
			}, func() bool { return setTerminalFont.Get() != "JetBrainsMono Nerd Font" }, func() {
				setTerminalFont.Set("JetBrainsMono Nerd Font")
			}),
			settingsNumberRow("终端字号", "终端字符的字号（9–20）", setTerminalSize, 9, 20, 0.5, 12.5, 100),
			settingsSelectRow("控制台配色", "终端 ANSI 16 色与默认前景色方案（跟随主题、Godot、GitHub、One Dark 或 Solarized）", setConsoleTheme, []string{"theme", "godot", "github", "one-dark", "solarized"}, "theme", 140,
				map[string]string{"theme": "跟随主题", "godot": "Godot", "github": "GitHub Dark", "one-dark": "One Dark", "solarized": "Solarized"}),
		)
		settingsCard("关于终端",
			settingsRow("工作目录", "新终端从当前项目根目录启动；PowerShell 会自动启用 Starship 提示符。", nil),
		)
	})
}

func (a *App) settingsShortcutsPage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text("点击快捷键框后按下新的组合键；Esc 取消，Backspace 清除。").
				Style(s.Grow(1), s.FontSize(11.5), s.TextColor(cTextMuted))
			ui.Button("恢复默认").OnClick(func() { a.resetShortcutOverrides() })
		})
		for _, group := range shortcutGroupOrder {
			var rows []func() ui.Element
			for _, act := range shortcutActions {
				if act.group != group {
					continue
				}
				act := act
				rows = append(rows, settingsRow(act.label, act.hint, func() ui.Element {
					return ui.ShortcutRecorder(shortcutSignalFor(act.id)).
						Placeholder("未设置").
						Validate(func(k ui.KeyShortcut) error { return validateShortcut(act.id, k) }).
						OnChange(func() { a.shortcutChanged() })
				}))
			}
			if len(rows) > 0 {
				settingsCard(group, rows...)
			}
		}
	})
}

// settingsSearchPage lists settings matching q across every page; clicking a
// result opens that page.
func (a *App) settingsSearchPage(q string) {
	matches := matchSettings(q)
	if len(matches) == 0 {
		ui.Column().
			Style(s.Width(s.Fill), s.Gap(10), s.PaddingY(40), s.Align(s.Center), s.Justify(s.Center)).
			Children(func() {
				iconEl("search", 26, cTextFaint)
				ui.Text("没有找到匹配的设置").Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cTextMuted))
				ui.Text("试试「主题」「字体」「快捷键」或「Git」").Style(s.FontSize(11.5), s.TextColor(cTextFaint))
			})
		return
	}
	var rows []func() ui.Element
	for _, m := range matches {
		m := m
		rows = append(rows, settingsRow(m.title, m.hint, func() ui.Element {
			return ui.Row().
				Style(s.Height(24), s.Radius(6), s.PaddingX(9), s.Background(cInput), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover))).
				OnClick(func() {
					a.settingsQuery.Set("")
					a.settingsTab.Set(m.tab)
				}).
				Children(func() {
					ui.Text(m.category).Style(s.FontSize(11), s.TextColor(cTextSecond))
				})
		}))
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("匹配的设置", rows...)
	})
}

// settingsCard is a titled card of rows in the settings dialog.
func settingsCard(title string, rows ...func() ui.Element) {
	settingsTitledCard(title, "", rows...)
}

// settingsTitledCard is a settingsCard with a one-line description beside
// the title, as OpenIDEA's settings groups have.
func settingsTitledCard(title, hint string, rows ...func() ui.Element) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
		if title != "" {
			ui.Row().Style(s.PaddingLeft(2), s.PaddingRight(2), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextMuted), s.LetterSpacing(0.2))
				if hint != "" {
					ui.Text(hint).Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"))
				}
			})
		}
		ui.Column().
			Style(s.Width(s.Fill), s.Radius(10), s.Background(cElev), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
			Children(func() {
				for i, row := range rows {
					if i > 0 {
						ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorderSubtle))
					}
					if row != nil {
						row()
					}
				}
			})
	})
}

// settingsSkeletonRow is one placeholder line of the loading page: a label
// and hint on the left, a control-sized block on the right. The blocks
// breathe with skeletonPulse, so the page reads as loading rather than a
// stalled frame.
func settingsSkeletonRow(controlW float32) ui.Element {
	block := func(w, h, radius float32) ui.Element {
		return ui.Box().Style(s.Width(w), s.Height(h), s.Radius(radius), s.Background(cBorderSubtle),
			s.Dynamic(func() s.Attr { return s.Opacity(float32(skeletonPulse.Get())) }))
	}
	return ui.Row().
		Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(12), s.Align(s.Center)).
		Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(6)).Children(func() {
				block(92, 10, 3)
				block(168, 8, 2)
			})
			block(controlW, 22, 6)
		})
}

// skeletonPulse drives the fade of the loading placeholders, a slow
// breathing between two opacities so the panel reads as busy. It only
// animates while the settings dialog mounts the placeholder.
var skeletonPulse = ui.NewSignal(0.85)

// settingsShimmer is the opacity of the accent line under the dialog's
// title bar: it pulses as the dialog opens and fades to nothing once the
// first frame settles.
// settingsShimmer is the opacity of the accent line under the dialog's
// title bar: one swell as the dialog opens, then it fades to the divider.
var settingsShimmer = ui.NewSignal(0.0)

// pulseSettingsShimmer animates the accent line: one bright swell that
// fades to the plain divider in about three quarters of a second. Each
// step is posted to the UI thread, so opening never waits on it.
func pulseSettingsShimmer() {
	safeGo("appui goroutine", func() {
		for i := 0; i <= 12; i++ {
			phase := float32(i) / 12
			v := (1 - float32(math.Cos(float64(phase)*math.Pi*2))) / 2
			val := 0.15 + 0.85*v*float32(math.Exp(-3*float64(phase)))
			postUI(func() { settingsShimmer.Set(float64(val)) })
			time.Sleep(55 * time.Millisecond)
		}
	})
}

// settingsPageSkeleton is the placeholder shown in the settings content
// area for the few frames it takes to size and bind the real rows.
func settingsPageSkeleton() {
	for _, controlW := range []float32{62, 28, 70} {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.MarginBottom(14)).Children(func() {
			ui.Box().Style(s.Width(70), s.Height(10), s.Radius(3), s.Background(cBorderSubtle),
				s.Dynamic(func() s.Attr { return s.Opacity(float32(skeletonPulse.Get())) }))
			ui.Column().
				Style(s.Width(s.Fill), s.Radius(10), s.Background(cElev), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
				Children(func() {
					for i := 0; i < 3; i++ {
						if i > 0 {
							ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorderSubtle))
						}
						settingsSkeletonRow(controlW)
					}
				})
		})
	}
}

// settingsRow is one settings line: label and hint on the left, control on
// the right.
func settingsRow(label, hint string, control func() ui.Element) func() ui.Element {
	return settingsRowReset(label, hint, control, nil, nil)
}

// settingsRowReset is a settings row that shows a one-click reset button
// whenever changed reports the value differs from its default. The reset
// slot keeps its width while the button is hidden, so rows never shift as
// a setting changes.
func settingsRowReset(label, hint string, control func() ui.Element, changed func() bool, reset func()) func() ui.Element {
	return func() ui.Element {
		return ui.Row().
			Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(9), s.Gap(12), s.Align(s.Center),
				s.Hover(s.Background(cHover.Alpha(0.35))), uiMotionFast).
			Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
					if hint != "" {
						ui.Text(hint).Style(s.FontSize(11), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
					}
				})
				if control != nil {
					control()
				}
				ui.Box().
					Style(s.Width(22), s.Height(22), s.Align(s.Center), s.Justify(s.Center)).
					Children(func() {
						if changed != nil && reset != nil {
							ui.Show(changed, func() {
								iconButtonBase("恢复默认", 22, 22, radiusXS, reset, func() {
									iconEl("undo-2", 12, cTextMuted)
								})
							})
						}
					})
			})
	}
}

// settingsBoolRow is a switch row with a reset-to-default button.
func settingsBoolRow(label, hint string, sig *ui.Signal[bool], def bool) func() ui.Element {
	return settingsRowReset(label, hint,
		func() ui.Element { return ui.Switch(sig, "") },
		func() bool { return sig.Get() != def },
		func() { sig.Set(def) })
}

// settingsNumberRow is a number input row with a reset-to-default button.
func settingsNumberRow(label, hint string, sig *ui.Signal[float64], lo, hi, step, def float64, width float32) func() ui.Element {
	return settingsRowReset(label, hint,
		func() ui.Element { return ui.NumberInput(sig, lo, hi, step).Style(s.Width(width)) },
		func() bool { return sig.Get() != def },
		func() { sig.Set(def) })
}

// settingsSelectRow is a select row with a reset-to-default button. names
// may be nil to show the raw option values.
func settingsSelectRow(label, hint string, sig *ui.Signal[string], opts []string, def string, width float32, names map[string]string) func() ui.Element {
	return settingsRowReset(label, hint,
		func() ui.Element {
			if names == nil {
				return ui.Select(sig, opts).Style(s.Width(width))
			}
			return ui.SelectNamed(sig, opts, func(v string) string {
				if n, ok := names[v]; ok {
					return n
				}
				return v
			}).Style(s.Width(width))
		},
		func() bool { return sig.Get() != def },
		func() { sig.Set(def) })
}

// settingsValueRow is a settings line whose right side is a read-only badge.
func settingsValueRow(label, hint, value string) func() ui.Element {
	return settingsRow(label, hint, func() ui.Element {
		return ui.Box().
			Style(s.Height(24), s.Radius(6), s.PaddingX(9), s.Background(cInput), s.Align(s.Center), s.Justify(s.Center)).
			Children(func() {
				ui.Text(value).Style(s.FontSize(11.5), s.TextColor(cTextSecond))
			})
	})
}

// settingsShortcutRow is a settings line whose right side is a key cap.
func settingsShortcutRow(label, hint, keys string) func() ui.Element {
	return settingsRow(label, hint, func() ui.Element {
		return ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			for _, key := range strings.Split(keys, " / ") {
				ui.Box().
					Style(s.Height(24), s.Radius(6), s.PaddingX(8), s.Background(cInput),
						s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center), s.Justify(s.Center)).
					Children(func() {
						ui.Text(key).Style(s.FontSize(11), s.TextColor(cTextSecond), s.Font(fontMono))
					})
			}
		})
	})
}

var _ = orbit.Service{}
var _ = lsp.TextEdit{}
