package docx

import (
	"bytes"
	"fmt"

	"github.com/HealisticEngineer/office/internal/ooxml"
)

// buildNumberingXML generates word/numbering.xml defining two list
// definitions used by Document.AddListItem: numId 1 (bullet) and numId 2
// (decimal), each with 9 indent levels.
func buildNumberingXML() []byte {
	var buf bytes.Buffer
	buf.WriteString(ooxml.XMLDeclaration)
	fmt.Fprintf(&buf, `<w:numbering xmlns:w="%s">`, nsW)

	writeAbstractNum(&buf, 0, "bullet", "\u2022")
	writeAbstractNum(&buf, 1, "decimal", "%1.")

	fmt.Fprintf(&buf, `<w:num w:numId="%d"><w:abstractNumId w:val="0"/></w:num>`, numIDBullet)
	fmt.Fprintf(&buf, `<w:num w:numId="%d"><w:abstractNumId w:val="1"/></w:num>`, numIDDecimal)

	buf.WriteString(`</w:numbering>`)
	return buf.Bytes()
}

func writeAbstractNum(buf *bytes.Buffer, abstractID int, numFmt, lvlText string) {
	fmt.Fprintf(buf, `<w:abstractNum w:abstractNumId="%d">`, abstractID)
	for lvl := 0; lvl < 9; lvl++ {
		indent := 720 * (lvl + 1)
		hanging := 360
		fmt.Fprintf(buf, `<w:lvl w:ilvl="%d">`+
			`<w:start w:val="1"/><w:numFmt w:val="%s"/><w:lvlText w:val=%q/><w:lvlJc w:val="left"/>`+
			`<w:pPr><w:ind w:left="%d" w:hanging="%d"/></w:pPr>`+
			`</w:lvl>`, lvl, numFmt, lvlText, indent, hanging)
	}
	buf.WriteString(`</w:abstractNum>`)
}
