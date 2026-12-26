//go:build !windows

package lsp

// expandShortPath is a no-op outside Windows: 8.3 short names are a Windows
// filesystem feature.
func expandShortPath(p string) string { return p }
