# Implementation 06: Base64 Encoding for URLs

## The Problem with URLs

ASCII art contains characters that break URLs:

```
 _    _      _ _
| |  | |    | | |
| |__| | ___| | | ___
|  __  |/ _ \ | |/ _ \
| |  | |  __/ | | (_) |
|_|  |_|\___|_|_|\___/
```

This contains:
- Newlines (`\n`)
- Pipes (`|`)
- Underscores (`_`)
- Forward slashes (`/`)
- Backslashes (`\`)
- Spaces

If you put this directly in a URL:
```
http://localhost:8080/?result= _    _      _ _ ...
```

The browser will:
1. Break at the space
2. Misinterpret special characters
3. Corrupt the data

---

## What is Base64?

Base64 encodes binary data into a safe alphabet:
- Letters: A-Z, a-z (52 characters)
- Numbers: 0-9 (10 characters)
- Symbols: +, / (2 characters)
- Padding: = (for alignment)

**Total: 64 characters** (hence "Base64")

### How It Works

Base64 takes 3 bytes (24 bits) and splits them into 4 groups of 6 bits:

```
Original (3 bytes):  01001000 01100101 01111001
                     "H"      "e"      "y"

Split into 6-bit groups:
010010 | 000110 | 010101 | 111001
  18       6       21       57

Map to Base64 alphabet:
  S        G        V        5

Result: "SGV5"
```

### Encoding Example
```
Input:  "Hello"
Bytes:  48 65 6c 6c 6f
Base64: "SGVsbG8="
```

The `=` is padding because "Hello" (5 bytes) doesn't divide evenly by 3.

---

## Base64 in Go

```go
import "encoding/base64"

// Encoding
original := "Hello, World!"
encoded := base64.StdEncoding.EncodeToString([]byte(original))
// encoded = "SGVsbG8sIFdvcmxkIQ=="

// Decoding
decoded, err := base64.StdEncoding.DecodeString(encoded)
if err != nil {
    // Handle invalid Base64
}
// string(decoded) = "Hello, World!"
```

---

## Our Implementation

### Encoding (POST handler)
```go
// main.go - After generating result
params := url.Values{}

// Encode ASCII art result
params.Set("result", base64.StdEncoding.EncodeToString([]byte(result)))

// Encode warning message
if warning != "" {
    params.Set("warning", base64.StdEncoding.EncodeToString([]byte(warning)))
}

// These don't need encoding (simple strings)
params.Set("color", color)       // "#ff0000"
params.Set("text", text)         // url.Values handles URL encoding
params.Set("banner", banner)     // "standard"

// Redirect with encoded data
http.Redirect(w, r, "/?"+params.Encode(), http.StatusSeeOther)
```

### Decoding (GET handler)
```go
// main.go - Rendering page
query := r.URL.Query()

// Decode Base64 result
if resultB64 := query.Get("result"); resultB64 != "" {
    if decoded, err := base64.StdEncoding.DecodeString(resultB64); err == nil {
        data.Result = string(decoded)
    }
}

// Decode Base64 warning
if warningB64 := query.Get("warning"); warningB64 != "" {
    if decoded, err := base64.StdEncoding.DecodeString(warningB64); err == nil {
        data.Warning = string(decoded)
    }
}

// These don't need decoding
data.Color = query.Get("color")
data.Text = query.Get("text")
data.Banner = query.Get("banner")
```

---

## URL Encoding vs Base64

Don't confuse them:

### URL Encoding (Percent Encoding)
Escapes unsafe characters with `%XX`:
```
"Hello World!" → "Hello%20World%21"
Space → %20
! → %21
```

### Base64
Encodes ALL bytes into safe alphabet:
```
"Hello World!" → "SGVsbG8gV29ybGQh"
```

### When to Use Which

| Use URL Encoding | Use Base64 |
|-----------------|------------|
| Short text with few special chars | Binary data |
| Form data | Long text with many special chars |
| Query parameter values | ASCII art with newlines |
| `url.Values.Encode()` handles it | Must encode/decode manually |

---

## URL-Safe Base64

Standard Base64 uses `+` and `/` which have meaning in URLs.

**URL-Safe Base64** replaces them:
- `+` → `-`
- `/` → `_`

```go
// Standard Base64
base64.StdEncoding.EncodeToString(data)

// URL-Safe Base64
base64.URLEncoding.EncodeToString(data)
```

We used `StdEncoding` because `url.Values.Encode()` handles the escaping.

---

## Size Considerations

Base64 increases size by ~33%:

```
3 bytes original → 4 bytes Base64
100 bytes → ~133 bytes
1000 bytes → ~1333 bytes
```

### URL Length Limits

| Browser/Server | Max URL Length |
|---------------|----------------|
| Chrome | ~2MB |
| Firefox | ~65,536 |
| IE/Edge | 2,083 |
| Apache | 8,192 (default) |
| Nginx | 4,096 (default) |

Our limit of 4096 characters input → ~5,500 bytes Base64 → Safe for most browsers.

---

## Security Note

Base64 is **NOT encryption**:

```
"password123" → "cGFzc3dvcmQxMjM="
```

Anyone can decode it:
```bash
echo "cGFzc3dvcmQxMjM=" | base64 -d
# Output: password123
```

**Never** use Base64 to hide sensitive data. It's encoding, not encryption.

---

## Testing Base64 in URLs

```go
func TestQueryParamDecode(t *testing.T) {
    // Encode test result
    testResult := "ASCII ART OUTPUT"
    encodedResult := base64.StdEncoding.EncodeToString([]byte(testResult))

    // Create request with encoded parameter
    req := httptest.NewRequest("GET", "/?result="+encodedResult, nil)

    // Decode and verify
    query := req.URL.Query()
    resultB64 := query.Get("result")
    decoded, err := base64.StdEncoding.DecodeString(resultB64)

    if err != nil {
        t.Fatalf("Failed to decode: %v", err)
    }

    if string(decoded) != testResult {
        t.Errorf("Expected '%s', got '%s'", testResult, string(decoded))
    }
}
```

---

## Exercise

1. Encode the string "Hello\nWorld" in Base64 by hand (use the Base64 table).

2. What happens if someone tampers with the Base64 in the URL? Try accessing:
   ```
   http://localhost:8080/?result=INVALID!!!
   ```

3. Calculate the maximum ASCII art size we can support given a 4096-byte URL limit (accounting for other parameters).
