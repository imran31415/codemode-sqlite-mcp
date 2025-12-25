package mcp

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// HTTPTransport handles MCP communication over HTTP
type HTTPTransport struct {
	server *Server
	port   string
}

// NewHTTPTransport creates a new HTTP transport
func NewHTTPTransport(server *Server, port string) *HTTPTransport {
	return &HTTPTransport{
		server: server,
		port:   port,
	}
}

// Run starts the HTTP server
func (t *HTTPTransport) Run() error {
	http.HandleFunc("/mcp", t.handleMCP)
	http.HandleFunc("/health", t.handleHealth)

	addr := fmt.Sprintf(":%s", t.port)
	log.Printf("Starting MCP HTTP server on http://localhost%s/mcp", addr)
	log.Printf("Health check available at http://localhost%s/health", addr)

	return http.ListenAndServe(addr, nil)
}

// handleMCP handles MCP requests
func (t *HTTPTransport) handleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request
	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		t.sendError(w, ParseError, "Parse error", nil)
		return
	}

	// Handle request
	resp := t.server.HandleRequest(&req)
	if resp == nil {
		// For requests that don't need a response, send empty success
		resp = &JSONRPCResponse{
			JSONRPC: "2.0",
			Result:  map[string]interface{}{},
			ID:      req.ID,
		}
	}

	// Send response
	t.sendResponse(w, resp)
}

// handleHealth handles health check requests
func (t *HTTPTransport) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"service": "codemode-sqlite-mcp",
	})
}

// sendResponse sends a JSON-RPC response
func (t *HTTPTransport) sendResponse(w http.ResponseWriter, resp *JSONRPCResponse) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// sendError sends an error response
func (t *HTTPTransport) sendError(w http.ResponseWriter, code int, message string, id interface{}) {
	resp := &JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &RPCError{
			Code:    code,
			Message: message,
		},
		ID: id,
	}
	t.sendResponse(w, resp)
}
