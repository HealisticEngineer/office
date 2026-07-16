package docx

import (
	"bytes"
	"fmt"
)

// Numbering definition ids used by AddListItem; see numbering.go.
const (
	numIDBullet  = 1
	numIDDecimal = 2
)

// Alignment is a paragraph horizontal alignment.
type Alignment string

// Supported paragraph alignments.
const (
	AlignLeft    Alignment = "left"
	AlignCenter  Alignment = "center"
	AlignRight   Alignment = "right"
	AlignJustify Alignment = "both"
)

// Paragraph is a single paragraph of a document body, made up of one or more
// runs of text (and/or an image).
type Paragraph struct {
	runs      []*Run
	alignment Alignment
	style     string
	numID     int
	ilvl      int
}

// SetAlignment sets the paragraph's horizontal alignment.
func (p *Paragraph) SetAlignment(a Alignment) *Paragraph {
	p.alignment = a
	return p
}

// SetStyle sets the paragraph style id (e.g. "Heading1", "ListParagraph").
// Most callers should use Document.AddHeading / AddListItem instead of
// setting this directly.
func (p *Paragraph) SetStyle(styleID string) *Paragraph {
	p.style = styleID
	return p
}

// AddText appends a new run with the given text and returns it for further
// formatting (Bold, Italic, Size, ...).
func (p *Paragraph) AddText(text string) *Run {
	r := &Run{text: text}
	p.runs = append(p.runs, r)
	return r
}

// runImage holds the resolved placement info for an image embedded in a run.
type runImage struct {
	imageIndex int // index into Document.images
	relID      string
	widthEMU   int64
	heightEMU  int64
	id         int
}

// Run is a contiguous span of text within a paragraph sharing the same
// formatting.
type Run struct {
	text      string
	image     *runImage
	bold      bool
	italic    bool
	underline bool
	fontName  string
	sizePt    float64
	colorHex  string
}

// Bold makes the run bold.
func (r *Run) Bold() *Run { r.bold = true; return r }

// Italic makes the run italic.
func (r *Run) Italic() *Run { r.italic = true; return r }

// Underline underlines the run.
func (r *Run) Underline() *Run { r.underline = true; return r }

// Font sets the run's font family name.
func (r *Run) Font(name string) *Run { r.fontName = name; return r }

// Size sets the run's font size in points.
func (r *Run) Size(pt float64) *Run { r.sizePt = pt; return r }

// Color sets the run's text color as a 6-digit hex string (no '#'), e.g. "FF0000".
func (r *Run) Color(hex string) *Run { r.colorHex = hex; return r }

func (p *Paragraph) blockXML() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("<w:p>")

	if p.alignment != "" || p.style != "" || p.numID != 0 {
		buf.WriteString("<w:pPr>")
		if p.style != "" {
			fmt.Fprintf(&buf, `<w:pStyle w:val=%q/>`, p.style)
		}
		if p.numID != 0 {
			fmt.Fprintf(&buf, `<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, p.ilvl, p.numID)
		}
		if p.alignment != "" {
			fmt.Fprintf(&buf, `<w:jc w:val=%q/>`, string(p.alignment))
		}
		buf.WriteString("</w:pPr>")
	}

	for _, r := range p.runs {
		if err := r.writeXML(&buf); err != nil {
			return nil, err
		}
	}

	buf.WriteString("</w:p>")
	return buf.Bytes(), nil
}

func (r *Run) writeXML(buf *bytes.Buffer) error {
	buf.WriteString("<w:r>")
	if r.bold || r.italic || r.underline || r.fontName != "" || r.sizePt > 0 || r.colorHex != "" {
		buf.WriteString("<w:rPr>")
		if r.bold {
			buf.WriteString("<w:b/>")
		}
		if r.italic {
			buf.WriteString("<w:i/>")
		}
		if r.underline {
			buf.WriteString(`<w:u w:val="single"/>`)
		}
		if r.fontName != "" {
			fmt.Fprintf(buf, `<w:rFonts w:ascii=%q w:hAnsi=%q w:cs=%q/>`, r.fontName, r.fontName, r.fontName)
		}
		if r.sizePt > 0 {
			fmt.Fprintf(buf, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, int(r.sizePt*2), int(r.sizePt*2))
		}
		if r.colorHex != "" {
			fmt.Fprintf(buf, `<w:color w:val=%q/>`, r.colorHex)
		}
		buf.WriteString("</w:rPr>")
	}

	if r.image != nil {
		writeDrawingXML(buf, r.image)
	} else {
		buf.WriteString(`<w:t xml:space="preserve">`)
		buf.WriteString(escapeXMLText(r.text))
		buf.WriteString(`</w:t>`)
	}

	buf.WriteString("</w:r>")
	return nil
}

func writeDrawingXML(buf *bytes.Buffer, img *runImage) {
	fmt.Fprintf(buf, `<w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0">`+
		`<wp:extent cx="%d" cy="%d"/><wp:effectExtent l="0" t="0" r="0" b="0"/>`+
		`<wp:docPr id="%d" name="Picture %d"/>`+
		`<wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></wp:cNvGraphicFramePr>`+
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">`+
		`<pic:pic><pic:nvPicPr><pic:cNvPr id="%d" name="Picture %d"/><pic:cNvPicPr/></pic:nvPicPr>`+
		`<pic:blipFill><a:blip r:embed=%q/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`+
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>`+
		`</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing>`,
		img.widthEMU, img.heightEMU, img.id, img.id, img.id, img.id, img.relID, img.widthEMU, img.heightEMU)
}

func escapeXMLText(s string) string {
	var buf bytes.Buffer
	for _, r := range s {
		switch r {
		case '&':
			buf.WriteString("&amp;")
		case '<':
			buf.WriteString("&lt;")
		case '>':
			buf.WriteString("&gt;")
		default:
			buf.WriteRune(r)
		}
	}
	return buf.String()
}
