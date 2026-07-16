package docx

import (
	"bytes"
	"fmt"
)

// Table is a grid of cells, each containing one or more paragraphs.
type Table struct {
	rows [][]*TableCell
	cols int
}

// TableCell holds the paragraphs displayed inside a single table cell.
type TableCell struct {
	paragraphs []*Paragraph
}

func newTable(rows, cols int) *Table {
	if rows < 0 {
		rows = 0
	}
	if cols < 0 {
		cols = 0
	}
	t := &Table{cols: cols}
	for r := 0; r < rows; r++ {
		row := make([]*TableCell, cols)
		for c := 0; c < cols; c++ {
			cell := &TableCell{}
			cell.paragraphs = append(cell.paragraphs, &Paragraph{})
			row[c] = cell
		}
		t.rows = append(t.rows, row)
	}
	return t
}

// Cell returns the cell at the given zero-based row/column, or nil if out of range.
func (t *Table) Cell(row, col int) *TableCell {
	if row < 0 || row >= len(t.rows) || col < 0 || col >= t.cols {
		return nil
	}
	return t.rows[row][col]
}

// SetText replaces the cell's content with a single paragraph containing the
// given text, and returns the run for further formatting.
func (c *TableCell) SetText(text string) *Run {
	p := &Paragraph{}
	r := p.AddText(text)
	c.paragraphs = []*Paragraph{p}
	return r
}

// AddParagraph appends a new paragraph to the cell and returns it.
func (c *TableCell) AddParagraph() *Paragraph {
	p := &Paragraph{}
	c.paragraphs = append(c.paragraphs, p)
	return p
}

func (t *Table) blockXML() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("<w:tbl>")
	buf.WriteString(`<w:tblPr><w:tblW w:w="0" w:type="auto"/>` +
		`<w:tblBorders>` +
		`<w:top w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:left w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:right w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:insideH w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:insideV w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`</w:tblBorders></w:tblPr>`)

	buf.WriteString("<w:tblGrid>")
	for c := 0; c < t.cols; c++ {
		buf.WriteString(`<w:gridCol w:w="2000"/>`)
	}
	buf.WriteString("</w:tblGrid>")

	for _, row := range t.rows {
		buf.WriteString("<w:tr>")
		for _, cell := range row {
			buf.WriteString(`<w:tc><w:tcPr><w:tcW w:w="2000" w:type="dxa"/></w:tcPr>`)
			paras := cell.paragraphs
			if len(paras) == 0 {
				paras = []*Paragraph{{}}
			}
			for _, p := range paras {
				pxml, err := p.blockXML()
				if err != nil {
					return nil, fmt.Errorf("docx: table cell paragraph: %w", err)
				}
				buf.Write(pxml)
			}
			buf.WriteString("</w:tc>")
		}
		buf.WriteString("</w:tr>")
	}

	buf.WriteString("</w:tbl>")
	return buf.Bytes(), nil
}
