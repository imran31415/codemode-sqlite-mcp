package benchmark

import "time"

// Scenario represents a benchmark scenario
type Scenario struct {
	Name        string
	Description string
	Task        string
	Complexity  string // simple, medium, complex, extreme
	Category    string // crud, query, analytics, multi-step
}

// Result represents the result of running a scenario
type Result struct {
	Scenario     string
	Approach     string // "codemode" or "mcp"
	Success      bool
	Duration     time.Duration
	TokensUsed   int
	ToolCalls    int
	Error        string
	Output       string
	GeneratedCode string
}

// BenchmarkReport contains all benchmark results
type BenchmarkReport struct {
	Timestamp time.Time
	Results   []Result
	Summary   Summary
}

// Summary contains aggregate statistics
type Summary struct {
	TotalScenarios     int
	CodemodeSuccessRate float64
	MCPSuccessRate      float64
	CodemodeAvgDuration time.Duration
	MCPAvgDuration      time.Duration
	CodemodeAvgTokens   float64
	MCPAvgTokenCalls    float64
}

// GetScenarios returns all benchmark scenarios
func GetScenarios() []Scenario {
	return []Scenario{
		// Simple CRUD operations
		{
			Name:        "simple_read",
			Description: "Read all records from a table",
			Task:        "List all users in the database",
			Complexity:  "simple",
			Category:    "crud",
		},
		{
			Name:        "simple_create",
			Description: "Create a new record",
			Task:        "Add a new user named 'David' with email 'david@example.com' and age 29",
			Complexity:  "simple",
			Category:    "crud",
		},
		{
			Name:        "simple_update",
			Description: "Update an existing record",
			Task:        "Update Alice's age to 30",
			Complexity:  "simple",
			Category:    "crud",
		},
		{
			Name:        "simple_delete",
			Description: "Delete a record",
			Task:        "Delete the user named Bob",
			Complexity:  "simple",
			Category:    "crud",
		},

		// Medium complexity queries
		{
			Name:        "filtered_query",
			Description: "Query with filter conditions",
			Task:        "Find all users older than 30",
			Complexity:  "medium",
			Category:    "query",
		},
		{
			Name:        "count_query",
			Description: "Count records",
			Task:        "Count how many users are in the database",
			Complexity:  "medium",
			Category:    "query",
		},
		{
			Name:        "schema_inspection",
			Description: "Inspect database schema",
			Task:        "Show me the schema of the users table",
			Complexity:  "medium",
			Category:    "query",
		},

		// Complex analytics
		{
			Name:        "aggregation",
			Description: "Aggregate data",
			Task:        "Calculate the average age of all users",
			Complexity:  "complex",
			Category:    "analytics",
		},
		{
			Name:        "multi_table_join",
			Description: "Join multiple tables",
			Task:        "Show all orders with their customer names and product names",
			Complexity:  "complex",
			Category:    "analytics",
		},
		{
			Name:        "group_by",
			Description: "Group by aggregation",
			Task:        "Count the number of orders per customer, sorted by count descending",
			Complexity:  "complex",
			Category:    "analytics",
		},

		// Multi-step operations
		{
			Name:        "create_and_query",
			Description: "Create then query",
			Task:        "Add a new user named 'Eve' with age 25, then list all users under 30",
			Complexity:  "complex",
			Category:    "multi-step",
		},
		{
			Name:        "conditional_update",
			Description: "Update based on query results",
			Task:        "Find the oldest user and update their status to 'senior'",
			Complexity:  "complex",
			Category:    "multi-step",
		},

		// Extreme complexity
		{
			Name:        "bulk_operations",
			Description: "Bulk data operations",
			Task:        "Create 5 new products with prices ranging from $10 to $50, then calculate the total value if we had 10 of each",
			Complexity:  "extreme",
			Category:    "multi-step",
		},
		{
			Name:        "complex_analytics",
			Description: "Complex analytical query",
			Task:        "For each product category, show the total revenue, average order value, and the best-selling product",
			Complexity:  "extreme",
			Category:    "analytics",
		},
	}
}

// GetSimpleScenarios returns only simple scenarios for quick testing
func GetSimpleScenarios() []Scenario {
	all := GetScenarios()
	var simple []Scenario
	for _, s := range all {
		if s.Complexity == "simple" || s.Complexity == "medium" {
			simple = append(simple, s)
		}
	}
	return simple
}
