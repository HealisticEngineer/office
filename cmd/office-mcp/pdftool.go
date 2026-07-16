package main

import (
	"encoding/json"
	"fmt"

	"github.com/HealisticEngineer/office/mcp"
	"github.com/HealisticEngineer/office/pdf"
)

const (
	maxPdfPages          = 500
	maxPdfParagraphsPage = 2000
)

type pdfSpec struct {
	Path  string    `json:"path"`
	Pages []pdfPage `json:"pages"`
}

type pdfPage struct {
	Size       string   `json:"size"` // "letter" (default) or "a4"
	Title      string   `json:"title"`
	Paragraphs []string `json:"paragraphs"`
}

func createPdfTool(baseDir string) mcp.Tool {
	return mcp.Tool{
		Name:        "create_pdf",
		Description: "Create a new PDF document from a simple structured spec (one or more pages, each with an optional title and body paragraphs) and write it to disk.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": "Output file path (relative paths are resolved under the server's output directory)"},
				"pages": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"size":       map[string]any{"type": "string", "enum": []string{"letter", "a4"}},
							"title":      map[string]any{"type": "string"},
							"paragraphs": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
						},
					},
				},
			},
			"required": []string{"path", "pages"},
		},
		Handler: func(rawArgs json.RawMessage) (mcp.ToolResult, error) {
			var spec pdfSpec
			if err := json.Unmarshal(rawArgs, &spec); err != nil {
				return mcp.ToolResult{}, fmt.Errorf("invalid arguments: %w", err)
			}
			if len(spec.Pages) > maxPdfPages {
				return mcp.ToolResult{}, fmt.Errorf("too many pages: %d (max %d)", len(spec.Pages), maxPdfPages)
			}
			outPath, err := resolveOutputPath(baseDir, spec.Path)
			if err != nil {
				return mcp.ToolResult{}, err
			}

			doc := pdf.New()
			for _, pg := range spec.Pages {
				if len(pg.Paragraphs) > maxPdfParagraphsPage {
					return mcp.ToolResult{}, fmt.Errorf("too many paragraphs on one page: %d (max %d)", len(pg.Paragraphs), maxPdfParagraphsPage)
				}
				applyPdfPage(doc, pg)
			}

			if err := doc.Save(outPath); err != nil {
				return mcp.ToolResult{}, fmt.Errorf("saving pdf: %w", err)
			}
			return mcp.ToolResult{Content: []mcp.ContentBlock{mcp.TextContent(fmt.Sprintf("Created %s", outPath))}}, nil
		},
	}
}

func applyPdfPage(doc *pdf.Document, pg pdfPage) {
	w, h := pdf.LetterWidth, pdf.LetterHeight
	if pg.Size == "a4" {
		w, h = pdf.A4Width, pdf.A4Height
	}
	page := doc.AddPage(w, h)

	const margin = 72.0
	y := h - margin

	if pg.Title != "" {
		page.DrawText(margin, y, pg.Title, pdf.HelveticaBold, 18)
		y -= 32
	}

	for _, para := range pg.Paragraphs {
		y = page.DrawParagraph(margin, y, w-2*margin, 16, para, pdf.Helvetica, 12)
		y -= 12 // blank line between paragraphs
	}
}
