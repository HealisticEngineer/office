package pptx

import (
	"bytes"
	"fmt"
)

// TextBox is a shape containing one or more paragraphs of text.
type TextBox struct {
	x, y, w, h int64
	paragraphs []*TextParagraph
}

// AddParagraph appends a new paragraph to the text box and returns it.
func (tb *TextBox) AddParagraph() *TextParagraph {
	p := &TextParagraph{}
	tb.paragraphs = append(tb.paragraphs, p)
	return p
}

// TextAlign is a paragraph horizontal alignment.
type TextAlign string

// Supported paragraph alignments.
const (
	TextAlignLeft    TextAlign = "l"
	TextAlignCenter  TextAlign = "ctr"
	TextAlignRight   TextAlign = "r"
	TextAlignJustify TextAlign = "just"
)

// TextParagraph is a single paragraph within a TextBox.
type TextParagraph struct {
	runs   []*TextRun
	align  TextAlign
	bullet bool
	level  int
}

// SetAlignment sets the paragraph's horizontal alignment.
func (p *TextParagraph) SetAlignment(a TextAlign) *TextParagraph {
	p.align = a
	return p
}

// SetBullet marks the paragraph as a bulleted list item at the given indent
// level (0-based).
func (p *TextParagraph) SetBullet(level int) *TextParagraph {
	p.bullet = true
	if level < 0 {
		level = 0
	}
	p.level = level
	return p
}

// AddText appends a new run with the given text and returns it for further
// formatting (Bold, Italic, Size, Color).
func (p *TextParagraph) AddText(text string) *TextRun {
	r := &TextRun{text: text}
	p.runs = append(p.runs, r)
	return r
}

// TextRun is a contiguous span of text within a paragraph sharing the same formatting.
type TextRun struct {
	text     string
	bold     bool
	italic   bool
	sizePt   float64
	colorHex string
}

// Bold makes the run bold.
func (r *TextRun) Bold() *TextRun { r.bold = true; return r }

// Italic makes the run italic.
func (r *TextRun) Italic() *TextRun { r.italic = true; return r }

// Size sets the run's font size in points.
func (r *TextRun) Size(pt float64) *TextRun { r.sizePt = pt; return r }

// Color sets the run's text color as a 6-digit hex string (no '#'), e.g. "FF0000".
func (r *TextRun) Color(hex string) *TextRun { r.colorHex = hex; return r }

func (tb *TextBox) shapeXML(id int) ([]byte, error) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="TextBox %d"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>`+
		`<p:txBody><a:bodyPr wrap="square"><a:spAutoFit/></a:bodyPr><a:lstStyle/>`,
		id, id, tb.x, tb.y, tb.w, tb.h)

	if len(tb.paragraphs) == 0 {
		buf.WriteString(`<a:p/>`)
	}
	for _, p := range tb.paragraphs {
		p.writeXML(&buf)
	}

	buf.WriteString(`</p:txBody></p:sp>`)
	return buf.Bytes(), nil
}

func (p *TextParagraph) writeXML(buf *bytes.Buffer) {
	buf.WriteString(`<a:p>`)
	if p.align != "" || p.bullet {
		buf.WriteString(`<a:pPr`)
		if p.align != "" {
			fmt.Fprintf(buf, ` algn="%s"`, p.align)
		}
		if p.bullet {
			fmt.Fprintf(buf, ` marL="%d" indent="-228600"`, 228600*(p.level+1))
		}
		buf.WriteString(`>`)
		if p.bullet {
			buf.WriteString(`<a:buFont typeface="Arial"/><a:buChar char="&#8226;"/>`)
		} else {
			buf.WriteString(`<a:buNone/>`)
		}
		buf.WriteString(`</a:pPr>`)
	}
	for _, r := range p.runs {
		r.writeXML(buf)
	}
	buf.WriteString(`</a:p>`)
}

func (r *TextRun) writeXML(buf *bytes.Buffer) {
	buf.WriteString(`<a:r><a:rPr lang="en-US" dirty="0"`)
	if r.bold {
		buf.WriteString(` b="1"`)
	}
	if r.italic {
		buf.WriteString(` i="1"`)
	}
	if r.sizePt > 0 {
		fmt.Fprintf(buf, ` sz="%d"`, int(r.sizePt*100))
	}
	if r.colorHex == "" {
		buf.WriteString(`/>`)
	} else {
		fmt.Fprintf(buf, `><a:solidFill><a:srgbClr val="%s"/></a:solidFill></a:rPr>`, r.colorHex)
	}
	buf.WriteString(`<a:t>`)
	buf.WriteString(escapeXMLText(r.text))
	buf.WriteString(`</a:t></a:r>`)
}

func escapeXMLText(s string) string {
	var buf bytes.Buffer
	for _, ru := range s {
		switch ru {
		case '&':
			buf.WriteString("&amp;")
		case '<':
			buf.WriteString("&lt;")
		case '>':
			buf.WriteString("&gt;")
		default:
			buf.WriteRune(ru)
		}
	}
	return buf.String()
}
