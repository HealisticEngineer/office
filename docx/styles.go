package docx

import (
	"bytes"
	"fmt"

	"github.com/HealisticEngineer/office/internal/ooxml"
)

// headingSizesPt gives the run font size (in points) used for Heading1-6,
// indexed 0..5.
var headingSizesPt = [6]int{28, 24, 20, 18, 16, 14}

// buildStylesXML generates word/styles.xml with a minimal but complete set
// of styles: Normal, Heading1-6 and ListParagraph.
func buildStylesXML() []byte {
	var buf bytes.Buffer
	buf.WriteString(ooxml.XMLDeclaration)
	fmt.Fprintf(&buf, `<w:styles xmlns:w="%s">`, nsW)

	buf.WriteString(`<w:docDefaults><w:rPrDefault><w:rPr>` +
		`<w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/>` +
		`<w:sz w:val="22"/><w:szCs w:val="22"/>` +
		`</w:rPr></w:rPrDefault></w:docDefaults>`)

	buf.WriteString(`<w:style w:type="paragraph" w:default="1" w:styleId="Normal">` +
		`<w:name w:val="Normal"/><w:qFormat/></w:style>`)

	for level := 1; level <= 6; level++ {
		sizeHalfPt := headingSizesPt[level-1] * 2
		fmt.Fprintf(&buf, `<w:style w:type="paragraph" w:styleId="Heading%d">`+
			`<w:name w:val="heading %d"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/>`+
			`<w:pPr><w:keepNext/><w:spacing w:before="240" w:after="60"/></w:pPr>`+
			`<w:rPr><w:b/><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr>`+
			`</w:style>`, level, level, sizeHalfPt, sizeHalfPt)
	}

	buf.WriteString(`<w:style w:type="paragraph" w:styleId="ListParagraph">` +
		`<w:name w:val="List Paragraph"/><w:basedOn w:val="Normal"/>` +
		`<w:pPr><w:contextualSpacing/></w:pPr></w:style>`)

	buf.WriteString(`</w:styles>`)
	return buf.Bytes()
}
