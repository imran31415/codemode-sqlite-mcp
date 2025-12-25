package codemode

import (
	"os"
	"strings"
	"testing"

	"github.com/imran31415/codemode-sqlite-mcp/pkg/tools"
)

func setupTestDB(t *testing.T) {
	t.Helper()
	dbPath := "test_agent.db"
	os.Remove(dbPath)
	if err := tools.InitDB(dbPath); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	t.Cleanup(func() {
		tools.CloseDB()
		os.Remove(dbPath)
	})
}

func TestNewAgent(t *testing.T) {
	registry := tools.NewRegistry()
	config := AgentConfig{
		APIKey: "test-key",
	}

	agent := NewAgent(registry, config)

	if agent == nil {
		t.Fatal("Expected non-nil agent")
	}

	if agent.apiKey != "test-key" {
		t.Errorf("Expected apiKey 'test-key', got %s", agent.apiKey)
	}

	// Should have default model
	if agent.model == "" {
		t.Error("Expected non-empty default model")
	}

	// Should have default API URL
	if agent.apiURL == "" {
		t.Error("Expected non-empty default API URL")
	}
}

func TestNewAgent_CustomConfig(t *testing.T) {
	registry := tools.NewRegistry()
	config := AgentConfig{
		APIKey: "test-key",
		Model:  "custom-model",
		APIURL: "https://custom.api.com",
	}

	agent := NewAgent(registry, config)

	if agent.model != "custom-model" {
		t.Errorf("Expected model 'custom-model', got %s", agent.model)
	}

	if agent.apiURL != "https://custom.api.com" {
		t.Errorf("Expected API URL 'https://custom.api.com', got %s", agent.apiURL)
	}
}

func TestAgent_GetDocumentation(t *testing.T) {
	registry := tools.NewRegistry()
	agent := NewAgent(registry, AgentConfig{APIKey: "test"})

	doc := agent.GetDocumentation()

	if doc == "" {
		t.Error("Expected non-empty documentation")
	}

	// Should contain tool names
	if !strings.Contains(doc, "db_info") {
		t.Error("Documentation should contain 'db_info'")
	}

	if !strings.Contains(doc, "query") {
		t.Error("Documentation should contain 'query'")
	}
}

func TestAgent_SetModel(t *testing.T) {
	registry := tools.NewRegistry()
	agent := NewAgent(registry, AgentConfig{APIKey: "test"})

	agent.SetModel("new-model")

	if agent.model != "new-model" {
		t.Errorf("Expected model 'new-model', got %s", agent.model)
	}
}

func TestAgent_BuildSystemPrompt(t *testing.T) {
	setupTestDB(t)

	registry := tools.NewRegistry()
	agent := NewAgent(registry, AgentConfig{APIKey: "test"})

	prompt := agent.buildSystemPrompt()

	if prompt == "" {
		t.Error("Expected non-empty system prompt")
	}

	// Should contain base prompt content
	if !strings.Contains(prompt, "registryCall") {
		t.Error("System prompt should mention registryCall")
	}

	// Should contain available tools
	if !strings.Contains(prompt, "db_info") {
		t.Error("System prompt should list db_info tool")
	}
}

func TestGetSystemPromptWithContext(t *testing.T) {
	prompt := GetSystemPromptWithContext("db info here", "table list here")

	if !strings.Contains(prompt, "db info here") {
		t.Error("Prompt should contain db info")
	}

	if !strings.Contains(prompt, "table list here") {
		t.Error("Prompt should contain table list")
	}

	if !strings.Contains(prompt, "Current Database State") {
		t.Error("Prompt should contain context section")
	}
}

func TestGetSystemPromptWithContext_Empty(t *testing.T) {
	prompt := GetSystemPromptWithContext("", "")

	// Should still contain base prompt
	if !strings.Contains(prompt, "registryCall") {
		t.Error("Prompt should contain base content")
	}
}

func TestSystemPrompt_ContainsAllTools(t *testing.T) {
	expectedTools := []string{
		"db_info",
		"list_tables",
		"get_table_schema",
		"create_record",
		"read_records",
		"update_records",
		"delete_records",
		"query",
	}

	for _, tool := range expectedTools {
		if !strings.Contains(SystemPrompt, tool) {
			t.Errorf("SystemPrompt should document '%s' tool", tool)
		}
	}
}

func TestSystemPrompt_ContainsCodeExample(t *testing.T) {
	if !strings.Contains(SystemPrompt, "package main") {
		t.Error("SystemPrompt should contain example with 'package main'")
	}

	if !strings.Contains(SystemPrompt, "func main()") {
		t.Error("SystemPrompt should contain example with 'func main()'")
	}
}

func TestExecutionResult_Fields(t *testing.T) {
	result := &ExecutionResult{
		Code:       "test code",
		Output:     "test output",
		Success:    true,
		TokensUsed: 100,
	}

	if result.Code != "test code" {
		t.Errorf("Expected Code 'test code', got %s", result.Code)
	}

	if result.Output != "test output" {
		t.Errorf("Expected Output 'test output', got %s", result.Output)
	}

	if !result.Success {
		t.Error("Expected Success to be true")
	}

	if result.TokensUsed != 100 {
		t.Errorf("Expected TokensUsed 100, got %d", result.TokensUsed)
	}
}
