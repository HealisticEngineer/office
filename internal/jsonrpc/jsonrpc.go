// Package jsonrpc implements a minimal JSON-RPC 2.0 message layer over a
// newline-delimited stdio transport (one JSON message per line), matching
// the framing MCP uses for its stdio transport. It has no third-party
// dependencies.
package jsonrpc

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// Standard JSON-RPC 2.0 error codes.
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603
)

// ErrorObject is a JSON-RPC 2.0 error object.
type ErrorObject struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *ErrorObject) Error() string {
	return fmt.Sprintf("jsonrpc error %d: %s", e.Code, e.Message)
}

// NewError creates an *ErrorObject.
func NewError(code int, message string) *ErrorObject {
	return &ErrorObject{Code: code, Message: message}
}

// inMessage is the wire shape of an incoming request or notification. A
// message is a notification (no reply expected) when ID is nil/absent.
type inMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// outMessage is the wire shape of a response.
type outMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *ErrorObject    `json:"error,omitempty"`
}

// RequestHandler handles a request and returns its result, or a non-nil
// *ErrorObject on failure.
type RequestHandler func(params json.RawMessage) (result any, errObj *ErrorObject)

// NotificationHandler handles a notification (no response is sent).
type NotificationHandler func(params json.RawMessage)

// Server reads newline-delimited JSON-RPC 2.0 messages from an input stream,
// dispatches them to registered handlers by method name, and writes
// responses (for requests only) to an output stream.
type Server struct {
	requestHandlers      map[string]RequestHandler
	notificationHandlers map[string]NotificationHandler

	in *bufio.Scanner

	outMu sync.Mutex
	out   *bufio.Writer
}

// NewServer creates a Server reading from r and writing responses to w.
func NewServer(r io.Reader, w io.Writer) *Server {
	scanner := bufio.NewScanner(r)
	// Document specs can be sizable; allow generous line lengths (16 MiB).
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	return &Server{
		requestHandlers:      make(map[string]RequestHandler),
		notificationHandlers: make(map[string]NotificationHandler),
		in:                   scanner,
		out:                  bufio.NewWriter(w),
	}
}

// Handle registers a handler for request method name.
func (s *Server) Handle(method string, h RequestHandler) {
	s.requestHandlers[method] = h
}

// HandleNotification registers a handler for notification method name.
func (s *Server) HandleNotification(method string, h NotificationHandler) {
	s.notificationHandlers[method] = h
}

// Serve reads and dispatches messages until the input stream is closed
// (io.EOF) or a read error occurs.
func (s *Server) Serve() error {
	for s.in.Scan() {
		line := bytes.TrimSpace(s.in.Bytes())
		if len(line) == 0 {
			continue
		}
		s.dispatch(line)
	}
	return s.in.Err()
}

func (s *Server) dispatch(line []byte) {
	var msg inMessage
	if err := json.Unmarshal(line, &msg); err != nil {
		s.writeResponse(nil, nil, NewError(CodeParseError, "parse error: "+err.Error()))
		return
	}

	isNotification := len(msg.ID) == 0

	if msg.Method == "" {
		// Not a request/notification we can handle (e.g. a response
		// message echoed back to us); silently ignore.
		return
	}

	if isNotification {
		if h, ok := s.notificationHandlers[msg.Method]; ok {
			h(msg.Params)
		}
		return
	}

	h, ok := s.requestHandlers[msg.Method]
	if !ok {
		s.writeResponse(msg.ID, nil, NewError(CodeMethodNotFound, "method not found: "+msg.Method))
		return
	}
	result, errObj := h(msg.Params)
	s.writeResponse(msg.ID, result, errObj)
}

func (s *Server) writeResponse(id json.RawMessage, result any, errObj *ErrorObject) {
	if id == nil {
		id = json.RawMessage("null")
	}
	out := outMessage{JSONRPC: "2.0", ID: id, Result: result, Error: errObj}
	data, err := json.Marshal(out)
	if err != nil {
		return
	}

	s.outMu.Lock()
	defer s.outMu.Unlock()
	s.out.Write(data)
	s.out.WriteByte('\n')
	s.out.Flush()
}
