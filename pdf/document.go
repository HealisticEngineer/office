// Package pdf creates new PDF documents from scratch using a low-level,
// from-scratch PDF object writer (no third-party PDF library). It supports
// basic text (via the 14 standard PDF base fonts), vector shapes, and
// embedded PNG/JPEG images - it does not read, edit, or extract content
// (text/tables/layout) from existing PDFs.
package pdf

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

// Common page sizes, in points (1/72 inch).
const (
	LetterWidth  = 612.0
	LetterHeight = 792.0
	A4Width      = 595.28
	A4Height     = 841.89
)

// Document is an in-memory representation of a PDF document being built.
// Create one with New, add pages, then call Save or WriteTo.
type Document struct {
	pages []*Page
}

// New creates an empty document.
func New() *Document {
	return &Document{}
}

// AddPage appends a new, empty page of the given size (in points) and
// returns it for further configuration (drawing text, shapes, images).
func (d *Document) AddPage(widthPt, heightPt float64) *Page {
	p := &Page{doc: d, width: widthPt, height: heightPt, fontIndex: make(map[Font]int)}
	d.pages = append(d.pages, p)
	return p
}

// Save writes the document to the named file.
func (d *Document) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = d.WriteTo(f)
	return err
}

// WriteTo writes the document as a PDF stream to w.
func (d *Document) WriteTo(w io.Writer) (int64, error) {
	n := len(d.pages)

	objNum := 1
	catalogNum := objNum
	objNum++
	pagesNum := objNum
	objNum++

	pageNums := make([]int, n)
	for i := range pageNums {
		pageNums[i] = objNum
		objNum++
	}
	contentNums := make([]int, n)
	for i := range contentNums {
		contentNums[i] = objNum
		objNum++
	}

	var fontOrder []Font
	fontSeen := make(map[Font]bool)
	for _, p := range d.pages {
		for _, f := range p.fontOrder {
			if !fontSeen[f] {
				fontSeen[f] = true
				fontOrder = append(fontOrder, f)
			}
		}
	}
	fontNums := make(map[Font]int, len(fontOrder))
	for _, f := range fontOrder {
		fontNums[f] = objNum
		objNum++
	}

	imgNums := make([][]int, n)
	for i, p := range d.pages {
		imgNums[i] = make([]int, len(p.images))
		for j := range p.images {
			imgNums[i][j] = objNum
			objNum++
		}
	}

	totalObjs := objNum - 1
	objects := make([][]byte, totalObjs+1) // 1-indexed; index 0 unused

	objects[catalogNum] = []byte(fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R >>", pagesNum))

	var kids bytes.Buffer
	for _, pn := range pageNums {
		fmt.Fprintf(&kids, "%d 0 R ", pn)
	}
	objects[pagesNum] = []byte(fmt.Sprintf("<< /Type /Pages /Kids [ %s] /Count %d >>", kids.String(), n))

	for _, f := range fontOrder {
		objects[fontNums[f]] = []byte(fmt.Sprintf("<< /Type /Font /Subtype /Type1 /BaseFont /%s >>", f))
	}

	for i, p := range d.pages {
		var fontRes bytes.Buffer
		for j, f := range p.fontOrder {
			fmt.Fprintf(&fontRes, "/F%d %d 0 R ", j+1, fontNums[f])
		}
		var xobjRes bytes.Buffer
		for j := range p.images {
			fmt.Fprintf(&xobjRes, "/Im%d %d 0 R ", j+1, imgNums[i][j])
		}
		resDict := fmt.Sprintf("<< /Font << %s>> /XObject << %s>> /ProcSet [/PDF /Text /ImageC /ImageB] >>",
			fontRes.String(), xobjRes.String())
		objects[pageNums[i]] = []byte(fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %s %s] /Resources %s /Contents %d 0 R >>",
			pagesNum, fmtNum(p.width), fmtNum(p.height), resDict, contentNums[i]))

		content := p.content.Bytes()
		objects[contentNums[i]] = append(
			[]byte(fmt.Sprintf("<< /Length %d >>\nstream\n", len(content))),
			append(content, []byte("\nendstream")...)...,
		)

		for j, img := range p.images {
			header := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /%s /BitsPerComponent %d /Filter /%s /Length %d >>\nstream\n",
				img.width, img.height, img.colorSpace, img.bitsPerComponent, img.filter, len(img.data))
			objects[imgNums[i][j]] = append([]byte(header), append(append([]byte{}, img.data...), []byte("\nendstream")...)...)
		}
	}

	var out bytes.Buffer
	out.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")

	offsets := make([]int, totalObjs+1)
	for num := 1; num <= totalObjs; num++ {
		offsets[num] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n", num)
		out.Write(objects[num])
		out.WriteString("\nendobj\n")
	}

	xrefOffset := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", totalObjs+1)
	out.WriteString("0000000000 65535 f \n")
	for num := 1; num <= totalObjs; num++ {
		fmt.Fprintf(&out, "%010d %05d n \n", offsets[num], 0)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF", totalObjs+1, catalogNum, xrefOffset)

	written, err := w.Write(out.Bytes())
	return int64(written), err
}
