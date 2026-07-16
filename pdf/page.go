package pdf

import (
	"bytes"
	"fmt"
)

// Page is a single page of a document, drawn to via an immediate-mode API:
// each Draw* call appends directly to the page's PDF content stream.
type Page struct {
	doc    *Document
	width  float64
	height float64

	content bytes.Buffer

	fontOrder []Font
	fontIndex map[Font]int // Font -> 1-based resource index (F1, F2, ...)

	images []*pdfImageData
}

func (p *Page) fontResourceName(f Font) string {
	if idx, ok := p.fontIndex[f]; ok {
		return fmt.Sprintf("F%d", idx)
	}
	idx := len(p.fontOrder) + 1
	p.fontOrder = append(p.fontOrder, f)
	p.fontIndex[f] = idx
	return fmt.Sprintf("F%d", idx)
}

// DrawText draws a single line of text with its baseline at (x, y), in
// points from the bottom-left corner of the page.
func (p *Page) DrawText(x, y float64, text string, font Font, sizePt float64) {
	fname := p.fontResourceName(font)
	fmt.Fprintf(&p.content, "BT /%s %s Tf %s %s Td (%s) Tj ET\n",
		fname, fmtNum(sizePt), fmtNum(x), fmtNum(y), escapePDFString(text))
}

// DrawParagraph draws word-wrapped text starting at (x, y) constrained to
// maxWidth points, with each line advancing down by leading points. It
// returns the y coordinate immediately below the last line drawn, so
// callers can continue placing content below it. Word-wrap uses an
// average-glyph-width estimate (see TextWidth) rather than exact per-glyph
// metrics.
func (p *Page) DrawParagraph(x, y, maxWidth, leading float64, text string, font Font, sizePt float64) float64 {
	words := splitWords(text)
	cy := y
	line := ""
	flush := func() {
		if line != "" {
			p.DrawText(x, cy, line, font, sizePt)
			cy -= leading
			line = ""
		}
	}
	for _, word := range words {
		candidate := word
		if line != "" {
			candidate = line + " " + word
		}
		if line != "" && TextWidth(candidate, font, sizePt) > maxWidth {
			flush()
			line = word
		} else {
			line = candidate
		}
	}
	flush()
	return cy
}

func splitWords(s string) []string {
	var words []string
	start := -1
	for i, r := range s {
		if r == ' ' || r == '\n' || r == '\t' {
			if start >= 0 {
				words = append(words, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		words = append(words, s[start:])
	}
	return words
}

// DrawRect draws a rectangle at (x, y) (bottom-left corner) with the given
// width/height. fillHex and/or strokeHex select 6-digit hex colors (no
// '#'); pass an empty string to skip fill or stroke respectively.
func (p *Page) DrawRect(x, y, w, h float64, fillHex, strokeHex string, lineWidth float64) {
	fmt.Fprintf(&p.content, "q %s %s %s %s re ", fmtNum(x), fmtNum(y), fmtNum(w), fmtNum(h))
	p.writeFillStrokeOp(fillHex, strokeHex, lineWidth)
}

// DrawLine draws a straight line from (x1, y1) to (x2, y2) in the given
// 6-digit hex color (no '#') and line width (points).
func (p *Page) DrawLine(x1, y1, x2, y2 float64, colorHex string, lineWidth float64) {
	r, g, b := hexToRGB(colorHex)
	fmt.Fprintf(&p.content, "q %s %s %s RG %s w %s %s m %s %s l S Q\n",
		fmtNum(r), fmtNum(g), fmtNum(b), fmtNum(lineWidth), fmtNum(x1), fmtNum(y1), fmtNum(x2), fmtNum(y2))
}

func (p *Page) writeFillStrokeOp(fillHex, strokeHex string, lineWidth float64) {
	if fillHex != "" {
		r, g, b := hexToRGB(fillHex)
		fmt.Fprintf(&p.content, "%s %s %s rg ", fmtNum(r), fmtNum(g), fmtNum(b))
	}
	if strokeHex != "" {
		r, g, b := hexToRGB(strokeHex)
		fmt.Fprintf(&p.content, "%s %s %s RG %s w ", fmtNum(r), fmtNum(g), fmtNum(b), fmtNum(lineWidth))
	}
	switch {
	case fillHex != "" && strokeHex != "":
		p.content.WriteString("B Q\n")
	case fillHex != "":
		p.content.WriteString("f Q\n")
	case strokeHex != "":
		p.content.WriteString("S Q\n")
	default:
		p.content.WriteString("n Q\n")
	}
}

// DrawImage embeds the given PNG or JPEG image data at (x, y) (bottom-left
// corner) scaled to (w, h) points.
func (p *Page) DrawImage(data []byte, x, y, w, h float64) error {
	img, err := decodePDFImage(data)
	if err != nil {
		return err
	}
	idx := len(p.images) + 1
	p.images = append(p.images, img)
	fmt.Fprintf(&p.content, "q %s 0 0 %s %s %s cm /Im%d Do Q\n", fmtNum(w), fmtNum(h), fmtNum(x), fmtNum(y), idx)
	return nil
}
