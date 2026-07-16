package xlsx

import (
	"bytes"
	"fmt"
	"strconv"
	"time"
)

// Formula marks a cell value as a formula string (without the leading '='),
// e.g. xlsx.Formula("SUM(A1:A10)"). Formulas are written as-is; this package
// does not evaluate them, so Excel/LibreOffice will compute the result on
// first open.
type Formula string

// Alignment is a cell horizontal alignment.
type Alignment string

// Supported cell alignments.
const (
	AlignLeft   Alignment = "left"
	AlignCenter Alignment = "center"
	AlignRight  Alignment = "right"
)

type cellKind int

const (
	kindEmpty cellKind = iota
	kindString
	kindNumber
	kindBool
	kindFormula
	kindDate
)

// Cell is a single worksheet cell: a value plus optional formatting.
type Cell struct {
	sheet *Sheet

	kind    cellKind
	strVal  string
	numVal  float64
	boolVal bool
	formula string

	bold      bool
	italic    bool
	fontColor string
	bgColor   string
	numFmt    string
	align     Alignment
}

// Bold makes the cell's text bold.
func (c *Cell) Bold() *Cell { c.bold = true; return c }

// Italic makes the cell's text italic.
func (c *Cell) Italic() *Cell { c.italic = true; return c }

// Color sets the cell's font color as a 6-digit hex string (no '#').
func (c *Cell) Color(hex string) *Cell { c.fontColor = hex; return c }

// Background sets the cell's fill color as a 6-digit hex string (no '#').
func (c *Cell) Background(hex string) *Cell { c.bgColor = hex; return c }

// NumberFormat sets a custom Excel number format code, e.g. "0.00" or "yyyy-mm-dd".
func (c *Cell) NumberFormat(formatCode string) *Cell { c.numFmt = formatCode; return c }

// Align sets the cell's horizontal alignment.
func (c *Cell) Align(a Alignment) *Cell { c.align = a; return c }

func (c *Cell) setValue(value any) {
	switch v := value.(type) {
	case string:
		c.kind, c.strVal = kindString, v
	case bool:
		c.kind, c.boolVal = kindBool, v
	case Formula:
		c.kind, c.formula = kindFormula, string(v)
	case time.Time:
		c.kind, c.numVal = kindDate, excelSerial(v)
		if c.numFmt == "" {
			c.numFmt = "yyyy-mm-dd"
		}
	case int:
		c.kind, c.numVal = kindNumber, float64(v)
	case int8:
		c.kind, c.numVal = kindNumber, float64(v)
	case int16:
		c.kind, c.numVal = kindNumber, float64(v)
	case int32:
		c.kind, c.numVal = kindNumber, float64(v)
	case int64:
		c.kind, c.numVal = kindNumber, float64(v)
	case uint:
		c.kind, c.numVal = kindNumber, float64(v)
	case uint8:
		c.kind, c.numVal = kindNumber, float64(v)
	case uint16:
		c.kind, c.numVal = kindNumber, float64(v)
	case uint32:
		c.kind, c.numVal = kindNumber, float64(v)
	case uint64:
		c.kind, c.numVal = kindNumber, float64(v)
	case float32:
		c.kind, c.numVal = kindNumber, float64(v)
	case float64:
		c.kind, c.numVal = kindNumber, v
	default:
		c.kind, c.strVal = kindString, fmt.Sprintf("%v", v)
	}
}

// excelSerial converts t to an Excel date serial number (days since the
// 1899-12-30 epoch, matching Excel/LibreOffice's date system including its
// intentional 1900 leap-year bug compatibility).
func excelSerial(t time.Time) float64 {
	epoch := time.Date(1899, time.December, 30, 0, 0, 0, 0, time.UTC)
	return t.UTC().Sub(epoch).Hours() / 24
}

func (c *Cell) writeXML(buf *bytes.Buffer, row, col int) {
	styleIdx := c.sheet.wb.styles.resolve(c)
	ref := cellRef(row, col)

	if c.kind == kindEmpty {
		if styleIdx != 0 {
			fmt.Fprintf(buf, `<c r="%s" s="%d"/>`, ref, styleIdx)
		}
		return
	}

	styleAttr := ""
	if styleIdx != 0 {
		styleAttr = fmt.Sprintf(` s="%d"`, styleIdx)
	}

	switch c.kind {
	case kindString:
		idx := c.sheet.wb.strings.index(c.strVal)
		fmt.Fprintf(buf, `<c r="%s" t="s"%s><v>%d</v></c>`, ref, styleAttr, idx)
	case kindNumber, kindDate:
		fmt.Fprintf(buf, `<c r="%s"%s><v>%s</v></c>`, ref, styleAttr, strconv.FormatFloat(c.numVal, 'f', -1, 64))
	case kindBool:
		b := "0"
		if c.boolVal {
			b = "1"
		}
		fmt.Fprintf(buf, `<c r="%s" t="b"%s><v>%s</v></c>`, ref, styleAttr, b)
	case kindFormula:
		fmt.Fprintf(buf, `<c r="%s"%s><f>%s</f></c>`, ref, styleAttr, xmlAttrEscape(c.formula))
	}
}
