package jsonrpc

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestServeDispatchesRequestsAndNotifications(t *testing.T) {
	var notified bool
	in := strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"ping","params":{}}` + "\n" +
			`{"jsonrpc":"2.0","method":"notify","params":{}}` + "\n" +
			`{"jsonrpc":"2.0","id":"abc","method":"echo","params":{"x":42}}` + "\n" +
			`{"jsonrpc":"2.0","id":2,"method":"missing"}` + "\n",
	)
	var out bytes.Buffer
	s := NewServer(in, &out)
	s.Handle("ping", func(params json.RawMessage) (any, *ErrorObject) {
		return map[string]string{"pong": "true"}, nil
	})
	s.HandleNotification("notify", func(params json.RawMessage) {
		notified = true
	})
	s.Handle("echo", func(params json.RawMessage) (any, *ErrorObject) {
		var v struct {
			X int `json:"x"`
		}
		json.Unmarshal(params, &v)
		return v, nil
	})

	if err := s.Serve(); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	if !notified {
		t.Errorf("expected notification handler to run")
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
	if len(responses) != 3 {
		t.Fatalf("expected 3 responses (no response for notification), got %d: %v", len(responses), responses)
	}

	if id := responses[0]["id"]; id != float64(1) {
		t.Errorf("response[0] id = %v, want 1", id)
	}
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["pong"] != "true" {
		t.Errorf("response[0] result = %v", responses[0]["result"])
	}

	if id := responses[1]["id"]; id != "abc" {
		t.Errorf("response[1] id = %v, want abc", id)
	}

	if responses[2]["error"] == nil {
		t.Errorf("expected error for missing method, got %v", responses[2])
	}
}
