# ASCII Art Web

## Description

ASCII Art Web is a Go web application that converts text into ASCII art using different font styles. It provides a web-based graphical user interface for the ASCII art generator, allowing users to:

- Enter text to convert
- Choose from three font styles (Standard, Shadow, Thinkertoy)
- Select a custom color for the output
- View the generated ASCII art in the browser

The application implements a POST-redirect-GET pattern with server-side rendering and proper HTTP status code handling.

## Authors

- Christoforos Kotsalas
- Diogenis Staikos
- Lefteris Papanthymou

## Usage

### Running the Server

```bash
# Build and run
go build
./ascii-art-web

# Or run directly
go run main.go
```

The server starts at http://localhost:8080

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...
```

## Implementation Details: Algorithm

### Processing Pipeline

```
Input Text --> Filter (ASCII 32-126) --> Font Lookup --> Render ASCII Art
```

1. **Input**: User submits text and selects a banner font
2. **Filter**: Non-printable characters (outside ASCII 32-126) are removed
3. **Font Lookup**: Each character is mapped to 9 lines in the font file
4. **Render**: Character blocks are assembled horizontally, line by line

### Font File Format

Each printable ASCII character (codes 32-126) occupies 9 consecutive lines in the font file:
- 8 lines for the character artwork
- 1 line as a separator

**Character lookup formula:**
```
blockStart = (charCode - 32) * 9
```

**Font file structure:**
- Total characters: 95 (printable ASCII range)
- Lines per character: 9
- Total lines: 854 (95 * 9 + 1 header line)

### Available Fonts

| Font | File | Description |
|------|------|-------------|
| Standard | `assets/standard.txt` | Classic block letters |
| Shadow | `assets/shadow.txt` | Letters with shadow effect |
| Thinkertoy | `assets/thinkertoy.txt` | Thin line art style |

### HTTP Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Main page with form and results |
| POST | `/ascii-art` | Process form, generate art, redirect |
| GET | `/static/*` | Serve static files (CSS) |

### HTTP Status Codes

| Code | Condition |
|------|-----------|
| 200 | Success |
| 400 | Empty text, invalid banner, text too long, missing fields |
| 404 | Invalid path, missing banner file |
| 500 | Internal server error |
