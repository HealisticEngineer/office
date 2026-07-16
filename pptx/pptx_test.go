package pptx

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
			img.Set(x, y, color.RGBA{G: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestPresentationWriteTo(t *testing.T) {
	pres := New().SetTitle("Test Deck").SetCreator("office")

	slide1 := pres.AddSlide()
	title := slide1.AddTextBox(36, 36, 600, 60)
	title.AddParagraph().SetAlignment(TextAlignCenter).AddText("Hello Deck").Bold().Size(32)

	body := slide1.AddTextBox(36, 120, 600, 200)
	p1 := body.AddParagraph()
	p1.SetBullet(0)
	p1.AddText("first point")
	p2 := body.AddParagraph()
	p2.SetBullet(0)
	p2.AddText("second point").Italic().Color("FF0000")

	if err := slide1.AddImage(testPNG(t), 36, 340, 100, 100); err != nil {
		t.Fatalf("AddImage: %v", err)
	}

	tbl := slide1.AddTable(2, 2, 36, 460, 400, 100)
	tbl.Cell(0, 0).SetText("A1")
	tbl.Cell(0, 1).SetText("B1").Bold()
	tbl.Cell(1, 0).SetText("A2")
	tbl.Cell(1, 1).SetText("B2")

	pres.AddSlide().AddTextBox(36, 36, 400, 60).AddParagraph().AddText("Second slide")

	var buf bytes.Buffer
	if _, err := pres.WriteTo(&buf); err != nil {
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
		"ppt/presentation.xml",
		"ppt/_rels/presentation.xml.rels",
		"ppt/slideMasters/slideMaster1.xml",
		"ppt/slideMasters/_rels/slideMaster1.xml.rels",
		"ppt/slideLayouts/slideLayout1.xml",
		"ppt/slideLayouts/_rels/slideLayout1.xml.rels",
		"ppt/theme/theme1.xml",
		"ppt/slides/slide1.xml",
		"ppt/slides/_rels/slide1.xml.rels",
		"ppt/slides/slide2.xml",
		"ppt/media/image1.png",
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
		if name == "ppt/media/image1.png" {
			continue
		}
		if err := xmlWellFormed(data); err != nil {
			t.Errorf("part %q not well-formed XML: %v", name, err)
		}
	}

	slide1XML := string(found["ppt/slides/slide1.xml"])
	if !bytes.Contains([]byte(slide1XML), []byte("r:embed=")) {
		t.Errorf("expected slide1.xml to reference embedded image, got:\n%s", slide1XML)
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
