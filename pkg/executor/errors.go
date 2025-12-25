package executor

// ExecutionError represents an error that occurred during code execution
type ExecutionError struct {
	Type    string
	Message string
}

func (e *ExecutionError) Error() string {
	return e.Message
}

// ExecutionResult contains the result of executing code
type ExecutionResult struct {
	Stdout        string
	Stderr        string
	Duration      int64 // milliseconds
	Success       bool
	Error         string
	RawCode       string // Original code from LLM (for debugging)
	ProcessedCode string // Code after preprocessing (for debugging)
}
