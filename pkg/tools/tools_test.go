package tools

import (
	"os"
	"testing"
)

func setupTestDB(t *testing.T) string {
	t.Helper()

	dbPath := "test_tools.db"

	// Remove existing test database
	os.Remove(dbPath)

	// Initialize database
	if err := InitDB(dbPath); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	// Create test table
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE,
			age INTEGER,
			created_at TEXT DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	return dbPath
}

func cleanupTestDB(t *testing.T, dbPath string) {
	t.Helper()
	CloseDB()
	os.Remove(dbPath)
}

func TestDB_Info(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	result, err := db_info(nil)
	if err != nil {
		t.Fatalf("db_info() error = %v", err)
	}

	info, ok := result.(map[string]interface{})
	if !ok {
		t.Fatal("Expected map result")
	}

	if info["path"] != dbPath {
		t.Errorf("Expected path %s, got %s", dbPath, info["path"])
	}

	if info["table_count"].(int) < 1 {
		t.Error("Expected at least 1 table")
	}
}

func TestList_Tables(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	result, err := list_tables(nil)
	if err != nil {
		t.Fatalf("list_tables() error = %v", err)
	}

	info, ok := result.(map[string]interface{})
	if !ok {
		t.Fatal("Expected map result")
	}

	tables := info["tables"].([]string)
	found := false
	for _, table := range tables {
		if table == "users" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected 'users' table in list")
	}
}

func TestGet_Table_Schema(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	result, err := get_table_schema(map[string]interface{}{
		"tableName": "users",
	})
	if err != nil {
		t.Fatalf("get_table_schema() error = %v", err)
	}

	info, ok := result.(map[string]interface{})
	if !ok {
		t.Fatal("Expected map result")
	}

	if info["table_name"] != "users" {
		t.Errorf("Expected table_name 'users', got %s", info["table_name"])
	}

	columns := info["columns"].([]map[string]interface{})
	if len(columns) != 5 {
		t.Errorf("Expected 5 columns, got %d", len(columns))
	}

	// Check that 'id' column exists and is primary key
	for _, col := range columns {
		if col["name"] == "id" {
			if !col["primary_key"].(bool) {
				t.Error("Expected 'id' to be primary key")
			}
			break
		}
	}
}

func TestCreate_Record(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	result, err := create_record(map[string]interface{}{
		"table": "users",
		"data": map[string]interface{}{
			"name":  "John Doe",
			"email": "john@example.com",
			"age":   30,
		},
	})
	if err != nil {
		t.Fatalf("create_record() error = %v", err)
	}

	info, ok := result.(map[string]interface{})
	if !ok {
		t.Fatal("Expected map result")
	}

	if !info["success"].(bool) {
		t.Error("Expected success to be true")
	}

	if info["last_id"].(int64) != 1 {
		t.Errorf("Expected last_id 1, got %d", info["last_id"])
	}
}

func TestRead_Records(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	// Insert test data
	create_record(map[string]interface{}{
		"table": "users",
		"data": map[string]interface{}{
			"name":  "Alice",
			"email": "alice@example.com",
			"age":   25,
		},
	})
	create_record(map[string]interface{}{
		"table": "users",
		"data": map[string]interface{}{
			"name":  "Bob",
			"email": "bob@example.com",
			"age":   30,
		},
	})

	// Test read all
	result, err := read_records(map[string]interface{}{
		"table": "users",
	})
	if err != nil {
		t.Fatalf("read_records() error = %v", err)
	}

	info := result.(map[string]interface{})
	if info["count"].(int) != 2 {
		t.Errorf("Expected 2 records, got %d", info["count"])
	}

	// Test read with conditions
	result, err = read_records(map[string]interface{}{
		"table": "users",
		"conditions": map[string]interface{}{
			"name": "Alice",
		},
	})
	if err != nil {
		t.Fatalf("read_records() with conditions error = %v", err)
	}

	info = result.(map[string]interface{})
	if info["count"].(int) != 1 {
		t.Errorf("Expected 1 record, got %d", info["count"])
	}

	// Test read with limit
	result, err = read_records(map[string]interface{}{
		"table": "users",
		"limit": float64(1),
	})
	if err != nil {
		t.Fatalf("read_records() with limit error = %v", err)
	}

	info = result.(map[string]interface{})
	if info["count"].(int) != 1 {
		t.Errorf("Expected 1 record with limit, got %d", info["count"])
	}
}

func TestUpdate_Records(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	// Insert test data
	create_record(map[string]interface{}{
		"table": "users",
		"data": map[string]interface{}{
			"name":  "Charlie",
			"email": "charlie@example.com",
			"age":   35,
		},
	})

	// Update the record
	result, err := update_records(map[string]interface{}{
		"table": "users",
		"data": map[string]interface{}{
			"age": 36,
		},
		"conditions": map[string]interface{}{
			"name": "Charlie",
		},
	})
	if err != nil {
		t.Fatalf("update_records() error = %v", err)
	}

	info := result.(map[string]interface{})
	if !info["success"].(bool) {
		t.Error("Expected success to be true")
	}

	if info["rows_affected"].(int64) != 1 {
		t.Errorf("Expected 1 row affected, got %d", info["rows_affected"])
	}

	// Verify the update
	readResult, _ := read_records(map[string]interface{}{
		"table": "users",
		"conditions": map[string]interface{}{
			"name": "Charlie",
		},
	})
	records := readResult.(map[string]interface{})["records"].([]interface{})
	record := records[0].(map[string]interface{})
	// Note: numeric values are normalized to float64
	if record["age"].(float64) != 36 {
		t.Errorf("Expected age 36 after update, got %v", record["age"])
	}
}

func TestDelete_Records(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	// Insert test data
	create_record(map[string]interface{}{
		"table": "users",
		"data": map[string]interface{}{
			"name":  "David",
			"email": "david@example.com",
			"age":   40,
		},
	})

	// Verify record exists
	readResult, _ := read_records(map[string]interface{}{
		"table": "users",
	})
	if readResult.(map[string]interface{})["count"].(int) != 1 {
		t.Fatal("Expected 1 record before delete")
	}

	// Delete the record
	result, err := delete_records(map[string]interface{}{
		"table": "users",
		"conditions": map[string]interface{}{
			"name": "David",
		},
	})
	if err != nil {
		t.Fatalf("delete_records() error = %v", err)
	}

	info := result.(map[string]interface{})
	if !info["success"].(bool) {
		t.Error("Expected success to be true")
	}

	if info["rows_affected"].(int64) != 1 {
		t.Errorf("Expected 1 row affected, got %d", info["rows_affected"])
	}

	// Verify the delete
	readResult, _ = read_records(map[string]interface{}{
		"table": "users",
	})
	if readResult.(map[string]interface{})["count"].(int) != 0 {
		t.Error("Expected 0 records after delete")
	}
}

func TestQuery_Exec_Select(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	// Insert test data
	create_record(map[string]interface{}{
		"table": "users",
		"data": map[string]interface{}{
			"name":  "Eve",
			"email": "eve@example.com",
			"age":   28,
		},
	})

	// Test SELECT query
	result, err := query_exec(map[string]interface{}{
		"sql": "SELECT name, age FROM users WHERE age > ?",
		"values": []interface{}{25},
	})
	if err != nil {
		t.Fatalf("query_exec() SELECT error = %v", err)
	}

	info := result.(map[string]interface{})
	if info["count"].(int) != 1 {
		t.Errorf("Expected 1 record, got %d", info["count"])
	}
}

func TestQuery_Exec_CreateTable(t *testing.T) {
	dbPath := setupTestDB(t)
	defer cleanupTestDB(t, dbPath)

	// Test CREATE TABLE
	result, err := query_exec(map[string]interface{}{
		"sql": "CREATE TABLE products (id INTEGER PRIMARY KEY, name TEXT, price REAL)",
	})
	if err != nil {
		t.Fatalf("query_exec() CREATE TABLE error = %v", err)
	}

	info := result.(map[string]interface{})
	if !info["success"].(bool) {
		t.Error("Expected success to be true")
	}

	// Verify table was created
	tables, _ := list_tables(nil)
	tableList := tables.(map[string]interface{})["tables"].([]string)
	found := false
	for _, table := range tableList {
		if table == "products" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected 'products' table to be created")
	}
}

func TestDB_NotInitialized(t *testing.T) {
	// Close any existing connection
	CloseDB()
	DB = nil

	_, err := db_info(nil)
	if err == nil {
		t.Error("Expected error when database not initialized")
	}

	_, err = list_tables(nil)
	if err == nil {
		t.Error("Expected error when database not initialized")
	}
}

func TestToJSON(t *testing.T) {
	data := map[string]interface{}{
		"name": "test",
		"age":  25,
	}

	json := ToJSON(data)
	if json == "" {
		t.Error("Expected non-empty JSON")
	}

	if len(json) < 10 {
		t.Error("Expected formatted JSON output")
	}
}
