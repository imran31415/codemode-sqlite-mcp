package benchmark

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/arsheenali/codemode-sqlite-mcp/codemode"
	"github.com/arsheenali/codemode-sqlite-mcp/pkg/tools"
)

// SimpleTest runs a basic test of the codemode agent
func SimpleTest(apiKey string) error {
	fmt.Println("=== Simple Codemode Test ===")
	fmt.Println()

	// Setup database
	dbPath := "simple_test.db"
	os.Remove(dbPath)
	defer os.Remove(dbPath)

	if err := tools.InitDB(dbPath); err != nil {
		return fmt.Errorf("failed to init db: %w", err)
	}
	defer tools.CloseDB()

	// Create test table
	registry := tools.NewRegistry()
	_, err := registry.Call("query", map[string]interface{}{
		"sql": `CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT,
			age INTEGER
		)`,
	})
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	// Insert some test data
	testUsers := []map[string]interface{}{
		{"name": "Alice", "email": "alice@example.com", "age": float64(28)},
		{"name": "Bob", "email": "bob@example.com", "age": float64(35)},
		{"name": "Carol", "email": "carol@example.com", "age": float64(42)},
	}
	for _, user := range testUsers {
		registry.Call("create_record", map[string]interface{}{
			"table": "users",
			"data":  user,
		})
	}

	fmt.Println("Database setup complete with 3 users")
	fmt.Println()

	// Create agent
	agent := codemode.NewAgent(registry, codemode.AgentConfig{
		APIKey: apiKey,
	})

	// Simple task
	task := "List all users in the database and print their names"

	fmt.Printf("Task: %s\n", task)
	fmt.Println()

	start := time.Now()
	result, err := agent.Execute(context.Background(), task)
	duration := time.Since(start)

	if err != nil {
		return fmt.Errorf("execution failed: %w", err)
	}

	fmt.Println("Generated Code:")
	fmt.Println("---")
	fmt.Println(result.Code)
	fmt.Println("---")
	fmt.Println()

	if result.Success {
		fmt.Println("Output:")
		fmt.Println(result.Output)
	} else {
		fmt.Printf("Error: %s\n", result.Error)
	}

	fmt.Println()
	fmt.Printf("Duration: %v\n", duration)
	fmt.Printf("Tokens: %d\n", result.TokensUsed)
	fmt.Printf("Success: %v\n", result.Success)

	return nil
}
