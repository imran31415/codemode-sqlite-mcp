package executor

import (
	"strings"
	"testing"
)

func TestCodePreprocessor_ExtractGoCode(t *testing.T) {
	p := NewCodePreprocessor()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "extract from go code block",
			input: "Here's the code:\n```go\npackage main\n\nfunc main() {}\n```",
			expected: "package main\n\nfunc main() {}",
		},
		{
			name: "extract from generic code block",
			input: "```\npackage main\n\nfunc main() {}\n```",
			expected: "package main\n\nfunc main() {}",
		},
		{
			name: "no code block returns trimmed input",
			input: "package main\n\nfunc main() {}",
			expected: "package main\n\nfunc main() {}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := p.ExtractGoCode(tt.input)
			if result != tt.expected {
				t.Errorf("ExtractGoCode() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestCodePreprocessor_PrepareForExecution(t *testing.T) {
	p := NewCodePreprocessor()

	code := `package main

var registry = NewRegistry()

func main() {
	result, _ := registry.Call("test", nil)
	_ = result
}`

	result := p.PrepareForExecution(code, "registryCall")

	// Should replace registry.Call with registryCall
	if !strings.Contains(result, "registryCall") {
		t.Error("Expected registry.Call to be replaced with registryCall")
	}

	// Should remove registry declaration
	if strings.Contains(result, "var registry") {
		t.Error("Expected registry declaration to be removed")
	}

	if strings.Contains(result, "NewRegistry()") {
		t.Error("Expected NewRegistry() to be removed")
	}
}

func TestCodePreprocessor_ValidateBasicStructure(t *testing.T) {
	p := NewCodePreprocessor()

	tests := []struct {
		name     string
		code     string
		hasError bool
	}{
		{
			name:     "valid code",
			code:     "package main\n\nfunc main() {}",
			hasError: false,
		},
		{
			name:     "missing package",
			code:     "func main() {}",
			hasError: true,
		},
		{
			name:     "missing main",
			code:     "package main\n\nfunc foo() {}",
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := p.ValidateBasicStructure(tt.code)
			if tt.hasError && err == "" {
				t.Error("Expected error but got none")
			}
			if !tt.hasError && err != "" {
				t.Errorf("Expected no error but got: %s", err)
			}
		})
	}
}

func TestCodePreprocessor_Process(t *testing.T) {
	p := NewCodePreprocessor()

	input := "Here's your code:\n```go\npackage main\n\nfunc main() {\n\tregistry.Call(\"test\", nil)\n}\n```"

	result := p.Process(input, "dbCall")

	if !strings.Contains(result, "package main") {
		t.Error("Expected package main in result")
	}

	if !strings.Contains(result, "dbCall") {
		t.Error("Expected registry.Call to be replaced with dbCall")
	}

	if strings.Contains(result, "```") {
		t.Error("Expected markdown to be stripped")
	}
}
