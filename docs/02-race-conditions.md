# Implementation 02: Race Conditions and Global Variables

## The Problem

The original code stored request data in global variables:

```go
// main.go (BEFORE)
var tempResult string
var tempColor string
var tempText string
var tempBanner string

// POST handler
func handlePost(w http.ResponseWriter, r *http.Request) {
    text := r.FormValue("text")
    tempResult = GenerateAsciiArt(text, banner)  // Write to global
    tempColor = color
    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// GET handler
func handleGet(w http.ResponseWriter, r *http.Request) {
    data := PageData{
        Result: tempResult,  // Read from global
        Color:  tempColor,
    }
    tmpl.Execute(w, data)
    tempResult = ""  // Clear
}
```

---

## What is a Race Condition?

A race condition occurs when multiple processes access shared data simultaneously, and the outcome depends on timing.

### Timeline of a Race Condition

```
Time    Server State          User A                  User B
────────────────────────────────────────────────────────────────
0ms     tempResult = ""
10ms                          POST "Hello"
15ms    tempResult = "Hello"
20ms                                                  POST "World"
25ms    tempResult = "World"  (overwritten!)
30ms                          GET / (redirect)
35ms                          Sees "World" ← WRONG!
```

User A submitted "Hello" but sees User B's "World"!

---

## Why This Happens in Go Web Servers

Go's `net/http` handles each request in its own **goroutine** (lightweight thread):

```
Request 1 → goroutine 1 → reads/writes globals
Request 2 → goroutine 2 → reads/writes globals  (simultaneously!)
Request 3 → goroutine 3 → reads/writes globals  (simultaneously!)
```

Without synchronization, goroutines interleave unpredictably.

---

## Solution 1: Mutexes (Not Recommended for This Case)

You could protect globals with a mutex:

```go
var mu sync.Mutex
var tempResult string

func handlePost(...) {
    mu.Lock()
    tempResult = result
    mu.Unlock()
}
```

**Problems:**
- Still sequential (defeats Go's concurrency)
- Easy to forget locks
- Data still shared conceptually

---

## Solution 2: Request-Scoped Data (Our Approach)

Make each request carry its own data:

```go
// main.go (AFTER)

// POST handler
http.HandleFunc("/ascii-art", func(w http.ResponseWriter, r *http.Request) {
    // Generate result
    result, warning, err := internal.GenerateResult(text, banner)

    // Encode data into URL parameters
    params := url.Values{}
    params.Set("result", base64.StdEncoding.EncodeToString([]byte(result)))
    params.Set("color", color)
    params.Set("text", text)
    params.Set("banner", banner)

    // Redirect with data in URL
    http.Redirect(w, r, "/?"+params.Encode(), http.StatusSeeOther)
})

// GET handler
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    // Extract data from URL
    query := r.URL.Query()

    data := PageData{
        Color:  query.Get("color"),
        Text:   query.Get("text"),
        Banner: query.Get("banner"),
    }

    // Decode result
    if resultB64 := query.Get("result"); resultB64 != "" {
        decoded, _ := base64.StdEncoding.DecodeString(resultB64)
        data.Result = string(decoded)
    }

    tmpl.Execute(w, data)
})
```

---

## How Query Parameters Solve Race Conditions

```
Time    User A's URL                           User B's URL
────────────────────────────────────────────────────────────────
0ms     /
10ms    POST "Hello"
15ms    Redirect: /?result=SGVsbG8=&text=Hello
20ms                                           POST "World"
25ms                                           Redirect: /?result=V29ybGQ=&text=World
30ms    GET /?result=SGVsbG8=&text=Hello
35ms    Sees "Hello" ✓                         GET /?result=V29ybGQ=&text=World
40ms                                           Sees "World" ✓
```

Each user's data travels with their request - no sharing!

---

## Benefits of Query Parameters

### 1. Bookmarkable Results
Users can save/share URLs:
```
http://localhost:8080/?result=SGVsbG8=&color=%23ff0000&text=Hello&banner=standard
```

### 2. Back/Forward Navigation Works
Browser history stores each unique URL.

### 3. Stateless Server
Server doesn't need to remember anything between requests - scales better.

### 4. No Race Conditions
Each request is independent.

---

## Trade-offs

| Query Parameters | Sessions/Cookies |
|-----------------|------------------|
| Visible in URL | Hidden |
| Limited size (~2KB URL limit) | Larger storage |
| Bookmarkable | Not bookmarkable |
| No server storage | Requires server memory/DB |
| Stateless | Stateful |

For ASCII art results, query parameters are ideal because:
- Results should be shareable
- Data size is manageable with Base64
- No sensitive information

---

## Detecting Race Conditions

Race conditions are hard to reproduce but tools can help:

```bash
# Go's race detector
go test -race ./...

# Run server with race detection
go run -race main.go
```

The race detector instruments your code to detect concurrent access.

---

## Exercise

1. Draw a timeline showing what happens when 3 users submit forms simultaneously with the OLD global variable approach.

2. Draw the same timeline with the NEW query parameter approach.

3. What would happen if we stored data in cookies instead? Would there be race conditions?
