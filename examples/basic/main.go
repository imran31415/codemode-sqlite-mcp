// Example: Basic usage of codemode-sqlite-mcp as a library
//
// This example demonstrates how to:
// 1. Initialize the database
// 2. Use the tool registry directly
// 3. Use the Codemode agent for natural language queries
//
// Run with: go run examples/basic_usage.go

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/arsheenali/codemode-sqlite-mcp/codemode"
	"github.com/arsheenali/codemode-sqlite-mcp/pkg/tools"
)

func main() {
	// Initialize the database connection
	dbPath := "./example.db"
	if err := tools.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer tools.CloseDB()
	defer os.Remove(dbPath) // Clean up example database

	// Create the tool registry (registers all SQLite tools automatically)
	registry := tools.NewRegistry()

	fmt.Println("=== Direct Tool Usage ===")
	fmt.Println()

	// Example 1: Create a table using raw SQL
	fmt.Println("Creating users table...")
	_, err := registry.Call("query", map[string]interface{}{
		"sql": `CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE,
			age INTEGER
		)`,
	})
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	// Example 2: Insert records
	fmt.Println("Inserting sample users...")
	users := []map[string]interface{}{
		{"name": "Alice", "email": "alice@example.com", "age": 30},
		{"name": "Bob", "email": "bob@example.com", "age": 25},
		{"name": "Carol", "email": "carol@example.com", "age": 35},
	}

	for _, user := range users {
		_, err := registry.Call("create_record", map[string]interface{}{
			"table": "users",
			"data":  user,
		})
		if err != nil {
			log.Printf("Warning: Failed to insert user: %v", err)
		}
	}

	// Example 3: List tables
	fmt.Println("\nListing tables...")
	result, err := registry.Call("list_tables", nil)
	if err != nil {
		log.Fatalf("Failed to list tables: %v", err)
	}
	printJSON(result)

	// Example 4: Get table schema
	fmt.Println("\nGetting users table schema...")
	result, err = registry.Call("get_table_schema", map[string]interface{}{
		"tableName": "users",
	})
	if err != nil {
		log.Fatalf("Failed to get schema: %v", err)
	}
	printJSON(result)

	// Example 5: Read records with filtering
	fmt.Println("\nReading users older than 25...")
	result, err = registry.Call("query", map[string]interface{}{
		"sql":    "SELECT * FROM users WHERE age > ?",
		"values": []interface{}{25},
	})
	if err != nil {
		log.Fatalf("Failed to read records: %v", err)
	}
	printJSON(result)

	// Example 6: Update a record
	fmt.Println("\nUpdating Bob's age...")
	result, err = registry.Call("update_records", map[string]interface{}{
		"table": "users",
		"data":  map[string]interface{}{"age": 26},
		"conditions": map[string]interface{}{
			"name": "Bob",
		},
	})
	if err != nil {
		log.Fatalf("Failed to update record: %v", err)
	}
	printJSON(result)

	// Example 7: Aggregation query
	fmt.Println("\nCalculating average age...")
	result, err = registry.Call("query", map[string]interface{}{
		"sql": "SELECT AVG(age) as average_age, COUNT(*) as total_users FROM users",
	})
	if err != nil {
		log.Fatalf("Failed to run aggregation: %v", err)
	}
	printJSON(result)

	// Example 8: Using the Codemode agent (requires ANTHROPIC_API_KEY)
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey != "" {
		fmt.Println()
		fmt.Println("=== Codemode Agent Usage ===")
		fmt.Println()

		agent := codemode.NewAgent(registry, codemode.AgentConfig{
			APIKey: apiKey,
		})

		fmt.Println("Asking agent: 'List all users sorted by age'")
		execResult, err := agent.Execute(context.Background(),
			"List all users sorted by age, showing their name and age")
		if err != nil {
			log.Printf("Agent error: %v", err)
		} else {
			fmt.Printf("\nGenerated Code:\n%s\n", execResult.Code)
			fmt.Printf("\nOutput:\n%s\n", execResult.Output)
			fmt.Printf("\nTokens used: %d, Duration: %v\n",
				execResult.TokensUsed, execResult.Duration)
		}
	} else {
		fmt.Println("\n(Skipping Codemode agent example - set ANTHROPIC_API_KEY to enable)")
	}
}

func printJSON(v interface{}) {
	data, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(data))
}
