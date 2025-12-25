package validator

import (
	"fmt"
	"regexp"
	"strings"
)

// Validator validates Go source code for security concerns
type Validator struct {
	maxSourceSize     int
	forbiddenImports  []string
	forbiddenKeywords []string
}

// NewValidator creates a new validator with default security settings
func NewValidator() *Validator {
	return &Validator{
		maxSourceSize: 1024 * 1024, // 1MB
		forbiddenImports: []string{
			"os/exec",      // Command execution
			"syscall",      // Low-level system calls
			"unsafe",       // Unsafe memory operations
			"plugin",       // Dynamic loading
			"net/http",     // Network access
			"net",          // Network access
			"os/signal",    // Signal handling
			"runtime/debug", // Debug capabilities
		},
		forbiddenKeywords: []string{
			"//go:linkname",
			"//go:noescape",
			"//export",
		},
	}
}

// Validate checks source code for security issues
func (v *Validator) Validate(sourceCode string) error {
	// Check source size
	if len(sourceCode) > v.maxSourceSize {
		return fmt.Errorf("source code exceeds maximum size of %d bytes", v.maxSourceSize)
	}

	// Check for empty code
	if strings.TrimSpace(sourceCode) == "" {
		return fmt.Errorf("source code is empty")
	}

	// Check for forbidden imports
	if err := v.checkForbiddenImports(sourceCode); err != nil {
		return err
	}

	// Check for forbidden keywords/directives
	if err := v.checkForbiddenKeywords(sourceCode); err != nil {
		return err
	}

	return nil
}

// checkForbiddenImports checks for imports that are not allowed
func (v *Validator) checkForbiddenImports(sourceCode string) error {
	// Extract import block
	importRegex := regexp.MustCompile(`import\s*\(\s*([\s\S]*?)\s*\)`)
	singleImportRegex := regexp.MustCompile(`import\s+"([^"]+)"`)

	// Check import blocks
	matches := importRegex.FindAllStringSubmatch(sourceCode, -1)
	for _, match := range matches {
		if len(match) > 1 {
			importBlock := match[1]
			for _, forbidden := range v.forbiddenImports {
				if strings.Contains(importBlock, `"`+forbidden+`"`) {
					return fmt.Errorf("forbidden import: %s", forbidden)
				}
			}
		}
	}

	// Check single imports
	singleMatches := singleImportRegex.FindAllStringSubmatch(sourceCode, -1)
	for _, match := range singleMatches {
		if len(match) > 1 {
			importPath := match[1]
			for _, forbidden := range v.forbiddenImports {
				if importPath == forbidden {
					return fmt.Errorf("forbidden import: %s", forbidden)
				}
			}
		}
	}

	return nil
}

// checkForbiddenKeywords checks for disallowed compiler directives
func (v *Validator) checkForbiddenKeywords(sourceCode string) error {
	for _, keyword := range v.forbiddenKeywords {
		if strings.Contains(sourceCode, keyword) {
			return fmt.Errorf("forbidden directive: %s", keyword)
		}
	}
	return nil
}

// SetMaxSourceSize sets the maximum allowed source code size
func (v *Validator) SetMaxSourceSize(size int) {
	v.maxSourceSize = size
}

// AddForbiddenImport adds an import to the forbidden list
func (v *Validator) AddForbiddenImport(importPath string) {
	v.forbiddenImports = append(v.forbiddenImports, importPath)
}

// AddForbiddenKeyword adds a keyword to the forbidden list
func (v *Validator) AddForbiddenKeyword(keyword string) {
	v.forbiddenKeywords = append(v.forbiddenKeywords, keyword)
}

// GetForbiddenImports returns the list of forbidden imports
func (v *Validator) GetForbiddenImports() []string {
	return v.forbiddenImports
}

// GetForbiddenKeywords returns the list of forbidden keywords
func (v *Validator) GetForbiddenKeywords() []string {
	return v.forbiddenKeywords
}
