package validator

import (
	"strings"
	"testing"
)

func TestValidator_Validate_ValidCode(t *testing.T) {
	v := NewValidator()

	validCode := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	err := v.Validate(validCode)
	if err != nil {
		t.Errorf("Expected valid code to pass, got error: %v", err)
	}
}

func TestValidator_Validate_EmptyCode(t *testing.T) {
	v := NewValidator()

	err := v.Validate("")
	if err == nil {
		t.Error("Expected error for empty code")
	}

	err = v.Validate("   \n\t  ")
	if err == nil {
		t.Error("Expected error for whitespace-only code")
	}
}

func TestValidator_Validate_SourceTooLarge(t *testing.T) {
	v := NewValidator()
	v.SetMaxSourceSize(100)

	largeCode := strings.Repeat("x", 200)
	err := v.Validate(largeCode)
	if err == nil {
		t.Error("Expected error for code exceeding size limit")
	}
}

func TestValidator_Validate_ForbiddenImports(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name      string
		code      string
		forbidden string
	}{
		{
			name: "os/exec import",
			code: `package main

import "os/exec"

func main() {
	exec.Command("ls")
}
`,
			forbidden: "os/exec",
		},
		{
			name: "syscall import",
			code: `package main

import "syscall"

func main() {}
`,
			forbidden: "syscall",
		},
		{
			name: "unsafe import in block",
			code: `package main

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println("test")
}
`,
			forbidden: "unsafe",
		},
		{
			name: "net/http import",
			code: `package main

import "net/http"

func main() {
	http.Get("http://example.com")
}
`,
			forbidden: "net/http",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Validate(tt.code)
			if err == nil {
				t.Errorf("Expected error for forbidden import: %s", tt.forbidden)
			}
			if !strings.Contains(err.Error(), "forbidden import") {
				t.Errorf("Expected 'forbidden import' error, got: %v", err)
			}
		})
	}
}

func TestValidator_Validate_ForbiddenKeywords(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name    string
		code    string
		keyword string
	}{
		{
			name: "go:linkname directive",
			code: `package main

//go:linkname localname runtime.something

func main() {}
`,
			keyword: "//go:linkname",
		},
		{
			name: "go:noescape directive",
			code: `package main

//go:noescape
func riskyFunc() {}

func main() {}
`,
			keyword: "//go:noescape",
		},
		{
			name: "export directive",
			code: `package main

//export MyFunc
func MyFunc() {}

func main() {}
`,
			keyword: "//export",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Validate(tt.code)
			if err == nil {
				t.Errorf("Expected error for forbidden keyword: %s", tt.keyword)
			}
			if !strings.Contains(err.Error(), "forbidden directive") {
				t.Errorf("Expected 'forbidden directive' error, got: %v", err)
			}
		})
	}
}

func TestValidator_AddForbiddenImport(t *testing.T) {
	v := NewValidator()
	v.AddForbiddenImport("custom/forbidden")

	code := `package main

import "custom/forbidden"

func main() {}
`
	err := v.Validate(code)
	if err == nil {
		t.Error("Expected error for custom forbidden import")
	}
}

func TestValidator_AddForbiddenKeyword(t *testing.T) {
	v := NewValidator()
	v.AddForbiddenKeyword("DANGEROUS")

	code := `package main

// DANGEROUS code here

func main() {}
`
	err := v.Validate(code)
	if err == nil {
		t.Error("Expected error for custom forbidden keyword")
	}
}

func TestValidator_GetForbiddenImports(t *testing.T) {
	v := NewValidator()
	imports := v.GetForbiddenImports()

	if len(imports) == 0 {
		t.Error("Expected non-empty forbidden imports list")
	}

	found := false
	for _, imp := range imports {
		if imp == "os/exec" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected os/exec in forbidden imports")
	}
}

func TestValidator_GetForbiddenKeywords(t *testing.T) {
	v := NewValidator()
	keywords := v.GetForbiddenKeywords()

	if len(keywords) == 0 {
		t.Error("Expected non-empty forbidden keywords list")
	}

	found := false
	for _, kw := range keywords {
		if kw == "//go:linkname" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected //go:linkname in forbidden keywords")
	}
}

func TestValidator_AllowedImports(t *testing.T) {
	v := NewValidator()

	// These imports should be allowed
	allowedCode := `package main

import (
	"fmt"
	"strings"
	"encoding/json"
	"time"
	"math"
	"sort"
	"strconv"
)

func main() {
	fmt.Println(strings.ToUpper("hello"))
}
`
	err := v.Validate(allowedCode)
	if err != nil {
		t.Errorf("Expected allowed imports to pass, got error: %v", err)
	}
}
