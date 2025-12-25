package codemode

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/arsheenali/codemode-sqlite-mcp/pkg/executor"
	"github.com/arsheenali/codemode-sqlite-mcp/pkg/tools"
)

// Agent is the codemode agent that generates and executes code
type Agent struct {
	executor *executor.Executor
	registry *tools.Registry
	apiKey   string
	model    string
	apiURL   string
}

// AgentConfig contains configuration for the agent
type AgentConfig struct {
	APIKey string
	Model  string
	APIURL string
}

// NewAgent creates a new codemode agent
func NewAgent(registry *tools.Registry, config AgentConfig) *Agent {
	if config.Model == "" {
		config.Model = "claude-sonnet-4-20250514"
	}
	if config.APIURL == "" {
		config.APIURL = "https://api.anthropic.com/v1/messages"
	}

	return &Agent{
		executor: executor.NewExecutor(),
		registry: registry,
		apiKey:   config.APIKey,
		model:    config.Model,
		apiURL:   config.APIURL,
	}
}

// ExecutionResult contains the result of executing a task
type ExecutionResult struct {
	Code        string
	Output      string
	Success     bool
	Error       string
	Duration    time.Duration
	TokensUsed  int
	GeneratedAt time.Time
}

// Execute runs a natural language task
func (a *Agent) Execute(ctx context.Context, task string) (*ExecutionResult, error) {
	startTime := time.Now()
	result := &ExecutionResult{
		GeneratedAt: startTime,
	}

	// Step 1: Generate code from the task
	code, tokensUsed, err := a.generateCode(ctx, task)
	if err != nil {
		result.Error = fmt.Sprintf("code generation failed: %v", err)
		return result, err
	}
	result.Code = code
	result.TokensUsed = tokensUsed

	// Step 2: Execute the generated code
	execResult, err := a.executeCode(ctx, code)
	if err != nil {
		result.Error = fmt.Sprintf("execution failed: %v", err)
		result.Duration = time.Since(startTime)
		return result, err
	}

	result.Output = execResult.Stdout
	if execResult.Stderr != "" {
		result.Output += "\n" + execResult.Stderr
	}
	result.Success = execResult.Success
	if !execResult.Success {
		result.Error = execResult.Error
	}
	result.Duration = time.Since(startTime)

	return result, nil
}

// generateCode calls the LLM to generate code
func (a *Agent) generateCode(ctx context.Context, task string) (string, int, error) {
	// Build the system prompt with context
	systemPrompt := a.buildSystemPrompt()

	// Create the request
	reqBody := map[string]interface{}{
		"model":      a.model,
		"max_tokens": 4096,
		"system":     systemPrompt,
		"messages": []map[string]interface{}{
			{
				"role":    "user",
				"content": task,
			},
		},
	}

	reqData, err := json.Marshal(reqBody)
	if err != nil {
		return "", 0, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Make the API request
	req, err := http.NewRequestWithContext(ctx, "POST", a.apiURL, bytes.NewReader(reqData))
	if err != nil {
		return "", 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", a.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", 0, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var apiResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", 0, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(apiResp.Content) == 0 {
		return "", 0, fmt.Errorf("empty response from API")
	}

	code := apiResp.Content[0].Text
	tokens := apiResp.Usage.InputTokens + apiResp.Usage.OutputTokens

	return code, tokens, nil
}

// executeCode runs the generated code
func (a *Agent) executeCode(ctx context.Context, rawCode string) (*executor.ExecutionResult, error) {
	// Create the registry call function
	registryCall := func(name string, args map[string]interface{}) (interface{}, error) {
		return a.registry.Call(name, args)
	}

	// Execute using the executor
	return a.executor.ExecuteGeneratedCode(ctx, rawCode, 30*time.Second, registryCall)
}

// buildSystemPrompt builds the system prompt with current DB context
func (a *Agent) buildSystemPrompt() string {
	var dbInfo, tableList string

	// Try to get database info
	if result, err := a.registry.Call("db_info", nil); err == nil {
		if data, err := json.MarshalIndent(result, "", "  "); err == nil {
			dbInfo = string(data)
		}
	}

	// Try to get table list
	if result, err := a.registry.Call("list_tables", nil); err == nil {
		if data, err := json.MarshalIndent(result, "", "  "); err == nil {
			tableList = string(data)
		}
	}

	return GetSystemPromptWithContext(dbInfo, tableList)
}

// GetDocumentation returns the tool documentation
func (a *Agent) GetDocumentation() string {
	return a.registry.GetDocumentation()
}

// SetModel sets the LLM model to use
func (a *Agent) SetModel(model string) {
	a.model = model
}

// SetTimeout sets the execution timeout
func (a *Agent) SetTimeout(timeout time.Duration) {
	a.executor.SetDefaultTimeout(timeout)
}
