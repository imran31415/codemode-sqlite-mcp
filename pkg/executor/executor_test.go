package executor

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/traefik/yaegi/interp"
)

func TestExecutor_NewExecutor(t *testing.T) {
	e := NewExecutor()

	if e == nil {
		t.Fatal("Expected non-nil executor")
	}

	if e.validator == nil {
		t.Error("Expected non-nil validator")
	}

	if e.defaultTimeout != 30*time.Second {
		t.Errorf("Expected 30s default timeout, got %v", e.defaultTimeout)
	}
}

func TestExecutor_ExecuteWithTimeout(t *testing.T) {
	e := NewExecutor()

	// Code that would take too long
	code := `package main

import "time"

func main() {
	time.Sleep(10 * time.Second)
}
`
	ctx := context.Background()
	result, err := e.Execute(ctx, code, 100*time.Millisecond)

	if err == nil {
		t.Error("Expected timeout error but got nil")
	}

	if result.Success {
		t.Error("Expected failure due to timeout")
	}
}

func TestExecutor_ExecuteValidationFailure(t *testing.T) {
	e := NewExecutor()

	// Code with forbidden import
	code := `package main

import "os/exec"

func main() {
	exec.Command("ls")
}
`
	result, err := e.ExecuteSimple(code)

	if err == nil {
		t.Error("Expected validation error but got nil")
	}

	if result.Success {
		t.Error("Expected failure due to validation")
	}

	if !strings.Contains(result.Error, "validation") {
		t.Errorf("Expected validation error, got: %s", result.Error)
	}
}

func TestExecutor_ExecutePanic(t *testing.T) {
	e := NewExecutor()

	code := `package main

func main() {
	panic("intentional panic")
}
`
	result, err := e.ExecuteSimple(code)

	if err == nil {
		t.Error("Expected panic error but got nil")
	}

	if result.Success {
		t.Error("Expected failure due to panic")
	}

	if !strings.Contains(result.Error, "panic") {
		t.Errorf("Expected panic error, got: %s", result.Error)
	}
}

func TestExecutor_SetDefaultTimeout(t *testing.T) {
	e := NewExecutor()

	newTimeout := 10 * time.Second
	e.SetDefaultTimeout(newTimeout)

	if e.defaultTimeout != newTimeout {
		t.Errorf("Expected timeout %v, got %v", newTimeout, e.defaultTimeout)
	}
}

func TestExecutor_SetCustomSymbols(t *testing.T) {
	e := NewExecutor()

	symbols := map[string]map[string]interface{}{
		"main/main": {
			"testFunc": func() {},
		},
	}

	e.SetCustomSymbols(symbols)

	if e.customSymbols == nil {
		t.Error("Expected custom symbols to be set")
	}
}

func TestInterpreterPool(t *testing.T) {
	pool := newInterpreterPool(3)

	// Get all interpreters
	var interpreters []*interp.Interpreter
	for i := 0; i < 3; i++ {
		interpreters = append(interpreters, pool.get())
	}

	// Pool should be empty, next get creates new
	extra := pool.get()
	if extra == nil {
		t.Error("Expected new interpreter to be created")
	}

	// Return all interpreters
	for _, i := range interpreters {
		pool.put(i)
	}

	// Try to put extra (should be discarded since pool is full)
	pool.put(extra) // Should not panic
}

func TestExecutor_ClassifyError_Timeout(t *testing.T) {
	e := NewExecutor()

	err := e.classifyExecutionError(context.DeadlineExceeded)
	if err.Type != "timeout" {
		t.Errorf("Expected timeout type, got %s", err.Type)
	}
}

func TestExecutor_ClassifyError_Canceled(t *testing.T) {
	e := NewExecutor()

	err := e.classifyExecutionError(context.Canceled)
	if err.Type != "canceled" {
		t.Errorf("Expected canceled type, got %s", err.Type)
	}
}

func TestExecutor_ClassifyError_Panic(t *testing.T) {
	e := NewExecutor()

	err := e.classifyExecutionError(&ExecutionError{Message: "panic: something went wrong"})
	if err.Type != "panic" {
		t.Errorf("Expected panic type, got %s", err.Type)
	}
}

func TestExecutor_ClassifyError_Runtime(t *testing.T) {
	e := NewExecutor()

	err := e.classifyExecutionError(&ExecutionError{Message: "some other error"})
	if err.Type != "runtime" {
		t.Errorf("Expected runtime type, got %s", err.Type)
	}
}

func TestExecutionResult_Fields(t *testing.T) {
	result := &ExecutionResult{
		Stdout:   "test output",
		Stderr:   "test error",
		Duration: 100,
		Success:  true,
		Error:    "",
	}

	if result.Stdout != "test output" {
		t.Errorf("Expected Stdout 'test output', got %s", result.Stdout)
	}

	if result.Stderr != "test error" {
		t.Errorf("Expected Stderr 'test error', got %s", result.Stderr)
	}

	if result.Duration != 100 {
		t.Errorf("Expected Duration 100, got %d", result.Duration)
	}

	if !result.Success {
		t.Error("Expected Success to be true")
	}
}

func TestExecutionError(t *testing.T) {
	err := &ExecutionError{
		Type:    "test",
		Message: "test message",
	}

	if err.Error() != "test message" {
		t.Errorf("Expected error message 'test message', got %s", err.Error())
	}
}
