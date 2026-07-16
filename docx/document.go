// Package docx creates new Word (.docx / WordprocessingML) documents from
// scratch. It does not read, edit, validate against XSD, or preserve
// unrelated parts of existing files - only creation of new documents is
// supported.
package docx

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"

	"github.com/HealisticEngineer/office/internal/ooxml"
)

// Namespaces used by the WordprocessingML parts this package generates.
const (
	nsW   = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	nsR   = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	nsWP  = "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"
	nsA   = "http://schemas.openxmlformats.org/drawingml/2006/main"
	nsPic = "http://schemas.openxmlformats.org/drawingml/2006/picture"
)

// block is implemented by every top-level body element (Paragraph, Table).
type block interface {
	blockXML() ([]byte, error)
}

// Document is an in-memory representation of a WordprocessingML document
// being built. Create one with New, add content, then call Save or WriteTo.
type Document struct {
	blocks  []block
	images  []docImage
	title   string
	creator string
}

type docImage struct {
	relID       string
	partName    string
	contentType string
	data        []byte
}

// New creates an empty document.
func New() *Document {
	return &Document{}
}

// SetTitle sets the docProps/core.xml document title.
func (d *Document) SetTitle(title string) *Document {
	d.title = title
	return d
}

// SetCreator sets the docProps/core.xml document author.
func (d *Document) SetCreator(creator string) *Document {
	d.creator = creator
	return d
}

// AddParagraph appends a new, empty paragraph and returns it for further
// configuration (alignment, style, runs).
func (d *Document) AddParagraph() *Paragraph {
	p := &Paragraph{}
	d.blocks = append(d.blocks, p)
	return p
}

// AddHeading appends a paragraph styled as a heading (level 1-6) containing
// a single run with the given text, and returns the paragraph.
func (d *Document) AddHeading(text string, level int) *Paragraph {
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	p := d.AddParagraph()
	p.style = fmt.Sprintf("Heading%d", level)
	p.AddText(text)
	return p
}

// AddListItem appends a paragraph formatted as a bullet (ordered=false) or
// numbered (ordered=true) list item at the given indent level (0-based) and
// returns it.
func (d *Document) AddListItem(text string, ordered bool, level int) *Paragraph {
	if level < 0 {
		level = 0
	}
	p := d.AddParagraph()
	p.style = "ListParagraph"
	p.ilvl = level
	if ordered {
		p.numID = numIDDecimal
	} else {
		p.numID = numIDBullet
	}
	p.AddText(text)
	return p
}

// AddTable appends a new table with the given number of rows and columns
// (all cells start empty) and returns it.
func (d *Document) AddTable(rows, cols int) *Table {
	t := newTable(rows, cols)
	d.blocks = append(d.blocks, t)
	return t
}

// ImageOptions configures an embedded image. If WidthPt/HeightPt are zero,
// the image's pixel dimensions are used assuming 96 DPI.
type ImageOptions struct {
	WidthPt  float64
	HeightPt float64
}

// AddImage embeds the given PNG or JPEG image data as its own paragraph.
func (d *Document) AddImage(data []byte, opts ImageOptions) error {
	format, widthPt, heightPt, err := decodeImageSize(data)
	if err != nil {
		return err
	}
	if opts.WidthPt > 0 {
		widthPt = opts.WidthPt
	}
	if opts.HeightPt > 0 {
		heightPt = opts.HeightPt
	}

	idx := len(d.images) + 1
	ext := format
	contentType := "image/" + format
	if format == "jpeg" {
		ext = "jpg"
	}
	img := docImage{
		partName:    fmt.Sprintf("word/media/image%d.%s", idx, ext),
		contentType: contentType,
		data:        data,
	}
	d.images = append(d.images, img)

	p := d.AddParagraph()
	r := p.AddText("")
	r.image = &runImage{
		imageIndex: idx - 1,
		widthEMU:   int64(widthPt * 12700),
		heightEMU:  int64(heightPt * 12700),
		id:         idx,
	}
	return nil
}

func decodeImageSize(data []byte) (format string, widthPt, heightPt float64, err error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", 0, 0, fmt.Errorf("docx: unsupported image data: %w", err)
	}
	if format != "png" && format != "jpeg" {
		return "", 0, 0, fmt.Errorf("docx: unsupported image format %q (only png and jpeg are supported)", format)
	}
	widthPt = float64(cfg.Width) * 72 / 96
	heightPt = float64(cfg.Height) * 72 / 96
	return format, widthPt, heightPt, nil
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

// WriteTo writes the document as a .docx (ZIP/OPC) stream to w.
func (d *Document) WriteTo(w io.Writer) (int64, error) {
	pkg := ooxml.NewPackage()

	rootRels, err := ooxml.RootRelationships("word/document.xml")
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("_rels/.rels", rootRels)

	core, err := ooxml.CoreProperties(ooxml.CorePropertiesOptions{
		Title:   d.title,
		Creator: d.creator,
	})
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("docProps/core.xml", core)

	app, err := ooxml.AppProperties("github.com/HealisticEngineer/office")
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("docProps/app.xml", app)

	docRels := ooxml.NewRelationshipBuilder()
	docRels.Add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles", "styles.xml")
	docRels.Add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering", "numbering.xml")
	for i := range d.images {
		rid := docRels.Add(ooxml.RelTypeImage, "media/"+baseName(d.images[i].partName))
		d.images[i].relID = rid
	}
	d.resolveImageRelIDs()
	docRelsXML, err := docRels.XML()
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("word/_rels/document.xml.rels", docRelsXML)

	docXML, err := d.buildDocumentXML()
	if err != nil {
		return 0, err
	}
	pkg.Add("word/document.xml", "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml", docXML)

	pkg.Add("word/styles.xml", "application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml", buildStylesXML())
	pkg.Add("word/numbering.xml", "application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml", buildNumberingXML())

	for _, img := range d.images {
		pkg.Add(img.partName, "", img.data)
	}

	return pkg.WriteTo(w)
}

// resolveImageRelIDs copies each image's assigned relationship id onto the
// runs that embed it, so paragraph marshaling can emit r:embed directly.
func (d *Document) resolveImageRelIDs() {
	for _, b := range d.blocks {
		p, ok := b.(*Paragraph)
		if !ok {
			continue
		}
		for _, r := range p.runs {
			if r.image != nil {
				r.image.relID = d.images[r.image.imageIndex].relID
			}
		}
	}
}

func (d *Document) buildDocumentXML() ([]byte, error) {
	var body bytes.Buffer
	for _, b := range d.blocks {
		xmlBytes, err := b.blockXML()
		if err != nil {
			return nil, err
		}
		body.Write(xmlBytes)
	}
	body.WriteString(defaultSectPr)

	out := ooxml.XMLDeclaration +
		`<w:document xmlns:w="` + nsW + `" xmlns:r="` + nsR + `" xmlns:wp="` + nsWP + `" xmlns:a="` + nsA + `" xmlns:pic="` + nsPic + `">` +
		`<w:body>` + body.String() + `</w:body></w:document>`
	return []byte(out), nil
}

const defaultSectPr = `<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/></w:sectPr>`

func baseName(partName string) string {
	for i := len(partName) - 1; i >= 0; i-- {
		if partName[i] == '/' {
			return partName[i+1:]
		}
	}
	return partName
}
