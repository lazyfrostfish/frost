package appui

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// previewSnapshot is the data shown by the preview dialog. Images are decoded
// once off the UI goroutine; Markdown and PDF text are plain strings rendered
// reactively.
type previewSnapshot struct {
	Path     string
	Name     string
	Kind     string
	Loading  bool
	Err      string
	Text     string
	Image    ui.ImageSource
	Pages    int
	PDFText  string
	Size     int64
	Messages []string
	Hex      string
	Summary  []string
}

var (
	previewOpen = ui.NewSignal(false)
	previewSnap = ui.NewSignal[*previewSnapshot](nil)
)

// previewKind classifies a file for the preview dialog.
func previewKind(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdx":
		return "markdown"
	case ".svg":
		return "svg"
	case ".png", ".jpg", ".jpeg", ".gif", ".ico", ".bmp", ".webp", ".tif", ".tiff", ".apng":
		return "image"
	case ".pdf":
		return "pdf"
	case ".dll", ".exe", ".so", ".dylib", ".bin", ".o", ".a", ".lib", ".obj",
		".class", ".pyc", ".pyo", ".wasm", ".jar", ".zip", ".gz", ".tar", ".xz", ".7z", ".rar",
		".ttf", ".otf", ".woff", ".woff2", ".eot",
		".mp3", ".wav", ".flac", ".ogg", ".mp4", ".mkv", ".avi", ".mov", ".webm",
		".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".db", ".sqlite", ".sqlite3", ".pdb":
		return "binary"
	default:
		return "text"
	}
}

// canPreview reports whether path opens in the preview dialog.
func canPreview(path string) bool {
	return previewKind(path) != "text"
}

// previewKindForFile is previewKind with a content sniff fallback for files
// whose extension is missing or unknown: images, PDF, SVG and arbitrary
// binary files are recognized by their leading bytes.
func previewKindForFile(path string) string {
	if k := previewKind(path); k != "text" {
		return k
	}
	f, err := os.Open(path)
	if err != nil {
		return "text"
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := f.Read(head)
	head = head[:n]
	if n == 0 {
		return "text" // an empty file opens as an empty text editor
	}
	has := func(prefix ...byte) bool {
		if len(head) < len(prefix) {
			return false
		}
		for i, b := range prefix {
			if head[i] != b {
				return false
			}
		}
		return true
	}
	hasStr := func(s string) bool {
		return len(head) >= len(s) && string(head[:len(s)]) == s
	}
	switch {
	case has(0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'),
		has(0xff, 0xd8, 0xff),
		hasStr("GIF87a"), hasStr("GIF89a"),
		hasStr("BM"),
		has('I', 'I', '*', 0x00), has('M', 'M', 0x00, '*'),
		len(head) >= 12 && hasStr("RIFF") && string(head[8:12]) == "WEBP",
		len(head) >= 12 && string(head[4:8]) == "ftyp":
		return "image"
	case hasStr("%PDF"):
		return "pdf"
	case strings.Contains(strings.ToLower(string(head)), "<svg"):
		return "svg"
	}
	switch {
	case hasStr("MZ"), hasStr("\x7fELF"), hasStr("PK\x03\x04"), hasStr("\x1f\x8b"),
		hasStr("7z\xbc\xaf\x27\x1c"), hasStr("Rar!"), hasStr("\xca\xfe\xba\xbe"),
		hasStr("\x00asm"), hasStr("\xcf\xfa\xed\xfe"), hasStr("\xfe\xed\xfa\xcf"):
		return "binary"
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return "binary"
	}
	return "text"
}

// openPreview opens the preview dialog for path and loads its content off the
// UI goroutine.
func (a *App) openPreview(path string) {
	a.openPreviewAs(path, previewKindForFile(path))
}

// openPreviewAs opens the preview dialog using an explicit preview kind, for
// callers that already know how a file should be shown (for example a binary
// fallback after a text read fails).
func (a *App) openPreviewAs(path, kind string) {
	if path == "" {
		return
	}
	if kind == "" || kind == "text" {
		a.toast("该文件没有可用的预览")
		return
	}
	snap := &previewSnapshot{Path: path, Name: filepath.Base(path), Kind: kind, Loading: true}
	previewSnap.Set(snap)
	previewOpen.Set(true)
	safeGo("appui goroutine", func() {
		loaded := loadPreview(path, kind)
		postUI(func() {
			cur := previewSnap.Peek()
			if cur == nil || cur.Path != path {
				return
			}
			previewSnap.Set(loaded)
		})
	})
}

func loadPreview(path, kind string) *previewSnapshot {
	snap := &previewSnapshot{Path: path, Name: filepath.Base(path), Kind: kind}
	info, err := os.Stat(path)
	if err != nil {
		snap.Err = err.Error()
		return snap
	}
	limit := int64(32 << 20)
	if kind == "binary" {
		// Binary files can be large; the hex preview only needs the header
		// and summary, so read a bounded head for executables and libraries.
		if info.Size() > limit {
			limit = 4 << 20
		}
	} else if info.Size() > limit {
		snap.Err = "文件过大（超过 32 MB），无法预览"
		return snap
	}
	snap.Size = info.Size()
	f, err := os.Open(path)
	if err != nil {
		snap.Err = err.Error()
		return snap
	}
	defer f.Close()
	if kind == "binary" {
		data, err := io.ReadAll(io.LimitReader(f, 64<<10))
		if err != nil {
			snap.Err = err.Error()
			return snap
		}
		snap.Summary = binarySummary(path, data)
		snap.Hex = hexDump(data, 512)
		snap.Messages = []string{"二进制文件以十六进制预览（前 512 字节）"}
		return snap
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		snap.Err = err.Error()
		return snap
	}
	if int64(len(data)) > limit {
		snap.Err = "文件过大，无法预览"
		return snap
	}
	switch kind {
	case "markdown":
		snap.Text = string(data)
	case "image":
		img, err := decodePreviewImage(path, data)
		if err != nil {
			// A picture format without a decoder (or a corrupt file) still
			// opens: fall back to the summary + hex view instead of failing.
			snap.Kind = "binary"
			snap.Summary = binarySummary(path, data)
			snap.Hex = hexDump(data, 512)
			snap.Messages = []string{"图片无法解码，已切换为十六进制预览：" + err.Error()}
			return snap
		}
		snap.Image = img
	case "svg":
		svg, err := ui.ParseSVG(data)
		if err != nil {
			snap.Kind = "binary"
			snap.Summary = binarySummary(path, data)
			snap.Hex = hexDump(data, 512)
			snap.Messages = []string{"SVG 解析失败，已切换为十六进制预览：" + err.Error()}
			return snap
		}
		snap.Image = svg
	case "pdf":
		snap.Pages = pdfPageCount(data)
		snap.PDFText = pdfExtractText(data)
		snap.Messages = []string{"PDF 以文本提取方式预览"}
		if snap.PDFText == "" {
			snap.Messages = append(snap.Messages, "未提取到文本（可能是扫描件、压缩方式不受支持或加密）")
		}
	case "binary":
		snap.Summary = binarySummary(path, data)
		snap.Hex = hexDump(data, 512)
		snap.Messages = []string{"二进制文件以十六进制预览（前 512 字节）"}
	}
	return snap
}

// binarySummary describes a binary file: type, size and common headers.
func binarySummary(path string, data []byte) []string {
	out := []string{"类型: " + binaryKindName(path, data)}
	out = append(out, fmt.Sprintf("大小: %d 字节 (%s)", len(data), humanSize(int64(len(data)))))
	if len(data) >= 2 && data[0] == 'M' && data[1] == 'Z' {
		out = append(out, "PE / Windows 可执行文件")
		if len(data) >= 64 {
			peOff := int(uint32(data[60]) | uint32(data[61])<<8 | uint32(data[62])<<16 | uint32(data[63])<<24)
			if peOff > 0 && peOff+6 <= len(data) && string(data[peOff:peOff+4]) == "PE\x00\x00" {
				machine := uint16(data[peOff+4]) | uint16(data[peOff+5])<<8
				out = append(out, fmt.Sprintf("PE 机器类型: 0x%04X", machine))
			}
		}
	} else if len(data) >= 4 && string(data[:4]) == "\x7fELF" {
		out = append(out, "ELF / Linux 可执行文件或共享库")
	} else if len(data) >= 4 && (string(data[:4]) == "\xfe\xed\xfa\xce" || string(data[:4]) == "\xcf\xfa\xed\xfe" || string(data[:4]) == "\xca\xfe\xba\xbe") {
		out = append(out, "Mach-O / macOS 二进制")
	} else if len(data) >= 4 && string(data[:4]) == "PK\x03\x04" {
		out = append(out, "ZIP 归档")
	} else if len(data) >= 4 && (string(data[:2]) == "\x1f\x8b") {
		out = append(out, "GZIP 压缩流")
	} else if len(data) >= 8 && string(data[4:8]) == "ftyp" {
		out = append(out, "ISO Base Media 媒体容器")
	}
	return out
}

func binaryKindName(path string, data []byte) string {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == "" {
		return "未知"
	}
	return strings.TrimPrefix(ext, ".") + " 文件"
}

// hexDump formats the first max bytes as an offset / hex / ASCII table.
func hexDump(data []byte, max int) string {
	if len(data) > max {
		data = data[:max]
	}
	var b strings.Builder
	for off := 0; off < len(data); off += 16 {
		line := data[off:min(off+16, len(data))]
		fmt.Fprintf(&b, "%08X  ", off)
		for i := 0; i < 16; i++ {
			if i < len(line) {
				fmt.Fprintf(&b, "%02X ", line[i])
			} else {
				b.WriteString("   ")
			}
			if i == 7 {
				b.WriteByte(' ')
			}
		}
		b.WriteString(" |")
		for _, c := range line {
			if c >= 32 && c < 127 {
				b.WriteByte(c)
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteString("|\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

var pdfPagePattern = regexp.MustCompile(`/Type\s*/Page\b`)

func pdfPageCount(data []byte) int {
	return len(pdfPagePattern.FindAllIndex(data, -1))
}

var pdfStreamPattern = regexp.MustCompile(`(?s)<<(.*?)>>\s*stream\r?\n(.*?)\r?\nendstream`)

// pdfExtractText decodes FlateDecode streams and pulls text operators out of
// simple PDF content streams. It is deliberately a lightweight preview, not a
// full PDF renderer.
func pdfExtractText(data []byte) string {
	var out strings.Builder
	for _, m := range pdfStreamPattern.FindAllSubmatch(data, -1) {
		dict := string(m[1])
		body := m[2]
		if strings.Contains(dict, "FlateDecode") {
			zr, err := zlib.NewReader(bytes.NewReader(body))
			if err != nil {
				continue
			}
			dec, _ := io.ReadAll(io.LimitReader(zr, 8<<20))
			_ = zr.Close()
			body = dec
		}
		extractPDFStreamText(body, &out)
		if out.Len() > 300000 {
			break
		}
	}
	return strings.TrimSpace(out.String())
}

func extractPDFStreamText(content []byte, out *strings.Builder) {
	// Collect literal strings and move to a new line on text positioning
	// operators. Good enough for invoices, README PDFs and simple exports.
	s := string(content)
	inText := false
	lineStart := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == 'B' && i+1 < len(s) && s[i+1] == 'T' && (i == 0 || !isPDFNameChar(s[i-1])) {
			inText = true
			i++
			continue
		}
		if c == 'E' && i+1 < len(s) && s[i+1] == 'T' && (i == 0 || !isPDFNameChar(s[i-1])) {
			inText = false
			out.WriteByte('\n')
			lineStart = true
			i++
			continue
		}
		if !inText {
			continue
		}
		if c == '(' {
			var b strings.Builder
			i++
			depth := 1
			for ; i < len(s); i++ {
				ch := s[i]
				if ch == '\\' && i+1 < len(s) {
					i++
					switch s[i] {
					case 'n':
						b.WriteByte('\n')
					case 'r':
						b.WriteByte('\r')
					case 't':
						b.WriteByte('\t')
					case 'b':
						b.WriteByte('\b')
					case 'f':
						b.WriteByte('\f')
					case '(', ')', '\\':
						b.WriteByte(s[i])
					default:
						if s[i] >= '0' && s[i] <= '7' {
							oct := string(s[i])
							for k := 0; k < 2 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '7'; k++ {
								i++
								oct += string(s[i])
							}
							if v, err := strconv.ParseInt(oct, 8, 32); err == nil {
								b.WriteRune(rune(v))
							}
						} else {
							b.WriteByte(s[i])
						}
					}
					continue
				}
				if ch == '(' {
					depth++
					b.WriteByte(ch)
				} else if ch == ')' {
					depth--
					if depth == 0 {
						break
					}
					b.WriteByte(ch)
				} else {
					b.WriteByte(ch)
				}
			}
			txt := b.String()
			if txt != "" {
				out.WriteString(txt)
				lineStart = false
			}
			continue
		}
		if (c == 'T' && i+1 < len(s) && (s[i+1] == 'd' || s[i+1] == 'D' || s[i+1] == '*')) || (c == '\'' && lineStart == false) {
			if !lineStart {
				out.WriteByte('\n')
				lineStart = true
			}
			if c == 'T' && i+1 < len(s) && (s[i+1] == 'd' || s[i+1] == 'D') {
				i++
			}
		}
	}
}

func isPDFNameChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}

// ---- preview dialog ----

func (a *App) previewDialog() {
	ui.Dialog(previewOpen, func(panel ui.Element) {
		panel.Style(s.Width(960), s.Height(700), s.Padding(0), s.Gap(0), s.Radius(radiusLG),
			s.Background(cIsland), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip))
		ui.Dynamic(func() {
			snap := previewSnap.Get()
			previewOpen.Get()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(0)).Children(func() {
				ui.Row().
					Style(s.Height(44), s.Width(s.Fill), s.PaddingLeft(14), s.PaddingRight(10), s.Gap(8), s.Align(s.Center)).
					Children(func() {
						iconEl("eye", 15, cTextSecond)
						ui.Text("预览").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
						if snap != nil {
							ui.Text(snap.Name).Style(s.FontSize(12.5), s.TextColor(cText))
							badge(previewKindLabel(snap.Kind), cTextMuted)
							if snap.Size > 0 && !snap.Loading {
								ui.Text(humanSize(snap.Size)).Style(s.FontSize(11.5), s.TextColor(cTextMuted))
							}
						}
						ui.Spacer().Style(s.Grow(1))
						if snap != nil && !snap.Loading {
							ui.ButtonBase().Label("刷新预览").Tooltip("刷新预览").TabStop(false).
								Style(s.Width(26), s.Height(26), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
									s.Hover(s.Background(cHover)), uiMotionFast).
								OnClick(func() { a.openPreview(snap.Path) }).
								Children(func() { iconEl("refresh-cw", 13, cTextMuted) })
						}
						ui.ButtonBase().Label("关闭").Tooltip("关闭").TabStop(false).
							Style(s.Width(26), s.Height(26), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
								s.Hover(s.Background(cHover)), uiMotionFast).
							OnClick(func() { previewOpen.Set(false) }).
							Children(func() { iconEl("x", 14, cTextMuted) })
					})
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorder))
				ui.Show(func() bool { return snap == nil || snap.Loading }, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
						Children(func() {
							iconEl("loader-circle", 22, cAccent)
							ui.Text("正在加载预览…").Style(s.FontSize(12), s.TextColor(cTextMuted))
						})
				})
				ui.Show(func() bool { return snap != nil && !snap.Loading && snap.Err != "" }, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(24)).
						Children(func() {
							iconEl("circle-alert", 24, cDanger)
							ui.Text("预览失败").Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
							ui.Text(func() string {
								if snap == nil {
									return ""
								}
								return snap.Err
							}()).Style(s.FontSize(12), s.TextColor(cTextMuted))
						})
				})
				ui.Show(func() bool { return snap != nil && !snap.Loading && snap.Err == "" && snap.Image != nil }, func() {
					ui.Box().
						Style(s.Grow(1), s.Width(s.Fill), s.Padding(16), s.Align(s.Center), s.Justify(s.Center), s.Background(cFrame)).
						Children(func() {
							ui.Image(func() ui.ImageSource {
								if cur := previewSnap.Get(); cur != nil && cur.Image != nil {
									return cur.Image
								}
								return nil
							}).Style(s.Width(s.Fill), s.Height(s.Fill))
						})
				})
				ui.Show(func() bool {
					return snap != nil && !snap.Loading && snap.Err == "" && snap.Image == nil && snap.Kind == "binary"
				}, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(0)).Children(func() {
						ui.Dynamic(func() {
							cur := previewSnap.Get()
							if cur == nil {
								return
							}
							ui.Column().Style(s.Width(s.Fill), s.PaddingX(16), s.PaddingY(10), s.Gap(4)).Children(func() {
								for _, line := range cur.Summary {
									ui.Text(line).Style(s.FontSize(12), s.TextColor(cTextSecond))
								}
								for _, msg := range cur.Messages {
									ui.Text(msg).Style(s.FontSize(11.5), s.TextColor(cTextMuted))
								}
							})
							ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
								ui.Box().Style(s.Width(s.Fill), s.Padding(16), s.Background(cFrame)).Children(func() {
									ui.Text(cur.Hex).Style(s.FontSize(12), s.Font(fontMono), s.TextColor(cText), s.LineHeight(1.5))
								})
							})
						})
					})
				})
				ui.Show(func() bool {
					return snap != nil && !snap.Loading && snap.Err == "" && snap.Image == nil && snap.Kind == "markdown"
				}, func() {
					ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Padding(22)).Children(func() {
							ui.Dynamic(func() {
								cur := previewSnap.Get()
								if cur == nil {
									return
								}
								previewMarkdown(cur.Text)
							})
						})
					})
				})
				ui.Show(func() bool {
					return snap != nil && !snap.Loading && snap.Err == "" && snap.Image == nil && snap.Kind == "pdf"
				}, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(0)).Children(func() {
						ui.Dynamic(func() {
							cur := previewSnap.Get()
							if cur == nil {
								return
							}
							ui.Row().Style(s.Width(s.Fill), s.PaddingX(16), s.PaddingY(8), s.Gap(12), s.Align(s.Center)).Children(func() {
								ui.Text("页数 "+strconv.Itoa(cur.Pages)).Style(s.FontSize(12), s.TextColor(cTextSecond))
								for _, msg := range cur.Messages {
									ui.Text(msg).Style(s.FontSize(11.5), s.TextColor(cTextMuted))
								}
							})
							if cur.PDFText == "" {
								ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
									Children(func() {
										iconEl("file-text", 28, cTextFaint)
										ui.Text("此 PDF 没有可提取的文本").Style(s.FontSize(12.5), s.TextColor(cTextMuted))
									})
								return
							}
							ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
								ui.Box().Style(s.Width(s.Fill), s.Padding(18), s.Background(cFrame)).Children(func() {
									ui.Text(cur.PDFText).Style(s.FontSize(12.5), s.TextColor(cText), s.Font("Consolas"), s.LineHeight(1.55))
								})
							})
						})
					})
				})
			})
		})
	})
}

func previewKindLabel(kind string) string {
	switch kind {
	case "markdown":
		return "Markdown"
	case "svg":
		return "SVG"
	case "image":
		return "图片"
	case "pdf":
		return "PDF"
	case "binary":
		return "二进制"
	}
	return kind
}

func humanSize(n int64) string {
	if n < 1024 {
		return strconv.FormatInt(n, 10) + " B"
	}
	if n < 1024*1024 {
		return strconv.FormatFloat(float64(n)/1024, 'f', 1, 64) + " KB"
	}
	return strconv.FormatFloat(float64(n)/(1024*1024), 'f', 1, 64) + " MB"
}

// ---- markdown renderer ----

type mdBlock struct {
	Kind  string // heading, para, code, list, quote, hr, table
	Level int
	Text  string
	Lang  string
	Items []mdListItem
	Rows  [][]string
	Order bool
}

type mdListItem struct {
	Text   string
	Indent int
	Order  bool
	Number int
}

// renderMarkdown renders the Markdown subset Orbit supports. Kept as pure
// rendering functions so the preview dialog and tests can share them.
// Settings shared by the Markdown preview, the split view and the editor.
var (
	mdPreviewOpen  = ui.NewSignal(false)
	mdPreviewSplit = ui.NewSignal(false)
)

// isMarkdownTab reports whether the tab's file is a Markdown document.
func isMarkdownTab(t *tab) bool {
	if t == nil {
		return false
	}
	return previewKind(t.name) == "markdown" || strings.EqualFold(filepath.Ext(t.path), ".mdx")
}

// markdownFontFamily resolves the preview font family: the Markdown font
// setting, else the UI font.
func markdownFontFamily() string {
	if f := strings.TrimSpace(setMarkdownFont.Peek()); f != "" {
		return f
	}
	return fontUI
}

// markdownFontSize resolves the preview font size from the Markdown settings.
func markdownFontSize() float32 {
	sz := float32(setMarkdownFontSize.Peek())
	if sz < 10 || sz > 32 {
		sz = 14
	}
	return sz
}

// markdownContentWidth resolves the max width of the rendered Markdown body.
func markdownContentWidth() float32 {
	switch setMarkdownWidth.Peek() {
	case "wide":
		return 980
	case "full":
		return 0
	}
	return 760
}

// markdownOption is the per-render configuration of the Markdown renderer.
type markdownOption struct {
	fontFamily   string
	fontSize     float32
	showLineNums bool
	showFront    bool
	headingNums  bool
	strictNL     bool
	tableWrap    bool
	baseColor    s.Color
}

// currentMarkdownOption reads the Markdown settings for the renderer.
func currentMarkdownOption() markdownOption {
	return markdownOption{
		fontFamily:   markdownFontFamily(),
		fontSize:     markdownFontSize(),
		showLineNums: setMarkdownLineNumbers.Peek(),
		showFront:    setMarkdownFrontMatter.Peek(),
		headingNums:  setMarkdownHeadingNums.Peek(),
		strictNL:     setMarkdownStrictNL.Peek(),
		tableWrap:    setMarkdownTableWrap.Peek(),
		baseColor:    cText,
	}
}

// previewMarkdown renders Markdown source using the current settings.
func previewMarkdown(src string) {
	renderMarkdownWith(src, currentMarkdownOption())
}

// renderMarkdownWith renders Markdown blocks under opt.
func renderMarkdownWith(src string, opt markdownOption) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if opt.showFront {
		if front, rest, ok := splitFrontMatter(src); ok {
			renderFrontMatter(front, opt)
			src = rest
		}
	}
	blocks := parseMarkdownWith(src, opt.strictNL)
	line := 1
	for _, b := range blocks {
		startLine := line
		line += blockLineCount(b)
		if opt.showLineNums {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(10)).Children(func() {
				ui.Text(fmt.Sprint(startLine)).Style(s.FontSize(max(opt.fontSize-3, 9)), s.Font(opt.fontFamily),
					s.TextColor(cTextFaint), s.Width(34), s.TextAlign(s.End), s.Shrink(0), s.PaddingTop(3))
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					renderMarkdownBlock(b, opt)
				})
			})
			return
		}
		renderMarkdownBlock(b, opt)
	}
}

// splitFrontMatter separates a leading YAML front matter block from the body.
func splitFrontMatter(src string) (front, rest string, ok bool) {
	if !strings.HasPrefix(src, "---\n") {
		return "", src, false
	}
	body := src[4:]
	end := strings.Index(body, "\n---\n")
	if end < 0 {
		if strings.HasSuffix(body, "\n---") {
			end = len(body) - 4
		} else {
			return "", src, false
		}
		return body[:end], "", true
	}
	return body[:end], body[end+5:], true
}

func renderFrontMatter(front string, opt markdownOption) {
	if strings.TrimSpace(front) == "" {
		return
	}
	ui.Column().
		Style(s.Width(s.Fill), s.MarginBottom(12), s.Padding(10, 12), s.Radius(8), s.Background(cElev),
			s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Gap(4)).
		Children(func() {
			for _, ln := range strings.Split(front, "\n") {
				ln := strings.TrimRight(ln, "\r")
				if strings.TrimSpace(ln) == "" {
					continue
				}
				key, val, has := strings.Cut(ln, ":")
				if !has {
					ui.Text(ln).Style(s.FontSize(opt.fontSize-2), s.Font(opt.fontFamily), s.TextColor(cTextSecond))
					continue
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
					ui.Text(strings.TrimSpace(key)).Style(s.FontSize(opt.fontSize-2), s.Font(opt.fontFamily), s.FontWeight(s.Medium),
						s.TextColor(cTextMuted), s.Width(110), s.Shrink(0), s.NoWrap(true))
					ui.Text(strings.TrimSpace(val)).Style(s.FontSize(opt.fontSize-2), s.Font(opt.fontFamily), s.TextColor(cText),
						s.Grow(1), s.MinWidth(0))
				})
			}
		})
}

// blockLineCount estimates the number of source lines a parsed block spans
// so the gutter line numbers stay roughly aligned with the source.
func blockLineCount(b mdBlock) int {
	switch b.Kind {
	case "code":
		n := 1 + len(strings.Split(b.Text, "\n"))
		if b.Lang != "" {
			n++
		}
		return n
	case "heading", "para", "quote":
		return 2
	case "list":
		return len(b.Items) + 1
	case "table":
		return len(b.Rows) + 1
	}
	return 1
}

// parseMarkdownWith parses Markdown; strict joins single newlines inside
// paragraphs with a space and only breaks on two trailing spaces or a
// trailing backslash.
func parseMarkdownWith(src string, strict bool) []mdBlock {
	blocks := parseMarkdown(src)
	if !strict {
		return blocks
	}
	for i := range blocks {
		if blocks[i].Kind != "para" {
			continue
		}
		lines := strings.Split(blocks[i].Text, "\n")
		var out []string
		var cur strings.Builder
		flush := func() {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		}
		for _, ln := range lines {
			hard := strings.HasSuffix(ln, "  ") || strings.HasSuffix(ln, "\\")
			trimmed := strings.TrimRight(ln, " \t\\")
			if cur.Len() > 0 {
				cur.WriteByte(' ')
			}
			cur.WriteString(strings.TrimSpace(trimmed))
			if hard {
				flush()
			}
		}
		flush()
		blocks[i].Text = strings.Join(out, "\n")
	}
	return blocks
}

func renderMarkdownBlock(b mdBlock, opt markdownOption) {
	fs := opt.fontSize
	switch b.Kind {
	case "heading":
		size := fs + 9
		switch b.Level {
		case 2:
			size = fs + 5.5
		case 3:
			size = fs + 3
		case 4:
			size = fs + 1.5
		case 5, 6:
			size = fs + 0.5
		}
		ui.Box().Style(s.Width(s.Fill), s.MarginTop(10), s.MarginBottom(6)).Children(func() {
			renderMarkdownInline(b.Text, size, cTextStrong, true, opt)
		})
	case "para":
		ui.Box().Style(s.Width(s.Fill), s.MarginBottom(10)).Children(func() {
			renderMarkdownInline(b.Text, fs, opt.baseColor, false, opt)
		})
	case "code":
		ui.Column().Style(s.Width(s.Fill), s.MarginBottom(10), s.Padding(12), s.Gap(2), s.Radius(radiusSM),
			s.Background(cFrame), s.BorderWidth(1), s.BorderColor(cBorderSubtle)).Children(func() {
			if b.Lang != "" {
				ui.Text(b.Lang).Style(s.FontSize(10.5), s.Font(opt.fontFamily), s.TextColor(cTextMuted))
			}
			ui.Text(b.Text).Style(s.FontSize(max(fs-1.5, 10)), s.TextColor(cText), s.Font("Consolas, JetBrains Mono, Maple Mono"), s.LineHeight(1.5))
		})
	case "list":
		ui.Column().Style(s.Width(s.Fill), s.MarginBottom(10), s.Gap(4)).Children(func() {
			for _, it := range b.Items {
				it := it
				ui.Row().Style(s.Width(s.Fill), s.PaddingLeft(float32(it.Indent)*16), s.Gap(7), s.Align(s.Start)).Children(func() {
					marker := "•"
					if it.Order {
						marker = strconv.Itoa(it.Number) + "."
					}
					ui.Text(marker).Style(s.FontSize(fs-0.5), s.Font(opt.fontFamily), s.TextColor(cTextMuted), s.MinWidth(18))
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						renderMarkdownInline(it.Text, fs-0.5, opt.baseColor, false, opt)
					})
				})
			}
		})
	case "quote":
		ui.Row().Style(s.Width(s.Fill), s.MarginBottom(10), s.Gap(10)).Children(func() {
			ui.Box().Style(s.Width(3), s.Background(cBorder), s.Radius(2))
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				renderMarkdownInline(b.Text, fs-0.5, cTextSecond, false, opt)
			})
		})
	case "hr":
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle), s.MarginTop(6), s.MarginBottom(12))
	case "table":
		renderMarkdownTable(b.Rows, opt)
	}
}

// renderMarkdownTable draws a Markdown table. With the table-wrap setting
// on, cells wrap inside the body width instead of pushing the table wider.
func renderMarkdownTable(rows [][]string, opt markdownOption) {
	wrap := opt.tableWrap
	if !wrap {
		// Wide tables scroll horizontally inside their own container.
		ui.ScrollView().Style(s.Width(s.Fill), s.MarginBottom(10), s.BorderWidth(1), s.BorderColor(cBorderSubtle),
			s.Radius(radiusSM), s.Overflow(s.ClipX)).Children(func() {
			ui.Column().Style(s.MinWidth(s.Fill)).Children(func() {
				for ri, row := range rows {
					ri := ri
					ui.Row().Style(s.MinWidth(s.Fill), s.PaddingY(5), s.PaddingX(8), s.Gap(0),
						s.Background(func() s.Color {
							if ri == 0 {
								return cElev
							}
							if ri%2 == 0 {
								return cFrame
							}
							return cIsland
						}())).Children(func() {
						for _, cell := range row {
							cell := cell
							ui.Box().Style(s.MinWidth(120), s.PaddingX(6)).Children(func() {
								renderMarkdownInline(cell, opt.fontSize-1.5, opt.baseColor, ri == 0, opt)
							})
						}
					})
					if ri == 0 {
						ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorderSubtle))
					}
				}
			})
		})
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.MarginBottom(10), s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Radius(radiusSM), s.Overflow(s.Clip)).Children(func() {
		for ri, row := range rows {
			ri := ri
			ui.Row().Style(s.Width(s.Fill), s.PaddingY(5), s.PaddingX(8), s.Gap(0), s.Align(s.Start),
				s.Background(func() s.Color {
					if ri == 0 {
						return cElev
					}
					if ri%2 == 0 {
						return cFrame
					}
					return cIsland
				}())).Children(func() {
				for _, cell := range row {
					cell := cell
					ui.Box().Style(s.Grow(1), s.MinWidth(0), s.PaddingX(6)).Children(func() {
						renderMarkdownInline(cell, opt.fontSize-1.5, opt.baseColor, ri == 0, opt)
					})
				}
			})
			if ri == 0 {
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorderSubtle))
			}
		}
	})
}

func renderMarkdownInline(text string, size float32, color s.Color, bold bool, opt markdownOption) {
	ui.RichText(func() {
		for _, sp := range parseInlineMarkdown(text) {
			sp := sp
			switch {
			case sp.Code:
				ui.Text(sp.Text).Style(s.FontSize(size-0.5), s.TextColor(cAccent), s.Font("Consolas, JetBrains Mono, Maple Mono"),
					s.Background(cElev), s.PaddingX(4), s.Radius(4))
			case sp.Link:
				ui.Text(sp.Text).Style(s.FontSize(size), s.Font(opt.fontFamily), s.TextColor(cLink))
			case sp.Bold || bold:
				ui.Text(sp.Text).Style(s.FontSize(size), s.Font(opt.fontFamily), s.FontWeight(s.Bold), s.TextColor(color))
			case sp.Italic:
				ui.Text(sp.Text).Style(s.FontSize(size), s.Font(opt.fontFamily), s.Italic(true), s.TextColor(color))
			default:
				ui.Text(sp.Text).Style(s.FontSize(size), s.Font(opt.fontFamily), s.TextColor(color), s.LineHeight(1.55))
			}
		}
	}).Style(s.Width(s.Fill))
}

type mdInline struct {
	Text   string
	Bold   bool
	Italic bool
	Code   bool
	Link   bool
}

func parseInlineMarkdown(text string) []mdInline {
	var out []mdInline
	var buf strings.Builder
	flush := func(flags mdInline) {
		if buf.Len() == 0 {
			return
		}
		sp := flags
		sp.Text = buf.String()
		out = append(out, sp)
		buf.Reset()
	}
	var bold, italic bool
	for i := 0; i < len(text); {
		if strings.HasPrefix(text[i:], "**") {
			flush(mdInline{Bold: bold, Italic: italic})
			bold = !bold
			i += 2
			continue
		}
		if text[i] == '`' {
			flush(mdInline{Bold: bold, Italic: italic})
			end := strings.IndexByte(text[i+1:], '`')
			if end >= 0 {
				out = append(out, mdInline{Text: expandTabs(text[i+1 : i+1+end]), Code: true})
				i += end + 2
				continue
			}
		}
		if text[i] == '*' && (i+1 >= len(text) || text[i+1] != '*') {
			flush(mdInline{Bold: bold, Italic: italic})
			italic = !italic
			i++
			continue
		}
		if text[i] == '[' {
			if close := strings.IndexByte(text[i+1:], ']'); close >= 0 {
				rest := text[i+1+close+1:]
				if strings.HasPrefix(rest, "(") {
					if end := strings.IndexByte(rest, ')'); end >= 0 {
						flush(mdInline{Bold: bold, Italic: italic})
						label := text[i+1 : i+1+close]
						out = append(out, mdInline{Text: label, Link: true})
						i += 1 + close + 1 + end + 1
						continue
					}
				}
			}
		}
		buf.WriteByte(text[i])
		i++
	}
	flush(mdInline{Bold: bold, Italic: italic})
	if len(out) == 0 && text != "" {
		return []mdInline{{Text: text}}
	}
	return out
}

func expandTabs(s string) string {
	return strings.ReplaceAll(s, "\t", "    ")
}

var mdOrdered = regexp.MustCompile(`^(\d+)[.)]\s+(.*)$`)
var mdTableSep = regexp.MustCompile(`^\s*\|?(\s*:?-+:?\s*\|)+\s*:?-+:?\s*\|?\s*$`)

func parseMarkdown(src string) []mdBlock {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(src, "\n")
	var blocks []mdBlock
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence := trimmed[:3]
			lang := strings.TrimSpace(trimmed[3:])
			var code []string
			for i++; i < len(lines); i++ {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
					break
				}
				code = append(code, expandTabs(lines[i]))
			}
			blocks = append(blocks, mdBlock{Kind: "code", Lang: lang, Text: strings.Join(code, "\n")})
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			level := 0
			for level < len(trimmed) && trimmed[level] == '#' {
				level++
			}
			if level >= 1 && level <= 6 && (level < len(trimmed) && trimmed[level] == ' ' || level == len(trimmed)) {
				blocks = append(blocks, mdBlock{Kind: "heading", Level: level, Text: strings.TrimSpace(trimmed[level:])})
				continue
			}
		}
		if trimmed == "---" || trimmed == "***" || trimmed == "___" {
			blocks = append(blocks, mdBlock{Kind: "hr"})
			continue
		}
		if strings.HasPrefix(trimmed, ">") {
			var q []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				q = append(q, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
				i++
			}
			i--
			blocks = append(blocks, mdBlock{Kind: "quote", Text: strings.Join(q, " ")})
			continue
		}
		if strings.HasPrefix(trimmed, "|") && strings.Contains(trimmed, "|") && i+1 < len(lines) && mdTableSep.MatchString(lines[i+1]) {
			rows := [][]string{splitTableRow(lines[i])}
			i += 2
			for ; i < len(lines); i++ {
				if !strings.Contains(lines[i], "|") {
					break
				}
				rows = append(rows, splitTableRow(lines[i]))
			}
			i--
			blocks = append(blocks, mdBlock{Kind: "table", Rows: rows})
			continue
		}
		if _, ok := parseListItem(lines[i]); ok {
			var items []mdListItem
			for i < len(lines) {
				it, ok := parseListItem(lines[i])
				if !ok {
					break
				}
				items = append(items, it)
				i++
			}
			i--
			blocks = append(blocks, mdBlock{Kind: "list", Items: items})
			continue
		}
		var para []string
		for i < len(lines) {
			t := strings.TrimSpace(lines[i])
			if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "```") ||
				strings.HasPrefix(t, ">") || t == "---" || mdOrdered.MatchString(t) ||
				strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") {
				break
			}
			para = append(para, t)
			i++
		}
		i--
		blocks = append(blocks, mdBlock{Kind: "para", Text: strings.Join(para, " ")})
	}
	return blocks
}

func parseListItem(line string) (mdListItem, bool) {
	trimmed := strings.TrimSpace(line)
	indent := 0
	for _, c := range line {
		if c == '\t' {
			indent += 4 / 4
		} else if c == ' ' {
			indent++
		} else {
			break
		}
	}
	indent /= 2
	if m := mdOrdered.FindStringSubmatch(trimmed); m != nil {
		n, _ := strconv.Atoi(m[1])
		return mdListItem{Text: m[2], Indent: indent, Order: true, Number: n}, true
	}
	for _, prefix := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(trimmed, prefix) {
			return mdListItem{Text: strings.TrimPrefix(trimmed, prefix), Indent: indent}, true
		}
	}
	return mdListItem{}, false
}

func splitTableRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
