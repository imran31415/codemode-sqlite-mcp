package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

// StdioTransport handles MCP communication over stdin/stdout
type StdioTransport struct {
	server *Server
	reader *bufio.Reader
	writer io.Writer
}

// NewStdioTransport creates a new stdio transport
func NewStdioTransport(server *Server) *StdioTransport {
	return &StdioTransport{
		server: server,
		reader: bufio.NewReader(os.Stdin),
		writer: os.Stdout,
	}
}

// Run starts the stdio transport loop
func (t *StdioTransport) Run() error {
	log.Println("Starting MCP stdio transport...")

	for {
		// Read a line from stdin
		line, err := t.reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				log.Println("EOF received, shutting down")
				return nil
			}
			return fmt.Errorf("error reading from stdin: %w", err)
		}

		// Skip empty lines
		if len(line) <= 1 {
			continue
		}

		// Parse the request
		req, err := ParseRequest(line)
		if err != nil {
			t.sendError(ParseError, "Parse error", nil)
			continue
		}

		// Handle the request
		resp := t.server.HandleRequest(req)
		if resp == nil {
			// Some requests don't need a response (like "initialized")
			continue
		}

		// Send the response
		if err := t.sendResponse(resp); err != nil {
			log.Printf("Error sending response: %v", err)
		}
	}
}

// sendResponse sends a JSON-RPC response
func (t *StdioTransport) sendResponse(resp *JSONRPCResponse) error {
	data, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("error marshaling response: %w", err)
	}

	// Write response followed by newline
	_, err = fmt.Fprintf(t.writer, "%s\n", data)
	return err
}

// sendError sends an error response
func (t *StdioTransport) sendError(code int, message string, id interface{}) {
	resp := &JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &RPCError{
			Code:    code,
			Message: message,
		},
		ID: id,
	}
	t.sendResponse(resp)
}
