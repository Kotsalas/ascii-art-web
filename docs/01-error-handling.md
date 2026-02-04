# Implementation 01: Error Handling in Go

## The Problem

The original code used `panic()` when errors occurred:

```go
// internal/read-file.go (BEFORE)
func ReadFile(inputFile string) []string {
    file, err := os.Open(inputFile)
    if err != nil {
        panic(err)  // Server crashes!
    }
    defer file.Close()
    // ...
}
```

### Why Panic is Dangerous in Web Servers

```
User A requests valid file   → Works fine
User B requests missing file → panic() → ENTIRE SERVER CRASHES
User A, C, D, E...           → Connection refused (server is dead)
```

`panic` is designed for **unrecoverable** situations (programmer errors, impossible states). A missing file is **recoverable** - we should tell the user, not crash.

---

## The Solution: Error Returns

Go's idiomatic pattern is to return errors as values:

```go
// internal/read-file.go (AFTER)
func ReadFile(inputFile string) ([]string, error) {
    file, err := os.Open(inputFile)
    if err != nil {
        return nil, fmt.Errorf("failed to open file: %w", err)
    }
    defer file.Close()

    var lines []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }

    if scanner.Err() != nil {
        return nil, fmt.Errorf("error reading file: %w", scanner.Err())
    }

    return lines, nil
}
```

### Key Changes

| Before | After |
|--------|-------|
| `func ReadFile(inputFile string) []string` | `func ReadFile(inputFile string) ([]string, error)` |
| `panic(err)` | `return nil, fmt.Errorf(...)` |
| Caller assumes success | Caller must check error |

---

## Error Wrapping with `%w`

Notice the `%w` verb in `fmt.Errorf`:

```go
return nil, fmt.Errorf("failed to open file: %w", err)
```

This **wraps** the original error, preserving the chain:

```
"failed to open file: open ./assets/invalid.txt: no such file or directory"
```

Error wrapping with `%w` enables checking the underlying error type:

```go
// POSSIBLE (not used in our code, but shows what wrapping enables)
if errors.Is(err, os.ErrNotExist) {
    // Handle missing file specifically
}
```

**What we actually do:** In `main.go`, we check file existence *before* calling `ReadFile()`:

```go
// main.go - Our actual implementation (line 138-143)
bannerFile := "./assets/" + banner + ".txt"
if _, err := os.Stat(bannerFile); os.IsNotExist(err) {
    data.Error = "Banner file not found"
    renderError(w, http.StatusNotFound, data)  // 404
    return
}
```

### Breaking Down Line 139

```go
if _, err := os.Stat(bannerFile); os.IsNotExist(err) {
   ▲  ▲▲▲    ▲▲▲▲▲▲▲▲▲▲▲▲▲▲▲▲▲    ▲▲▲▲▲▲▲▲▲▲▲▲▲▲▲▲▲▲▲
   │  │││         │                       │
   │  │││         │                       └─ Condition: is error "file not exist"?
   │  │││         │
   │  │││         └─ os.Stat() returns (FileInfo, error)
   │  ││└─ Short declaration (:=)
   │  │└─ err captures the error
   │  └─ _ discards FileInfo (we only care if file exists)
   └─ Go's "if with initializer" syntax
```

**Key parts:**
- `os.Stat(bannerFile)` - Gets file info, returns error if file doesn't exist
- `_` (blank identifier) - Discards the `FileInfo` since we don't need it
- `;` - Separates initializer from condition (Go's if-with-initializer syntax)
- `os.IsNotExist(err)` - Returns `true` only if error means "file not found" (not permission denied, not disk error, etc.)

### Two Layers of Defense

We have **two** places that handle missing files:

```
┌─────────────────────────────────────────────────────────────────┐
│  LAYER 1: main.go (line 139) - "Check First"                    │
│  ─────────────────────────────────────────                      │
│  BEFORE calling GenerateResult(), we check if file exists.      │
│  If not → return 404 immediately, never call ReadFile()         │
│                                                                 │
│  Why: We can give a specific 404 status code                    │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼ (file exists, proceed)
┌─────────────────────────────────────────────────────────────────┐
│  LAYER 2: internal/read-file.go - "Defense in Depth"            │
│  ────────────────────────────────────────────────────           │
│  If somehow the file disappears between check and read,         │
│  or if there's a different error, ReadFile() returns an error   │
│  instead of panicking.                                          │
│                                                                 │
│  return nil, fmt.Errorf("failed to open file: %w", err)         │
│                                                                 │
│  Why: Graceful failure, error can be logged/handled             │
└─────────────────────────────────────────────────────────────────┘
```

**Layer 1 (main.go):** Proactive check - we verify the file exists before trying to use it. This lets us return a proper 404 status code.

**Layer 2 (read-file.go):** Safety net - if something goes wrong despite the check (race condition, permissions change, etc.), we return an error instead of crashing. The `%w` wrapping preserves the original error for debugging.

### When Would `errors.Is()` Be Better?

The "check first" approach works when:
- You can easily check the condition beforehand
- You're at the HTTP layer and can set status codes

`errors.Is()` becomes valuable when:
- Errors come from deep in a call stack (you can't check beforehand)
- You're in a library and don't control the calling code
- Multiple error types need different handling

---

## Why Validate If the UI Limits Options?

You might wonder: "The HTML `<select>` only allows 3 banners - why validate on the server?"

### Ways to Bypass the UI

**1. Direct HTTP Requests (curl, Postman, scripts)**
```bash
# Anyone can send requests without using your website
curl -X POST http://localhost:8080/ascii-art \
    -d "text=Hello&banner=hacked&color=#000000"
```

**2. Browser DevTools**
- Right-click → Inspect → Edit the HTML
- Change `<option value="standard">` to `<option value="malicious">`
- Submit the form

**3. Intercepting Requests**
Using browser DevTools Network tab or tools like Burp Suite to modify requests.

**4. Bots & Security Scanners**
Automated tools probe websites with random/malicious inputs.

**5. Deleted Asset Files**
The banner file exists at deploy time, but someone deletes `assets/shadow.txt` later.

### Security Principle: Never Trust the Client

```
┌─────────────────────────────────────────────────────────┐
│  CLIENT (Browser)                                       │
│  ─────────────────                                      │
│  <select> limits to 3 options                           │
│                                                         │
│  Can be bypassed! HTML is just a suggestion.            │
└─────────────────────────────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────┐
│  SERVER (Go)                                            │
│  ───────────                                            │
│  if !validBanners[banner] { return 400 }                │
│                                                         │
│  This is the REAL enforcement                           │
└─────────────────────────────────────────────────────────┘
```

- **Client-side validation** (HTML `required`, `<select>`) = User experience (helpful, fast)
- **Server-side validation** (Go code) = Security (cannot be bypassed)

### Proof: Testing with curl

```bash
curl -i -X POST http://localhost:8080/ascii-art \
    -d "text=Hello&banner=hacked&color=#000000"
```

Response:
```
HTTP/1.1 400 Bad Request
Content-Type: text/html; charset=utf-8

...
<div class="error-container">
    <strong>Error:</strong> Invalid banner: must be standard, shadow, or thinkertoy
</div>
...
```

The validation caught the invalid banner and returned:
- **Status code:** 400 Bad Request
- **Error message:** Displayed in the HTML error container

```
curl request (banner=hacked)
       │
       ▼
┌─────────────────────────────────────────┐
│  Validation (main.go line 130)          │
│  if !validBanners["hacked"] ← true!     │
│                                         │
│  → Returns 400 + renders error page     │
└─────────────────────────────────────────┘
```

---

## The Caller's Responsibility

When a function returns an error, the caller **must** handle it:

```go
// internal/generate-result.go
func GenerateResult(text string, inputFile string) (string, string, error) {
    // ...

    lines, err := ReadFile(filePath)
    if err != nil {
        return "", "", err  // Propagate error up
    }

    // Continue only if no error
    output := GenerateArt(cleanText, lines)
    // ...
}
```

```go
// main.go (HTTP handler)
result, warning, err := internal.GenerateResult(text, banner)
if err != nil {
    data.Error = "Failed to generate ASCII art: " + err.Error()
    renderError(w, http.StatusInternalServerError, data)
    return
}
```

---

## Error Handling Hierarchy

```
ReadFile() returns error
       ↓
GenerateResult() checks & propagates
       ↓
HTTP Handler decides response:
  - 404 for missing file
  - 500 for other errors
  - 200 for success
```

Each layer has a choice:
1. **Handle** the error (log it, retry, show message)
2. **Propagate** it to the caller
3. **Transform** it (add context, change type)

---

## Testing Error Cases

The test file now checks that errors are returned (not panics):

```go
// internal/read-file_test.go
func TestReadFileNonExistent(t *testing.T) {
    _, err := ReadFile("non-existent-file.txt")

    if err == nil {
        t.Error("Expected error for non-existent file")
    }
}
```

Before, this test expected a panic:

```go
// OLD - Testing for panic (awkward)
func TestReadFileNonExistent(t *testing.T) {
    defer func() {
        if r := recover(); r == nil {
            t.Error("Expected panic")
        }
    }()
    ReadFile("non-existent-file.txt")
}
```

---

## When TO Use Panic

Panic is appropriate for:

1. **Programmer errors** (bugs that should never happen)
   ```go
   if index < 0 {
       panic("negative index - this is a bug")
   }
   ```

2. **Initialization failures** (app can't start)
   ```go
   func main() {
       tmpl, err := template.ParseFiles("template.html")
       if err != nil {
           log.Fatal(err)  // log.Fatal calls os.Exit(1)
       }
   }
   ```

3. **Impossible states**
   ```go
   switch state {
   case A: // handle
   case B: // handle
   default:
       panic("impossible state")
   }
   ```

---

## Exercise

Look at `internal/generate-result.go`. Trace how errors flow:

1. Where does `ReadFile` get called?
2. What happens if it returns an error?
3. How does `main.go` ultimately handle that error?

Try adding a test case that requests a non-existent banner and verify you get a proper error message instead of a crash.
