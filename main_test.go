package main

import (
	"os"
	"testing"

	"github.com/arsheenali/codemode-sqlite-mcp/pkg/tools"
)

func TestInitializeSampleData(t *testing.T) {
	dbPath := "test_main.db"
	os.Remove(dbPath)
	defer os.Remove(dbPath)

	if err := tools.InitDB(dbPath); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer tools.CloseDB()

	if err := initializeSampleData(); err != nil {
		t.Fatalf("initializeSampleData() error = %v", err)
	}

	// Verify tables were created
	registry := tools.NewRegistry()

	result, err := registry.Call("list_tables", nil)
	if err != nil {
		t.Fatalf("Failed to list tables: %v", err)
	}

	tables := result.(map[string]interface{})["tables"].([]string)
	expectedTables := map[string]bool{"users": true, "products": true, "orders": true}

	for _, table := range tables {
		if expectedTables[table] {
			delete(expectedTables, table)
		}
	}

	if len(expectedTables) > 0 {
		t.Errorf("Missing tables: %v", expectedTables)
	}

	// Verify sample data was inserted
	usersResult, err := registry.Call("read_records", map[string]interface{}{
		"table": "users",
	})
	if err != nil {
		t.Fatalf("Failed to read users: %v", err)
	}

	count := usersResult.(map[string]interface{})["count"].(int)
	if count != 3 {
		t.Errorf("Expected 3 users, got %d", count)
	}

	productsResult, err := registry.Call("read_records", map[string]interface{}{
		"table": "products",
	})
	if err != nil {
		t.Fatalf("Failed to read products: %v", err)
	}

	count = productsResult.(map[string]interface{})["count"].(int)
	if count != 4 {
		t.Errorf("Expected 4 products, got %d", count)
	}

	ordersResult, err := registry.Call("read_records", map[string]interface{}{
		"table": "orders",
	})
	if err != nil {
		t.Fatalf("Failed to read orders: %v", err)
	}

	count = ordersResult.(map[string]interface{})["count"].(int)
	if count != 2 {
		t.Errorf("Expected 2 orders, got %d", count)
	}
}
