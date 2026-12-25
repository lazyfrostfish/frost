package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadText returns the contents of path as a string.
func ReadText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteText writes text to path, creating the file if needed and
// truncating it otherwise.
func WriteText(path, text string) error {
	return os.WriteFile(path, []byte(text), 0o644)
}

// CreateFile creates an empty file at path. It fails if path already
// exists.
func CreateFile(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

// CreateDir creates path and any missing parents.
func CreateDir(path string) error {
	return os.MkdirAll(path, 0o755)
}

// Rename moves oldPath to newPath.
func Rename(oldPath, newPath string) error {
	return os.Rename(oldPath, newPath)
}

// Delete removes path, recursively when it is a directory. It refuses
// obviously dangerous targets such as the current directory or a volume
// root.
func Delete(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("core.Delete: empty path")
	}
	clean := filepath.Clean(path)
	if clean == "." || clean == ".." || clean == string(filepath.Separator) ||
		(len(clean) == 3 && clean[1] == ':' && (clean[2] == '\\' || clean[2] == '/')) {
		return fmt.Errorf("core.Delete: refusing to delete %q", path)
	}
	return os.RemoveAll(path)
}

// Rel returns path relative to root using forward slashes. When no
// relative path can be formed it returns the slash-normalized path.
func Rel(root, path string) string {
	if root != "" {
		if ar, err := filepath.Abs(root); err == nil {
			root = ar
		}
	}
	if ap, err := filepath.Abs(path); err == nil {
		path = ap
	}
	r, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(r)
}

// IsGoFile reports whether name has the .go extension.
func IsGoFile(name string) bool {
	return strings.EqualFold(filepath.Ext(name), ".go")
}

var classifyImageExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".bmp": true,
	".webp": true, ".ico": true, ".svg": true, ".tif": true, ".tiff": true,
	".avif": true, ".heic": true,
}

var classifyTextExt = map[string]bool{
	".txt": true, ".text": true, ".log": true, ".toml": true, ".ini": true,
	".cfg": true, ".conf": true, ".xml": true, ".html": true, ".htm": true,
	".css": true, ".scss": true, ".less": true, ".js": true, ".jsx": true,
	".mjs": true, ".cjs": true, ".ts": true, ".tsx": true, ".py": true,
	".rb": true, ".rs": true, ".c": true, ".h": true, ".cc": true,
	".cpp": true, ".hpp": true, ".java": true, ".kt": true, ".cs": true,
	".php": true, ".sh": true, ".bash": true, ".zsh": true, ".fish": true,
	".ps1": true, ".bat": true, ".cmd": true, ".sql": true, ".csv": true,
	".tsv": true, ".env": true, ".properties": true, ".lua": true,
	".swift": true, ".vue": true, ".svelte": true, ".dart": true,
	".tex": true, ".proto": true, ".graphql": true,
	".gitignore": true, ".dockerignore": true, ".editorconfig": true,
	".gitattributes": true,
}

// Classify maps a file name to a broad content class used for icons:
// "go", "mod", "md", "json", "yaml", "text", "image" or "other".
func Classify(name string) string {
	b := strings.ToLower(filepath.Base(name))
	ext := filepath.Ext(b)

	switch {
	case ext == ".go":
		return "go"
	case b == "go.mod" || b == "go.sum" || b == "go.work" || b == "go.work.sum" || ext == ".mod":
		return "mod"
	case ext == ".md" || ext == ".markdown" || ext == ".mdx":
		return "md"
	case ext == ".json" || ext == ".jsonc":
		return "json"
	case ext == ".yaml" || ext == ".yml":
		return "yaml"
	case classifyImageExt[ext]:
		return "image"
	case classifyTextExt[ext]:
		return "text"
	}

	switch b {
	case "makefile", "dockerfile", "license", "licence", "notice",
		"readme", "changelog", "authors":
		return "text"
	}
	if strings.HasPrefix(b, "dockerfile.") || strings.HasPrefix(b, "readme.") {
		return "text"
	}
	return "other"
}
