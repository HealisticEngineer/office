// Package ooxml provides shared helpers for building Office Open XML (OOXML)
// packages - the ZIP-based container format shared by .docx, .pptx and .xlsx
// files. It implements only what is needed to CREATE new, well-formed
// packages from scratch; it does not read, edit or validate existing files.
package ooxml

import (
	"bytes"
	"encoding/xml"
)

// XMLDeclaration is the standard OOXML part header written at the top of
// every XML part in the package.
const XMLDeclaration = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"

// Marshal encodes v as XML and prefixes it with the standard OOXML XML
// declaration. It is a thin wrapper around encoding/xml.Marshal so callers
// don't have to remember to prepend the declaration by hand.
func Marshal(v any) ([]byte, error) {
	body, err := xml.Marshal(v)
	if err != nil {
		return nil, err
	}
	buf := bytes.NewBufferString(XMLDeclaration)
	buf.Write(body)
	return buf.Bytes(), nil
}

// EscapeText escapes s for safe inclusion as XML character data. Most
// document text is written via encoding/xml struct marshaling (which escapes
// automatically), but this is available for the rare cases where a part is
// assembled by hand.
func EscapeText(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}
