package xlsx

import (
	"bytes"
	"fmt"

	"github.com/HealisticEngineer/office/internal/ooxml"
)

// sharedStringTable deduplicates cell string values into xl/sharedStrings.xml,
// as SpreadsheetML expects for good Excel compatibility (rather than inline
// strings).
type sharedStringTable struct {
	strs   []string
	lookup map[string]int
}

func newSharedStringTable() *sharedStringTable {
	return &sharedStringTable{lookup: make(map[string]int)}
}

// index returns the shared-string index for s, registering it if new.
func (t *sharedStringTable) index(s string) int {
	if i, ok := t.lookup[s]; ok {
		return i
	}
	i := len(t.strs)
	t.strs = append(t.strs, s)
	t.lookup[s] = i
	return i
}

func (t *sharedStringTable) buildXML() []byte {
	var buf bytes.Buffer
	buf.WriteString(ooxml.XMLDeclaration)
	fmt.Fprintf(&buf, `<sst xmlns="%s" count="%d" uniqueCount="%d">`, nsMain, len(t.strs), len(t.strs))
	for _, s := range t.strs {
		buf.WriteString(`<si><t xml:space="preserve">`)
		buf.WriteString(xmlAttrEscape(s))
		buf.WriteString(`</t></si>`)
	}
	buf.WriteString(`</sst>`)
	return buf.Bytes()
}
