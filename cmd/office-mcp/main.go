// Command office-mcp runs an MCP (Model Context Protocol) server over stdio
// that exposes four tools for creating new Office/PDF documents:
// create_docx, create_pptx, create_xlsx, and create_pdf. Each tool writes
// its output to disk under a configurable base output directory.
package main

import (
	"fmt"
	"os"

	"github.com/HealisticEngineer/office/mcp"
)

func main() {
	baseDir := os.Getenv("OFFICE_MCP_OUTPUT_DIR")
	if baseDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintln(os.Stderr, "office-mcp: cannot determine working directory:", err)
			os.Exit(1)
		}
		baseDir = wd
	}

	server := mcp.NewServer("office-mcp", "0.1.0")
	server.AddTool(createDocxTool(baseDir))
	server.AddTool(createPptxTool(baseDir))
	server.AddTool(createXlsxTool(baseDir))
	server.AddTool(createPdfTool(baseDir))

	if err := server.Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "office-mcp: server error:", err)
		os.Exit(1)
	}
}
