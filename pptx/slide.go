package pptx

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"github.com/HealisticEngineer/office/internal/ooxml"
)

// shape is implemented by every slide-level shape (TextBox, Image, Table).
type shape interface {
	shapeXML(id int) ([]byte, error)
}

// Slide is a single slide of a presentation, made up of an ordered list of
// shapes (text boxes, images, tables).
type Slide struct {
	shapes []shape
	images []*slideImage
}

type slideImage struct {
	index       int
	ext         string
	contentType string
	data        []byte
	relID       string
}

func (img *slideImage) fileName() string {
	return fmt.Sprintf("image%d.%s", img.index, img.ext)
}

// AddTextBox adds a text box positioned at (xPt, yPt) with size (wPt, hPt),
// all in points, and returns it for further configuration.
func (s *Slide) AddTextBox(xPt, yPt, wPt, hPt float64) *TextBox {
	tb := &TextBox{x: ptToEMU(xPt), y: ptToEMU(yPt), w: ptToEMU(wPt), h: ptToEMU(hPt)}
	s.shapes = append(s.shapes, tb)
	return tb
}

// AddTable adds a table positioned at (xPt, yPt) with size (wPt, hPt), all in
// points, with the given number of rows and columns, and returns it.
func (s *Slide) AddTable(rows, cols int, xPt, yPt, wPt, hPt float64) *Table {
	t := newTable(rows, cols, ptToEMU(xPt), ptToEMU(yPt), ptToEMU(wPt), ptToEMU(hPt))
	s.shapes = append(s.shapes, t)
	return t
}

// AddImage embeds the given PNG or JPEG image data as a picture shape
// positioned at (xPt, yPt) with size (wPt, hPt), in points. If wPt/hPt are
// zero, the image's pixel dimensions are used assuming 96 DPI.
func (s *Slide) AddImage(data []byte, xPt, yPt, wPt, hPt float64) error {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("pptx: unsupported image data: %w", err)
	}
	if format != "png" && format != "jpeg" {
		return fmt.Errorf("pptx: unsupported image format %q (only png and jpeg are supported)", format)
	}
	if wPt <= 0 {
		wPt = float64(cfg.Width) * 72 / 96
	}
	if hPt <= 0 {
		hPt = float64(cfg.Height) * 72 / 96
	}

	ext := format
	if format == "jpeg" {
		ext = "jpg"
	}
	img := &slideImage{
		index:       len(s.images) + 1,
		ext:         ext,
		contentType: "image/" + format,
		data:        data,
	}
	s.images = append(s.images, img)

	pic := &imageShape{
		x: ptToEMU(xPt), y: ptToEMU(yPt), w: ptToEMU(wPt), h: ptToEMU(hPt),
		img: img,
	}
	s.shapes = append(s.shapes, pic)
	return nil
}

func (s *Slide) buildSlideXML() ([]byte, error) {
	var body bytes.Buffer
	nextID := 2 // id 1 is reserved for the group shape properties
	for _, sh := range s.shapes {
		xmlBytes, err := sh.shapeXML(nextID)
		if err != nil {
			return nil, err
		}
		nextID++
		body.Write(xmlBytes)
	}

	out := ooxml.XMLDeclaration +
		fmt.Sprintf(`<p:sld xmlns:a="%s" xmlns:r="%s" xmlns:p="%s">`, nsA, nsR, nsP) +
		`<p:cSld><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>` +
		body.String() +
		`</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>`
	return []byte(out), nil
}

// imageShape is the p:pic shape rendering an embedded image.
type imageShape struct {
	x, y, w, h int64
	img        *slideImage
}

func (p *imageShape) shapeXML(id int) ([]byte, error) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, `<p:pic><p:nvPicPr><p:cNvPr id="%d" name="Picture %d"/>`+
		`<p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr><p:nvPr/></p:nvPicPr>`+
		`<p:blipFill><a:blip r:embed=%q/><a:stretch><a:fillRect/></a:stretch></p:blipFill>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr></p:pic>`,
		id, id, p.img.relID, p.x, p.y, p.w, p.h)
	return buf.Bytes(), nil
}
