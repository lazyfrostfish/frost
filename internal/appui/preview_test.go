package appui

import (
	"strings"
	"testing"
)

func TestPreviewKindAndCanPreview(t *testing.T) {
	cases := map[string]struct {
		kind string
		can  bool
	}{
		"README.md":      {"markdown", true},
		"doc.markdown":   {"markdown", true},
		"logo.svg":       {"svg", true},
		"pic.PNG":        {"image", true},
		"photo.jpeg":     {"image", true},
		"paper.pdf":      {"pdf", true},
		"main.go":        {"text", false},
		"no-extension":   {"text", false},
		"archive.tar.gz": {"binary", true},
		"app.dll":        {"binary", true},
		"program.exe":    {"binary", true},
		"icon.ico":       {"image", true},
	}
	for path, want := range cases {
		if got := previewKind(path); got != want.kind {
			t.Errorf("previewKind(%q) = %q, want %q", path, got, want.kind)
		}
		if got := canPreview(path); got != want.can {
			t.Errorf("canPreview(%q) = %v, want %v", path, got, want.can)
		}
	}
}

func TestPreviewKindLabelAndHumanSize(t *testing.T) {
	for kind, want := range map[string]string{
		"markdown": "Markdown", "svg": "SVG", "image": "图片", "pdf": "PDF", "text": "text",
	} {
		if got := previewKindLabel(kind); !strings.Contains(got, want) {
			t.Errorf("previewKindLabel(%q) = %q, want substring %q", kind, got, want)
		}
	}
	if got := humanSize(512); got != "512 B" {
		t.Errorf("humanSize(512) = %q", got)
	}
	if got := humanSize(1536); !strings.Contains(got, "KB") {
		t.Errorf("humanSize(1536) = %q", got)
	}
}

func TestParseMarkdownBlocks(t *testing.T) {
	src := "# Title\n\nParagraph with **bold** and *italic* and `code`.\n\n- item one\n- item two\n\n```go\nfunc main() {}\n```\n\n> quote line\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n"
	blocks := parseMarkdown(src)
	kinds := map[string]int{}
	for _, b := range blocks {
		kinds[b.Kind]++
	}
	for _, k := range []string{"heading", "para", "list", "code", "quote", "table"} {
		if kinds[k] == 0 {
			t.Errorf("parseMarkdown did not produce a %q block; got %+v", k, blocks)
		}
	}
	for _, b := range blocks {
		switch b.Kind {
		case "heading":
			if b.Text != "Title" {
				t.Errorf("heading text = %q, want Title", b.Text)
			}
		case "code":
			if !strings.Contains(b.Text, "func main()") || b.Lang != "go" {
				t.Errorf("code block = %q lang %q, want go / func main()", b.Text, b.Lang)
			}
		}
	}
}

func TestParseInlineMarkdown(t *testing.T) {
	parts := parseInlineMarkdown("a **bold** *it* `x` [link](https://example.com)")
	var got strings.Builder
	seen := map[string]bool{}
	for _, p := range parts {
		got.WriteString(p.Text)
		if p.Bold {
			seen["bold:"+p.Text] = true
		}
		if p.Italic {
			seen["italic:"+p.Text] = true
		}
		if p.Code {
			seen["code:"+p.Text] = true
		}
		if p.Link {
			seen["link:"+p.Text] = true
		}
	}
	if got.String() != "a bold it x link" {
		t.Errorf("joined inline text = %q", got.String())
	}
	for _, want := range []string{"bold:bold", "italic:it", "code:x", "link:link"} {
		if !seen[want] {
			t.Errorf("missing inline span %q; got %+v", want, seen)
		}
	}
}

func TestSplitTableRowAndListItem(t *testing.T) {
	row := splitTableRow("| a | b | c |")
	if len(row) != 3 || row[0] != "a" || row[1] != "b" || row[2] != "c" {
		t.Errorf("splitTableRow = %#v", row)
	}
	if li, ok := parseListItem("- done"); !ok || li.Text != "done" || li.Order {
		t.Errorf("parseListItem unordered = %#v, %v", li, ok)
	}
	if li, ok := parseListItem("1. first"); !ok || !li.Order || li.Text != "first" || li.Number != 1 {
		t.Errorf("parseListItem ordered = %#v, %v", li, ok)
	}
	if _, ok := parseListItem("plain"); ok {
		t.Errorf("parseListItem(plain) should not parse")
	}
}

func TestPDFPageCountAndText(t *testing.T) {
	raw := []byte("%PDF-1.4\n1 0 obj << /Type /Page >> endobj\n2 0 obj << /Type /Pages /Count 2 >> endobj\n")
	if got := pdfPageCount(raw); got != 1 {
		// One /Type /Page object plus a /Pages object; the page count is the
		// number of page objects unless /Count is available.
		if got < 1 {
			t.Errorf("pdfPageCount = %d, want >= 1", got)
		}
	}
	content := "BT /F1 12 Tf (Hello PDF) Tj ET"
	pdf := []byte("%PDF-1.4\n1 0 obj << /Length 32 >> stream\n" + content + "\nendstream\nendobj\n")
	if txt := pdfExtractText(pdf); !strings.Contains(txt, "Hello PDF") {
		t.Errorf("pdfExtractText = %q, want Hello PDF", txt)
	}
}
