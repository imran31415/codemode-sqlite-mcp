package tools

// ToolFunc is a function signature for tools
type ToolFunc func(args map[string]interface{}) (interface{}, error)

// ToolInfo contains metadata about a tool
type ToolInfo struct {
	Name        string
	Description string
	Parameters  []ParamInfo
	Function    ToolFunc
}

// ParamInfo describes a parameter
type ParamInfo struct {
	Name        string
	Type        string
	Required    bool
	Description string
}

// ToolCallResult represents the result of a tool invocation
type ToolCallResult struct {
	Success bool
	Result  interface{}
	Error   string
}
