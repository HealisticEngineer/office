package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestServerHandshakeListAndCall(t *testing.T) {
	s := NewServer("test-server", "0.1.0")
	s.AddTool(Tool{
		Name:        "echo",
		Description: "Echoes the given text back",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"text": map[string]any{"type": "string"}},
			"required":   []string{"text"},
		},
		Handler: func(rawArgs json.RawMessage) (ToolResult, error) {
			var args struct {
				Text string `json:"text"`
			}
			if err := json.Unmarshal(rawArgs, &args); err != nil {
				return ToolResult{}, err
			}
			if args.Text == "fail" {
				return ToolResult{}, errors.New("boom")
			}
			return ToolResult{Content: []ContentBlock{TextContent(args.Text)}}, nil
		},
	})

	in := strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}` + "\n" +
			`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
			`{"jsonrpc":"2.0","id":2,"method":"tools/list"}` + "\n" +
			`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hi"}}}` + "\n" +
			`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"echo","arguments":{"text":"fail"}}}` + "\n" +
			`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"nope","arguments":{}}}` + "\n",
	)
	var out bytes.Buffer
	if err := s.Serve(in, &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}

	scanner := bufio.NewScanner(&out)
	var responses []map[string]any
	for scanner.Scan() {
		var m map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &m); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		responses = append(responses, m)
	}
	if len(responses) != 5 {
		t.Fatalf("expected 5 responses, got %d: %+v", len(responses), responses)
	}

	initResult := responses[0]["result"].(map[string]any)
	if initResult["protocolVersion"] != "2024-11-05" {
		t.Errorf("unexpected protocolVersion: %v", initResult["protocolVersion"])
	}
	serverInfo := initResult["serverInfo"].(map[string]any)
	if serverInfo["name"] != "test-server" {
		t.Errorf("unexpected serverInfo.name: %v", serverInfo["name"])
	}

	listResult := responses[1]["result"].(map[string]any)
	tools := listResult["tools"].([]any)
	if len(tools) != 1 || tools[0].(map[string]any)["name"] != "echo" {
		t.Errorf("unexpected tools/list result: %v", tools)
	}

	callResult := responses[2]["result"].(map[string]any)
	if callResult["isError"] != false {
		t.Errorf("expected isError=false, got %v", callResult["isError"])
	}
	content := callResult["content"].([]any)[0].(map[string]any)
	if content["text"] != "hi" {
		t.Errorf("unexpected echoed text: %v", content["text"])
	}

	failResult := responses[3]["result"].(map[string]any)
	if failResult["isError"] != true {
		t.Errorf("expected isError=true for handler error, got %v", failResult)
	}

	if responses[4]["error"] == nil {
		t.Errorf("expected a jsonrpc error for an unknown tool, got %+v", responses[4])
	}
}
