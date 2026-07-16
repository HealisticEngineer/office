// Package pptx creates new PowerPoint (.pptx / PresentationML) presentations
// from scratch. It does not read, edit, or generate thumbnails for existing
// files - only creation of new presentations is supported.
package pptx

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/HealisticEngineer/office/internal/ooxml"
)

// Namespaces used by the PresentationML/DrawingML parts this package generates.
const (
	nsA = "http://schemas.openxmlformats.org/drawingml/2006/main"
	nsR = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	nsP = "http://schemas.openxmlformats.org/presentationml/2006/main"
)

// Standard 16:9 widescreen slide size, in EMU.
const (
	slideWidthEMU  = 12192000
	slideHeightEMU = 6858000
)

// ptToEMU converts points to English Metric Units (1pt = 12700 EMU).
func ptToEMU(pt float64) int64 {
	return int64(pt * 12700)
}

// Presentation is an in-memory representation of a PresentationML document
// being built. Create one with New, add slides, then call Save or WriteTo.
type Presentation struct {
	slides  []*Slide
	title   string
	creator string
}

// New creates an empty presentation.
func New() *Presentation {
	return &Presentation{}
}

// SetTitle sets the docProps/core.xml presentation title.
func (p *Presentation) SetTitle(title string) *Presentation {
	p.title = title
	return p
}

// SetCreator sets the docProps/core.xml presentation author.
func (p *Presentation) SetCreator(creator string) *Presentation {
	p.creator = creator
	return p
}

// AddSlide appends a new, empty slide and returns it for further configuration.
func (p *Presentation) AddSlide() *Slide {
	s := &Slide{}
	p.slides = append(p.slides, s)
	return s
}

// Save writes the presentation to the named file.
func (p *Presentation) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = p.WriteTo(f)
	return err
}

// WriteTo writes the presentation as a .pptx (ZIP/OPC) stream to w.
func (p *Presentation) WriteTo(w io.Writer) (int64, error) {
	pkg := ooxml.NewPackage()

	rootRels, err := ooxml.RootRelationships("ppt/presentation.xml")
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("_rels/.rels", rootRels)

	core, err := ooxml.CoreProperties(ooxml.CorePropertiesOptions{Title: p.title, Creator: p.creator})
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("docProps/core.xml", core)

	app, err := ooxml.AppProperties("github.com/HealisticEngineer/office")
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("docProps/app.xml", app)

	// Static, shared parts: one slide master, one blank slide layout, one theme.
	pkg.Add("ppt/slideMasters/slideMaster1.xml", "application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml", []byte(slideMasterXML))
	pkg.AddDefault("ppt/slideMasters/_rels/slideMaster1.xml.rels", []byte(slideMasterRelsXML))
	pkg.Add("ppt/slideLayouts/slideLayout1.xml", "application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml", []byte(slideLayoutXML))
	pkg.AddDefault("ppt/slideLayouts/_rels/slideLayout1.xml.rels", []byte(slideLayoutRelsXML))
	pkg.Add("ppt/theme/theme1.xml", "application/vnd.openxmlformats-officedocument.theme+xml", []byte(themeXML))

	// presentation.xml + its relationships (slide master + each slide).
	presRels := ooxml.NewRelationshipBuilder()
	masterRelID := presRels.Add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster", "slideMasters/slideMaster1.xml")

	slideRelIDs := make([]string, len(p.slides))
	for i := range p.slides {
		slideRelIDs[i] = presRels.Add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide", fmt.Sprintf("slides/slide%d.xml", i+1))
	}
	presRelsXML, err := presRels.XML()
	if err != nil {
		return 0, err
	}
	pkg.AddDefault("ppt/_rels/presentation.xml.rels", presRelsXML)

	pkg.Add("ppt/presentation.xml", "application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml",
		buildPresentationXML(masterRelID, slideRelIDs))

	// Per-slide parts + relationships (layout + any embedded images).
	for i, s := range p.slides {
		slideRels := ooxml.NewRelationshipBuilder()
		slideRels.Add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout", "../slideLayouts/slideLayout1.xml")
		for j := range s.images {
			rid := slideRels.Add(ooxml.RelTypeImage, "../media/"+s.images[j].fileName())
			s.images[j].relID = rid
		}
		slideRelsXML, err := slideRels.XML()
		if err != nil {
			return 0, err
		}
		pkg.AddDefault(fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", i+1), slideRelsXML)

		slideXML, err := s.buildSlideXML()
		if err != nil {
			return 0, err
		}
		pkg.Add(fmt.Sprintf("ppt/slides/slide%d.xml", i+1), "application/vnd.openxmlformats-officedocument.presentationml.slide+xml", slideXML)

		for _, img := range s.images {
			pkg.Add("ppt/media/"+img.fileName(), "", img.data)
		}
	}

	return pkg.WriteTo(w)
}

func buildPresentationXML(masterRelID string, slideRelIDs []string) []byte {
	var buf bytes.Buffer
	buf.WriteString(ooxml.XMLDeclaration)
	fmt.Fprintf(&buf, `<p:presentation xmlns:a="%s" xmlns:r="%s" xmlns:p="%s">`, nsA, nsR, nsP)
	fmt.Fprintf(&buf, `<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="%s"/></p:sldMasterIdLst>`, masterRelID)
	buf.WriteString(`<p:sldIdLst>`)
	for i, rid := range slideRelIDs {
		fmt.Fprintf(&buf, `<p:sldId id="%d" r:id="%s"/>`, 256+i, rid)
	}
	buf.WriteString(`</p:sldIdLst>`)
	fmt.Fprintf(&buf, `<p:sldSz cx="%d" cy="%d"/>`, slideWidthEMU, slideHeightEMU)
	buf.WriteString(`<p:notesSz cx="6858000" cy="9144000"/>`)
	buf.WriteString(`</p:presentation>`)
	return buf.Bytes()
}
