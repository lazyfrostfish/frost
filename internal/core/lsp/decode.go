package lsp

import (
	"bufio"
	"io"
)

// jsonDecoder reads LSP's Content-Length framed JSON messages from a stream.
type jsonDecoder struct {
	r *bufio.Reader
}

func newJSONDecoder(r io.Reader) *jsonDecoder {
	return &jsonDecoder{r: bufio.NewReaderSize(r, 64*1024)}
}

// nextFrame blocks until one complete JSON message has been read.
func (d *jsonDecoder) nextFrame() ([]byte, error) {
	// Read headers until the blank line.
	var contentLength int
	for {
		line, err := d.r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = trimCRLF(line)
		if line == "" {
			break // end of headers
		}
		if n, ok := parseContentLength(line); ok {
			contentLength = n
		}
	}
	if contentLength <= 0 {
		return nil, io.ErrUnexpectedEOF
	}
	buf := make([]byte, contentLength)
	if _, err := io.ReadFull(d.r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func trimCRLF(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

func parseContentLength(line string) (int, bool) {
	const prefix = "Content-Length:"
	if len(line) < len(prefix) || !equalFoldASCII(line[:len(prefix)], prefix) {
		return 0, false
	}
	n := 0
	for _, c := range line[len(prefix):] {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		} else if c != ' ' && c != '\t' {
			return 0, false
		}
	}
	return n, n > 0
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 32
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}
