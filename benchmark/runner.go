package benchmark

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/imran31415/codemode-sqlite-mcp/pkg/tools"
)

// RunFullBenchmark runs all benchmark scenarios
func RunFullBenchmark(apiKey string) error {
	fmt.Println("=== Full Codemode Benchmark ===")
	fmt.Println()

	scenarios := GetScenarios()
	return runScenarios(apiKey, scenarios, true)
}

// RunComparison runs a comparison between codemode and MCP approaches
func RunComparison(apiKey string) error {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║       CODEMODE vs MCP BENCHMARK COMPARISON                   ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	scenarios := GetSimpleScenarios()
	return runComparisonScenarios(apiKey, scenarios)
}

func setupDatabase() (*tools.Registry, func(), error) {
	dbPath := "benchmark.db"
	os.Remove(dbPath)

	if err := tools.InitDB(dbPath); err != nil {
		return nil, nil, fmt.Errorf("failed to init db: %w", err)
	}

	registry := tools.NewRegistry()

	// Create comprehensive test schema
	queries := []string{
		`CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE,
			age INTEGER,
			status TEXT DEFAULT 'active',
			created_at TEXT DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE products (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			price REAL NOT NULL,
			category TEXT,
			stock INTEGER DEFAULT 0
		)`,
		`CREATE TABLE orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			total REAL NOT NULL,
			status TEXT DEFAULT 'pending',
			created_at TEXT DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL,
			price REAL NOT NULL,
			FOREIGN KEY (order_id) REFERENCES orders(id),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
	}

	for _, sql := range queries {
		if _, err := registry.Call("query", map[string]interface{}{"sql": sql}); err != nil {
			return nil, nil, fmt.Errorf("failed to create schema: %w", err)
		}
	}

	// Insert test data
	users := []map[string]interface{}{
		{"name": "Alice", "email": "alice@example.com", "age": float64(28), "status": "active"},
		{"name": "Bob", "email": "bob@example.com", "age": float64(35), "status": "active"},
		{"name": "Carol", "email": "carol@example.com", "age": float64(42), "status": "inactive"},
		{"name": "Dan", "email": "dan@example.com", "age": float64(31), "status": "active"},
	}
	for _, u := range users {
		registry.Call("create_record", map[string]interface{}{"table": "users", "data": u})
	}

	products := []map[string]interface{}{
		{"name": "Laptop", "price": float64(999.99), "category": "electronics", "stock": float64(10)},
		{"name": "Mouse", "price": float64(29.99), "category": "electronics", "stock": float64(50)},
		{"name": "Desk", "price": float64(249.99), "category": "furniture", "stock": float64(5)},
		{"name": "Chair", "price": float64(199.99), "category": "furniture", "stock": float64(8)},
		{"name": "Notebook", "price": float64(4.99), "category": "office", "stock": float64(100)},
	}
	for _, p := range products {
		registry.Call("create_record", map[string]interface{}{"table": "products", "data": p})
	}

	orders := []map[string]interface{}{
		{"user_id": float64(1), "total": float64(1029.98), "status": "completed"},
		{"user_id": float64(1), "total": float64(249.99), "status": "completed"},
		{"user_id": float64(2), "total": float64(199.99), "status": "pending"},
		{"user_id": float64(3), "total": float64(34.98), "status": "completed"},
	}
	for _, o := range orders {
		registry.Call("create_record", map[string]interface{}{"table": "orders", "data": o})
	}

	orderItems := []map[string]interface{}{
		{"order_id": float64(1), "product_id": float64(1), "quantity": float64(1), "price": float64(999.99)},
		{"order_id": float64(1), "product_id": float64(2), "quantity": float64(1), "price": float64(29.99)},
		{"order_id": float64(2), "product_id": float64(3), "quantity": float64(1), "price": float64(249.99)},
		{"order_id": float64(3), "product_id": float64(4), "quantity": float64(1), "price": float64(199.99)},
		{"order_id": float64(4), "product_id": float64(2), "quantity": float64(1), "price": float64(29.99)},
		{"order_id": float64(4), "product_id": float64(5), "quantity": float64(1), "price": float64(4.99)},
	}
	for _, oi := range orderItems {
		registry.Call("create_record", map[string]interface{}{"table": "order_items", "data": oi})
	}

	cleanup := func() {
		tools.CloseDB()
		os.Remove(dbPath)
	}

	return registry, cleanup, nil
}

func runScenarios(apiKey string, scenarios []Scenario, codemodeOnly bool) error {
	registry, cleanup, err := setupDatabase()
	if err != nil {
		return err
	}
	defer cleanup()

	codemodeRunner := NewCodemodeRunner(registry, apiKey)
	var results []Result

	for i, scenario := range scenarios {
		fmt.Printf("[%d/%d] %s (%s)\n", i+1, len(scenarios), scenario.Name, scenario.Complexity)
		fmt.Printf("    Task: %s\n", scenario.Task)

		result := codemodeRunner.Run(scenario)
		results = append(results, result)

		if result.Success {
			fmt.Printf("    ✅ Success (%.2fs, %d tokens)\n", result.Duration.Seconds(), result.TokensUsed)
		} else {
			fmt.Printf("    ❌ Failed: %s\n", result.Error)
		}
		fmt.Println()
	}

	printSummary(results)
	return nil
}

func runComparisonScenarios(apiKey string, scenarios []Scenario) error {
	registry, cleanup, err := setupDatabase()
	if err != nil {
		return err
	}
	defer cleanup()

	codemodeRunner := NewCodemodeRunner(registry, apiKey)
	mcpRunner := NewMCPRunner(registry, apiKey)

	var codemodeResults, mcpResults []Result

	for i, scenario := range scenarios {
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("Scenario %d/%d: %s [%s]\n", i+1, len(scenarios), scenario.Name, scenario.Complexity)
		fmt.Printf("Task: %s\n", scenario.Task)
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

		// Reset database state for fair comparison
		registry, cleanup, _ = setupDatabase()

		// Run codemode
		fmt.Println()
		fmt.Println("🤖 CODEMODE Approach:")
		codemodeResult := codemodeRunner.Run(scenario)
		codemodeResults = append(codemodeResults, codemodeResult)
		printResult(codemodeResult)

		// Reset database state
		cleanup()
		registry, cleanup, _ = setupDatabase()
		mcpRunner = NewMCPRunner(registry, apiKey)

		// Run MCP
		fmt.Println()
		fmt.Println("🔧 MCP Tool-Call Approach:")
		mcpResult := mcpRunner.Run(scenario)
		mcpResults = append(mcpResults, mcpResult)
		printResult(mcpResult)

		cleanup()
		registry, cleanup, _ = setupDatabase()
		codemodeRunner = NewCodemodeRunner(registry, apiKey)

		fmt.Println()
	}

	defer cleanup()
	printComparisonSummary(codemodeResults, mcpResults)
	return nil
}

func printResult(r Result) {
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
		fmt.Printf("   Error: %s\n", r.Error)
	}
	if r.Output != "" && len(r.Output) < 200 {
		fmt.Printf("   Output: %s\n", strings.TrimSpace(r.Output))
	}
}

func printSummary(results []Result) {
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("                         SUMMARY")
	fmt.Println("═══════════════════════════════════════════════════════════════")

	var successes, totalTokens int
	var totalDuration time.Duration

	for _, r := range results {
		if r.Success {
			successes++
		}
		totalTokens += r.TokensUsed
		totalDuration += r.Duration
	}

	fmt.Printf("Total Scenarios: %d\n", len(results))
	fmt.Printf("Success Rate: %.1f%% (%d/%d)\n", float64(successes)/float64(len(results))*100, successes, len(results))
	fmt.Printf("Average Duration: %.2fs\n", totalDuration.Seconds()/float64(len(results)))
	fmt.Printf("Average Tokens: %d\n", totalTokens/len(results))
	fmt.Printf("Total Tokens: %d\n", totalTokens)
}

func printComparisonSummary(codemodeResults, mcpResults []Result) {
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    COMPARISON SUMMARY                        ║")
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

	fmt.Println("┌─────────────────┬──────────────┬──────────────┬─────────────┐")
	fmt.Println("│     Metric      │   Codemode   │     MCP      │   Winner    │")
	fmt.Println("├─────────────────┼──────────────┼──────────────┼─────────────┤")

	// Success Rate
	cmRate := float64(cmSuccesses) / float64(n) * 100
	mcpRate := float64(mcpSuccesses) / float64(n) * 100
	winner := "Tie"
	if cmRate > mcpRate {
		winner = "Codemode"
	} else if mcpRate > cmRate {
		winner = "MCP"
	}
	fmt.Printf("│ Success Rate    │    %5.1f%%    │    %5.1f%%    │ %-11s │\n", cmRate, mcpRate, winner)

	// Avg Duration
	cmAvgDur := cmDuration.Seconds() / float64(n)
	mcpAvgDur := mcpDuration.Seconds() / float64(n)
	winner = "Tie"
	if cmAvgDur < mcpAvgDur {
		winner = "Codemode"
	} else if mcpAvgDur < cmAvgDur {
		winner = "MCP"
	}
	fmt.Printf("│ Avg Duration    │   %5.2fs     │   %5.2fs     │ %-11s │\n", cmAvgDur, mcpAvgDur, winner)

	// Avg Tokens
	cmAvgTok := cmTokens / n
	mcpAvgTok := mcpTokens / n
	winner = "Tie"
	if cmAvgTok < mcpAvgTok {
		winner = "Codemode"
	} else if mcpAvgTok < cmAvgTok {
		winner = "MCP"
	}
	fmt.Printf("│ Avg Tokens      │    %5d     │    %5d     │ %-11s │\n", cmAvgTok, mcpAvgTok, winner)

	// Tool Calls (MCP only)
	fmt.Printf("│ Avg Tool Calls  │      1       │    %5.1f     │      -      │\n", float64(mcpToolCalls)/float64(n))

	fmt.Println("└─────────────────┴──────────────┴──────────────┴─────────────┘")
	fmt.Println()

	// Totals
	fmt.Printf("Total Tokens Used: Codemode=%d, MCP=%d\n", cmTokens, mcpTokens)
	fmt.Printf("Total Duration: Codemode=%.2fs, MCP=%.2fs\n", cmDuration.Seconds(), mcpDuration.Seconds())
}
