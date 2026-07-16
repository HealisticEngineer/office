package ooxml

import (
	"archive/zip"
	"io"
)

// Part is a single file inside an OOXML (OPC) package, e.g.
// "word/document.xml" or "word/media/image1.png".
type Part struct {
	// Name is the part path relative to the package root, using forward
	// slashes (e.g. "word/document.xml").
	Name string
	// ContentType is the OPC content type for this part, used to build an
	// Override entry in [Content_Types].xml. Leave empty if the part's
	// extension is already covered by a Default entry (see ContentTypes).
	ContentType string
	// Data is the raw bytes to write for this part.
	Data []byte
}

// Package accumulates the parts of an OOXML package and writes them out as a
// single ZIP archive with a generated [Content_Types].xml.
//
// Package is a create-only builder: parts are added in the order callers
// want them written and are never read back or merged with an existing
// archive.
type Package struct {
	parts []Part
	seen  map[string]bool
}

// NewPackage creates an empty package builder.
func NewPackage() *Package {
	return &Package{seen: make(map[string]bool)}
}

// Add registers a part with an explicit content type override. Panics if the
// same part name is added twice, since that indicates a bug in the caller
// building the package.
func (p *Package) Add(name, contentType string, data []byte) {
	if p.seen[name] {
		panic("ooxml: duplicate part name " + name)
	}
	p.seen[name] = true
	p.parts = append(p.parts, Part{Name: name, ContentType: contentType, Data: data})
}

// AddDefault registers a part whose content type is covered by a Default
// (extension-based) entry in [Content_Types].xml rather than an Override.
func (p *Package) AddDefault(name string, data []byte) {
	p.Add(name, "", data)
}

// WriteTo writes the package as a ZIP archive to w, automatically
// generating and including [Content_Types].xml as the first entry.
func (p *Package) WriteTo(w io.Writer) (int64, error) {
	cw := &countingWriter{w: w}
	zw := zip.NewWriter(cw)

	ct := buildContentTypes(p.parts)
	if err := writeZipPart(zw, "[Content_Types].xml", ct); err != nil {
		return cw.n, err
	}
	for _, part := range p.parts {
		if err := writeZipPart(zw, part.Name, part.Data); err != nil {
			return cw.n, err
		}
	}
	if err := zw.Close(); err != nil {
		return cw.n, err
	}
	return cw.n, nil
}

func writeZipPart(zw *zip.Writer, name string, data []byte) error {
	fw, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = fw.Write(data)
	return err
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
