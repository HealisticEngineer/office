package main

import (
	"encoding/json"
	"fmt"

	"github.com/HealisticEngineer/office/docx"
	"github.com/HealisticEngineer/office/mcp"
)

const maxDocxBlocks = 5000

type docxSpec struct {
	Path    string      `json:"path"`
	Title   string      `json:"title"`
	Creator string      `json:"creator"`
	Blocks  []docxBlock `json:"blocks"`
}

type docxBlock struct {
	Type  string     `json:"type"` // "heading" | "paragraph" | "bullet_list" | "numbered_list" | "table"
	Text  string     `json:"text"`
	Level int        `json:"level"`
	Align string     `json:"align"` // "left" | "center" | "right" | "justify"
	Bold  bool       `json:"bold"`
	Items []string   `json:"items"` // for bullet_list / numbered_list
	Rows  [][]string `json:"rows"`  // for table
}

func createDocxTool(baseDir string) mcp.Tool {
	return mcp.Tool{
		Name:        "create_docx",
		Description: "Create a new Word (.docx) document from a simple structured spec (headings, paragraphs, lists, tables) and write it to disk.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":    map[string]any{"type": "string", "description": "Output file path (relative paths are resolved under the server's output directory)"},
				"title":   map[string]any{"type": "string"},
				"creator": map[string]any{"type": "string"},
				"blocks": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"type":  map[string]any{"type": "string", "enum": []string{"heading", "paragraph", "bullet_list", "numbered_list", "table"}},
							"text":  map[string]any{"type": "string"},
							"level": map[string]any{"type": "integer"},
							"align": map[string]any{"type": "string", "enum": []string{"left", "center", "right", "justify"}},
							"bold":  map[string]any{"type": "boolean"},
							"items": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
							"rows":  map[string]any{"type": "array", "items": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}},
						},
						"required": []string{"type"},
					},
				},
			},
			"required": []string{"path"},
		},
		Handler: func(rawArgs json.RawMessage) (mcp.ToolResult, error) {
			var spec docxSpec
			if err := json.Unmarshal(rawArgs, &spec); err != nil {
				return mcp.ToolResult{}, fmt.Errorf("invalid arguments: %w", err)
			}
			if len(spec.Blocks) > maxDocxBlocks {
				return mcp.ToolResult{}, fmt.Errorf("too many blocks: %d (max %d)", len(spec.Blocks), maxDocxBlocks)
			}
			outPath, err := resolveOutputPath(baseDir, spec.Path)
			if err != nil {
				return mcp.ToolResult{}, err
			}

			doc := docx.New().SetTitle(spec.Title).SetCreator(spec.Creator)
			for _, b := range spec.Blocks {
				if err := applyDocxBlock(doc, b); err != nil {
					return mcp.ToolResult{}, err
				}
			}

			if err := doc.Save(outPath); err != nil {
				return mcp.ToolResult{}, fmt.Errorf("saving docx: %w", err)
			}
			return mcp.ToolResult{Content: []mcp.ContentBlock{mcp.TextContent(fmt.Sprintf("Created %s", outPath))}}, nil
		},
	}
}

func applyDocxBlock(doc *docx.Document, b docxBlock) error {
	switch b.Type {
	case "heading":
		level := b.Level
		if level < 1 {
			level = 1
		}
		doc.AddHeading(b.Text, level)
	case "paragraph":
		p := doc.AddParagraph()
		if a := docxAlignment(b.Align); a != "" {
			p.SetAlignment(a)
		}
		r := p.AddText(b.Text)
		if b.Bold {
			r.Bold()
		}
	case "bullet_list":
		for _, item := range b.Items {
			doc.AddListItem(item, false, 0)
		}
	case "numbered_list":
		for _, item := range b.Items {
			doc.AddListItem(item, true, 0)
		}
	case "table":
		if len(b.Rows) == 0 {
			return nil
		}
		cols := 0
		for _, row := range b.Rows {
			if len(row) > cols {
				cols = len(row)
			}
		}
		tbl := doc.AddTable(len(b.Rows), cols)
		for r, row := range b.Rows {
			for c, text := range row {
				tbl.Cell(r, c).SetText(text)
			}
		}
	default:
		return fmt.Errorf("unknown block type %q", b.Type)
	}
	return nil
}

func docxAlignment(align string) docx.Alignment {
	switch align {
	case "left":
		return docx.AlignLeft
	case "center":
		return docx.AlignCenter
	case "right":
		return docx.AlignRight
	case "justify":
		return docx.AlignJustify
	default:
		return ""
	}
}
