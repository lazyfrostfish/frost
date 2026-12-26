// Package textenc decodes and encodes editor buffers for the file encodings
// offered in the status bar (UTF-8/UTF-16 with BOMs, GBK/GB18030, Big5,
// Shift_JIS, ISO-8859-1 and Windows-1252).
package textenc

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// Encoding names shown in the status bar menu.
const (
	UTF8        = "UTF-8"
	UTF8BOM     = "UTF-8 with BOM"
	UTF16LE     = "UTF-16 LE"
	UTF16BE     = "UTF-16 BE"
	GBK         = "GBK"
	GB18030     = "GB18030"
	Big5        = "Big5"
	ISO88591    = "ISO-8859-1"
	ShiftJIS    = "Shift_JIS"
	Windows1252 = "Windows-1252"
)

// ErrBinary reports that the data is not decodable text (e.g. it contains NUL
// bytes outside a UTF-16 BOM-prefixed file).
var ErrBinary = errors.New("binary files are not supported")

// Supported reports whether enc is one of the supported encodings.
func Supported(enc string) bool {
	switch enc {
	case UTF8, UTF8BOM, UTF16LE, UTF16BE, GBK, GB18030, Big5, ISO88591, ShiftJIS, Windows1252:
		return true
	}
	return false
}

func hasPrefix(data []byte, prefix ...byte) bool {
	if len(data) < len(prefix) {
		return false
	}
	for i, b := range prefix {
		if data[i] != b {
			return false
		}
	}
	return true
}

// Decode turns raw file bytes into UTF-8 text and reports the detected
// encoding. BOMs are stripped from the returned text.
func Decode(raw []byte) (text string, enc string, err error) {
	if len(raw) == 0 {
		return "", UTF8, nil
	}
	if hasPrefix(raw, 0xEF, 0xBB, 0xBF) {
		body := raw[3:]
		if !utf8.Valid(body) {
			return "", "", ErrBinary
		}
		return string(body), UTF8BOM, nil
	}
	if hasPrefix(raw, 0xFF, 0xFE) {
		return decodeUTF16(raw[2:], unicode.LittleEndian, UTF16LE)
	}
	if hasPrefix(raw, 0xFE, 0xFF) {
		return decodeUTF16(raw[2:], unicode.BigEndian, UTF16BE)
	}
	// NUL bytes outside UTF-16 BOM files are treated as binary data.
	head := raw
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return "", "", ErrBinary
	}
	if utf8.Valid(raw) {
		return string(raw), UTF8, nil
	}
	if out, ok := tryDecode(raw, simplifiedchinese.GBK.NewDecoder()); ok {
		return out, GBK, nil
	}
	if out, ok := tryDecode(raw, simplifiedchinese.GB18030.NewDecoder()); ok {
		return out, GB18030, nil
	}
	if out, ok := tryDecode(raw, traditionalchinese.Big5.NewDecoder()); ok {
		return out, Big5, nil
	}
	if out, ok := tryDecode(raw, japanese.ShiftJIS.NewDecoder()); ok {
		return out, ShiftJIS, nil
	}
	if out, ok := tryDecode(raw, charmap.Windows1252.NewDecoder()); ok {
		return out, Windows1252, nil
	}
	if out, ok := tryDecode(raw, charmap.ISO8859_1.NewDecoder()); ok {
		return out, ISO88591, nil
	}
	return "", "", fmt.Errorf("unable to detect text encoding")
}

// DecodeAs decodes raw bytes with a specific encoding (used when the user
// explicitly picks an encoding for the file rather than relying on BOM or
// automatic detection). BOMs are stripped from the returned text.
func DecodeAs(raw []byte, enc string) (string, error) {
	switch enc {
	case UTF8, UTF8BOM:
		body := raw
		if hasPrefix(body, 0xEF, 0xBB, 0xBF) {
			body = body[3:]
		}
		if !utf8.Valid(body) {
			return "", fmt.Errorf("不是有效的 %s 数据", enc)
		}
		return string(body), nil
	case UTF16LE:
		body := raw
		if hasPrefix(body, 0xFF, 0xFE) {
			body = body[2:]
		}
		out, _, err := decodeUTF16(body, unicode.LittleEndian, UTF16LE)
		return out, err
	case UTF16BE:
		body := raw
		if hasPrefix(body, 0xFE, 0xFF) {
			body = body[2:]
		}
		out, _, err := decodeUTF16(body, unicode.BigEndian, UTF16BE)
		return out, err
	}
	var dec *encoding.Decoder
	switch enc {
	case GBK:
		dec = simplifiedchinese.GBK.NewDecoder()
	case GB18030:
		dec = simplifiedchinese.GB18030.NewDecoder()
	case Big5:
		dec = traditionalchinese.Big5.NewDecoder()
	case ISO88591:
		dec = charmap.ISO8859_1.NewDecoder()
	case ShiftJIS:
		dec = japanese.ShiftJIS.NewDecoder()
	case Windows1252:
		dec = charmap.Windows1252.NewDecoder()
	default:
		return "", fmt.Errorf("unsupported encoding %q", enc)
	}
	out, ok := tryDecode(raw, dec)
	if !ok {
		return "", fmt.Errorf("无法按 %s 解码", enc)
	}
	return out, nil
}

func decodeUTF16(body []byte, order unicode.Endianness, name string) (string, string, error) {
	if len(body)%2 != 0 {
		return "", "", ErrBinary
	}
	dec := unicode.UTF16(order, unicode.IgnoreBOM).NewDecoder()
	out, _, err := transform.Bytes(dec, body)
	if err != nil || !utf8.Valid(out) {
		return "", "", ErrBinary
	}
	if strings.ContainsRune(string(out), utf8.RuneError) {
		return "", "", ErrBinary
	}
	return string(out), name, nil
}

func tryDecode(raw []byte, dec *encoding.Decoder) (string, bool) {
	out, _, err := transform.Bytes(dec, raw)
	if err != nil || !utf8.Valid(out) {
		return "", false
	}
	if bytes.Contains(out, []byte(string(utf8.RuneError))) {
		return "", false
	}
	return string(out), true
}

// Encode converts UTF-8 text into the byte representation of enc. An
// unsupported encoding or an unrepresentable rune returns an error.
func Encode(text, enc string) ([]byte, error) {
	switch enc {
	case "", UTF8:
		return []byte(text), nil
	case UTF8BOM:
		out := make([]byte, 0, len(text)+3)
		out = append(out, 0xEF, 0xBB, 0xBF)
		return append(out, text...), nil
	}
	var e *encoding.Encoder
	switch enc {
	case UTF16LE:
		e = unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder()
	case UTF16BE:
		e = unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewEncoder()
	case GBK:
		e = simplifiedchinese.GBK.NewEncoder()
	case GB18030:
		e = simplifiedchinese.GB18030.NewEncoder()
	case Big5:
		e = traditionalchinese.Big5.NewEncoder()
	case ISO88591:
		e = charmap.ISO8859_1.NewEncoder()
	case ShiftJIS:
		e = japanese.ShiftJIS.NewEncoder()
	case Windows1252:
		e = charmap.Windows1252.NewEncoder()
	default:
		return nil, fmt.Errorf("unsupported encoding %q", enc)
	}
	out, _, err := transform.Bytes(e, []byte(text))
	if err != nil {
		return nil, fmt.Errorf("不能以 %s 编码保存（包含无法表示的字符）", enc)
	}
	return out, nil
}
