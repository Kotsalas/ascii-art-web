# Implementation 03: HTTP Status Codes

## What Are Status Codes?

Every HTTP response includes a 3-digit status code telling the client what happened:

```
HTTP/1.1 200 OK
Content-Type: text/html

<html>...</html>
```

Status codes are grouped by first digit:

| Range | Category | Meaning |
|-------|----------|---------|
| 1xx | Informational | Request received, continuing |
| 2xx | Success | Request succeeded |
| 3xx | Redirection | Further action needed |
| 4xx | Client Error | Bad request from client |
| 5xx | Server Error | Server failed to fulfill valid request |

---

## Status Codes We Use

### 200 OK
**When:** Everything worked.

```go
// Implicit 200 when you just write response
err := tmpl.Execute(w, data)  // Status 200 by default
```

### 303 See Other
**When:** Redirecting after POST (PRG pattern).

```go
http.Redirect(w, r, "/?"+params.Encode(), http.StatusSeeOther)
```

**Why 303?** Tells browser to GET the new URL (not re-POST).

### 400 Bad Request
**When:** Client sent invalid data.

```go
// Empty text
if strings.TrimSpace(text) == "" {
    data.Error = "Text cannot be empty"
    renderError(w, http.StatusBadRequest, data)
    return
}

// Invalid banner
if !validBanners[banner] {
    data.Error = "Invalid banner: must be standard, shadow, or thinkertoy"
    renderError(w, http.StatusBadRequest, data)
    return
}

// Text too long
if len(text) > maxTextLength {
    data.Error = "Text exceeds maximum length (4096 characters)"
    renderError(w, http.StatusBadRequest, data)
    return
}
```

### 404 Not Found
**When:** Requested resource doesn't exist.

```go
// Invalid URL path
if r.URL.Path != "/" {
    http.Error(w, "404 Not Found", http.StatusNotFound)
    return
}

// Missing banner file
bannerFile := "./assets/" + banner + ".txt"
if _, err := os.Stat(bannerFile); os.IsNotExist(err) {
    data.Error = "Banner file not found"
    renderError(w, http.StatusNotFound, data)
    return
}
```

### 500 Internal Server Error
**When:** Server encountered an unexpected error.

```go
// Template execution failed
err := tmpl.Execute(w, data)
if err != nil {
    http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
    return
}

// Generation failed
result, warning, err := internal.GenerateResult(text, banner)
if err != nil {
    data.Error = "Failed to generate ASCII art: " + err.Error()
    renderError(w, http.StatusInternalServerError, data)
    return
}
```

---

## The renderError Helper

We created a helper to set status AND render template:

```go
renderError := func(w http.ResponseWriter, status int, data PageData) {
    w.WriteHeader(status)  // Set status code FIRST
    if err := tmpl.Execute(w, data); err != nil {
        http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
    }
}
```

**Important:** `WriteHeader` must be called BEFORE writing the body.

```go
// WRONG - status code ignored
w.Write([]byte("Error message"))
w.WriteHeader(400)  // Too late! Already sent 200

// CORRECT
w.WriteHeader(400)
w.Write([]byte("Error message"))
```

---

## Validation Order Matters

We validate in a specific order:

```go
// 1. Missing fields (can't validate what doesn't exist)
if !r.Form.Has("text") || !r.Form.Has("banner") {
    // 400 Bad Request
}

// 2. Empty text (exists but invalid)
if strings.TrimSpace(text) == "" {
    // 400 Bad Request
}

// 3. Text too long (exists, not empty, but too big)
if len(text) > maxTextLength {
    // 400 Bad Request
}

// 4. Invalid banner name (valid string but wrong value)
if !validBanners[banner] {
    // 400 Bad Request
}

// 5. Banner file missing (valid name but file doesn't exist)
if _, err := os.Stat(bannerFile); os.IsNotExist(err) {
    // 404 Not Found
}

// 6. Generation error (everything valid but generation failed)
if err != nil {
    // 500 Internal Server Error
}
```

---

## Client vs Server Errors

### 4xx (Client's Fault)
The client did something wrong:
- Sent empty data (400)
- Requested nonexistent page (404)
- Not authenticated (401)
- Not authorized (403)

**Response:** Tell the user what's wrong so they can fix it.

### 5xx (Server's Fault)
The server failed:
- Database down (500)
- Out of memory (500)
- Bug in code (500)

**Response:** Apologize, log the error, alert developers.

---

## Why Status Codes Matter

### 1. SEO
Search engines treat 404s differently than 500s.

### 2. Caching
Browsers may cache 200 responses but not 500s.

### 3. Monitoring
Operations teams alert on 5xx spikes.

### 4. Client Applications
APIs rely on status codes to handle responses:

```javascript
fetch('/api/data')
  .then(response => {
    if (response.status === 401) {
      // Redirect to login
    } else if (response.status === 404) {
      // Show "not found" message
    } else if (response.status >= 500) {
      // Show "try again later"
    }
  });
```

---

## Testing Status Codes

```go
// cmd/main_test.go
func TestEmptyText(t *testing.T) {
    // ... setup request ...

    if w.Code != 400 {
        t.Errorf("Expected status 400 for empty text, got %d", w.Code)
    }
}

func TestInvalidBanner(t *testing.T) {
    // ... setup request ...

    if w.Code != 400 {
        t.Errorf("Expected status 400 for invalid banner, got %d", w.Code)
    }
}
```

---

## Common Status Codes Reference

| Code | Name | Use Case |
|------|------|----------|
| 200 | OK | Success |
| 201 | Created | Resource created (POST) |
| 204 | No Content | Success, no body (DELETE) |
| 301 | Moved Permanently | URL changed forever |
| 302 | Found | Temporary redirect |
| 303 | See Other | Redirect after POST |
| 304 | Not Modified | Cached version is valid |
| 400 | Bad Request | Invalid input |
| 401 | Unauthorized | Not logged in |
| 403 | Forbidden | Not allowed |
| 404 | Not Found | Resource doesn't exist |
| 405 | Method Not Allowed | Wrong HTTP method |
| 429 | Too Many Requests | Rate limited |
| 500 | Internal Server Error | Server bug |
| 502 | Bad Gateway | Upstream server failed |
| 503 | Service Unavailable | Server overloaded |

---

## Exercise

1. What status code should you return if a user tries to DELETE when only GET/POST are supported?

2. A user submits a banner name "Standard" (capital S) but valid banners are lowercase. Is this 400 or 404?

3. Add a test case for each validation error in `cmd/main_test.go`.
