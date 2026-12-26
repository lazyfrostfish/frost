package appui

import (
	"fmt"
	"path/filepath"
	"strings"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// projectPanel is the body of the Project tool window: the tree of the
// open folder, followed by the helper sections and the outline.
func (a *App) projectPanel() {
	ui.ScrollView().
		Role(ui.RoleTree).Label("项目").
		Style(s.Grow(1), s.Width(s.Fill), s.PaddingBottom(8)).
		Children(func() {
			ui.Dynamic(func() {
				a.treeTick.Get()
				a.tabs.Get()
				a.active.Get()
				p := a.project.Get()
				if p == nil {
					ui.Text("没有打开的项目").Style(s.FontSize(12), s.TextColor(cTextFaint), s.Padding(12))
					return
				}
				a.rootRow(p)
				if a.expanded.Has(p.Root) {
					a.treeRows(a.tree.Get(), 0)
				}
				a.explorerExtras()
			})
		})
}

// rootRow is the row of the open folder itself: chevron, folder icon,
// project name and its muted path, like JetBrains' project view header.
func (a *App) rootRow(p *orbit.Project) {
	expanded := a.expanded.Has(p.Root)
	ui.Row().
		Role(ui.RoleTreeItem).Label(p.Name).Expanded(func() bool { return a.expanded.Has(p.Root) }).
		Style(s.Height(30), s.Width(s.Fill), s.Radius(radiusSM), s.PaddingLeft(9), s.PaddingRight(10), s.Gap(6),
			s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
		Tooltip(p.Root).
		OnClick(func() {
			if expanded {
				a.expanded.Delete(p.Root)
			} else {
				a.expanded.Add(p.Root)
			}
			a.treeBump()
		}).
		ContextMenu(func(m *ui.Menu) {
			m.Item("打开文件夹…").Shortcut(ui.Cmd, ui.KeyO).OnClick(a.pickProject)
			m.Item("在资源管理器中显示").OnClick(func() { reveal(p.Root) })
			m.Item("复制路径").OnClick(func() { copyText(p.Root) })
			m.Separator()
			m.Item("刷新").OnClick(a.refreshProject)
			m.Item("全部展开").OnClick(a.expandAll)
			m.Item("全部折叠").OnClick(a.collapseAll)
			m.Separator()
			m.Item("关闭项目").OnClick(a.closeProject)
		}).
		Children(func() {
			ui.Box().
				Style(s.Width(14), s.Height(explorerRowHeight), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() { iconEl(chevronName(expanded), 14, cTextMuted) })
			iconEl(expuiBase("nodes/module"), 16, cFolder)
			ui.Text(p.Name).
				Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(cTextStrong), s.Ellipsis("…"), s.NoWrap(true))
			ui.Spacer().Style(s.Grow(1), s.MinWidth(0))
			files, dirs := treeCounts(a.tree.Get())
			ui.Text(fmt.Sprintf("%d 文件 · %d 目录", files, dirs)).
				Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true), s.NoShrink(true)).
				Tooltip(fmt.Sprintf("项目共 %d 个文件、%d 个文件夹", files, dirs))
		})
}

// treeCounts totals the files and folders below the project root.
func treeCounts(entries []orbit.TreeEntry) (files, dirs int) {
	for _, e := range entries {
		if e.Dir {
			dirs++
			f, d := treeCounts(e.Children)
			files += f
			dirs += d
			continue
		}
		files++
	}
	return files, dirs
}

func chooseIcon(cond bool, yes, no string) string {
	if cond {
		return yes
	}
	return no
}

func chevronName(expanded bool) string {
	if expanded {
		return expuiBase("general/chevronDown")
	}
	return expuiBase("general/chevronRight")
}

// treeRows draws a level of the tree and the levels below it.
func (a *App) treeRows(entries []orbit.TreeEntry, depth int) {
	for _, e := range sortedTree(entries) {
		e := e
		a.treeRow(e, depth)
		if e.Dir && a.expanded.Has(e.Path) {
			a.treeRows(e.Children, depth+1)
		}
	}
}

// guideCell is a 1px vertical indent guide centered in one indent level.
func guideCell(active bool) ui.Element {
	line := cGuideLine
	if active {
		line = cGuide
	}
	return ui.Box().
		Style(s.Width(explorerIndent), s.Height(explorerRowHeight), s.Align(s.Center), s.Justify(s.Center)).
		Children(func() {
			ui.Box().Style(s.Width(1), s.Height(explorerRowHeight), s.Background(line))
		})
}

// treeRow is one file or folder of the tree.
func (a *App) treeRow(e orbit.TreeEntry, depth int) {
	expanded := a.expanded.Has(e.Path)
	open := e.Dir && expanded

	iconName := expuiBase(fileIconBase(e.Name))
	iconColor := cTextMuted
	if e.Dir {
		iconName = expuiBase(folderIconBase(e.Name))
		iconColor = cFolder
	}
	kind := ""
	if !e.Dir {
		kind = changeKind(a.project.Get(), e.Rel)
	}

	ui.Row().
		Role(ui.RoleTreeItem).Label(e.Name).
		AccessSelected(func() bool { return a.isSelected(e.Path) }).
		Expanded(func() bool { return e.Dir && a.expanded.Has(e.Path) }).
		Style(s.Height(explorerRowHeight), s.Width(s.Fill), s.Radius(radiusXS),
			s.PaddingLeft(8), s.PaddingRight(6), s.Align(s.Center), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				if a.isSelected(e.Path) {
					return s.Background(cSelected)
				}
				return s.Background(s.Transparent)
			}),
			s.Hover(s.Background(cHover)), uiMotion).
		Tooltip(e.Rel).
		Focusable().FocusRing(false).
		OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerPress {
				return
			}
			if ev.Button == 1 {
				if !a.isSelected(e.Path) {
					a.selectOnly(e.Path)
				}
				return
			}
			if ev.Button != 0 {
				return
			}
			ctrl := ev.Mods&primaryMod() != 0
			if ev.Clicks >= 2 {
				if !e.Dir {
					a.selectOnly(e.Path)
					a.openFile(e.Path)
				}
				return
			}
			if ctrl {
				a.togglePathSelection(e.Path)
				return
			}
			a.selectOnly(e.Path)
			if e.Dir {
				if expanded {
					a.expanded.Delete(e.Path)
				} else {
					a.expanded.Add(e.Path)
				}
				a.treeBump()
			}
		}).
		OnKey(func(k ui.KeyEvent) bool {
			switch {
			case k.Key == ui.KeyDelete && k.Mods == 0:
				a.deleteSelected()
				return true
			case k.Key == ui.KeyEnter && k.Mods == 0 && !e.Dir:
				a.selectOnly(e.Path)
				a.openFile(e.Path)
				return true
			}
			return false
		}).
		ContextMenu(func(m *ui.Menu) { a.treeMenu(m, e) }).
		Children(func() {
			for i := 0; i < depth; i++ {
				guideCell(i == depth-1)
			}
			ui.Box().
				Style(s.Width(16), s.Height(explorerRowHeight), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					if e.Dir {
						iconEl(chevronName(open), 14, cTextMuted)
					}
				})
			ui.Box().
				Style(s.Width(18), s.Height(explorerRowHeight), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					iconEl(iconName, 16, iconColor)
				})
			ui.Spacer().Style(s.Width(5))
			ui.Text(e.Name).
				Style(s.Grow(1), s.FontSize(12.5), s.NoWrap(true), s.Ellipsis("…"),
					s.Dynamic(func() s.Attr {
						if a.isSelected(e.Path) {
							return s.TextColor(cTextStrong)
						}
						switch kind {
						case "modified":
							return s.TextColor(s.Hex("#6897BB"))
						case "added":
							return s.TextColor(cSuccess)
						case "deleted":
							return s.TextColor(cTextMuted)
						}
						return s.TextColor(cText)
					}))
			if kind != "" {
				label, col := gitMark(kind)
				ui.Text(label).
					Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(col), s.PaddingLeft(4))
			}
		})
}

// changeKind reports how rel differs from the project's git baseline,
// for the badge on its tree row.
func changeKind(p *orbit.Project, rel string) string {
	if p == nil {
		return ""
	}
	for _, c := range p.Changed {
		if c == rel {
			return "modified"
		}
	}
	return ""
}

// gitMark maps a change kind to its badge letter and color.
func gitMark(kind string) (string, s.Color) {
	switch kind {
	case "added":
		return "A", cSuccess
	case "deleted":
		return "D", cDanger
	case "modified":
		return "M", cLink
	}
	return "", cTextMuted
}

// expuiIconMap maps the OpenIDEA icon names to the ExpUI sets bundled
// under assets/expui (mirrors src/icons/iconMap.ts of the web reference).
var expuiIconMap = map[string]string{
	"file":               "fileTypes/text",
	"file-text":          "fileTypes/text",
	"file-unknown":       "fileTypes/unknown",
	"file-code":          "fileTypes/anyType",
	"file-json":          "fileTypes/json",
	"file-md":            "openidea/fileTypes/markdown",
	"file-word":          "openidea/fileTypes/word",
	"file-pdf":           "openidea/fileTypes/pdf",
	"file-image":         "fileTypes/image",
	"file-config":        "fileTypes/config",
	"file-python":        "fileTypes/python",
	"file-js":            "fileTypes/javaScript",
	"file-jsx":           "openidea/fileTypes/jsx",
	"file-ts":            "fileTypes/typeScript",
	"file-tsx":           "openidea/fileTypes/tsx",
	"file-vue":           "fileTypes/vue",
	"file-svelte":        "openidea/fileTypes/svelte",
	"file-yaml":          "fileTypes/yaml",
	"file-toml":          "fileTypes/toml",
	"file-html":          "fileTypes/html",
	"file-css":           "fileTypes/css",
	"file-scss":          "openidea/fileTypes/scss",
	"file-less":          "openidea/fileTypes/less",
	"file-xml":           "fileTypes/xml",
	"file-shell":         "fileTypes/shell",
	"file-powershell":    "openidea/fileTypes/powershell",
	"file-windows":       "fileTypes/microsoftWindows",
	"file-sql":           "fileTypes/sql",
	"file-proto":         "fileTypes/protoFile",
	"file-graphql":       "fileTypes/graphql",
	"file-csv":           "fileTypes/csv",
	"file-git":           "fileTypes/gitignore",
	"file-archive":       "fileTypes/archive",
	"file-binary":        "fileTypes/binaryData",
	"file-font":          "fileTypes/font",
	"file-patch":         "fileTypes/patch",
	"file-java":          "fileTypes/java",
	"file-kotlin":        "fileTypes/kotlin",
	"file-kotlin-script": "fileTypes/kotlinScript",
	"file-c":             "fileTypes/c",
	"file-h":             "fileTypes/h",
	"file-cpp":           "fileTypes/cpp",
	"file-csharp":        "fileTypes/Csharp",
	"file-go":            "openidea/fileTypes/go",
	"file-go-test":       "openidea/fileTypes/goTest",
	"file-gomod":         "openidea/fileTypes/goMod",
	"file-gowork":        "openidea/fileTypes/goWork",
	"file-rust":          "fileTypes/rust",
	"file-ruby":          "openidea/fileTypes/ruby",
	"file-lua":           "openidea/fileTypes/lua",
	"file-dart":          "fileTypes/dart",
	"file-swift":         "fileTypes/swiftLang",
	"file-php":           "language/php",
	"file-scala":         "language/scala",
	"file-zig":           "openidea/fileTypes/zig",
	"file-r":             "openidea/fileTypes/r",
	"file-d":             "openidea/fileTypes/d",
	"file-elixir":        "openidea/fileTypes/elixir",
	"file-erlang":        "openidea/fileTypes/erlang",
	"file-haskell":       "openidea/fileTypes/haskell",
	"file-clojure":       "openidea/fileTypes/clojure",
	"file-julia":         "openidea/fileTypes/julia",
	"file-ocaml":         "openidea/fileTypes/ocaml",
	"file-fsharp":        "openidea/fileTypes/fsharp",
	"file-asm":           "openidea/fileTypes/asm",
	"file-nix":           "openidea/fileTypes/nix",
	"file-latex":         "openidea/fileTypes/latex",
	"file-odin":          "openidea/fileTypes/odin",
	"file-rst":           "fileTypes/rst",
	"file-typst":         "openidea/fileTypes/typst",
	"file-gdscript":      "openidea/fileTypes/gdscript",
	"file-groovy":        "fileTypes/groovy",
	"file-perl":          "fileTypes/perl",
	"file-properties":    "fileTypes/properties",
	"file-jupyter":       "fileTypes/jupyter",
	"file-docker":        "fileTypes/docker",
	"file-makefile":      "fileTypes/makefile",
	"file-cmake":         "openidea/fileTypes/cmake",
	"file-terraform":     "fileTypes/terraform",
	"file-kotlin-gradle": "fileTypes/kotlinGradleScript",
	"file-lock":          "openidea/fileTypes/lock",
	"folder":             "nodes/folder",
	"folder-source":      "nodes/sourceRoot",
	"folder-test":        "nodes/testRoot",
	"folder-exclude":     "nodes/excludeRoot",
	"folder-library":     "nodes/libraryFolder",
	"folder-resources":   "nodes/resourcesRoot",
	"module":             "nodes/module",
	"package":            "nodes/package",
	"library":            "nodes/library",
	"scratch":            "fileTypes/scratch",
	"database":           "openidea/toolwindows/database",
	"outline":            "toolwindows/structure",
}

// expuiFileExt maps a lower-case extension to an OpenIDEA icon name (see
// src/ui/fileIcon.ts of the web reference).
var expuiFileExt = map[string]string{
	"go": "file-go", "mod": "file-gomod", "sum": "file-gomod", "work": "file-gowork",
	"ts": "file-ts", "mts": "file-ts", "cts": "file-ts", "tsx": "file-tsx",
	"js": "file-js", "mjs": "file-js", "cjs": "file-js", "jsx": "file-jsx",
	"json": "file-json", "jsonc": "file-json", "md": "file-md", "mdx": "file-md",
	"css": "file-css", "scss": "file-scss", "less": "file-less",
	"html": "file-html", "htm": "file-html", "yaml": "file-yaml", "yml": "file-yaml",
	"toml": "file-toml", "xml": "file-xml",
	"svg": "file-image", "png": "file-image", "jpg": "file-image", "jpeg": "file-image",
	"gif": "file-image", "webp": "file-image", "ico": "file-image", "bmp": "file-image",
	"sh": "file-shell", "bash": "file-shell", "zsh": "file-shell", "ps1": "file-powershell",
	"bat": "file-windows", "cmd": "file-windows", "py": "file-python",
	"java": "file-java", "kt": "file-kotlin", "kts": "file-kotlin-script",
	"rs": "file-rust", "c": "file-c", "h": "file-h", "cpp": "file-cpp", "cc": "file-cpp",
	"cxx": "file-cpp", "hpp": "file-cpp", "cs": "file-csharp", "rb": "file-ruby",
	"php": "file-php", "sql": "file-sql", "proto": "file-proto", "graphql": "file-graphql",
	"csv": "file-csv", "ttf": "file-font", "otf": "file-font", "woff": "file-font",
	"woff2": "file-font", "dll": "file-binary", "exe": "file-binary", "so": "file-binary",
	"dylib": "file-binary", "zip": "file-archive", "gz": "file-archive", "tar": "file-archive",
	"jar": "file-archive", "lock": "file-lock", "txt": "file-text", "log": "file-text",
	"ini": "file-config", "cfg": "file-config", "conf": "file-config", "env": "file-config",
	"lua": "file-lua", "dart": "file-dart", "swift": "file-swift", "vue": "file-vue",
	"svelte": "file-svelte", "patch": "file-patch", "diff": "file-patch",
	"scala": "file-scala", "sc": "file-scala", "zig": "file-zig", "zon": "file-zig",
	"r": "file-r", "rmd": "file-r", "d": "file-d", "ex": "file-elixir", "exs": "file-elixir",
	"erl": "file-erlang", "hrl": "file-erlang", "hs": "file-haskell", "lhs": "file-haskell",
	"clj": "file-clojure", "cljs": "file-clojure", "cljc": "file-clojure", "edn": "file-clojure",
	"jl": "file-julia", "ml": "file-ocaml", "mli": "file-ocaml", "fs": "file-fsharp",
	"fsx": "file-fsharp", "fsi": "file-fsharp", "asm": "file-asm", "nix": "file-nix",
	"tex": "file-latex", "latex": "file-latex", "odin": "file-odin", "rst": "file-rst",
	"typ": "file-typst", "typst": "file-typst", "gd": "file-gdscript", "groovy": "file-groovy",
	"gradle": "file-groovy", "pl": "file-perl", "pm": "file-perl", "properties": "file-properties",
	"ipynb": "file-jupyter", "tf": "file-terraform", "tfvars": "file-terraform",
	"dockerfile": "file-docker", "cmake": "file-cmake", "mk": "file-makefile",
	"gql": "file-graphql",
}

// expuiPath translates an OpenIDEA icon name (for example "file-go") to
// the theme variant of the bundled ExpUI file.
func expuiPath(key string) string {
	if base, ok := expuiIconMap[key]; ok {
		return expuiBase(base)
	}
	return expuiBase("fileTypes/text")
}

// treeFileIcon picks the OpenIDEA icon name of a file from its name,
// mirroring fileIconName in src/ui/fileIcon.ts.
func treeFileIcon(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, "_test.go"):
		return "file-go-test"
	case lower == "go.mod" || lower == "go.sum" || lower == "go.work":
		return "file-gomod"
	case lower == ".gitignore" || lower == ".gitattributes" || lower == ".gitmodules":
		return "file-git"
	case lower == "dockerfile" || lower == "containerfile" || lower == "makefile" || lower == "justfile":
		return "file-config"
	case lower == "package.json" || lower == "tsconfig.json" || lower == "pom.xml":
		return "file-config"
	case strings.HasPrefix(lower, "readme") || strings.HasPrefix(lower, "license") || strings.HasPrefix(lower, "changelog"):
		return "file-md"
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if k, ok := expuiFileExt[ext]; ok {
		return k
	}
	return "file"
}

// folderIconBase picks the ExpUI base path of a folder, giving source
// roots, test roots and excluded folders their own decorated icons.
func folderIconBase(name string) string {
	lower := strings.ToLower(name)
	switch lower {
	case "test", "tests", "__tests__", "testdata":
		return expuiIconMap["folder-test"]
	case "node_modules", ".git", "dist", "build", "target":
		return expuiIconMap["folder-exclude"]
	case "src":
		return expuiIconMap["folder-source"]
	}
	return expuiIconMap["folder"]
}

// fileIconBase picks the ExpUI base path of a file by its name.
func fileIconBase(name string) string {
	return expuiIconMap[treeFileIcon(name)]
}

// explorerExtras draws the helper sections under the tree and the outline
// of the active file.
func (a *App) explorerExtras() {
	ui.Box().Style(s.Height(6))
	a.explorerSection("special:external", "library", "外部库", func() {
		a.explorerHint("未配置外部库")
	})
	a.explorerSection("special:scratch", "scratch", "临时文件", func() {
		a.explorerHint("暂无临时文件")
	})
	a.explorerSection("special:db", "database", "数据库控制台", func() {
		a.explorerHint("暂无数据库控制台")
	})
	outlineKey := "special:outline"
	a.explorerSection(outlineKey, "outline", "大纲", func() {
		t := a.activeTab()
		if t == nil {
			a.explorerHint("打开文件以查看大纲")
			return
		}
		syms := outline(t.buf.String(), t.lang)
		if len(syms) == 0 {
			a.explorerHint("没有可显示的结构")
			return
		}
		for _, sym := range syms {
			sym := sym
			ui.Row().
				Style(s.Height(explorerRowHeight), s.Width(s.Fill), s.Radius(6), s.PaddingLeft(28), s.PaddingRight(10),
					s.Gap(6), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
				OnClick(func() {
					if t.st != nil {
						t.st.GoTo(editorPos(sym.Line, 0))
					}
				}).
				Children(func() {
					iconEl(sym.Icon, 13, cLink)
					ui.Text(sym.Name).
						Style(s.Grow(1), s.FontSize(12.5), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…"))
				})
		}
	})
}

// explorerSection is a collapsible helper row under the file tree.
func (a *App) explorerSection(key, icon, label string, body func()) {
	expanded := a.expanded.Has(key)
	ui.Row().
		Style(s.Height(explorerRowHeight+2), s.Width(s.Fill), s.Radius(6), s.PaddingLeft(8), s.PaddingRight(10),
			s.Gap(5), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
		OnClick(func() {
			if expanded {
				a.expanded.Delete(key)
			} else {
				a.expanded.Add(key)
			}
			a.treeBump()
		}).
		Children(func() {
			ui.Box().
				Style(s.Width(16), s.Height(explorerRowHeight), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() { iconEl(chevronName(expanded), 14, cTextMuted) })
			iconEl(expuiPath(icon), 16, cTextMuted)
			ui.Text(label).
				Style(s.FontSize(12.5), s.TextColor(cTextSecond), s.NoWrap(true))
		})
	if expanded {
		body()
	}
}

func (a *App) explorerHint(text string) {
	ui.Text(text).
		Style(s.FontSize(11.5), s.TextColor(cTextFaint), s.PaddingLeft(32), s.PaddingTop(3), s.PaddingBottom(4))
}

// collapseAll closes every folder of the tree.
func (a *App) collapseAll() {
	a.expanded.Clear()
	if p := a.project.Peek(); p != nil {
		a.expanded.Add(p.Root)
	}
	a.treeBump()
}

// expandAll opens every folder of the tree.
func (a *App) expandAll() {
	p := a.project.Peek()
	if p == nil {
		return
	}
	a.expanded.Add(p.Root)
	var walk func(list []orbit.TreeEntry)
	walk = func(list []orbit.TreeEntry) {
		for _, e := range list {
			if !e.Dir {
				continue
			}
			a.expanded.Add(e.Path)
			walk(e.Children)
		}
	}
	walk(a.tree.Peek())
	a.treeBump()
}
