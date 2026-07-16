package main

import (
	"encoding/json"
	"fmt"

	"github.com/HealisticEngineer/office/mcp"
	"github.com/HealisticEngineer/office/xlsx"
)

const (
	maxXlsxSheets       = 200
	maxXlsxCellsPerBook = 500000
)

type xlsxSpec struct {
	Path    string      `json:"path"`
	Title   string      `json:"title"`
	Creator string      `json:"creator"`
	Sheets  []xlsxSheet `json:"sheets"`
}

type xlsxSheet struct {
	Name string  `json:"name"`
	Rows [][]any `json:"rows"`
}

func createXlsxTool(baseDir string) mcp.Tool {
	return mcp.Tool{
		Name:        "create_xlsx",
		Description: "Create a new Excel (.xlsx) workbook from a simple structured spec (one or more sheets, each a 2D array of cell values) and write it to disk.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":    map[string]any{"type": "string", "description": "Output file path (relative paths are resolved under the server's output directory)"},
				"title":   map[string]any{"type": "string"},
				"creator": map[string]any{"type": "string"},
				"sheets": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"name": map[string]any{"type": "string"},
							"rows": map[string]any{
								"type":  "array",
								"items": map[string]any{"type": "array", "items": map[string]any{}},
							},
						},
						"required": []string{"name", "rows"},
					},
				},
			},
			"required": []string{"path", "sheets"},
		},
		Handler: func(rawArgs json.RawMessage) (mcp.ToolResult, error) {
			var spec xlsxSpec
			if err := json.Unmarshal(rawArgs, &spec); err != nil {
				return mcp.ToolResult{}, fmt.Errorf("invalid arguments: %w", err)
			}
			if len(spec.Sheets) > maxXlsxSheets {
				return mcp.ToolResult{}, fmt.Errorf("too many sheets: %d (max %d)", len(spec.Sheets), maxXlsxSheets)
			}
			outPath, err := resolveOutputPath(baseDir, spec.Path)
			if err != nil {
				return mcp.ToolResult{}, err
			}

			wb := xlsx.New().SetTitle(spec.Title).SetCreator(spec.Creator)
			totalCells := 0
			for _, sh := range spec.Sheets {
				sheet := wb.AddSheet(sh.Name)
				for r, row := range sh.Rows {
					for c, val := range row {
						totalCells++
						if totalCells > maxXlsxCellsPerBook {
							return mcp.ToolResult{}, fmt.Errorf("too many cells across all sheets (max %d)", maxXlsxCellsPerBook)
						}
						if val != nil {
							sheet.SetCell(r, c, val)
						}
					}
				}
			}

			if err := wb.Save(outPath); err != nil {
				return mcp.ToolResult{}, fmt.Errorf("saving xlsx: %w", err)
			}
			return mcp.ToolResult{Content: []mcp.ContentBlock{mcp.TextContent(fmt.Sprintf("Created %s", outPath))}}, nil
		},
	}
}
