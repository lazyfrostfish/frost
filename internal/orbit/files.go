package orbit

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"orbit/internal/textenc"
)

// FileInfo is an opened text file.
type FileInfo struct {
	Path  string `json:"path"`
	Rel   string `json:"rel"`
	Name  string `json:"name"`
	Lang  string `json:"lang"`
	Text  string `json:"text"`
	Lines int    `json:"lines"`
	// Encoding is the detected file encoding used to decode Text and restore
	// it on save (UTF-8, UTF-8 with BOM, UTF-16 LE/BE, GBK, ...).
	Encoding string `json:"encoding,omitempty"`
	// Large marks files opened in read-only, unhighlighted mode so that a
	// 100 MB log or SQL dump still opens within the Phase 0 budget.
	Large bool `json:"large,omitempty"`
	// Size is the original byte length, even when Text is a read-only prefix.
	Size int64 `json:"-"`
}

const (
	// LargeFileThreshold is the size beyond which files open read-only and
	// skip syntax highlighting, LSP sync and git gutter computation.
	LargeFileThreshold = 8 << 20
	// PreviewBytes bounds the editor's read-only prefix.
	PreviewBytes = 16 << 20
	// MaxFileBytes is the hard cap for opening a text file in the editor.
	MaxFileBytes = 128 << 20
)

// ReadFile opens a text file from the project.
func (s *Service) ReadFile(path string) (FileInfo, error) {
	return s.readFile(path, MaxFileBytes)
}

// ReadEditorFile reads at most PreviewBytes for large read-only tabs.
// Callers that need the entire file for edits must use ReadFile instead.
func (s *Service) ReadEditorFile(path string) (FileInfo, error) {
	return s.readFile(path, PreviewBytes)
}

func (s *Service) readFile(path string, limit int64) (FileInfo, error) {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	st, err := os.Stat(path)
	if err != nil {
		return FileInfo{}, err
	}
	if st.IsDir() {
		return FileInfo{}, errors.New("path is a directory")
	}
	if st.Size() > MaxFileBytes {
		return FileInfo{}, errors.New("file is too large to open (over 128 MB)")
	}
	info := FileInfo{Path: path, Rel: relForRoot(root, path), Name: filepath.Base(path), Lang: languageOf(path), Size: st.Size()}
	if st.Size() > LargeFileThreshold {
		f, err := os.Open(path)
		if err != nil {
			return FileInfo{}, err
		}
		defer f.Close()
		n := min(st.Size(), limit)
		var text strings.Builder
		text.Grow(int(n))
		if _, err := io.CopyN(&text, f, n); err != nil {
			return FileInfo{}, err
		}
		if isBinaryString(text.String()) {
			return FileInfo{}, errors.New("binary files are not supported")
		}
		info.Text, info.Large, info.Encoding = text.String(), true, textenc.UTF8
		return info, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return FileInfo{}, err
	}
	if len(raw) > LargeFileThreshold {
		return FileInfo{}, errors.New("file grew during read, please reopen it")
	}
	text, enc, derr := textenc.Decode(raw)
	if derr != nil {
		if errors.Is(derr, textenc.ErrBinary) {
			return FileInfo{}, errors.New("binary files are not supported")
		}
		return FileInfo{}, derr
	}
	info.Text, info.Encoding, info.Lines = text, enc, countLines(text)
	info.Size = int64(len(raw))
	return info, nil
}

func isBinaryString(text string) bool {
	n := len(text)
	if n > 8192 {
		n = 8192
	}
	return strings.IndexByte(text[:n], 0) >= 0
}

// SaveFile writes UTF-8 text to path, invalidating working-tree caches.
func (s *Service) SaveFile(path, text string) error {
	return s.SaveFileEncoded(path, text, textenc.UTF8)
}

// SaveFileEncoded writes text using the given file encoding.
func (s *Service) SaveFileEncoded(path, text, enc string) error {
	data, err := textenc.Encode(text, enc)
	if err != nil {
		return err
	}
	err = os.WriteFile(path, data, 0o644)
	s.invalidateWorkingTreeCaches()
	return err
}
