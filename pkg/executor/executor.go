package executor

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/imran31415/codemode-sqlite-mcp/pkg/validator"
	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
)

// Executor runs Go code using the yaegi interpreter
// This provides a sandbox for executing LLM-generated code
type Executor struct {
	validator       *validator.Validator
	defaultTimeout  time.Duration
	interpreterPool *interpreterPool
	customSymbols   map[string]map[string]interface{}
}

// interpreterPool maintains a pool of reusable yaegi interpreters
type interpreterPool struct {
	pool chan *interp.Interpreter
	mu   sync.Mutex
}

// NewExecutor creates a new interpreter-based executor
func NewExecutor() *Executor {
	return &Executor{
		validator:       validator.NewValidator(),
		defaultTimeout:  30 * time.Second,
		interpreterPool: newInterpreterPool(5), // Pool of 5 interpreters
	}
}

// newInterpreterPool creates a pool of pre-initialized interpreters
func newInterpreterPool(size int) *interpreterPool {
	pool := &interpreterPool{
		pool: make(chan *interp.Interpreter, size),
	}

	// Pre-create interpreters
	for i := 0; i < size; i++ {
		i := interp.New(interp.Options{})
		i.Use(stdlib.Symbols) // Load standard library
		pool.pool <- i
	}

	return pool
}

// get retrieves an interpreter from the pool
func (p *interpreterPool) get() *interp.Interpreter {
	select {
	case i := <-p.pool:
		return i
	default:
		// Pool empty, create new interpreter
		i := interp.New(interp.Options{})
		i.Use(stdlib.Symbols)
		return i
	}
}

// put returns an interpreter to the pool
func (p *interpreterPool) put(i *interp.Interpreter) {
	select {
	case p.pool <- i:
		// Successfully returned to pool
	default:
		// Pool full, let it be garbage collected
	}
}

// Execute interprets and runs Go source code directly (no compilation)
func (e *Executor) Execute(ctx context.Context, sourceCode string, timeout time.Duration) (*ExecutionResult, error) {
	startTime := time.Now()

	// Use default timeout if none specified
	if timeout == 0 {
		timeout = e.defaultTimeout
	}

	// Step 1: Validate source code
	if err := e.validator.Validate(sourceCode); err != nil {
		return &ExecutionResult{
			Success:  false,
			Error:    fmt.Sprintf("validation failed: %v", err),
			Duration: time.Since(startTime).Milliseconds(),
		}, err
	}

	// Step 2: Execute directly (no compilation needed!)
	result, err := e.executeInterpreted(ctx, sourceCode, timeout)
	result.Duration = time.Since(startTime).Milliseconds()

	return result, err
}

// executeInterpreted runs Go code using yaegi interpreter
func (e *Executor) executeInterpreted(ctx context.Context, sourceCode string, timeout time.Duration) (*ExecutionResult, error) {
	result := &ExecutionResult{
		Success: false,
	}

	// Create execution context with timeout
	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Get interpreter from pool
	i := e.interpreterPool.get()
	defer e.interpreterPool.put(i)

	// Capture stdout and stderr
	var stdout, stderr bytes.Buffer
	originalStdout := os.Stdout
	originalStderr := os.Stderr

	// Create pipes for output capture
	stdoutR, stdoutW, _ := os.Pipe()
	stderrR, stderrW, _ := os.Pipe()

	os.Stdout = stdoutW
	os.Stderr = stderrW

	// Channel to signal completion
	done := make(chan error, 1)

	// Run interpreter in goroutine
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("panic: %v", r)
			}
		}()

		// Evaluate the code - yaegi runs the main function automatically
		// for package main with a main() function
		_, err := i.Eval(sourceCode)
		done <- err
	}()

	// Copy output
	go func() {
		io.Copy(&stdout, stdoutR)
	}()
	go func() {
		io.Copy(&stderr, stderrR)
	}()

	// Wait for completion or timeout
	var err error
	select {
	case err = <-done:
		// Execution completed
	case <-execCtx.Done():
		err = execCtx.Err()
	}

	// Restore stdout/stderr
	stdoutW.Close()
	stderrW.Close()
	os.Stdout = originalStdout
	os.Stderr = originalStderr

	// Wait a bit for output to flush
	time.Sleep(10 * time.Millisecond)

	stdoutR.Close()
	stderrR.Close()

	// Capture output
	result.Stdout = stdout.String()
	result.Stderr = stderr.String()

	// Handle execution errors
	if err != nil {
		execErr := e.classifyExecutionError(err)
		result.Error = execErr.Message
		return result, execErr
	}

	result.Success = true
	return result, nil
}

// classifyExecutionError categorizes execution errors
func (e *Executor) classifyExecutionError(err error) *ExecutionError {
	errMsg := err.Error()

	// Check for timeout
	if err == context.DeadlineExceeded {
		return &ExecutionError{
			Type:    "timeout",
			Message: "execution timeout exceeded",
		}
	}

	// Check for context cancellation
	if err == context.Canceled {
		return &ExecutionError{
			Type:    "canceled",
			Message: "execution was canceled",
		}
	}

	// Check for panic
	if strings.Contains(errMsg, "panic") {
		return &ExecutionError{
			Type:    "panic",
			Message: errMsg,
		}
	}

	// Generic execution error
	return &ExecutionError{
		Type:    "runtime",
		Message: errMsg,
	}
}

// ExecuteSimple is a convenience method with default timeout
func (e *Executor) ExecuteSimple(sourceCode string) (*ExecutionResult, error) {
	return e.Execute(context.Background(), sourceCode, e.defaultTimeout)
}

// SetDefaultTimeout sets the default execution timeout
func (e *Executor) SetDefaultTimeout(timeout time.Duration) {
	e.defaultTimeout = timeout
}

// SetCustomSymbols sets custom symbols that will be available to executed code
// The symbols map should be: package path -> symbol name -> value
// Example: map[string]map[string]interface{}{"main/main": {"myFunc": myFunction}}
func (e *Executor) SetCustomSymbols(symbols map[string]map[string]interface{}) {
	e.customSymbols = symbols
}

// ExecuteWithSymbols executes code with custom symbols injected
// This is useful for providing tool registries or other external dependencies
func (e *Executor) ExecuteWithSymbols(ctx context.Context, sourceCode string, timeout time.Duration, symbols map[string]map[string]interface{}) (*ExecutionResult, error) {
	startTime := time.Now()

	if timeout == 0 {
		timeout = e.defaultTimeout
	}

	// Skip validation for code with external dependencies
	// The validator may not understand custom symbols

	// Execute with custom symbols
	result, err := e.executeWithCustomSymbols(ctx, sourceCode, timeout, symbols)
	result.Duration = time.Since(startTime).Milliseconds()

	return result, err
}

// ExecuteGeneratedCode is a high-level API for executing LLM-generated code
// It handles markdown extraction, code preprocessing, and registry injection
func (e *Executor) ExecuteGeneratedCode(ctx context.Context, rawCode string, timeout time.Duration, registryCall func(string, map[string]interface{}) (interface{}, error)) (*ExecutionResult, error) {
	// Preprocess the code
	preprocessor := NewCodePreprocessor()
	processedCode := preprocessor.Process(rawCode, "registryCall")

	// Validate basic structure
	if err := preprocessor.ValidateBasicStructure(processedCode); err != "" {
		return &ExecutionResult{
			Success:       false,
			Error:         "code validation failed: " + err,
			RawCode:       rawCode,
			ProcessedCode: processedCode,
		}, nil
	}

	// Create symbols map with the registry call function
	// The path "tools/tools" matches the import "tools" in the preprocessed code
	symbols := map[string]map[string]interface{}{
		"tools/tools": {
			"registryCall": registryCall,
		},
	}

	// Execute with the injected symbols
	result, err := e.ExecuteWithSymbols(ctx, processedCode, timeout, symbols)

	// Add code to result for auditing
	if result != nil {
		result.RawCode = rawCode
		result.ProcessedCode = processedCode

		// Enhance error message with context if there's an error
		if !result.Success && result.Error != "" {
			result.Error = enhanceErrorWithContext(result.Error, processedCode)
		}
	}

	return result, err
}

// enhanceErrorWithContext adds line context to error messages
func enhanceErrorWithContext(errMsg string, code string) string {
	// Try to extract line number from error (format: "X:Y: message")
	re := regexp.MustCompile(`^(\d+):(\d+):(.+)`)
	matches := re.FindStringSubmatch(errMsg)

	if len(matches) < 4 {
		return errMsg
	}

	lineNum := 0
	fmt.Sscanf(matches[1], "%d", &lineNum)

	if lineNum <= 0 {
		return errMsg
	}

	// Get the problematic line
	lines := strings.Split(code, "\n")
	if lineNum > len(lines) {
		return errMsg
	}

	// Build context (show 2 lines before and after)
	var context strings.Builder
	context.WriteString(fmt.Sprintf("Error at line %d: %s\n", lineNum, strings.TrimSpace(matches[3])))
	context.WriteString("Code context:\n")

	startLine := lineNum - 2
	if startLine < 1 {
		startLine = 1
	}
	endLine := lineNum + 2
	if endLine > len(lines) {
		endLine = len(lines)
	}

	for i := startLine; i <= endLine; i++ {
		marker := "  "
		if i == lineNum {
			marker = "> "
		}
		context.WriteString(fmt.Sprintf("%s%3d: %s\n", marker, i, lines[i-1]))
	}

	return context.String()
}

// executeWithCustomSymbols runs code with custom symbols injected
func (e *Executor) executeWithCustomSymbols(ctx context.Context, sourceCode string, timeout time.Duration, symbols map[string]map[string]interface{}) (*ExecutionResult, error) {
	result := &ExecutionResult{
		Success: false,
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Capture stdout and stderr using sync mechanism
	// IMPORTANT: Set up pipes BEFORE creating interpreter so it uses the correct stdout/stderr
	var stdout, stderr bytes.Buffer
	var wg sync.WaitGroup

	originalStdout := os.Stdout
	originalStderr := os.Stderr

	stdoutR, stdoutW, _ := os.Pipe()
	stderrR, stderrW, _ := os.Pipe()

	os.Stdout = stdoutW
	os.Stderr = stderrW

	// Start goroutines to copy output
	wg.Add(2)
	go func() {
		defer wg.Done()
		io.Copy(&stdout, stdoutR)
	}()
	go func() {
		defer wg.Done()
		io.Copy(&stderr, stderrR)
	}()

	// Create fresh interpreter AFTER setting up pipes
	i := interp.New(interp.Options{})
	i.Use(stdlib.Symbols)

	// Inject custom symbols
	if symbols != nil {
		reflectSymbols := make(map[string]map[string]reflect.Value)
		for pkg, syms := range symbols {
			reflectSymbols[pkg] = make(map[string]reflect.Value)
			for name, val := range syms {
				reflectSymbols[pkg][name] = reflect.ValueOf(val)
			}
		}
		i.Use(reflectSymbols)
	}

	done := make(chan error, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("panic: %v", r)
			}
		}()

		// Evaluate the code - yaegi runs the main function automatically
		// for package main with a main() function
		_, err := i.Eval(sourceCode)
		done <- err
	}()

	var err error
	select {
	case err = <-done:
	case <-execCtx.Done():
		err = execCtx.Err()
	}

	// Close write ends first to signal EOF to readers
	stdoutW.Close()
	stderrW.Close()

	// Restore original stdout/stderr
	os.Stdout = originalStdout
	os.Stderr = originalStderr

	// Wait for all output to be captured
	wg.Wait()

	stdoutR.Close()
	stderrR.Close()

	result.Stdout = stdout.String()
	result.Stderr = stderr.String()

	if err != nil {
		execErr := e.classifyExecutionError(err)
		result.Error = execErr.Message
		return result, execErr
	}

	result.Success = true
	return result, nil
}
