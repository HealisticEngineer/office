package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestDocumentWriteTo(t *testing.T) {
	doc := New().SetTitle("Test Doc").SetCreator("office")

	doc.AddHeading("Report", 1)
	p := doc.AddParagraph()
	p.SetAlignment(AlignCenter)
	p.AddText("Hello, ").Bold()
	p.AddText("world!").Italic().Color("FF0000").Size(14)

	doc.AddListItem("first bullet", false, 0)
	doc.AddListItem("second bullet", false, 0)
	doc.AddListItem("first numbered", true, 0)

	tbl := doc.AddTable(2, 2)
	tbl.Cell(0, 0).SetText("A1")
	tbl.Cell(0, 1).SetText("B1")
	tbl.Cell(1, 0).SetText("A2")
	tbl.Cell(1, 1).SetText("B2")

	if err := doc.AddImage(testPNG(t), ImageOptions{}); err != nil {
		t.Fatalf("AddImage: %v", err)
	}

	var buf bytes.Buffer
	if _, err := doc.WriteTo(&buf); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}

	wantParts := []string{
		"[Content_Types].xml",
		"_rels/.rels",
		"docProps/core.xml",
		"docProps/app.xml",
		"word/document.xml",
		"word/_rels/document.xml.rels",
		"word/styles.xml",
		"word/numbering.xml",
		"word/media/image1.png",
	}
	found := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %q: %v", f.Name, err)
		}
		var data bytes.Buffer
		data.ReadFrom(rc)
		rc.Close()
		found[f.Name] = data.Bytes()
	}
	for _, name := range wantParts {
		data, ok := found[name]
		if !ok {
			t.Errorf("missing part %q", name)
			continue
		}
		if name == "word/media/image1.png" {
			continue
		}
		dec := xml.NewDecoder(bytes.NewReader(data))
		for {
			if _, err := dec.Token(); err != nil {
				break
			}
		}
		if err := xmlWellFormed(data); err != nil {
			t.Errorf("part %q not well-formed XML: %v", name, err)
		}
	}

	docXML := string(found["word/document.xml"])
	if !bytes.Contains([]byte(docXML), []byte("r:embed=\"rId3\"")) {
		t.Errorf("expected image run to reference rId3, got:\n%s", docXML)
	}
}

func xmlWellFormed(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}
