// Package mcp implements the small subset of the Model Context Protocol
// (MCP) needed to expose Go functions as tools over the stdio transport:
// the initialize handshake, tools/list, and tools/call. It is built
// directly on internal/jsonrpc with no third-party MCP SDK.
package mcp

import (
	"encoding/json"
	"io"

	"github.com/HealisticEngineer/office/internal/jsonrpc"
)

// protocolVersion is the MCP protocol version this server implements.
const protocolVersion = "2024-11-05"

// ContentBlock is a single block of a tool result's content array.
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// TextContent builds a single text ContentBlock.
func TextContent(text string) ContentBlock {
	return ContentBlock{Type: "text", Text: text}
}

// ToolResult is the outcome of a tool call.
type ToolResult struct {
	Content []ContentBlock
	IsError bool
}

// ToolHandler executes a tool call given its raw JSON arguments.
type ToolHandler func(rawArgs json.RawMessage) (ToolResult, error)

// Tool describes a single callable tool exposed to MCP clients.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Handler     ToolHandler
}

// Server is an MCP server exposing a fixed set of tools over stdio.
type Server struct {
	name    string
	version string

	tools     map[string]Tool
	toolOrder []string
}

// NewServer creates an MCP server that identifies itself with the given
// name/version during the initialize handshake.
func NewServer(name, version string) *Server {
	return &Server{name: name, version: version, tools: make(map[string]Tool)}
}

// AddTool registers a tool. Tools are listed (via tools/list) in the order
// they were added.
func (s *Server) AddTool(t Tool) {
	if _, exists := s.tools[t.Name]; !exists {
		s.toolOrder = append(s.toolOrder, t.Name)
	}
	s.tools[t.Name] = t
}

// Serve runs the MCP server, reading JSON-RPC requests from r and writing
// responses to w, until r is closed.
func (s *Server) Serve(r io.Reader, w io.Writer) error {
	rpc := jsonrpc.NewServer(r, w)

	rpc.Handle("initialize", s.handleInitialize)
	rpc.HandleNotification("notifications/initialized", func(json.RawMessage) {})
	rpc.Handle("tools/list", s.handleToolsList)
	rpc.Handle("tools/call", s.handleToolsCall)
	rpc.Handle("ping", func(json.RawMessage) (any, *jsonrpc.ErrorObject) {
		return map[string]any{}, nil
	})

	return rpc.Serve()
}

func (s *Server) handleInitialize(params json.RawMessage) (any, *jsonrpc.ErrorObject) {
	var req struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &req)

	version := protocolVersion
	if req.ProtocolVersion != "" {
		// Best-effort: agree to whatever version the client asked for
		// rather than maintaining a compatibility matrix, since this
		// server only implements the small stable subset of MCP used
		// here (initialize/tools/list/tools/call).
		version = req.ProtocolVersion
	}

	return map[string]any{
		"protocolVersion": version,
		"capabilities": map[string]any{
			"tools": map[string]any{},
		},
		"serverInfo": map[string]any{
			"name":    s.name,
			"version": s.version,
		},
	}, nil
}

func (s *Server) handleToolsList(params json.RawMessage) (any, *jsonrpc.ErrorObject) {
	tools := make([]map[string]any, 0, len(s.toolOrder))
	for _, name := range s.toolOrder {
		t := s.tools[name]
		schema := t.InputSchema
		if schema == nil {
			schema = map[string]any{"type": "object"}
		}
		tools = append(tools, map[string]any{
			"name":        t.Name,
			"description": t.Description,
			"inputSchema": schema,
		})
	}
	return map[string]any{"tools": tools}, nil
}

func (s *Server) handleToolsCall(params json.RawMessage) (any, *jsonrpc.ErrorObject) {
	var req struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, jsonrpc.NewError(jsonrpc.CodeInvalidParams, "invalid tools/call params: "+err.Error())
	}

	t, ok := s.tools[req.Name]
	if !ok {
		return nil, jsonrpc.NewError(jsonrpc.CodeInvalidParams, "unknown tool: "+req.Name)
	}

	result, err := t.Handler(req.Arguments)
	if err != nil {
		return map[string]any{
			"content": []ContentBlock{TextContent(err.Error())},
			"isError": true,
		}, nil
	}
	return map[string]any{
		"content": result.Content,
		"isError": result.IsError,
	}, nil
}
