# ASCII Art Web - Learning Guide

## Overview

This guide documents the refactoring journey of the ASCII Art Web project. Each lesson covers a specific concept that was applied during the implementation.

## Lessons

| # | Topic | Key Concept |
|---|-------|-------------|
| 01 | [Error Handling](./01-error-handling.md) | Panic vs Error returns in Go |
| 02 | [Race Conditions](./02-race-conditions.md) | Global variables in web servers |
| 03 | [HTTP Status Codes](./03-http-status-codes.md) | REST conventions and validation |
| 04 | [Package Organization](./04-package-organization.md) | Go's `internal/` convention |
| 05 | [Function Signatures](./05-function-signatures.md) | Multi-value returns in Go |
| 06 | [Base64 in URLs](./06-base64-encoding.md) | Safe data transfer in URLs |
| 07 | [Git Workflow](./07-git-workflow.md) | Atomic commits and conventions |

## Project Context

The ASCII Art Web application converts text to ASCII art through a web interface. The original implementation worked but had several issues:

1. Server crashes on missing files (panic)
2. Race conditions with concurrent users
3. No input validation
4. Missing HTTP status codes
5. No user feedback for errors

Each lesson addresses one or more of these issues.

## How to Use This Guide

1. Read lessons in order - they build on each other
2. Look at the "Before/After" code comparisons
3. Try the exercises at the end of each lesson
4. Reference the actual source files mentioned

## Files Modified During Refactoring

```
main.go                          # HTTP handlers, validation, routing
internal/
├── generate-result.go           # Main generation pipeline
├── read-file.go                 # File reading with error handling
├── filter.go                    # Character filtering
├── printer.go                   # Warning message formatting
└── ascii.go                     # ASCII art rendering
templates/template.html          # Error/warning display
static/styles.css                # Error/warning styling
```
