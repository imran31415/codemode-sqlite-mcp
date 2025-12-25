package executor

import (
	"fmt"
	"regexp"
	"strings"
)

// CodePreprocessor handles preprocessing of LLM-generated Go code
type CodePreprocessor struct{}

// NewCodePreprocessor creates a new code preprocessor
func NewCodePreprocessor() *CodePreprocessor {
	return &CodePreprocessor{}
}

// ExtractGoCode extracts Go code from markdown code blocks
func (p *CodePreprocessor) ExtractGoCode(text string) string {
	// Try to find ```go code blocks first
	goBlockRe := regexp.MustCompile("(?s)```go\\s*\n(.*?)```")
	matches := goBlockRe.FindStringSubmatch(text)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}

	// Try generic code blocks
	genericBlockRe := regexp.MustCompile("(?s)```\\s*\n(.*?)```")
	matches = genericBlockRe.FindStringSubmatch(text)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}

	// Strip any remaining markdown artifacts
	result := text
	result = regexp.MustCompile("^\\s*```go\\s*\n?").ReplaceAllString(result, "")
	result = regexp.MustCompile("^\\s*```\\s*\n?").ReplaceAllString(result, "")
	result = regexp.MustCompile("\n?```\\s*$").ReplaceAllString(result, "")

	return strings.TrimSpace(result)
}

// PrepareForExecution prepares code for execution with custom symbols
// This transforms registry.Call to the injected function name
func (p *CodePreprocessor) PrepareForExecution(code string, registryFuncName string) string {
	// Replace registry.Call with the custom function name
	modifiedCode := strings.Replace(code, "registry.Call", registryFuncName, -1)

	// Remove registry variable declarations that would conflict
	modifiedCode = regexp.MustCompile(`(?m)^var registry.*$`).ReplaceAllString(modifiedCode, "")
	modifiedCode = regexp.MustCompile(`(?ms)type Registry interface \{[^}]*\}`).ReplaceAllString(modifiedCode, "")

	// Auto-fix missing imports for common packages
	modifiedCode = p.ensureImports(modifiedCode)

	// Add import for the custom symbols package (dot import makes registryCall available)
	if !strings.Contains(modifiedCode, `"tools"`) && strings.Contains(modifiedCode, "package main") {
		modifiedCode = strings.Replace(modifiedCode, "package main", `package main

import . "tools"`, 1)
	}

	return modifiedCode
}

// ensureImports checks if packages are used but not imported, and adds missing imports
func (p *CodePreprocessor) ensureImports(code string) string {
	// Map of package usage patterns to import statements
	packagePatterns := map[string]string{
		`strings\.`:  "strings",
		`strconv\.`:  "strconv",
		`sort\.`:     "sort",
		`time\.`:     "time",
		`math\.`:     "math",
		`fmt\.`:      "fmt",
		`json\.`:     "encoding/json",
		`bytes\.`:    "bytes",
		`regexp\.`:   "regexp",
		`filepath\.`: "path/filepath",
	}

	var missingImports []string

	for pattern, pkg := range packagePatterns {
		// Check if package is used
		if regexp.MustCompile(pattern).MatchString(code) {
			// Check if it's already imported
			importPattern := fmt.Sprintf(`import\s+["']%s["']|import\s*\([^)]*["']%s["'][^)]*\)`, pkg, pkg)
			if !regexp.MustCompile(importPattern).MatchString(code) {
				missingImports = append(missingImports, pkg)
			}
		}
	}

	// Add missing imports
	if len(missingImports) > 0 {
		importBlock := "\nimport (\n"
		for _, pkg := range missingImports {
			importBlock += fmt.Sprintf("\t\"%s\"\n", pkg)
		}
		importBlock += ")\n"

		// Find the package declaration and add imports after it
		packageRegex := regexp.MustCompile(`(package\s+\w+\s*\n)`)
		if packageRegex.MatchString(code) {
			code = packageRegex.ReplaceAllString(code, "${1}"+importBlock)
		}
	}

	return code
}

// Process performs full preprocessing of raw LLM output
func (p *CodePreprocessor) Process(rawCode string, registryFuncName string) string {
	code := p.ExtractGoCode(rawCode)
	code = p.PrepareForExecution(code, registryFuncName)
	return code
}

// ValidateBasicStructure validates that the code has basic Go structure
func (p *CodePreprocessor) ValidateBasicStructure(code string) string {
	// Check for package declaration
	if !strings.Contains(code, "package main") {
		return "missing package main declaration"
	}

	// Check for main function
	if !regexp.MustCompile(`func\s+main\s*\(`).MatchString(code) {
		return "missing main function"
	}

	return ""
}
