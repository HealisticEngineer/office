# office

Pure-Go library for **creating** new Microsoft Office documents (`.docx`,
`.pptx`, `.xlsx`) and PDF files from scratch — no third-party dependencies,
no cgo, no external binaries.

This library only *creates* new files. It does not read, parse, edit, or
validate existing Office/PDF documents.

```
go get github.com/HealisticEngineer/office
```

## Packages

| Package | Creates | Import path |
|---|---|---|
| [`docx`](docx) | Word documents | `github.com/HealisticEngineer/office/docx` |
| [`pptx`](pptx) | PowerPoint presentations | `github.com/HealisticEngineer/office/pptx` |
| [`xlsx`](xlsx) | Excel workbooks | `github.com/HealisticEngineer/office/xlsx` |
| [`pdf`](pdf) | PDF documents | `github.com/HealisticEngineer/office/pdf` |
| [`mcp`](mcp) | MCP server protocol layer | `github.com/HealisticEngineer/office/mcp` |
| [`cmd/office-mcp`](cmd/office-mcp) | Standalone MCP server binary exposing the four packages above as tools | — |

Every package follows the same shape: `New()` an in-memory builder, call
methods to add content, then `Save(path)` (or `WriteTo(io.Writer)` to avoid
touching disk).

## docx

```go
package main

import "github.com/HealisticEngineer/office/docx"

func main() {
	doc := docx.New().SetTitle("Quarterly Report").SetCreator("Ada Lovelace")

	doc.AddHeading("Quarterly Report", 1)

	p := doc.AddParagraph()
	p.AddText("Revenue is up ")
	p.AddText("12%").Bold()
	p.AddText(" from last quarter.")

	doc.AddListItem("Ship the new feature", false, 0)
	doc.AddListItem("Fix the reporting bug", false, 0)

	table := doc.AddTable(2, 2)
	table.Cell(0, 0).SetText("Metric")
	table.Cell(0, 1).SetText("Value")
	table.Cell(1, 0).SetText("Revenue")
	table.Cell(1, 1).SetText("$1.2M")

	if err := doc.Save("report.docx"); err != nil {
		panic(err)
	}
}
```

Highlights:
- `AddHeading(text, level)`, `AddParagraph()`, `AddListItem(text, ordered, level)`, `AddTable(rows, cols)`, `AddImage(pngOrJpegBytes, docx.ImageOptions{})`
- `Run` formatting: `Bold()`, `Italic()`, `Underline()`, `Font(name)`, `Size(pt)`, `Color(hex)`
- `Paragraph.SetAlignment(docx.AlignLeft|AlignCenter|AlignRight|AlignJustify)`

## pptx

```go
package main

import "github.com/HealisticEngineer/office/pptx"

func main() {
	pres := pptx.New().SetTitle("Roadmap")

	slide := pres.AddSlide()
	box := slide.AddTextBox(50, 50, 600, 100)
	box.AddParagraph().AddText("Q3 Roadmap").Bold().Size(32)

	bullets := slide.AddTextBox(50, 160, 600, 300)
	for _, item := range []string{"Ship v2", "Improve onboarding", "Reduce latency"} {
		bullets.AddParagraph().SetBullet(0).AddText(item)
	}

	table := slide.AddTable(2, 2, 50, 400, 600, 150)
	table.Cell(0, 0).SetText("Owner")
	table.Cell(0, 1).SetText("Status")

	if err := pres.Save("roadmap.pptx"); err != nil {
		panic(err)
	}
}
```

Highlights:
- `AddSlide()`, `Slide.AddTextBox(x, y, w, h float64Pt)`, `Slide.AddTable(rows, cols, x, y, w, h)`, `Slide.AddImage(data, x, y, w, h)`
- `TextParagraph.SetAlignment`, `SetBullet(level)`, `AddText(text)` returning a `TextRun` with `Bold()`, `Italic()`, `Size(pt)`, `Color(hex)`

## xlsx

```go
package main

import "github.com/HealisticEngineer/office/xlsx"

func main() {
	wb := xlsx.New().SetTitle("Budget")

	sheet := wb.AddSheet("Sheet1")
	sheet.SetCell(0, 0, "Item").Bold()
	sheet.SetCell(0, 1, "Cost").Bold()
	sheet.SetCell(1, 0, "Widgets")
	sheet.SetCell(1, 1, 12.5).NumberFormat("0.00")
	sheet.SetCell(2, 1, xlsx.Formula("SUM(B2:B2)"))
	sheet.SetColWidth(0, 20)

	if err := wb.Save("budget.xlsx"); err != nil {
		panic(err)
	}
}
```

Highlights:
- `AddSheet(name)`, `SetCell(row, col, value)` accepts `string`, `bool`, any int/float type, `time.Time` (written as an Excel date serial), or `xlsx.Formula("SUM(...)")`
- `Cell` formatting: `Bold()`, `Italic()`, `Color(hex)`, `Background(hex)`, `NumberFormat(code)`, `Align(xlsx.AlignLeft|AlignCenter|AlignRight)`
- `Sheet.SetColWidth(col, width)`, `Sheet.MergeCells(row1, col1, row2, col2)`
- Rows/columns are 0-based; formulas are written as-is and evaluated by Excel/LibreOffice on open (not evaluated by this library)

## pdf

```go
package main

import "github.com/HealisticEngineer/office/pdf"

func main() {
	doc := pdf.New()

	page := doc.AddPage(pdf.LetterWidth, pdf.LetterHeight)
	page.DrawText(72, 720, "Invoice #1042", pdf.HelveticaBold, 18)
	y := page.DrawParagraph(72, 690, pdf.LetterWidth-144, 16,
		"Thank you for your business. Payment is due within 30 days.",
		pdf.Helvetica, 12)
	page.DrawRect(72, y-20, 468, 1, "000000", "", 0) // a thin divider line
	page.DrawLine(72, y-40, 540, y-40, "888888", 1)

	if err := doc.Save("invoice.pdf"); err != nil {
		panic(err)
	}
}
```

Highlights:
- `AddPage(widthPt, heightPt)` — use `pdf.LetterWidth/LetterHeight` or `pdf.A4Width/A4Height`, or any custom size
- `Page.DrawText(x, y, text, font, sizePt)`, `DrawParagraph(x, y, maxWidth, leading, text, font, sizePt) (nextY float64)`, `DrawRect`, `DrawLine`, `DrawImage`
- 14 standard base fonts (no embedding needed): `pdf.Helvetica`, `HelveticaBold`, `HelveticaOblique`, `HelveticaBoldOblique`, `pdf.Times...`, `pdf.Courier...`, `pdf.Symbol`, `pdf.ZapfDingbats`
- Coordinates are in points, origin at the bottom-left of the page (standard PDF space)
- `DrawParagraph` word-wraps using an average-glyph-width estimate rather than exact per-glyph metrics — fine for body text, not pixel-perfect

## MCP server (`cmd/office-mcp`)

`cmd/office-mcp` is a standalone binary that exposes the four packages above
as [MCP](https://modelcontextprotocol.io) tools over stdio, so an AI agent
can ask for a `.docx`/`.pptx`/`.xlsx`/`.pdf` to be generated from a simple
JSON spec instead of writing Go code.

Build it:

```powershell
go build -o office-mcp.exe ./cmd/office-mcp
```

Run it (communicates via JSON-RPC 2.0 over stdin/stdout, per the MCP stdio
transport):

```powershell
$env:OFFICE_MCP_OUTPUT_DIR = "C:\path\to\output"  # optional, defaults to cwd
.\office-mcp.exe
```

Register it with an MCP-compatible client (e.g. add to your client's MCP
server config):

```json
{
  "mcpServers": {
    "office": {
      "command": "C:\\path\\to\\office-mcp.exe",
      "env": { "OFFICE_MCP_OUTPUT_DIR": "C:\\path\\to\\output" }
    }
  }
}
```

Exposed tools:

| Tool | Spec shape |
|---|---|
| `create_docx` | `{ path, title?, creator?, blocks: [{ type: "heading"\|"paragraph"\|"bullet_list"\|"numbered_list"\|"table", text?, level?, align?, bold?, items?, rows? }] }` |
| `create_pptx` | `{ path, title?, creator?, slides: [{ title?, bullets?: string[], rows?: string[][] }] }` |
| `create_xlsx` | `{ path, title?, creator?, sheets: [{ name, rows: any[][] }] }` |
| `create_pdf` | `{ path, pages: [{ size?: "letter"\|"a4", title?, paragraphs?: string[] }] }` |

`path` is always resolved relative to `OFFICE_MCP_OUTPUT_DIR` (or the
process's working directory) and cannot escape it — absolute paths or `..`
segments that would resolve outside the output directory are rejected.

## Design notes / known limitations

- **Creation only.** There is no reader/parser for existing Office or PDF
  files, no XSD/schema validation, and no round-trip (load-modify-save)
  support.
- **No thumbnails.** `.pptx`/`.docx` thumbnail generation is intentionally
  out of scope.
- **PDF text metrics.** Word-wrapping uses an average character-width
  heuristic per font rather than full AFM glyph metrics (Courier's fixed
  width is exact; proportional fonts are a close approximation).
- **PDF images.** PNG images are re-encoded with Flate compression; JPEG is
  embedded as-is (DCTDecode). Alpha transparency is currently dropped.
- **Zero third-party dependencies**, including the MCP server, which
  implements JSON-RPC 2.0 and the MCP stdio transport by hand rather than
  pulling in an SDK.

## Development

```powershell
gofmt -l -w .
go build ./...
go vet ./...
go test ./...
```
