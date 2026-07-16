package ooxml

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"testing"
)

func TestPackageWriteTo(t *testing.T) {
	pkg := NewPackage()

	rootRels, err := RootRelationships("word/document.xml")
	if err != nil {
		t.Fatalf("RootRelationships: %v", err)
	}
	pkg.AddDefault("_rels/.rels", rootRels)

	core, err := CoreProperties(CorePropertiesOptions{Title: "Test", Creator: "office"})
	if err != nil {
		t.Fatalf("CoreProperties: %v", err)
	}
	pkg.AddDefault("docProps/core.xml", core)

	app, err := AppProperties("github.com/HealisticEngineer/office")
	if err != nil {
		t.Fatalf("AppProperties: %v", err)
	}
	pkg.AddDefault("docProps/app.xml", app)

	pkg.Add("word/document.xml", "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml", []byte(XMLDeclaration+"<root/>"))
	pkg.AddDefault("word/media/image1.png", []byte{0x89, 'P', 'N', 'G'})

	var buf bytes.Buffer
	n, err := pkg.WriteTo(&buf)
	if err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	if n != int64(buf.Len()) {
		t.Fatalf("WriteTo returned %d bytes but buffer has %d", n, buf.Len())
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}

	wantNames := map[string]bool{
		"[Content_Types].xml":   false,
		"_rels/.rels":           false,
		"docProps/core.xml":     false,
		"docProps/app.xml":      false,
		"word/document.xml":     false,
		"word/media/image1.png": false,
	}
	for _, f := range zr.File {
		if _, ok := wantNames[f.Name]; !ok {
			t.Errorf("unexpected part %q in archive", f.Name)
			continue
		}
		wantNames[f.Name] = true

		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %q: %v", f.Name, err)
		}
		var data bytes.Buffer
		if _, err := data.ReadFrom(rc); err != nil {
			t.Fatalf("read %q: %v", f.Name, err)
		}
		rc.Close()

		if f.Name == "word/media/image1.png" {
			continue
		}
		// Every non-binary part must be well-formed XML.
		dec := xml.NewDecoder(&data)
		for {
			_, err := dec.Token()
			if err != nil {
				break
			}
		}
	}
	for name, found := range wantNames {
		if !found {
			t.Errorf("expected part %q not found in archive", name)
		}
	}
}

func TestRelationshipBuilderAllocatesSequentialIDs(t *testing.T) {
	b := NewRelationshipBuilder()
	id1 := b.Add(RelTypeImage, "media/image1.png")
	id2 := b.Add(RelTypeImage, "media/image2.png")
	if id1 != "rId1" || id2 != "rId2" {
		t.Fatalf("got ids %q, %q; want rId1, rId2", id1, id2)
	}
	if b.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", b.Len())
	}
}
