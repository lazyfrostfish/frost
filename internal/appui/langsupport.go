package appui

import (
	"strings"

	"orbit/internal/lang"

	"github.com/egoist/mygo/ui/editor"
)

// langMeta looks up the embedded OpenIDEA language metadata for a display
// name or language id.
func langMeta(idOrName string) *lang.Language {
	name := strings.TrimSpace(idOrName)
	if name == "" {
		return nil
	}
	if l := lang.ByID(name); l != nil {
		return l
	}
	if id := lang.LanguageByName(name); id != "" {
		return lang.ByID(id)
	}
	// Older callers use lower-case ids ("c++", "shell") or file extensions.
	lower := strings.ToLower(name)
	if l := lang.ByID(lower); l != nil {
		return l
	}
	if l := lang.LanguageForExtension(lower); l != nil {
		return l
	}
	return nil
}

// builtinLanguageForMode finds the editor highlighter that matches an
// OpenIDEA uiMode ("C++", "TypeScript", ...), so languages without a
// dedicated lexer still get syntax highlighting from their base language.
func builtinLanguageForMode(mode string) *editor.Language {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return nil
	}
	alias := mode
	switch strings.ToLower(mode) {
	case "jsx":
		alias = "javascript"
	case "tsx":
		alias = "typescript"
	case "gomod", "go template":
		alias = "go"
	case "less", "sass":
		alias = "css"
	case "protobuf text format":
		alias = "protobuf"
	case "properties files", "dotenv":
		alias = "toml"
	case "jinja", "jinja html", "django template", "twig", "erb", "blade", "astro":
		alias = "html"
	case "bat", "batch":
		alias = "shell"
	}
	if l := editor.LanguageNamed(alias); l != nil {
		return l
	}
	if l := editor.LanguageNamed(mode); l != nil {
		return l
	}
	return nil
}

// embeddedEditorLanguage builds an editor highlighter from the embedded
// language table. It gives the 109 OpenIDEA languages comment handling,
// indentation and a base syntax highlighter (via uiMode) even when the
// built-in lexer table has no entry for their extension.
func embeddedEditorLanguage(path string) *editor.Language {
	m := lang.Match(path)
	if m == nil {
		return nil
	}
	out := &editor.Language{
		Name:        m.Name,
		LineComment: m.LineComment,
		TabSize:     m.TabSize,
		HardTabs:    !m.InsertSpaces && m.TabSize > 0,
		Filenames:   nil,
		Extensions:  make([]string, 0, len(m.Extensions)),
	}
	for _, e := range m.Extensions {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		out.Extensions = append(out.Extensions, e)
	}
	for _, f := range m.Filenames {
		if f != "" && !strings.ContainsAny(f, "*?") {
			out.Filenames = append(out.Filenames, f)
		}
	}
	if len(m.BlockComment) >= 2 {
		out.BlockComment = [2]string{m.BlockComment[0], m.BlockComment[1]}
	}
	if base := builtinLanguageForMode(m.UIMode); base != nil {
		out.Tokenizer = base.Tokenizer
		out.Brackets = base.Brackets
		out.AutoClose = base.AutoClose
		out.WordChars = base.WordChars
		out.IncreaseIndent = base.IncreaseIndent
		out.DecreaseIndent = base.DecreaseIndent
		out.IndentScopes = base.IndentScopes
		out.Imports = base.Imports
		out.Interpreters = base.Interpreters
		if out.LineComment == "" {
			out.LineComment = base.LineComment
		}
		if out.BlockComment[0] == "" {
			out.BlockComment = base.BlockComment
		}
		if out.TabSize <= 0 {
			out.TabSize = base.TabSize
			out.HardTabs = base.HardTabs
		}
		out.Brackets = base.Brackets
		out.AutoClose = base.AutoClose
	}
	if out.TabSize <= 0 {
		out.TabSize = 4
	}
	return out
}

// languageForFile picks the editor language of a file: a JSON-configured
// custom language first, then the built-in highlighter, then a highlighter
// synthesized from the embedded OpenIDEA language table.
func languageForFile(path, text string) *editor.Language {
	if l := customLanguageFor(path); l != nil {
		return l
	}
	if l := editor.LanguageFor(path); l != nil {
		return l
	}
	if text != "" {
		if l := editor.LanguageForText(path, text); l != nil {
			return l
		}
	}
	return embeddedEditorLanguage(path)
}
