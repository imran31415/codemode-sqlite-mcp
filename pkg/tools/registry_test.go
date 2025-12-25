package tools

import (
	"os"
	"strings"
	"testing"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()

	if r == nil {
		t.Fatal("Expected non-nil registry")
	}

	// Should have 8 tools registered
	if r.Count() != 8 {
		t.Errorf("Expected 8 tools, got %d", r.Count())
	}
}

func TestRegistry_Register(t *testing.T) {
	r := &Registry{
		tools: make(map[string]*ToolInfo),
	}

	err := r.Register(&ToolInfo{
		Name:        "test_tool",
		Description: "A test tool",
		Parameters:  []ParamInfo{},
		Function: func(args map[string]interface{}) (interface{}, error) {
			return "test", nil
		},
	})

	if err != nil {
		t.Errorf("Register() error = %v", err)
	}

	// Try to register same tool again
	err = r.Register(&ToolInfo{
		Name:        "test_tool",
		Description: "Duplicate",
		Parameters:  []ParamInfo{},
		Function:    nil,
	})

	if err == nil {
		t.Error("Expected error when registering duplicate tool")
	}
}

func TestRegistry_Get(t *testing.T) {
	r := NewRegistry()

	// Get existing tool
	tool, found := r.Get("db_info")
	if !found {
		t.Error("Expected to find 'db_info' tool")
	}
	if tool.Name != "db_info" {
		t.Errorf("Expected tool name 'db_info', got %s", tool.Name)
	}

	// Get non-existing tool
	_, found = r.Get("non_existent")
	if found {
		t.Error("Expected not to find non-existent tool")
	}
}

func TestRegistry_Call(t *testing.T) {
	// Setup test database
	dbPath := "test_registry.db"
	os.Remove(dbPath)
	defer os.Remove(dbPath)

	if err := InitDB(dbPath); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer CloseDB()

	r := NewRegistry()

	// Call db_info tool
	result, err := r.Call("db_info", nil)
	if err != nil {
		t.Errorf("Call(db_info) error = %v", err)
	}

	info, ok := result.(map[string]interface{})
	if !ok {
		t.Error("Expected map result from db_info")
	}

	if info["path"] != dbPath {
		t.Errorf("Expected path %s, got %s", dbPath, info["path"])
	}

	// Call non-existent tool
	_, err = r.Call("non_existent", nil)
	if err == nil {
		t.Error("Expected error when calling non-existent tool")
	}
}

func TestRegistry_List(t *testing.T) {
	r := NewRegistry()

	names := r.List()
	if len(names) != 8 {
		t.Errorf("Expected 8 tool names, got %d", len(names))
	}

	// Check that some expected tools are in the list
	expectedTools := []string{"db_info", "list_tables", "query", "create_record", "read_records"}
	for _, expected := range expectedTools {
		found := false
		for _, name := range names {
			if name == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected tool '%s' in list", expected)
		}
	}
}

func TestRegistry_ListTools(t *testing.T) {
	r := NewRegistry()

	tools := r.ListTools()
	if len(tools) != 8 {
		t.Errorf("Expected 8 tools, got %d", len(tools))
	}

	// Verify each tool has required fields
	for _, tool := range tools {
		if tool.Name == "" {
			t.Error("Expected non-empty tool name")
		}
		if tool.Description == "" {
			t.Error("Expected non-empty tool description")
		}
		if tool.Function == nil {
			t.Errorf("Expected non-nil function for tool %s", tool.Name)
		}
	}
}

func TestRegistry_GetDocumentation(t *testing.T) {
	r := NewRegistry()

	doc := r.GetDocumentation()

	if doc == "" {
		t.Error("Expected non-empty documentation")
	}

	// Should contain tool names
	if !strings.Contains(doc, "db_info") {
		t.Error("Documentation should contain 'db_info'")
	}

	if !strings.Contains(doc, "query") {
		t.Error("Documentation should contain 'query'")
	}

	// Should contain parameters section
	if !strings.Contains(doc, "Parameters:") {
		t.Error("Documentation should contain parameters section")
	}
}

func TestRegistry_Count(t *testing.T) {
	r := &Registry{
		tools: make(map[string]*ToolInfo),
	}

	if r.Count() != 0 {
		t.Errorf("Expected 0 tools, got %d", r.Count())
	}

	r.Register(&ToolInfo{Name: "tool1", Description: "desc", Function: nil})
	r.Register(&ToolInfo{Name: "tool2", Description: "desc", Function: nil})

	if r.Count() != 2 {
		t.Errorf("Expected 2 tools, got %d", r.Count())
	}
}

func TestRegistry_Unregister(t *testing.T) {
	r := &Registry{
		tools: make(map[string]*ToolInfo),
	}

	r.Register(&ToolInfo{Name: "tool1", Description: "desc", Function: nil})

	if r.Count() != 1 {
		t.Fatal("Expected 1 tool before unregister")
	}

	removed := r.Unregister("tool1")
	if !removed {
		t.Error("Expected Unregister to return true")
	}

	if r.Count() != 0 {
		t.Error("Expected 0 tools after unregister")
	}

	// Try to unregister non-existent tool
	removed = r.Unregister("non_existent")
	if removed {
		t.Error("Expected Unregister to return false for non-existent tool")
	}
}

func TestRegistry_ConcurrentAccess(t *testing.T) {
	r := NewRegistry()

	// Simulate concurrent access
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			// Read operations
			r.Get("db_info")
			r.List()
			r.ListTools()
			r.Count()
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestRegisteredToolsHaveValidParameters(t *testing.T) {
	r := NewRegistry()

	tools := r.ListTools()
	for _, tool := range tools {
		for _, param := range tool.Parameters {
			if param.Name == "" {
				t.Errorf("Tool %s has parameter with empty name", tool.Name)
			}
			if param.Type == "" {
				t.Errorf("Tool %s parameter %s has empty type", tool.Name, param.Name)
			}
		}
	}
}
