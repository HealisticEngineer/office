package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"regexp"
	"strconv"
	"testing"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{B: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestDocumentWriteTo(t *testing.T) {
	doc := New()

	page1 := doc.AddPage(LetterWidth, LetterHeight)
	page1.DrawText(72, 720, "Hello, PDF!", Helvetica, 18)
	page1.DrawParagraph(72, 680, 400, 16, "This is a longer paragraph that should wrap across multiple lines once it exceeds the configured maximum width in points.", TimesRoman, 12)
	page1.DrawRect(72, 500, 200, 100, "FF0000", "000000", 1)
	page1.DrawLine(72, 480, 272, 480, "0000FF", 2)
	if err := page1.DrawImage(testPNG(t), 72, 300, 50, 50); err != nil {
		t.Fatalf("DrawImage: %v", err)
	}

	doc.AddPage(LetterWidth, LetterHeight).DrawText(72, 720, "Page two", HelveticaBold, 14)

	var buf bytes.Buffer
	n, err := doc.WriteTo(&buf)
	if err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	if n != int64(buf.Len()) {
		t.Fatalf("WriteTo returned %d but buffer has %d bytes", n, buf.Len())
	}

	out := buf.Bytes()
	if !bytes.HasPrefix(out, []byte("%PDF-1.7")) {
		t.Fatalf("missing PDF header, got: %q", out[:20])
	}
	if !bytes.Contains(out, []byte("%%EOF")) {
		t.Fatalf("missing %%%%EOF trailer")
	}
	if !bytes.Contains(out, []byte("/Type /Catalog")) {
		t.Errorf("missing Catalog object")
	}
	if !bytes.Contains(out, []byte("/Type /Pages")) {
		t.Errorf("missing Pages object")
	}
	if !bytes.Contains(out, []byte("/BaseFont /Helvetica")) {
		t.Errorf("missing Helvetica font object")
	}
	if !bytes.Contains(out, []byte("/Subtype /Image")) {
		t.Errorf("missing Image XObject")
	}
	if !bytes.Contains(out, []byte("(Hello, PDF!)")) {
		t.Errorf("missing expected text content")
	}

	// Verify every xref-table byte offset actually points at "N 0 obj".
	xrefRe := regexp.MustCompile(`(?m)^(\d{10}) (\d{5}) n \n`)
	objRe := regexp.MustCompile(`^\d+ 0 obj`)
	matches := xrefRe.FindAllSubmatch(out, -1)
	if len(matches) == 0 {
		t.Fatalf("no xref entries found")
	}
	for _, m := range matches {
		offset, err := strconv.Atoi(string(m[1]))
		if err != nil {
			t.Fatalf("bad offset %q: %v", m[1], err)
		}
		if offset >= len(out) || !objRe.Match(out[offset:min(offset+20, len(out))]) {
			t.Errorf("xref offset %d does not point at a valid object header", offset)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestTextWidthCourierIsExact(t *testing.T) {
	// Courier is truly monospaced at exactly 0.6em.
	got := TextWidth("ABCDE", Courier, 10)
	want := 5 * 0.6 * 10
	if got != want {
		t.Errorf("TextWidth = %v, want %v", got, want)
	}
}
