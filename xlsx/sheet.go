package xlsx

import (
	"bytes"
	"fmt"
	"sort"
)

// Sheet is a single worksheet within a workbook. Rows and columns are
// addressed 0-based via SetCell/Cell; MergeCells and SetColWidth also use
// 0-based indices.
type Sheet struct {
	wb        *Workbook
	name      string
	rows      map[int]map[int]*Cell
	colWidths map[int]float64
	merges    []mergeRange
}

type mergeRange struct {
	r1, c1, r2, c2 int
}

// SetColWidth sets the display width (in Excel's "characters" width unit)
// of the given 0-based column index.
func (s *Sheet) SetColWidth(col int, width float64) {
	s.colWidths[col] = width
}

// MergeCells merges the rectangular range from (row1,col1) to (row2,col2)
// (0-based, inclusive).
func (s *Sheet) MergeCells(row1, col1, row2, col2 int) {
	s.merges = append(s.merges, mergeRange{row1, col1, row2, col2})
}

// Cell returns the cell at the given 0-based row/column, creating an empty
// one if it doesn't exist yet.
func (s *Sheet) Cell(row, col int) *Cell {
	if s.rows[row] == nil {
		s.rows[row] = make(map[int]*Cell)
	}
	c := s.rows[row][col]
	if c == nil {
		c = &Cell{sheet: s}
		s.rows[row][col] = c
	}
	return c
}

// SetCell sets the value of the cell at the given 0-based row/column and
// returns it for further formatting. value may be a string, bool, any
// integer/float type, time.Time (written as an Excel date serial), or a
// Formula (written as a formula cell).
func (s *Sheet) SetCell(row, col int, value any) *Cell {
	c := s.Cell(row, col)
	c.setValue(value)
	return c
}

func (s *Sheet) buildSheetXML() []byte {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	fmt.Fprintf(&buf, `<worksheet xmlns="%s">`, nsMain)

	if len(s.colWidths) > 0 {
		buf.WriteString(`<cols>`)
		cols := make([]int, 0, len(s.colWidths))
		for c := range s.colWidths {
			cols = append(cols, c)
		}
		sort.Ints(cols)
		for _, c := range cols {
			fmt.Fprintf(&buf, `<col min="%d" max="%d" width="%g" customWidth="1"/>`, c+1, c+1, s.colWidths[c])
		}
		buf.WriteString(`</cols>`)
	}

	buf.WriteString(`<sheetData>`)
	rowKeys := sortedIntKeys(s.rows)
	for _, r := range rowKeys {
		fmt.Fprintf(&buf, `<row r="%d">`, r+1)
		cols := s.rows[r]
		colKeys := make([]int, 0, len(cols))
		for c := range cols {
			colKeys = append(colKeys, c)
		}
		sort.Ints(colKeys)
		for _, c := range colKeys {
			cols[c].writeXML(&buf, r, c)
		}
		buf.WriteString(`</row>`)
	}
	buf.WriteString(`</sheetData>`)

	if len(s.merges) > 0 {
		fmt.Fprintf(&buf, `<mergeCells count="%d">`, len(s.merges))
		for _, m := range s.merges {
			fmt.Fprintf(&buf, `<mergeCell ref="%s:%s"/>`, cellRef(m.r1, m.c1), cellRef(m.r2, m.c2))
		}
		buf.WriteString(`</mergeCells>`)
	}

	buf.WriteString(`</worksheet>`)
	return buf.Bytes()
}

// cellRef converts a 0-based (row, col) pair into an Excel cell reference
// such as "A1" or "AB12".
func cellRef(row, col int) string {
	return colName(col) + fmt.Sprintf("%d", row+1)
}

func colName(col int) string {
	col++ // switch to 1-based for the standard bijective base-26 algorithm
	var buf []byte
	for col > 0 {
		col--
		buf = append([]byte{byte('A' + col%26)}, buf...)
		col /= 26
	}
	return string(buf)
}
