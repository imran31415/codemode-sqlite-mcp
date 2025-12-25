package benchmark

import (
	"context"
	"time"

	"github.com/arsheenali/codemode-sqlite-mcp/codemode"
	"github.com/arsheenali/codemode-sqlite-mcp/pkg/tools"
)

// CodemodeRunner runs benchmarks using the codemode approach
type CodemodeRunner struct {
	agent *codemode.Agent
}

// NewCodemodeRunner creates a new codemode runner
func NewCodemodeRunner(registry *tools.Registry, apiKey string) *CodemodeRunner {
	agent := codemode.NewAgent(registry, codemode.AgentConfig{
		APIKey: apiKey,
	})
	return &CodemodeRunner{agent: agent}
}

// Run executes a scenario and returns the result
func (r *CodemodeRunner) Run(scenario Scenario) Result {
	start := time.Now()

	execResult, err := r.agent.Execute(context.Background(), scenario.Task)

	result := Result{
		Scenario:  scenario.Name,
		Approach:  "codemode",
		Duration:  time.Since(start),
		ToolCalls: 1, // Codemode generates and runs code in one call
	}

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		return result
	}

	result.Success = execResult.Success
	result.TokensUsed = execResult.TokensUsed
	result.Output = execResult.Output
	result.GeneratedCode = execResult.Code

	if !execResult.Success {
		result.Error = execResult.Error
	}

	return result
}
