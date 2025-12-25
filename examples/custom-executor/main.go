// Example: Using the executor for custom code execution
//
// This example demonstrates how to use the executor package
// to run LLM-generated or user-provided Go code in a sandboxed
// environment with custom symbols injected.
//
// This is useful when you want to:
// - Execute user-provided code safely
// - Inject custom functions into the execution context
// - Build your own code generation agents

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/imran31415/codemode-sqlite-mcp/pkg/executor"
)

func main() {
	// Create an executor instance
	exec := executor.NewExecutor()
	exec.SetDefaultTimeout(10 * time.Second)

	fmt.Println("=== Basic Code Execution ===")
	fmt.Println()

	// Example 1: Execute simple Go code
	simpleCode := `
package main

import "fmt"

func main() {
	fmt.Println("Hello from sandboxed execution!")

	for i := 1; i <= 5; i++ {
		fmt.Printf("Count: %d\n", i)
	}
}
`

	result, err := exec.Execute(context.Background(), simpleCode, 5*time.Second)
	if err != nil {
		log.Printf("Execution error: %v", err)
	}
	fmt.Printf("Success: %v\n", result.Success)
	fmt.Printf("Output:\n%s\n", result.Stdout)

	fmt.Println()
	fmt.Println("=== Execution with Custom Symbols ===")
	fmt.Println()

	// Example 2: Execute code with injected custom functions
	// Define custom functions that will be available to the executed code
	customFunctions := map[string]interface{}{
		// A simple greeting function
		"greet": func(name string) string {
			return fmt.Sprintf("Hello, %s! Welcome to the sandbox.", name)
		},

		// A function that performs some calculation
		"calculate": func(a, b float64, op string) (float64, error) {
			switch op {
			case "add":
				return a + b, nil
			case "subtract":
				return a - b, nil
			case "multiply":
				return a * b, nil
			case "divide":
				if b == 0 {
					return 0, fmt.Errorf("division by zero")
				}
				return a / b, nil
			default:
				return 0, fmt.Errorf("unknown operation: %s", op)
			}
		},

		// A function that returns current time
		"getCurrentTime": func() string {
			return time.Now().Format("2006-01-02 15:04:05")
		},
	}

	// Create symbols map for injection into the executor
	// The executor will convert these to reflect.Value internally
	symbols := map[string]map[string]interface{}{
		"custom/custom": customFunctions,
	}

	// Code that uses the injected functions
	codeWithSymbols := `
package main

import (
	"fmt"
	. "custom"
)

func main() {
	// Use the injected greet function
	message := greet("Developer")
	fmt.Println(message)

	// Use the injected calculate function
	result, err := calculate(10, 5, "multiply")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 * 5 = %.0f\n", result)
	}

	// Use the injected getCurrentTime function
	fmt.Println("Current time:", getCurrentTime())
}
`

	result, err = exec.ExecuteWithSymbols(
		context.Background(),
		codeWithSymbols,
		5*time.Second,
		symbols,
	)
	if err != nil {
		log.Printf("Execution error: %v", err)
	}
	fmt.Printf("Success: %v\n", result.Success)
	fmt.Printf("Output:\n%s\n", result.Stdout)
	fmt.Printf("Duration: %dms\n", result.Duration)

	fmt.Println()
	fmt.Println("=== Code Preprocessing ===")
	fmt.Println()

	// Example 3: Use the preprocessor for LLM-generated code
	preprocessor := executor.NewCodePreprocessor()

	// Simulate LLM output with markdown code block
	llmOutput := "Here's the code to solve your problem:\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Extracted from markdown!\")\n}\n```\n\nThis code prints a message."

	// Extract the code from markdown
	extractedCode := preprocessor.ExtractGoCode(llmOutput)
	fmt.Println("Extracted code:")
	fmt.Println(extractedCode)

	// Validate basic structure
	if validationErr := preprocessor.ValidateBasicStructure(extractedCode); validationErr != "" {
		log.Printf("Validation error: %s", validationErr)
	} else {
		fmt.Println("\nCode structure is valid")
	}
}
