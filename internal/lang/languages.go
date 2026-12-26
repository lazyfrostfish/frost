// Package lang embeds the language metadata Orbit shares between its
// backend and UI: names, extensions, filenames, comment syntax, indentation
// and the language servers each language can use. The table mirrors the
// open-source OpenIDEA language definitions (languages/*.toml).
package lang

import (
	"embed"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed languages.json
var fs embed.FS

// Server describes one language server a language may use.
type Server struct {
	Name     string   `json:"name"`
	Command  string   `json:"command"`
	Args     []string `json:"args"`
	Install  string   `json:"install"`
	Fallback bool     `json:"fallback"`
}

// Language is one entry of the embedded language table.
type Language struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Extensions   []string `json:"extensions"`
	Filenames    []string `json:"filenames"`
	LineComment  string   `json:"lineComment"`
	BlockComment []string `json:"blockComment"`
	TabSize      int      `json:"tabSize"`
	InsertSpaces bool     `json:"insertSpaces"`
	UIMode       string   `json:"uiMode"`
	Servers      []Server `json:"servers"`
}

var (
	once   sync.Once
	langs  []Language
	byID   map[string]*Language
	byExt  map[string]*Language
	byName map[string]*Language
	byFile map[string]*Language
)

func load() {
	once.Do(func() {
		data, err := fs.ReadFile("languages.json")
		if err != nil {
			return
		}
		if err := json.Unmarshal(data, &langs); err != nil {
			return
		}
		byID = map[string]*Language{}
		byExt = map[string]*Language{}
		byName = map[string]*Language{}
		byFile = map[string]*Language{}
		for i := range langs {
			l := &langs[i]
			if l.ID == "" {
				continue
			}
			byID[strings.ToLower(l.ID)] = l
			if l.Name != "" {
				byName[strings.ToLower(l.Name)] = l
			}
			for _, e := range l.Extensions {
				e = strings.ToLower(strings.TrimPrefix(e, "."))
				if e != "" {
					if _, ok := byExt[e]; !ok {
						byExt[e] = l
					}
				}
			}
			for _, f := range l.Filenames {
				f = strings.ToLower(f)
				if f != "" && !strings.ContainsAny(f, "*?") {
					if _, ok := byFile[f]; !ok {
						byFile[f] = l
					}
				}
			}
		}
	})
}

// Languages returns every embedded language definition in table order.
func Languages() []Language {
	load()
	out := make([]Language, len(langs))
	copy(out, langs)
	return out
}

// ByID returns the language with the given id (case-insensitive).
func ByID(id string) *Language {
	load()
	return byID[strings.ToLower(strings.TrimSpace(id))]
}

// Match returns the language definition for a file name or path, matching
// filenames and filename patterns first, then extensions.
func Match(path string) *Language {
	load()
	if len(langs) == 0 {
		return nil
	}
	base := strings.ToLower(filepath.Base(path))
	if l, ok := byFile[base]; ok {
		return l
	}
	// filename patterns such as Dockerfile.*, *.Dockerfile, .env.*
	for i := range langs {
		for _, pat := range langs[i].Filenames {
			if !strings.ContainsAny(pat, "*?") {
				continue
			}
			if ok, _ := filepath.Match(strings.ToLower(pat), base); ok {
				return &langs[i]
			}
		}
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(base), "."))
	if ext != "" {
		if l, ok := byExt[ext]; ok {
			return l
		}
	}
	return nil
}

// DisplayName is the user-visible language name for a file: the embedded
// language's name, or Plain Text.
func DisplayName(path string) string {
	if l := Match(path); l != nil && l.Name != "" {
		return l.Name
	}
	return "Plain Text"
}

// ServerFor returns the preferred server for a language id or display name.
func ServerFor(idOrName string) (*Server, *Language) {
	load()
	l := ByID(idOrName)
	if l == nil {
		l = byName[strings.ToLower(strings.TrimSpace(idOrName))]
	}
	if l == nil {
		return nil, nil
	}
	for i := range l.Servers {
		if l.Servers[i].Command != "" {
			return &l.Servers[i], l
		}
	}
	return nil, l
}

// LanguageForExtension returns the language for a bare extension (".go" or
// "go").
func LanguageForExtension(ext string) *Language {
	load()
	return byExt[strings.ToLower(strings.TrimPrefix(ext, "."))]
}

// HasServer reports whether the language with this id/name has a server.
func HasServer(idOrName string) bool {
	s, _ := ServerFor(idOrName)
	return s != nil
}

// ServerCommands lists the language server commands referenced by the table,
// in first-seen order, with the language that introduced them.
type ServerEntry struct {
	Command string
	Name    string
	Install string
	Lang    string
	LangID  string
	Args    []string
}

// ServerCatalog returns every distinct server command in the table.
func ServerCatalog() []ServerEntry {
	load()
	seen := map[string]bool{}
	var out []ServerEntry
	for i := range langs {
		for _, s := range langs[i].Servers {
			if s.Command == "" || seen[s.Command] {
				continue
			}
			seen[s.Command] = true
			out = append(out, ServerEntry{Command: s.Command, Name: s.Name, Install: s.Install, Lang: langs[i].Name, LangID: langs[i].ID, Args: s.Args})
		}
	}
	return out
}

// ServerCommandsFor returns every server command a language can use, in the
// definition's order (preferred first).
func ServerCommandsFor(idOrName string) []ServerEntry {
	load()
	l := ByID(idOrName)
	if l == nil {
		l = byName[strings.ToLower(strings.TrimSpace(idOrName))]
	}
	if l == nil {
		return nil
	}
	out := make([]ServerEntry, 0, len(l.Servers))
	for _, s := range l.Servers {
		if s.Command == "" {
			continue
		}
		out = append(out, ServerEntry{Command: s.Command, Name: s.Name, Install: s.Install, Lang: l.Name, LangID: l.ID, Args: s.Args})
	}
	return out
}

// Label maps a display name or id to a friendly language label.
func Label(idOrName string) string {
	load()
	if l := ByID(idOrName); l != nil && l.Name != "" {
		return l.Name
	}
	if l, ok := byName[strings.ToLower(strings.TrimSpace(idOrName))]; ok && l.Name != "" {
		return l.Name
	}
	return idOrName
}

// LanguageByName returns the id of the language whose display name matches
// name (case-insensitive), or "" when none does.
func LanguageByName(name string) string {
	load()
	name = strings.ToLower(strings.TrimSpace(name))
	if l, ok := byName[name]; ok {
		return l.ID
	}
	for i := range langs {
		if strings.ToLower(langs[i].UIMode) == name {
			return langs[i].ID
		}
		// Accept the id with spaces instead of dots/dashes, as "Go Module".
		alt := strings.ReplaceAll(langs[i].ID, ".", " ")
		if alt == name {
			return langs[i].ID
		}
	}
	return ""
}

// LanguagesWithServers lists language ids that have at least one server,
// in table order.
func LanguagesWithServers() []string {
	load()
	var out []string
	seen := map[string]bool{}
	for i := range langs {
		id := langs[i].ID
		if seen[id] {
			continue
		}
		for _, s := range langs[i].Servers {
			if s.Command != "" {
				seen[id] = true
				out = append(out, id)
				break
			}
		}
	}
	return out
}
