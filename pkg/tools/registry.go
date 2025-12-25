package tools

import (
	"fmt"
	"sync"
)

// Registry manages all available tools
type Registry struct {
	mu    sync.RWMutex
	tools map[string]*ToolInfo
}

// NewRegistry creates a new tool registry with all SQLite tools registered
func NewRegistry() *Registry {
	r := &Registry{
		tools: make(map[string]*ToolInfo),
	}
	r.registerTools()
	return r
}

// registerTools registers all SQLite tools
func (r *Registry) registerTools() {
	r.Register(&ToolInfo{
		Name:        "db_info",
		Description: "Get detailed information about the connected database including file path, size, and table count.",
		Parameters:  []ParamInfo{},
		Function:    db_info,
	})

	r.Register(&ToolInfo{
		Name:        "list_tables",
		Description: "List all tables in the database.",
		Parameters:  []ParamInfo{},
		Function:    list_tables,
	})

	r.Register(&ToolInfo{
		Name:        "get_table_schema",
		Description: "Get detailed information about a table's schema including column names, types, and constraints.",
		Parameters: []ParamInfo{
			{Name: "tableName", Type: "string", Required: true, Description: "Name of the table to describe"},
		},
		Function: get_table_schema,
	})

	r.Register(&ToolInfo{
		Name:        "create_record",
		Description: "Insert a new record into a table.",
		Parameters: []ParamInfo{
			{Name: "table", Type: "string", Required: true, Description: "Name of the table"},
			{Name: "data", Type: "object", Required: true, Description: "Record data as key-value pairs"},
		},
		Function: create_record,
	})

	r.Register(&ToolInfo{
		Name:        "read_records",
		Description: "Query records from a table with optional filtering, pagination, and sorting.",
		Parameters: []ParamInfo{
			{Name: "table", Type: "string", Required: true, Description: "Name of the table"},
			{Name: "conditions", Type: "object", Required: false, Description: "Filter conditions as key-value pairs"},
			{Name: "limit", Type: "number", Required: false, Description: "Maximum number of records to return"},
			{Name: "offset", Type: "number", Required: false, Description: "Number of records to skip"},
			{Name: "orderBy", Type: "string", Required: false, Description: "Column to order results by"},
		},
		Function: read_records,
	})

	r.Register(&ToolInfo{
		Name:        "update_records",
		Description: "Update records in a table that match specified conditions.",
		Parameters: []ParamInfo{
			{Name: "table", Type: "string", Required: true, Description: "Name of the table"},
			{Name: "data", Type: "object", Required: true, Description: "New values as key-value pairs"},
			{Name: "conditions", Type: "object", Required: true, Description: "Filter conditions to select records to update"},
		},
		Function: update_records,
	})

	r.Register(&ToolInfo{
		Name:        "delete_records",
		Description: "Delete records from a table that match specified conditions.",
		Parameters: []ParamInfo{
			{Name: "table", Type: "string", Required: true, Description: "Name of the table"},
			{Name: "conditions", Type: "object", Required: true, Description: "Filter conditions to select records to delete"},
		},
		Function: delete_records,
	})

	r.Register(&ToolInfo{
		Name:        "query",
		Description: "Execute a custom SQL query against the connected SQLite database. Supports parameterized queries for security.",
		Parameters: []ParamInfo{
			{Name: "sql", Type: "string", Required: true, Description: "The SQL query to execute"},
			{Name: "values", Type: "array", Required: false, Description: "Array of parameter values to use in the query"},
		},
		Function: query_exec,
	})
}

// Register adds a tool to the registry
func (r *Registry) Register(info *ToolInfo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tools[info.Name]; exists {
		return fmt.Errorf("tool already registered: %s", info.Name)
	}

	r.tools[info.Name] = info
	return nil
}

// Get retrieves a tool by name
func (r *Registry) Get(name string) (*ToolInfo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, found := r.tools[name]
	return tool, found
}

// Call invokes a tool by name with arguments
func (r *Registry) Call(name string, args map[string]interface{}) (interface{}, error) {
	tool, found := r.Get(name)
	if !found {
		return nil, fmt.Errorf("tool not found: %s", name)
	}

	return tool.Function(args)
}

// List returns all registered tool names
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

// ListTools returns a list of all registered tools
func (r *Registry) ListTools() []*ToolInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]*ToolInfo, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// GetDocumentation returns formatted documentation for all tools
func (r *Registry) GetDocumentation() string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	doc := "Available SQLite Tools:\n\n"

	for _, tool := range r.tools {
		doc += fmt.Sprintf("## %s\n", tool.Name)
		doc += fmt.Sprintf("%s\n\n", tool.Description)

		if len(tool.Parameters) > 0 {
			doc += "Parameters:\n"
			for _, param := range tool.Parameters {
				required := ""
				if param.Required {
					required = " (required)"
				}
				desc := param.Description
				if desc == "" {
					desc = "No description provided"
				}
				doc += fmt.Sprintf("  - %s (%s)%s: %s\n", param.Name, param.Type, required, desc)
			}
			doc += "\n"
		}
	}

	return doc
}

// Count returns the number of registered tools
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.tools)
}

// Unregister removes a tool from the registry
func (r *Registry) Unregister(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tools[name]; exists {
		delete(r.tools, name)
		return true
	}
	return false
}
