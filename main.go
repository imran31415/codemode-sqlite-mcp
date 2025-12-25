package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/imran31415/codemode-sqlite-mcp/codemode"
	"github.com/imran31415/codemode-sqlite-mcp/pkg/mcp"
	"github.com/imran31415/codemode-sqlite-mcp/pkg/tools"
)

func main() {
	// Define CLI flags
	mode := flag.String("mode", "stdio", "Server mode: stdio, http, or codemode")
	port := flag.String("port", "8084", "HTTP port (for http mode)")
	dbPath := flag.String("db", "codemode.db", "Path to SQLite database")
	apiKey := flag.String("api-key", "", "Anthropic API key (for codemode)")
	model := flag.String("model", "", "LLM model to use (for codemode)")
	initDB := flag.Bool("init-db", false, "Initialize database with sample data")
	help := flag.Bool("help", false, "Show help")

	flag.Parse()

	if *help {
		printHelp()
		return
	}

	// Initialize database
	if err := tools.InitDB(*dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer tools.CloseDB()

	// Initialize database with sample data if requested
	if *initDB {
		if err := initializeSampleData(); err != nil {
			log.Fatalf("Failed to initialize sample data: %v", err)
		}
		fmt.Println("Database initialized with sample data")
		return
	}

	// Create registry
	registry := tools.NewRegistry()

	// Run in the selected mode
	switch *mode {
	case "stdio":
		runStdioMode(registry)
	case "http":
		runHTTPMode(registry, *port)
	case "codemode":
		runCodemodeMode(registry, *apiKey, *model)
	default:
		log.Fatalf("Unknown mode: %s. Use 'stdio', 'http', or 'codemode'", *mode)
	}
}

func printHelp() {
	fmt.Println(`codemode-sqlite-mcp - SQLite MCP Server with Codemode Support

USAGE:
  codemode-sqlite-mcp [OPTIONS]

OPTIONS:
  --mode=MODE       Server mode: stdio, http, or codemode (default: stdio)
  --port=PORT       HTTP port for http mode (default: 8084)
  --db=PATH         Path to SQLite database (default: codemode.db)
  --api-key=KEY     Anthropic API key (required for codemode)
  --model=MODEL     LLM model to use (optional, has sensible default)
  --init-db         Initialize database with sample data and exit
  --help            Show this help message

MODES:
  stdio     Run as MCP server with stdio transport (for Claude Desktop)
  http      Run as HTTP MCP server
  codemode  Run interactive codemode agent with LLM integration

EXAMPLES:
  # Run as MCP server for Claude Desktop
  codemode-sqlite-mcp --mode=stdio --db=./mydata.db

  # Run as HTTP server
  codemode-sqlite-mcp --mode=http --port=8084 --db=./mydata.db

  # Run codemode agent
  codemode-sqlite-mcp --mode=codemode --db=./mydata.db --api-key=$ANTHROPIC_API_KEY

  # Initialize database with sample data
  codemode-sqlite-mcp --init-db --db=./mydata.db

CLAUDE DESKTOP CONFIGURATION:
  Add to your Claude Desktop MCP config:
  {
    "mcpServers": {
      "codemode-sqlite": {
        "command": "codemode-sqlite-mcp",
        "args": ["--mode=stdio", "--db=/path/to/database.db"]
      }
    }
  }`)
}

func runStdioMode(registry *tools.Registry) {
	log.SetOutput(os.Stderr) // Log to stderr to keep stdout clean for MCP

	server := mcp.NewServer(registry)
	transport := mcp.NewStdioTransport(server)

	log.Println("Starting MCP stdio server...")
	if err := transport.Run(); err != nil {
		log.Fatalf("Stdio server error: %v", err)
	}
}

func runHTTPMode(registry *tools.Registry, port string) {
	server := mcp.NewServer(registry)
	transport := mcp.NewHTTPTransport(server, port)

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("🚀 SQLite MCP Server starting on http://localhost:%s/mcp\n", port)
	fmt.Printf("📁 Database: %s\n", tools.DBPath)
	fmt.Printf("📡 Exposing %d SQLite tools via MCP protocol\n", registry.Count())
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if err := transport.Run(); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}

func runCodemodeMode(registry *tools.Registry, apiKey string, model string) {
	if apiKey == "" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if apiKey == "" {
		log.Fatal("API key required for codemode. Use --api-key or set ANTHROPIC_API_KEY")
	}

	config := codemode.AgentConfig{
		APIKey: apiKey,
	}
	if model != "" {
		config.Model = model
	}

	agent := codemode.NewAgent(registry, config)

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("🤖 Codemode SQLite Agent")
	fmt.Printf("📁 Database: %s\n", tools.DBPath)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("")
	fmt.Println("Enter your database tasks in natural language.")
	fmt.Println("Type 'exit' or 'quit' to stop.")
	fmt.Println("Type 'help' to see available tools.")
	fmt.Println("")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("📝 Task: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Error reading input: %v", err)
			continue
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		switch strings.ToLower(input) {
		case "exit", "quit":
			fmt.Println("Goodbye!")
			return
		case "help":
			fmt.Println(agent.GetDocumentation())
			continue
		}

		fmt.Println("")
		fmt.Println("⏳ Generating and executing code...")

		result, err := agent.Execute(context.Background(), input)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Println("")
		fmt.Println("📄 Generated Code:")
		fmt.Println("─────────────────────────────────────────────────")
		fmt.Println(result.Code)
		fmt.Println("─────────────────────────────────────────────────")
		fmt.Println("")

		if result.Success {
			fmt.Println("✅ Output:")
		} else {
			fmt.Println("❌ Execution Error:")
		}
		fmt.Println("─────────────────────────────────────────────────")
		fmt.Println(result.Output)
		if result.Error != "" {
			fmt.Println("Error:", result.Error)
		}
		fmt.Println("─────────────────────────────────────────────────")
		fmt.Printf("⏱️  Duration: %v | 🔤 Tokens: %d\n", result.Duration, result.TokensUsed)
		fmt.Println("")
	}
}

func initializeSampleData() error {
	registry := tools.NewRegistry()

	// Create users table
	_, err := registry.Call("query", map[string]interface{}{
		"sql": `CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE,
			status TEXT DEFAULT 'active',
			created_at TEXT DEFAULT CURRENT_TIMESTAMP
		)`,
	})
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	// Create products table
	_, err = registry.Call("query", map[string]interface{}{
		"sql": `CREATE TABLE IF NOT EXISTS products (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			price REAL NOT NULL,
			stock INTEGER DEFAULT 0,
			category TEXT
		)`,
	})
	if err != nil {
		return fmt.Errorf("failed to create products table: %w", err)
	}

	// Create orders table
	_, err = registry.Call("query", map[string]interface{}{
		"sql": `CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			total REAL NOT NULL,
			status TEXT DEFAULT 'pending',
			created_at TEXT DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
	})
	if err != nil {
		return fmt.Errorf("failed to create orders table: %w", err)
	}

	// Insert sample users
	users := []map[string]interface{}{
		{"name": "Alice Johnson", "email": "alice@example.com", "status": "active"},
		{"name": "Bob Smith", "email": "bob@example.com", "status": "active"},
		{"name": "Carol White", "email": "carol@example.com", "status": "inactive"},
	}

	for _, user := range users {
		registry.Call("create_record", map[string]interface{}{
			"table": "users",
			"data":  user,
		})
	}

	// Insert sample products
	products := []map[string]interface{}{
		{"name": "Laptop", "price": 999.99, "stock": 10, "category": "electronics"},
		{"name": "Headphones", "price": 79.99, "stock": 25, "category": "electronics"},
		{"name": "Desk Chair", "price": 249.99, "stock": 5, "category": "furniture"},
		{"name": "Notebook", "price": 4.99, "stock": 100, "category": "office"},
	}

	for _, product := range products {
		registry.Call("create_record", map[string]interface{}{
			"table": "products",
			"data":  product,
		})
	}

	// Insert sample orders
	orders := []map[string]interface{}{
		{"user_id": float64(1), "total": 1079.98, "status": "completed"},
		{"user_id": float64(2), "total": 249.99, "status": "pending"},
	}

	for _, order := range orders {
		registry.Call("create_record", map[string]interface{}{
			"table": "orders",
			"data":  order,
		})
	}

	return nil
}
