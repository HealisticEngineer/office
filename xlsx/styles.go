package xlsx

import (
	"bytes"
	"fmt"

	"github.com/HealisticEngineer/office/internal/ooxml"
)

// styleRegistry deduplicates cell formatting (fonts, fills, number formats,
// alignment) into the small set of entries required by xl/styles.xml,
// assigning each unique combination a cellXfs index used as a cell's "s"
// attribute.
type styleRegistry struct {
	fonts   []fontKey
	fontIdx map[fontKey]int

	fills   []fillKey // custom fills only; logical id = index+2
	fillIdx map[fillKey]int

	numFmts   []string // custom formats; id = 164+index
	numFmtIdx map[string]int

	xfs   []xfKey
	xfIdx map[xfKey]int
}

type fontKey struct {
	bold, italic bool
	color        string
}

type fillKey struct {
	color string
}

type xfKey struct {
	fontID, fillID, numFmtID int
	align                    Alignment
}

func newStyleRegistry() *styleRegistry {
	r := &styleRegistry{
		fontIdx:   make(map[fontKey]int),
		fillIdx:   make(map[fillKey]int),
		numFmtIdx: make(map[string]int),
		xfIdx:     make(map[xfKey]int),
	}
	r.fonts = append(r.fonts, fontKey{})
	r.fontIdx[fontKey{}] = 0
	r.xfs = append(r.xfs, xfKey{})
	r.xfIdx[xfKey{}] = 0
	return r
}

func (r *styleRegistry) fontID(k fontKey) int {
	if i, ok := r.fontIdx[k]; ok {
		return i
	}
	i := len(r.fonts)
	r.fonts = append(r.fonts, k)
	r.fontIdx[k] = i
	return i
}

func (r *styleRegistry) fillID(k fillKey) int {
	if k.color == "" {
		return 0 // the mandatory "none" fill
	}
	if i, ok := r.fillIdx[k]; ok {
		return i
	}
	i := len(r.fills) + 2 // offset past the 2 mandatory default fills
	r.fills = append(r.fills, k)
	r.fillIdx[k] = i
	return i
}

func (r *styleRegistry) numFmtID(code string) int {
	if code == "" {
		return 0
	}
	if i, ok := r.numFmtIdx[code]; ok {
		return i
	}
	i := 164 + len(r.numFmts)
	r.numFmts = append(r.numFmts, code)
	r.numFmtIdx[code] = i
	return i
}

// resolve returns the cellXfs index to use for c, registering any new
// font/fill/numFmt/xf combination it requires.
func (r *styleRegistry) resolve(c *Cell) int {
	if !c.bold && !c.italic && c.fontColor == "" && c.bgColor == "" && c.numFmt == "" && c.align == "" {
		return 0
	}
	fID := r.fontID(fontKey{bold: c.bold, italic: c.italic, color: c.fontColor})
	flID := r.fillID(fillKey{color: c.bgColor})
	nID := r.numFmtID(c.numFmt)
	key := xfKey{fontID: fID, fillID: flID, numFmtID: nID, align: c.align}
	if i, ok := r.xfIdx[key]; ok {
		return i
	}
	i := len(r.xfs)
	r.xfs = append(r.xfs, key)
	r.xfIdx[key] = i
	return i
}

func (r *styleRegistry) buildXML() []byte {
	var buf bytes.Buffer
	buf.WriteString(ooxml.XMLDeclaration)
	fmt.Fprintf(&buf, `<styleSheet xmlns="%s">`, nsMain)

	if len(r.numFmts) > 0 {
		fmt.Fprintf(&buf, `<numFmts count="%d">`, len(r.numFmts))
		for i, code := range r.numFmts {
			fmt.Fprintf(&buf, `<numFmt numFmtId="%d" formatCode=%q/>`, 164+i, xmlAttrEscape(code))
		}
		buf.WriteString(`</numFmts>`)
	}

	fmt.Fprintf(&buf, `<fonts count="%d">`, len(r.fonts))
	for _, f := range r.fonts {
		buf.WriteString(`<font>`)
		if f.bold {
			buf.WriteString(`<b/>`)
		}
		if f.italic {
			buf.WriteString(`<i/>`)
		}
		buf.WriteString(`<sz val="11"/>`)
		if f.color != "" {
			fmt.Fprintf(&buf, `<color rgb="FF%s"/>`, f.color)
		}
		buf.WriteString(`<name val="Calibri"/></font>`)
	}
	buf.WriteString(`</fonts>`)

	fmt.Fprintf(&buf, `<fills count="%d">`, len(r.fills)+2)
	buf.WriteString(`<fill><patternFill patternType="none"/></fill>`)
	buf.WriteString(`<fill><patternFill patternType="gray125"/></fill>`)
	for _, fl := range r.fills {
		fmt.Fprintf(&buf, `<fill><patternFill patternType="solid"><fgColor rgb="FF%s"/><bgColor indexed="64"/></patternFill></fill>`, fl.color)
	}
	buf.WriteString(`</fills>`)

	buf.WriteString(`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>`)
	buf.WriteString(`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>`)

	fmt.Fprintf(&buf, `<cellXfs count="%d">`, len(r.xfs))
	for _, xf := range r.xfs {
		var attrs bytes.Buffer
		fmt.Fprintf(&attrs, ` numFmtId="%d" fontId="%d" fillId="%d" borderId="0" xfId="0"`, xf.numFmtID, xf.fontID, xf.fillID)
		if xf.fontID != 0 {
			attrs.WriteString(` applyFont="1"`)
		}
		if xf.fillID != 0 {
			attrs.WriteString(` applyFill="1"`)
		}
		if xf.numFmtID != 0 {
			attrs.WriteString(` applyNumberFormat="1"`)
		}
		if xf.align != "" {
			attrs.WriteString(` applyAlignment="1"`)
			fmt.Fprintf(&buf, `<xf%s><alignment horizontal="%s"/></xf>`, attrs.String(), xf.align)
			continue
		}
		fmt.Fprintf(&buf, `<xf%s/>`, attrs.String())
	}
	buf.WriteString(`</cellXfs>`)

	buf.WriteString(`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>`)
	buf.WriteString(`</styleSheet>`)
	return buf.Bytes()
}
