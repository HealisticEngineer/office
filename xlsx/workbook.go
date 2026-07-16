// Package xlsx creates new Excel (.xlsx / SpreadsheetML) workbooks from
// scratch. It does not read, edit, or preserve unrelated parts of existing
// files, and formulas are written as-is without evaluation - only creation
// of new workbooks is supported.
package xlsx

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/HealisticEngineer/office/internal/ooxml"
)

const nsMain = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
const nsR = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"

// Workbook is an in-memory representation of a SpreadsheetML document being
// built. Create one with New, add sheets, then call Save or WriteTo.
type Workbook struct {
	sheets  []*Sheet
	strings *sharedStringTable
	styles  *styleRegistry
	title   string
	creator string
}

// New creates an empty workbook.
func New() *Workbook {
	return &Workbook{
		strings: newSharedStringTable(),
		styles:  newStyleRegistry(),
	}
}

// SetTitle sets the docProps/core.xml workbook title.
func (wb *Workbook) SetTitle(title string) *Workbook {
	wb.title = title
	return wb
}

// SetCreator sets the docProps/core.xml workbook author.
func (wb *Workbook) SetCreator(creator string) *Workbook {
	wb.creator = creator
	return wb
}

// AddSheet appends a new, empty worksheet with the given name and returns it.
func (wb *Workbook) AddSheet(name string) *Sheet {
	s := &Sheet{
		wb:        wb,
		name:      name,
		rows:      make(map[int]map[int]*Cell),
		colWidths: make(map[int]float64),
	}
	wb.sheets = append(wb.sheets, s)
	return s
}

// Save writes the workbook to the named file.
func (wb *Workbook) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = wb.WriteTo(f)
	return err
}

// WriteTo writes the workbook as an .xlsx (ZIP/OPC) stream to w.
func (wb *Workbook) WriteTo(w io.Writer) (int64, error) {
	pkg := ooxml.NewPackage()

	rootRels, err := ooxml.RootRelationships("xl/workbook.xml")
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("_rels/.rels", rootRels)

	core, err := ooxml.CoreProperties(ooxml.CorePropertiesOptions{Title: wb.title, Creator: wb.creator})
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("docProps/core.xml", core)

	app, err := ooxml.AppProperties("github.com/HealisticEngineer/office")
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("docProps/app.xml", app)

	// Render each sheet first so shared strings / styles are fully populated
	// before we serialize sharedStrings.xml and styles.xml.
	sheetXMLs := make([][]byte, len(wb.sheets))
	for i, s := range wb.sheets {
		sheetXMLs[i] = s.buildSheetXML()
	}

	wbRels := ooxml.NewRelationshipBuilder()
	sheetRelIDs := make([]string, len(wb.sheets))
	for i := range wb.sheets {
		sheetRelIDs[i] = wbRels.Add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet", fmt.Sprintf("worksheets/sheet%d.xml", i+1))
	}
	wbRels.Add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles", "styles.xml")
	wbRels.Add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings", "sharedStrings.xml")
	wbRelsXML, err := wbRels.XML()
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("xl/_rels/workbook.xml.rels", wbRelsXML)

	pkg.Add("xl/workbook.xml", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml", wb.buildWorkbookXML(sheetRelIDs))

	for i, xmlBytes := range sheetXMLs {
		pkg.Add(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml", xmlBytes)
	}

	pkg.Add("xl/styles.xml", "application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml", wb.styles.buildXML())
	pkg.Add("xl/sharedStrings.xml", "application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml", wb.strings.buildXML())

	return pkg.WriteTo(w)
}

func (wb *Workbook) buildWorkbookXML(sheetRelIDs []string) []byte {
	var buf bytes.Buffer
	buf.WriteString(ooxml.XMLDeclaration)
	fmt.Fprintf(&buf, `<workbook xmlns="%s" xmlns:r="%s"><sheets>`, nsMain, nsR)
	for i, s := range wb.sheets {
		fmt.Fprintf(&buf, `<sheet name=%q sheetId="%d" r:id=%q/>`, xmlAttrEscape(s.name), i+1, sheetRelIDs[i])
	}
	buf.WriteString(`</sheets></workbook>`)
	return buf.Bytes()
}

func xmlAttrEscape(s string) string {
	var buf bytes.Buffer
	for _, r := range s {
		switch r {
		case '&':
			buf.WriteString("&amp;")
		case '<':
			buf.WriteString("&lt;")
		case '>':
			buf.WriteString("&gt;")
		case '"':
			buf.WriteString("&quot;")
		default:
			buf.WriteRune(r)
		}
	}
	return buf.String()
}

// sortedIntKeys returns the keys of m in ascending order.
func sortedIntKeys(m map[int]map[int]*Cell) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}
