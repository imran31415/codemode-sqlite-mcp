package mcp

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/imran31415/codemode-sqlite-mcp/pkg/tools"
)

func setupTestDB(t *testing.T) {
	t.Helper()
	dbPath := "test_mcp.db"
	os.Remove(dbPath)
	if err := tools.InitDB(dbPath); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	t.Cleanup(func() {
		tools.CloseDB()
		os.Remove(dbPath)
	})
}

func TestServer_HandleRequest_Initialize(t *testing.T) {
	registry := tools.NewRegistry()
	server := NewServer(registry)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "initialize",
		Params:  map[string]interface{}{},
		ID:      1,
	}

	resp := server.HandleRequest(req)

	if resp == nil {
		t.Fatal("Expected non-nil response")
	}

	if resp.Error != nil {
		t.Errorf("Unexpected error: %v", resp.Error)
	}

	result, ok := resp.Result.(*InitializeResult)
	if !ok {
		t.Fatal("Expected InitializeResult")
	}

	if result.ServerInfo.Name != "codemode-sqlite-mcp" {
		t.Errorf("Expected server name 'codemode-sqlite-mcp', got %s", result.ServerInfo.Name)
	}

	if result.ProtocolVersion == "" {
		t.Error("Expected non-empty protocol version")
	}
}

func TestServer_HandleRequest_ToolsList(t *testing.T) {
	registry := tools.NewRegistry()
	server := NewServer(registry)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		ID:      1,
	}

	resp := server.HandleRequest(req)

	if resp == nil {
		t.Fatal("Expected non-nil response")
	}

	if resp.Error != nil {
		t.Errorf("Unexpected error: %v", resp.Error)
	}

	result, ok := resp.Result.(*ToolsList)
	if !ok {
		t.Fatal("Expected ToolsList")
	}

	if len(result.Tools) != 8 {
		t.Errorf("Expected 8 tools, got %d", len(result.Tools))
	}

	// Check that each tool has required fields
	for _, tool := range result.Tools {
		if tool.Name == "" {
			t.Error("Expected non-empty tool name")
		}
		if tool.Description == "" {
			t.Error("Expected non-empty tool description")
		}
		if tool.InputSchema == nil {
			t.Error("Expected non-nil input schema")
		}
	}
}

func TestServer_HandleRequest_ToolsCall(t *testing.T) {
	setupTestDB(t)

	registry := tools.NewRegistry()
	server := NewServer(registry)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "db_info",
			"arguments": map[string]interface{}{},
		},
		ID: 1,
	}

	resp := server.HandleRequest(req)

	if resp == nil {
		t.Fatal("Expected non-nil response")
	}

	if resp.Error != nil {
		t.Errorf("Unexpected error: %v", resp.Error)
	}

	result, ok := resp.Result.(*ToolCallResult)
	if !ok {
		t.Fatal("Expected ToolCallResult")
	}

	if len(result.Content) == 0 {
		t.Error("Expected non-empty content")
	}

	if result.Content[0].Type != "text" {
		t.Errorf("Expected content type 'text', got %s", result.Content[0].Type)
	}
}

func TestServer_HandleRequest_ToolsCall_WithArgs(t *testing.T) {
	setupTestDB(t)

	registry := tools.NewRegistry()
	server := NewServer(registry)

	// First create a table using query
	createReq := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "query",
			"arguments": map[string]interface{}{
				"sql": "CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT)",
			},
		},
		ID: 1,
	}
	server.HandleRequest(createReq)

	// Now test read_records
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "read_records",
			"arguments": map[string]interface{}{
				"table": "test",
			},
		},
		ID: 2,
	}

	resp := server.HandleRequest(req)

	if resp.Error != nil {
		t.Errorf("Unexpected error: %v", resp.Error)
	}
}

func TestServer_HandleRequest_MethodNotFound(t *testing.T) {
	registry := tools.NewRegistry()
	server := NewServer(registry)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "unknown/method",
		ID:      1,
	}

	resp := server.HandleRequest(req)

	if resp == nil {
		t.Fatal("Expected non-nil response")
	}

	if resp.Error == nil {
		t.Fatal("Expected error response")
	}

	if resp.Error.Code != MethodNotFound {
		t.Errorf("Expected error code %d, got %d", MethodNotFound, resp.Error.Code)
	}
}

func TestServer_HandleRequest_ToolNotFound(t *testing.T) {
	setupTestDB(t)

	registry := tools.NewRegistry()
	server := NewServer(registry)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "nonexistent_tool",
			"arguments": map[string]interface{}{},
		},
		ID: 1,
	}

	resp := server.HandleRequest(req)

	if resp.Error == nil {
		t.Fatal("Expected error response")
	}

	if !strings.Contains(resp.Error.Message, "not found") {
		t.Errorf("Expected 'not found' in error message, got: %s", resp.Error.Message)
	}
}

func TestServer_HandleRequest_Ping(t *testing.T) {
	registry := tools.NewRegistry()
	server := NewServer(registry)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "ping",
		ID:      1,
	}

	resp := server.HandleRequest(req)

	if resp == nil {
		t.Fatal("Expected non-nil response")
	}

	if resp.Error != nil {
		t.Errorf("Unexpected error: %v", resp.Error)
	}
}

func TestServer_HandleRequest_ResourcesList(t *testing.T) {
	registry := tools.NewRegistry()
	server := NewServer(registry)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "resources/list",
		ID:      1,
	}

	resp := server.HandleRequest(req)

	if resp == nil {
		t.Fatal("Expected non-nil response")
	}

	if resp.Error != nil {
		t.Errorf("Unexpected error: %v", resp.Error)
	}

	result, ok := resp.Result.(*ResourcesList)
	if !ok {
		t.Fatal("Expected ResourcesList")
	}

	// Resources list should be empty for now
	if result.Resources == nil {
		t.Error("Expected non-nil resources list")
	}
}

func TestServer_HandleRequest_Initialized(t *testing.T) {
	registry := tools.NewRegistry()
	server := NewServer(registry)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "initialized",
		ID:      1,
	}

	resp := server.HandleRequest(req)

	// Initialized doesn't need a response
	if resp != nil {
		t.Error("Expected nil response for initialized")
	}
}

func TestParseRequest(t *testing.T) {
	data := []byte(`{"jsonrpc":"2.0","method":"tools/list","id":1}`)

	req, err := ParseRequest(data)
	if err != nil {
		t.Fatalf("ParseRequest() error = %v", err)
	}

	if req.Method != "tools/list" {
		t.Errorf("Expected method 'tools/list', got %s", req.Method)
	}

	if req.JSONRPC != "2.0" {
		t.Errorf("Expected jsonrpc '2.0', got %s", req.JSONRPC)
	}
}

func TestParseRequest_Invalid(t *testing.T) {
	data := []byte(`{invalid json}`)

	_, err := ParseRequest(data)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestSerializeResponse(t *testing.T) {
	resp := &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  map[string]interface{}{"status": "ok"},
		ID:      1,
	}

	data, err := SerializeResponse(resp)
	if err != nil {
		t.Fatalf("SerializeResponse() error = %v", err)
	}

	// Verify it can be parsed back
	var parsed JSONRPCResponse
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Failed to parse serialized response: %v", err)
	}

	if parsed.JSONRPC != "2.0" {
		t.Errorf("Expected jsonrpc '2.0', got %s", parsed.JSONRPC)
	}
}

func TestServer_MapTypeToJSONSchema(t *testing.T) {
	registry := tools.NewRegistry()
	server := NewServer(registry)

	tests := []struct {
		goType   string
		expected string
	}{
		{"string", "string"},
		{"int", "integer"},
		{"int64", "integer"},
		{"float64", "number"},
		{"bool", "boolean"},
		{"boolean", "boolean"},
		{"array", "array"},
		{"object", "object"},
		{"map[string]interface{}", "object"},
		{"unknown", "string"},
	}

	for _, tt := range tests {
		t.Run(tt.goType, func(t *testing.T) {
			result := server.mapTypeToJSONSchema(tt.goType)
			if result != tt.expected {
				t.Errorf("mapTypeToJSONSchema(%s) = %s, want %s", tt.goType, result, tt.expected)
			}
		})
	}
}
