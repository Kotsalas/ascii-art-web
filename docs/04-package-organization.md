# Implementation 04: Package Organization in Go

## Go Package Basics

In Go, a **package** is a collection of source files in the same directory that are compiled together.

```
myproject/
├── main.go           # package main
├── utils/
│   ├── helper.go     # package utils
│   └── helper_test.go
└── internal/
    └── core.go       # package internal
```

### Package Rules

1. All files in a directory must have the same package name
2. Package name is declared at the top of each file
3. `package main` is special - it defines an executable

---

## The `internal` Directory Convention

Go has a special rule: code in an `internal/` directory can **only** be imported by code in the parent tree.

```
myproject/
├── main.go              # Can import myproject/internal
├── internal/
│   └── secret.go        # package internal
└── other/
    └── other.go         # Can import myproject/internal

external-project/
└── main.go              # CANNOT import myproject/internal
```

### Why Use `internal`?

1. **Encapsulation:** Hide implementation details
2. **Freedom to change:** Internal APIs can change without breaking external users
3. **Clear boundaries:** Public API vs private implementation

---

## Our Project Structure

### Before (Using `cmd/`)
```
ascii-art-web/
├── main.go           # package main
├── cmd/              # package cmd (confusing name)
│   ├── ascii.go
│   ├── filter.go
│   └── ...
└── main_test.go      # package main
```

### After (Using `internal/`)
```
ascii-art-web/
├── main.go           # package main (HTTP handlers)
├── internal/         # package internal (core logic)
│   ├── ascii.go
│   ├── filter.go
│   ├── generate-result.go
│   └── *_test.go     # Tests for internal package
└── cmd/              # package cmd (HTTP handler tests)
    └── main_test.go
```

---

## Why This Structure?

### `internal/` - Core Business Logic
- ASCII art generation
- File reading
- Character filtering
- No HTTP knowledge

```go
// internal/generate-result.go
package internal

func GenerateResult(text string, inputFile string) (string, string, error) {
    // Pure logic - no http.Request, no http.ResponseWriter
}
```

### `main.go` - HTTP Layer
- Routes
- Validation
- Request/Response handling
- Calls internal package

```go
// main.go
package main

import "ascii-art-web/internal"

func main() {
    http.HandleFunc("/ascii-art", func(w http.ResponseWriter, r *http.Request) {
        result, warning, err := internal.GenerateResult(text, banner)
        // Handle HTTP response
    })
}
```

### `cmd/` - HTTP Handler Tests
- Tests that simulate HTTP requests
- Test validation logic
- Separate from internal package tests

---

## Import Paths

Go uses the module path + directory path for imports:

```go
// go.mod
module ascii-art-web

// main.go
import "ascii-art-web/internal"  // module-path/directory

// Usage
result, warning, err := internal.GenerateResult(text, banner)
//                      ^^^^^^^^ package name
```

---

## Exported vs Unexported

Go uses **capitalization** to control visibility:

```go
package internal

// Exported (public) - Capital letter
func GenerateResult(...) {}  // Can be called from main.go
func Filter(...) {}          // Can be called from main.go
type FilteredChar struct {}  // Can be used from main.go

// Unexported (private) - Lowercase letter
func helper(...) {}          // Only visible within internal package
var maxLines = 854           // Only visible within internal package
```

---

## Package Naming Conventions

| Pattern | Example | Usage |
|---------|---------|-------|
| Short, lowercase | `fmt`, `http` | Standard library style |
| No underscores | `httputil` not `http_util` | Go convention |
| Singular | `user` not `users` | Package represents concept |
| Avoid stutter | `http.Client` not `http.HTTPClient` | Don't repeat package name |

### Common Package Names

```
internal/     # Private implementation
pkg/          # Public library code (in larger projects)
cmd/          # Executable commands
api/          # API definitions
web/          # Web-related code
```

---

## Testing Packages

Test files have special naming:

```
internal/
├── filter.go           # package internal
├── filter_test.go      # package internal (same package)
```

Tests in the same package can access unexported items:

```go
// filter.go
package internal

func Filter(text string) (string, []FilteredChar) {
    // ...
}

// filter_test.go
package internal

func TestFilter(t *testing.T) {
    // Can test unexported helper functions too
}
```

### External Tests

For black-box testing, use `_test` suffix:

```go
// filter_external_test.go
package internal_test  // Different package!

import "ascii-art-web/internal"

func TestFilterExternal(t *testing.T) {
    // Can only access exported functions
    result, _ := internal.Filter("test")
}
```

---

## Circular Import Prevention

Go doesn't allow circular imports:

```
// NOT ALLOWED
package a imports package b
package b imports package a
```

Solution: Extract shared code to a third package:

```
package a imports package shared
package b imports package shared
```

Our structure avoids this:
```
main.go → imports → internal/
internal/ → imports → standard library only
```

---

## Exercise

1. Try importing `ascii-art-web/internal` from another Go project outside this directory. What error do you get?

2. In `internal/filter.go`, change `FilteredChar` to `filteredChar` (lowercase). What breaks?

3. Create a new file `internal/helper.go` with an unexported function. Can you call it from `main.go`?
