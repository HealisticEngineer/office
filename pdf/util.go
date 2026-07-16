package pdf

import (
	"bytes"
	"strconv"
	"strings"
)

func fmtNum(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// escapePDFString escapes s for use inside a PDF literal string "(...)".
// Only Latin-1 (byte) characters are supported by the standard 14 fonts'
// built-in encodings; characters outside that range are replaced with '?'.
func escapePDFString(s string) string {
	var buf bytes.Buffer
	for _, r := range s {
		switch r {
		case '\\':
			buf.WriteString(`\\`)
		case '(':
			buf.WriteString(`\(`)
		case ')':
			buf.WriteString(`\)`)
		default:
			if r < 256 {
				buf.WriteByte(byte(r))
			} else {
				buf.WriteByte('?')
			}
		}
	}
	return buf.String()
}

// hexToRGB parses a 6-digit hex color string (no '#') into 0-1 float components.
func hexToRGB(hex string) (r, g, b float64) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return 0, 0, 0
	}
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return 0, 0, 0
	}
	r = float64((v>>16)&0xFF) / 255
	g = float64((v>>8)&0xFF) / 255
	b = float64(v&0xFF) / 255
	return r, g, b
}
