# Implementation 05: Function Signatures and Multi-Value Returns

## Go's Multi-Value Returns

Go functions can return multiple values:

```go
func divide(a, b int) (int, int) {
    quotient := a / b
    remainder := a % b
    return quotient, remainder
}

q, r := divide(10, 3)  // q=3, r=1
```

This is **not** the same as returning a tuple or struct - it's a language feature.

---

## The Signature Evolution

### Original Signature
```go
// internal/generate-result.go (BEFORE)
func GenerateResult(text string, inputFile string) string
```

**Problems:**
1. No way to report errors (panic was the only option)
2. Warnings printed to stdout (lost in web context)
3. Caller can't distinguish success from failure

### New Signature
```go
// internal/generate-result.go (AFTER)
func GenerateResult(text string, inputFile string) (string, string, error)
//                                                  ^^^^^^  ^^^^^^  ^^^^^
//                                                  result  warning error
```

**Benefits:**
1. Errors returned to caller for handling
2. Warnings captured for UI display
3. Caller has full information to decide response

---

## Named Return Values

Go allows naming return values:

```go
func GenerateResult(text, inputFile string) (result string, warning string, err error) {
    // 'result', 'warning', 'err' are pre-declared variables

    result = GenerateArt(cleanText, lines)
    warning = FormatFilteredWarning(filtered)
    // err stays nil (zero value)

    return  // "naked return" - returns named values
}
```

**Pros:** Self-documenting, can modify before return
**Cons:** Can be confusing, naked returns hide what's returned

We used explicit returns for clarity:
```go
return output, warning, nil
```

---

## The (T, error) Pattern

Go's most common pattern:

```go
func DoSomething() (ResultType, error)
```

### Usage Pattern
```go
result, err := DoSomething()
if err != nil {
    // Handle error
    return
}
// Use result
```

### Why error Last?
Convention. Always check error before using result.

---

## Chaining Function Calls

When functions return multiple values, chaining requires care:

```go
// Can't do this (won't compile)
result := Process(Generate(input))  // Generate returns (string, error)

// Must do this
generated, err := Generate(input)
if err != nil {
    return err
}
result := Process(generated)
```

---

## Our Signature Changes

### ReadFile
```go
// Before
func ReadFile(inputFile string) []string

// After
func ReadFile(inputFile string) ([]string, error)
```

### Filter
```go
// Before - returned position indexes
func Filter(text string) (string, []int)

// After - returns structured info
func Filter(text string) (string, []FilteredChar)
```

### FormatFilteredWarning
```go
// Before - printed to stdout
func PrintNPErr(indexes []int)

// After - returns string
func FormatFilteredWarning(filtered []FilteredChar) string
```

### GenerateResult
```go
// Before
func GenerateResult(text, inputFile string) string

// After
func GenerateResult(text, inputFile string) (string, string, error)
```

---

## Using the New Signatures

### In main.go
```go
// Old way
result := cmd.GenerateResult(text, banner)  // Hope it doesn't panic!

// New way
result, warning, err := internal.GenerateResult(text, banner)
if err != nil {
    data.Error = "Failed to generate: " + err.Error()
    renderError(w, http.StatusInternalServerError, data)
    return
}
if warning != "" {
    data.Warning = warning  // Show yellow warning box
}
data.Result = result
```

---

## Ignoring Return Values

Sometimes you don't need all values:

```go
// Ignore warning
result, _, err := GenerateResult(text, banner)

// Ignore error (dangerous!)
result, warning, _ := GenerateResult(text, banner)
```

**Warning:** Ignoring errors is usually a bug. The `_` tells readers you intentionally ignored it.

---

## Struct Alternative

For many return values, consider a struct:

```go
// Instead of
func Process() (string, string, int, bool, error)

// Consider
type ProcessResult struct {
    Output   string
    Warning  string
    Count    int
    Complete bool
}

func Process() (ProcessResult, error)
```

**When to use struct:**
- 4+ return values
- Values are related/grouped
- Result will be passed around

We chose multiple returns because:
- Only 3 values
- Clear semantics (result, warning, error)
- Matches Go conventions

---

## Testing Multi-Value Returns

```go
func TestGenerateResultStandard(t *testing.T) {
    result, warning, err := GenerateResult("A", "standard")

    // Check error first
    if err != nil {
        t.Skipf("Assets not available: %v", err)
    }

    // Then check result
    if result == "" {
        t.Error("Expected non-empty result")
    }

    // Then check warning
    if warning != "" {
        t.Error("Expected no warning for valid input")
    }
}

func TestGenerateResultFilteredChars(t *testing.T) {
    result, warning, err := GenerateResult("Hello\x00World", "standard")

    if err != nil {
        t.Skipf("Assets not available: %v", err)
    }

    // Expect warning for filtered character
    if warning == "" {
        t.Error("Expected warning for filtered characters")
    }
}
```

---

## Exercise

1. What happens if you call `result := GenerateResult(text, banner)` with the new signature?

2. Modify `Filter()` to also return an error if the input is invalid UTF-8. What changes are needed?

3. Create a `GenerateResultResponse` struct and refactor to use it instead of three return values. Which is cleaner?
