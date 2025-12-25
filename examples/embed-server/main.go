// Example: Embedding the MCP server in your application
//
// This example demonstrates how to embed the codemode-sqlite-mcp
// server within your own Go application, allowing you to expose
// SQLite tools via MCP alongside your own custom functionality.
//
// This is useful when you want to:
// - Add custom tools to the MCP server
// - Integrate with existing HTTP servers
// - Add authentication or middleware

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/imran31415/codemode-sqlite-mcp/pkg/mcp"
	"github.com/imran31415/codemode-sqlite-mcp/pkg/tools"
)

func main() {
	// Initialize database
	if err := tools.InitDB("./embedded.db"); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer tools.CloseDB()

	// Create registry and add custom tools
	registry := tools.NewRegistry()

	// Add a custom tool
	registry.Register(&tools.ToolInfo{
		Name:        "health_check",
		Description: "Check the health status of the database and server",
		Parameters:  []tools.ParamInfo{},
		Function: func(args map[string]interface{}) (interface{}, error) {
			// Custom health check logic
			dbInfo, _ := registry.Call("db_info", nil)
			return map[string]interface{}{
				"status":   "healthy",
				"database": dbInfo,
			}, nil
		},
	})

	// Create MCP server
	server := mcp.NewServer(registry)

	// Set up HTTP routes
	mux := http.NewServeMux()

	// MCP endpoint
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse the request
		var req mcp.JSONRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, -32700, "Parse error")
			return
		}

		// Handle the request
		resp := server.HandleRequest(&req)
		if resp == nil {
			// No response needed (e.g., notifications)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Write response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// Custom health endpoint (non-MCP)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		result, _ := registry.Call("health_check", nil)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})

	// List available tools
	mux.HandleFunc("/tools", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"tools": registry.List(),
			"count": registry.Count(),
		})
	})

	// Start server
	addr := ":8085"
	fmt.Printf("Starting embedded MCP server on http://localhost%s\n", addr)
	fmt.Println("Endpoints:")
	fmt.Println("  POST /mcp    - MCP protocol endpoint")
	fmt.Println("  GET  /health - Health check")
	fmt.Println("  GET  /tools  - List available tools")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"jsonrpc": "2.0",
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
		},
		"id": nil,
	})
}
