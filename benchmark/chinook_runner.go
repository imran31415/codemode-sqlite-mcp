package benchmark

import (
	"fmt"
	"strings"
	"time"
)

// RunChinookBenchmark runs the Chinook database benchmark
func RunChinookBenchmark(apiKey string) error {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║           CHINOOK DATABASE BENCHMARK                         ║")
	fmt.Println("║      Complex Multi-Table Queries & Analytics                 ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	scenarios := GetChinookScenarios()
	return runChinookComparison(apiKey, scenarios)
}

func runChinookComparison(apiKey string, scenarios []Scenario) error {
	var codemodeResults, mcpResults []Result

	for i, scenario := range scenarios {
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		fmt.Printf("Scenario %d/%d: %s [%s]\n", i+1, len(scenarios), scenario.Name, scenario.Complexity)
		fmt.Printf("Task: %s\n", scenario.Task)
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

		// Setup fresh database for codemode
		registry, cleanup, err := SetupChinookDatabase("chinook_benchmark.db")
		if err != nil {
			return fmt.Errorf("failed to setup Chinook DB: %w", err)
		}

		// Run codemode
		fmt.Println()
		fmt.Println("🤖 CODEMODE Approach:")
		codemodeRunner := NewCodemodeRunner(registry, apiKey)
		codemodeResult := codemodeRunner.Run(scenario)
		codemodeResults = append(codemodeResults, codemodeResult)
		printChinookResult(codemodeResult)

		// Reset database for MCP
		cleanup()
		registry, cleanup, _ = SetupChinookDatabase("chinook_benchmark.db")

		// Run MCP
		fmt.Println()
		fmt.Println("🔧 MCP Tool-Call Approach:")
		mcpRunner := NewMCPRunner(registry, apiKey)
		mcpResult := mcpRunner.Run(scenario)
		mcpResults = append(mcpResults, mcpResult)
		printChinookResult(mcpResult)

		cleanup()
		fmt.Println()
	}

	printChinookSummary(codemodeResults, mcpResults)
	return nil
}

func printChinookResult(r Result) {
	status := "✅ Success"
	if !r.Success {
		status = "❌ Failed"
	}

	fmt.Printf("   Status: %s\n", status)
	fmt.Printf("   Duration: %.2fs\n", r.Duration.Seconds())
	fmt.Printf("   Tokens: %d\n", r.TokensUsed)
	if r.Approach == "mcp" {
		fmt.Printf("   Tool Calls: %d\n", r.ToolCalls)
	}
	if r.Error != "" {
		fmt.Printf("   Error:\n")
		// Print error with indentation
		lines := strings.Split(r.Error, "\n")
		for _, line := range lines {
			if line != "" {
				fmt.Printf("      %s\n", line)
			}
		}
	}
	if r.Output != "" {
		outputDisplay := r.Output
		if len(outputDisplay) > 200 {
			outputDisplay = outputDisplay[:200] + "..."
		}
		fmt.Printf("   Output: %s\n", outputDisplay)
	}
	// Show generated code on failure for debugging
	if !r.Success && r.GeneratedCode != "" {
		fmt.Printf("   Generated Code (for debugging):\n")
		lines := strings.Split(r.GeneratedCode, "\n")
		for i, line := range lines {
			if i < 30 { // Show first 30 lines
				fmt.Printf("      %3d: %s\n", i+1, line)
			}
		}
		if len(lines) > 30 {
			fmt.Printf("      ... (%d more lines)\n", len(lines)-30)
		}
	}
}

func printChinookSummary(codemodeResults, mcpResults []Result) {
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║              CHINOOK BENCHMARK SUMMARY                       ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Calculate stats
	var cmSuccesses, mcpSuccesses int
	var cmTokens, mcpTokens int
	var cmDuration, mcpDuration time.Duration
	var mcpToolCalls int

	for _, r := range codemodeResults {
		if r.Success {
			cmSuccesses++
		}
		cmTokens += r.TokensUsed
		cmDuration += r.Duration
	}

	for _, r := range mcpResults {
		if r.Success {
			mcpSuccesses++
		}
		mcpTokens += r.TokensUsed
		mcpDuration += r.Duration
		mcpToolCalls += r.ToolCalls
	}

	n := len(codemodeResults)

	// Print per-scenario comparison
	fmt.Println("┌─────────────────────────┬───────────┬───────────┬───────────┬───────────┐")
	fmt.Println("│       Scenario          │ CM Status │MCP Status │ CM Tokens │MCP Tokens │")
	fmt.Println("├─────────────────────────┼───────────┼───────────┼───────────┼───────────┤")

	for i := range codemodeResults {
		cmStatus := "✅"
		if !codemodeResults[i].Success {
			cmStatus = "❌"
		}
		mcpStatus := "✅"
		if !mcpResults[i].Success {
			mcpStatus = "❌"
		}

		name := codemodeResults[i].Scenario
		if len(name) > 21 {
			name = name[:21] + ".."
		}

		fmt.Printf("│ %-23s │    %s     │    %s     │   %5d   │   %5d   │\n",
			name, cmStatus, mcpStatus,
			codemodeResults[i].TokensUsed, mcpResults[i].TokensUsed)
	}
	fmt.Println("└─────────────────────────┴───────────┴───────────┴───────────┴───────────┘")
	fmt.Println()

	// Overall stats
	fmt.Println("┌─────────────────────┬──────────────┬──────────────┬─────────────┐")
	fmt.Println("│       Metric        │   Codemode   │     MCP      │   Winner    │")
	fmt.Println("├─────────────────────┼──────────────┼──────────────┼─────────────┤")

	// Success Rate
	cmRate := float64(cmSuccesses) / float64(n) * 100
	mcpRate := float64(mcpSuccesses) / float64(n) * 100
	winner := "Tie"
	if cmRate > mcpRate {
		winner = "Codemode"
	} else if mcpRate > cmRate {
		winner = "MCP"
	}
	fmt.Printf("│ Success Rate        │    %5.1f%%    │    %5.1f%%    │ %-11s │\n", cmRate, mcpRate, winner)

	// Avg Duration
	cmAvgDur := cmDuration.Seconds() / float64(n)
	mcpAvgDur := mcpDuration.Seconds() / float64(n)
	winner = "Tie"
	if cmAvgDur < mcpAvgDur {
		winner = "Codemode"
	} else if mcpAvgDur < cmAvgDur {
		winner = "MCP"
	}
	fmt.Printf("│ Avg Duration        │   %5.2fs     │   %5.2fs     │ %-11s │\n", cmAvgDur, mcpAvgDur, winner)

	// Avg Tokens
	cmAvgTok := cmTokens / n
	mcpAvgTok := mcpTokens / n
	winner = "Tie"
	if cmAvgTok < mcpAvgTok {
		winner = "Codemode"
	} else if mcpAvgTok < cmAvgTok {
		winner = "MCP"
	}
	fmt.Printf("│ Avg Tokens          │    %5d     │    %5d     │ %-11s │\n", cmAvgTok, mcpAvgTok, winner)

	// Tool Calls
	fmt.Printf("│ Avg Tool Calls      │      1       │    %5.1f     │      -      │\n", float64(mcpToolCalls)/float64(n))

	fmt.Println("└─────────────────────┴──────────────┴──────────────┴─────────────┘")
	fmt.Println()

	// Efficiency metrics
	tokenSavings := float64(mcpTokens-cmTokens) / float64(mcpTokens) * 100
	timeSavings := (mcpDuration.Seconds() - cmDuration.Seconds()) / mcpDuration.Seconds() * 100

	fmt.Println("📊 Efficiency Metrics:")
	fmt.Printf("   Token Savings: %.1f%% fewer tokens with Codemode\n", tokenSavings)
	fmt.Printf("   Time Savings: %.1f%% faster with Codemode\n", timeSavings)
	fmt.Printf("   Total Tokens: Codemode=%d, MCP=%d\n", cmTokens, mcpTokens)
	fmt.Printf("   Total Duration: Codemode=%.2fs, MCP=%.2fs\n", cmDuration.Seconds(), mcpDuration.Seconds())
}
