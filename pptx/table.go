package pptx

import (
	"bytes"
	"fmt"
)

// Table is a DrawingML table shape: a grid of cells, each containing text.
type Table struct {
	x, y, w, h int64
	rows       [][]*TableCell
	cols       int
}

// TableCell holds the text displayed inside a single table cell.
type TableCell struct {
	text     string
	bold     bool
	colorHex string
}

// SetText sets the cell's text content and returns the cell for chaining.
func (c *TableCell) SetText(text string) *TableCell {
	c.text = text
	return c
}

// Bold makes the cell's text bold.
func (c *TableCell) Bold() *TableCell {
	c.bold = true
	return c
}

func newTable(rows, cols int, x, y, w, h int64) *Table {
	if rows < 0 {
		rows = 0
	}
	if cols < 0 {
		cols = 0
	}
	t := &Table{x: x, y: y, w: w, h: h, cols: cols}
	for r := 0; r < rows; r++ {
		row := make([]*TableCell, cols)
		for c := 0; c < cols; c++ {
			row[c] = &TableCell{}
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

func (t *Table) shapeXML(id int) ([]byte, error) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, `<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="%d" name="Table %d"/>`+
		`<p:cNvGraphicFramePr><a:graphicFrameLocks noGrp="1"/></p:cNvGraphicFramePr><p:nvPr/></p:nvGraphicFramePr>`+
		`<p:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></p:xfrm>`+
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table">`+
		`<a:tbl><a:tblPr firstRow="1" bandRow="1"/>`,
		id, id, t.x, t.y, t.w, t.h)

	buf.WriteString(`<a:tblGrid>`)
	colWidth := int64(0)
	if t.cols > 0 {
		colWidth = t.w / int64(t.cols)
	}
	for c := 0; c < t.cols; c++ {
		fmt.Fprintf(&buf, `<a:gridCol w="%d"/>`, colWidth)
	}
	buf.WriteString(`</a:tblGrid>`)

	rowHeight := int64(0)
	if len(t.rows) > 0 {
		rowHeight = t.h / int64(len(t.rows))
	}
	for _, row := range t.rows {
		fmt.Fprintf(&buf, `<a:tr h="%d">`, rowHeight)
		for _, cell := range row {
			buf.WriteString(`<a:tc><a:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang="en-US" dirty="0"`)
			if cell.bold {
				buf.WriteString(` b="1"`)
			}
			if cell.colorHex == "" {
				buf.WriteString(`/>`)
			} else {
				fmt.Fprintf(&buf, `><a:solidFill><a:srgbClr val="%s"/></a:solidFill></a:rPr>`, cell.colorHex)
			}
			buf.WriteString(`<a:t>`)
			buf.WriteString(escapeXMLText(cell.text))
			buf.WriteString(`</a:t></a:r></a:p></a:txBody><a:tcPr/></a:tc>`)
		}
		buf.WriteString(`</a:tr>`)
	}

	buf.WriteString(`</a:tbl></a:graphicData></a:graphic></p:graphicFrame>`)
	return buf.Bytes(), nil
}
