package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"testing"
	"time"
)

func TestWorkbookWriteTo(t *testing.T) {
	wb := New().SetTitle("Test Book").SetCreator("office")

	s := wb.AddSheet("Sheet1")
	s.SetColWidth(0, 20)
	s.SetCell(0, 0, "Name").Bold().Background("D9D9D9")
	s.SetCell(0, 1, "Amount").Bold().Background("D9D9D9")
	s.SetCell(1, 0, "Widget")
	s.SetCell(1, 1, 12.5).NumberFormat("0.00")
	s.SetCell(2, 0, "Total")
	s.SetCell(2, 1, Formula("SUM(B2:B2)"))
	s.SetCell(3, 0, true)
	s.SetCell(4, 0, time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
	s.MergeCells(0, 0, 0, 1)

	wb.AddSheet("Sheet2").SetCell(0, 0, "second sheet")

	var buf bytes.Buffer
	if _, err := wb.WriteTo(&buf); err != nil {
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
		"xl/workbook.xml",
		"xl/_rels/workbook.xml.rels",
		"xl/worksheets/sheet1.xml",
		"xl/worksheets/sheet2.xml",
		"xl/styles.xml",
		"xl/sharedStrings.xml",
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
		if err := xmlWellFormed(data); err != nil {
			t.Errorf("part %q not well-formed XML: %v", name, err)
		}
	}

	sheet1 := string(found["xl/worksheets/sheet1.xml"])
	for _, want := range []string{
		`r="A1" t="s"`,
		`<f>SUM(B2:B2)</f>`,
		`t="b"><v>1</v>`,
		`mergeCell ref="A1:B1"`,
	} {
		if !bytes.Contains([]byte(sheet1), []byte(want)) {
			t.Errorf("sheet1.xml missing %q, got:\n%s", want, sheet1)
		}
	}

	sst := string(found["xl/sharedStrings.xml"])
	if !bytes.Contains([]byte(sst), []byte("Widget")) {
		t.Errorf("sharedStrings.xml missing expected string, got:\n%s", sst)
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

func TestColName(t *testing.T) {
	cases := map[int]string{0: "A", 1: "B", 25: "Z", 26: "AA", 27: "AB", 701: "ZZ", 702: "AAA"}
	for col, want := range cases {
		if got := colName(col); got != want {
			t.Errorf("colName(%d) = %q, want %q", col, got, want)
		}
	}
}
