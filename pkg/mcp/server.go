package mcp

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/imran31415/codemode-sqlite-mcp/pkg/tools"
)

// Server handles MCP protocol operations
type Server struct {
	registry    *tools.Registry
	serverName  string
	version     string
	initialized bool
}

// NewServer creates a new MCP server
func NewServer(registry *tools.Registry) *Server {
	return &Server{
		registry:   registry,
		serverName: "codemode-sqlite-mcp",
		version:    "1.0.0",
	}
}

// HandleRequest processes a JSON-RPC request and returns a response
func (s *Server) HandleRequest(req *JSONRPCRequest) *JSONRPCResponse {
	log.Printf("MCP Request: %s", req.Method)

	var result interface{}
	var err error

	switch req.Method {
	case "initialize":
		result, err = s.handleInitialize(req.Params)
	case "initialized":
		// Client acknowledgment, no response needed
		return nil
	case "tools/list":
		result = s.handleToolsList()
	case "tools/call":
		result, err = s.handleToolsCall(req.Params)
	case "resources/list":
		result = s.handleResourcesList()
	case "ping":
		result = map[string]interface{}{}
	default:
		return s.errorResponse(MethodNotFound, fmt.Sprintf("Method not found: %s", req.Method), req.ID)
	}

	if err != nil {
		return s.errorResponse(ServerError, err.Error(), req.ID)
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      req.ID,
	}
}

// handleInitialize handles the initialize request
func (s *Server) handleInitialize(params map[string]interface{}) (*InitializeResult, error) {
	s.initialized = true

	return &InitializeResult{
		ProtocolVersion: "2024-11-05",
		ServerInfo: ServerInfo{
			Name:    s.serverName,
			Version: s.version,
		},
		Capabilities: Capabilities{
			Tools: &ToolsCapability{
				ListChanged: false,
			},
		},
	}, nil
}

// handleToolsList returns the list of available tools
func (s *Server) handleToolsList() *ToolsList {
	toolsList := s.registry.ListTools()
	mcpTools := make([]MCPTool, len(toolsList))

	for i, tool := range toolsList {
		properties := make(map[string]interface{})
		required := []string{}

		for _, param := range tool.Parameters {
			propType := s.mapTypeToJSONSchema(param.Type)

			properties[param.Name] = map[string]interface{}{
				"type":        propType,
				"description": param.Description,
			}

			if param.Required {
				required = append(required, param.Name)
			}
		}

		mcpTools[i] = MCPTool{
			Name:        tool.Name,
			Description: tool.Description,
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": properties,
				"required":   required,
			},
		}
	}

	return &ToolsList{Tools: mcpTools}
}

// handleToolsCall executes a tool
func (s *Server) handleToolsCall(params map[string]interface{}) (*ToolCallResult, error) {
	toolName, ok := params["name"].(string)
	if !ok {
		return nil, fmt.Errorf("tool name required")
	}

	arguments, ok := params["arguments"].(map[string]interface{})
	if !ok {
		arguments = make(map[string]interface{})
	}

	log.Printf("Executing tool: %s", toolName)
	result, err := s.registry.Call(toolName, arguments)
	if err != nil {
		return nil, err
	}

	// Format result as MCP content
	resultJSON, _ := json.Marshal(result)
	return &ToolCallResult{
		Content: []ContentBlock{
			{
				Type: "text",
				Text: string(resultJSON),
			},
		},
	}, nil
}

// handleResourcesList returns an empty resources list
func (s *Server) handleResourcesList() *ResourcesList {
	return &ResourcesList{
		Resources: []MCPResource{},
	}
}

// errorResponse creates an error response
func (s *Server) errorResponse(code int, message string, id interface{}) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &RPCError{
			Code:    code,
			Message: message,
		},
		ID: id,
	}
}

// mapTypeToJSONSchema converts Go types to JSON Schema types
func (s *Server) mapTypeToJSONSchema(goType string) string {
	switch goType {
	case "string":
		return "string"
	case "int", "int32", "int64", "integer":
		return "integer"
	case "float32", "float64", "number":
		return "number"
	case "bool", "boolean":
		return "boolean"
	case "array", "[]interface{}":
		return "array"
	case "object", "map[string]interface{}":
		return "object"
	default:
		return "string"
	}
}

// ParseRequest parses a JSON-RPC request from bytes
func ParseRequest(data []byte) (*JSONRPCRequest, error) {
	var req JSONRPCRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return nil, fmt.Errorf("failed to parse request: %w", err)
	}
	return &req, nil
}

// SerializeResponse serializes a response to JSON
func SerializeResponse(resp *JSONRPCResponse) ([]byte, error) {
	return json.Marshal(resp)
}
