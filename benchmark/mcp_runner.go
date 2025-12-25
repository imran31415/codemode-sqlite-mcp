package benchmark

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/arsheenali/codemode-sqlite-mcp/pkg/tools"
)

// MCPRunner runs benchmarks using the traditional MCP tool-call approach
type MCPRunner struct {
	registry *tools.Registry
	apiKey   string
	model    string
}

// NewMCPRunner creates a new MCP runner
func NewMCPRunner(registry *tools.Registry, apiKey string) *MCPRunner {
	return &MCPRunner{
		registry: registry,
		apiKey:   apiKey,
		model:    "claude-sonnet-4-20250514",
	}
}

// Run executes a scenario using MCP tool calls
func (r *MCPRunner) Run(scenario Scenario) Result {
	start := time.Now()

	result := Result{
		Scenario: scenario.Name,
		Approach: "mcp",
	}

	// Build tools for Claude
	toolDefs := r.buildToolDefinitions()

	// Make initial API call
	messages := []map[string]interface{}{
		{"role": "user", "content": scenario.Task},
	}

	var totalTokens int
	var toolCalls int
	var outputs []string

	// Agentic loop - keep calling until done
	for i := 0; i < 10; i++ { // Max 10 iterations
		resp, tokens, err := r.callAPI(messages, toolDefs)
		if err != nil {
			result.Success = false
			result.Error = err.Error()
			result.Duration = time.Since(start)
			return result
		}
		totalTokens += tokens

		// Check if we got a final response or tool calls
		stopReason := resp["stop_reason"].(string)

		// Extract content
		content := resp["content"].([]interface{})

		if stopReason == "end_turn" {
			// Final response - extract text
			for _, block := range content {
				b := block.(map[string]interface{})
				if b["type"] == "text" {
					outputs = append(outputs, b["text"].(string))
				}
			}
			break
		}

		if stopReason == "tool_use" {
			// Process tool calls
			var toolResults []map[string]interface{}

			for _, block := range content {
				b := block.(map[string]interface{})
				if b["type"] == "tool_use" {
					toolCalls++
					toolName := b["name"].(string)
					toolInput := b["input"].(map[string]interface{})
					toolID := b["id"].(string)

					// Execute the tool
					toolResult, err := r.registry.Call(toolName, toolInput)
					var resultContent string
					if err != nil {
						resultContent = fmt.Sprintf("Error: %v", err)
					} else {
						resultBytes, _ := json.Marshal(toolResult)
						resultContent = string(resultBytes)
					}

					toolResults = append(toolResults, map[string]interface{}{
						"type":        "tool_result",
						"tool_use_id": toolID,
						"content":     resultContent,
					})
				}
			}

			// Add assistant message and tool results
			messages = append(messages, map[string]interface{}{
				"role":    "assistant",
				"content": content,
			})
			messages = append(messages, map[string]interface{}{
				"role":    "user",
				"content": toolResults,
			})
		}
	}

	result.Success = true
	result.Duration = time.Since(start)
	result.TokensUsed = totalTokens
	result.ToolCalls = toolCalls
	result.Output = fmt.Sprintf("%v", outputs)

	return result
}

// buildToolDefinitions creates Claude tool definitions from the registry
func (r *MCPRunner) buildToolDefinitions() []map[string]interface{} {
	var toolDefs []map[string]interface{}

	for _, tool := range r.registry.ListTools() {
		properties := make(map[string]interface{})
		required := []string{}

		for _, param := range tool.Parameters {
			propType := "string"
			switch param.Type {
			case "number", "float64":
				propType = "number"
			case "integer", "int":
				propType = "integer"
			case "boolean", "bool":
				propType = "boolean"
			case "object", "map[string]interface{}":
				propType = "object"
			case "array", "[]interface{}":
				propType = "array"
			}

			properties[param.Name] = map[string]interface{}{
				"type":        propType,
				"description": param.Description,
			}

			if param.Required {
				required = append(required, param.Name)
			}
		}

		toolDefs = append(toolDefs, map[string]interface{}{
			"name":        tool.Name,
			"description": tool.Description,
			"input_schema": map[string]interface{}{
				"type":       "object",
				"properties": properties,
				"required":   required,
			},
		})
	}

	return toolDefs
}

// callAPI makes an API call to Claude
func (r *MCPRunner) callAPI(messages []map[string]interface{}, tools []map[string]interface{}) (map[string]interface{}, int, error) {
	reqBody := map[string]interface{}{
		"model":      r.model,
		"max_tokens": 4096,
		"messages":   messages,
		"tools":      tools,
	}

	reqData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(reqData))
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", r.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, 0, err
	}

	// Extract token usage
	usage := result["usage"].(map[string]interface{})
	tokens := int(usage["input_tokens"].(float64) + usage["output_tokens"].(float64))

	return result, tokens, nil
}
