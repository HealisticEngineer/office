package main

import (
	"encoding/json"
	"fmt"

	"github.com/HealisticEngineer/office/mcp"
	"github.com/HealisticEngineer/office/pptx"
)

const (
	maxPptxSlides         = 500
	maxPptxBulletsPerSide = 500
)

type pptxSpec struct {
	Path    string      `json:"path"`
	Title   string      `json:"title"`
	Creator string      `json:"creator"`
	Slides  []pptxSlide `json:"slides"`
}

type pptxSlide struct {
	Title   string     `json:"title"`
	Bullets []string   `json:"bullets"`
	Rows    [][]string `json:"rows"` // optional table
}

func createPptxTool(baseDir string) mcp.Tool {
	return mcp.Tool{
		Name:        "create_pptx",
		Description: "Create a new PowerPoint (.pptx) presentation from a simple structured spec (slide titles, bullet points, optional table) and write it to disk.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":    map[string]any{"type": "string", "description": "Output file path (relative paths are resolved under the server's output directory)"},
				"title":   map[string]any{"type": "string"},
				"creator": map[string]any{"type": "string"},
				"slides": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"title":   map[string]any{"type": "string"},
							"bullets": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
							"rows":    map[string]any{"type": "array", "items": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}},
						},
					},
				},
			},
			"required": []string{"path", "slides"},
		},
		Handler: func(rawArgs json.RawMessage) (mcp.ToolResult, error) {
			var spec pptxSpec
			if err := json.Unmarshal(rawArgs, &spec); err != nil {
				return mcp.ToolResult{}, fmt.Errorf("invalid arguments: %w", err)
			}
			if len(spec.Slides) > maxPptxSlides {
				return mcp.ToolResult{}, fmt.Errorf("too many slides: %d (max %d)", len(spec.Slides), maxPptxSlides)
			}
			outPath, err := resolveOutputPath(baseDir, spec.Path)
			if err != nil {
				return mcp.ToolResult{}, err
			}

			pres := pptx.New().SetTitle(spec.Title).SetCreator(spec.Creator)
			for _, sl := range spec.Slides {
				if len(sl.Bullets) > maxPptxBulletsPerSide {
					return mcp.ToolResult{}, fmt.Errorf("too many bullets on one slide: %d (max %d)", len(sl.Bullets), maxPptxBulletsPerSide)
				}
				if err := applyPptxSlide(pres, sl); err != nil {
					return mcp.ToolResult{}, err
				}
			}

			if err := pres.Save(outPath); err != nil {
				return mcp.ToolResult{}, fmt.Errorf("saving pptx: %w", err)
			}
			return mcp.ToolResult{Content: []mcp.ContentBlock{mcp.TextContent(fmt.Sprintf("Created %s", outPath))}}, nil
		},
	}
}

func applyPptxSlide(pres *pptx.Presentation, sl pptxSlide) error {
	slide := pres.AddSlide()
	y := 36.0

	if sl.Title != "" {
		title := slide.AddTextBox(36, y, 860, 60)
		title.AddParagraph().AddText(sl.Title).Bold().Size(28)
		y += 80
	}

	if len(sl.Bullets) > 0 {
		height := float64(len(sl.Bullets))*28 + 20
		body := slide.AddTextBox(36, y, 860, height)
		for _, bullet := range sl.Bullets {
			p := body.AddParagraph()
			p.SetBullet(0)
			p.AddText(bullet).Size(18)
		}
		y += height + 20
	}

	if len(sl.Rows) > 0 {
		cols := 0
		for _, row := range sl.Rows {
			if len(row) > cols {
				cols = len(row)
			}
		}
		height := float64(len(sl.Rows)) * 28
		tbl := slide.AddTable(len(sl.Rows), cols, 36, y, 860, height)
		for r, row := range sl.Rows {
			for c, text := range row {
				tbl.Cell(r, c).SetText(text)
			}
		}
	}
	return nil
}
