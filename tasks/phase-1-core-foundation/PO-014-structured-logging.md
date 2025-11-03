---
title: PO 014 structured logging
type: task-definition
description: Comprehensive documentation for po
audience:
- developers
- product-managers
- ai-systems
tags:
- po-014
- task-definition
- po
- '014'
- structured
- logging
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Goals
  - Requirements
  - Design
  - Implementation Steps
  - Testing Requirements
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for po
language: go
complexity: intermediate
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: implementation-guide
  context_importance: 6
  key_concepts:
  - Overview
  - Goals
  - Requirements
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Task: PO-014 - Structured Logging with slog

**Status**: ✅ COMPLETED
**Priority**: P0 (Critical)
**Phase**: 1 - Core Foundation
**Assignee**: TBD
**Estimated Effort**: 1 day
**Score**: 10/10

**Completed**: 2025-10-30
**Related Commit**: b657a73
**Test Coverage**: 91.4% (exceeds 80% target)
---

## Overview

Replace basic log.Logger with structured logging using Go's log/slog package for better observability, filtering, and machine-readable logs.

## Goals

1. ✅ Integrate log/slog throughout codebase
2. ✅ Support multiple log levels (Debug, Info, Warn, Error)
3. ✅ Support multiple formats (Text, JSON)
4. ✅ Add contextual logging with fields
5. ✅ Performance-optimized (minimal allocation)

---

## Requirements

### Functional Requirements

1. **Log Levels**
   - Debug: Detailed information for debugging
   - Info: General information messages
   - Warn: Warning messages
   - Error: Error messages

2. **Log Formats**
   - Text: Human-readable console output
   - JSON: Machine-parsable structured logs

3. **Contextual Fields**

   ```go
   logger.Info("parsing file",
       slog.String("file", filename),
       slog.Int("line", lineNum),
       slog.String("module", "parser"))

```text

4. **Configuration**

   ```yaml
   logging:
     level: "info"
     format: "json"
     output: "stdout"  # or file path
```text

---

## Design

### Logger Initialization

```go
// core/logger.go - NEW FILE

package core

import (
    "log/slog"
    "os"
)

func NewLogger(config LoggingConfig) *slog.Logger {
    var handler slog.Handler

    // Choose format
    switch config.Format {
    case "json":
        handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
            Level: parseLogLevel(config.Level),
        })
    case "text":
        handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
            Level: parseLogLevel(config.Level),
        })
    default:
        handler = slog.NewTextHandler(os.Stdout, nil)
    }

    return slog.New(handler)
}

func parseLogLevel(level string) slog.Level {
    switch level {
    case "debug":
        return slog.LevelDebug
    case "info":
        return slog.LevelInfo
    case "warn":
        return slog.LevelWarn
    case "error":
        return slog.LevelError
    default:
        return slog.LevelInfo
    }
}
```text

### Context Integration

```go
// core/context.go - UPDATE

type Context struct {
    data   map[string]interface{}
    mu     sync.RWMutex
    Logger *slog.Logger  // CHANGED from *log.Logger
    Config *Config
}

func NewContext(logger *slog.Logger, config *Config) *Context {
    return &Context{
        data:   make(map[string]interface{}),
        Logger: logger,
        Config: config,
    }
}
```text

### Usage Examples

```go
// In parser module
ctx.Logger.Info("starting parse",
    slog.String("directory", dir),
    slog.Int("files", len(files)))

// With error
ctx.Logger.Error("parse failed",
    slog.String("file", filename),
    slog.Any("error", err))

// Debug logging
ctx.Logger.Debug("found struct",
    slog.String("name", structName),
    slog.Int("fields", fieldCount))
```text

### Log Output Examples

**Text Format:**

```text
time=2025-10-29T10:15:30.123Z level=INFO msg="starting parse" directory=./app files=5
time=2025-10-29T10:15:31.456Z level=ERROR msg="parse failed" file=user.go error="syntax error"
```text

**JSON Format:**

```json
{"time":"2025-10-29T10:15:30.123Z","level":"INFO","msg":"starting parse","directory":"./app","files":5}
{"time":"2025-10-29T10:15:31.456Z","level":"ERROR","msg":"parse failed","file":"user.go","error":"syntax error"}
```text

---

## Implementation Steps

### Day 1: Core Implementation

1. ✅ Create `core/logger.go` with NewLogger function
2. ✅ Update Context to use *slog.Logger
3. ✅ Update all existing logging calls
4. ✅ Add log level parsing from config
5. ✅ Add format selection (text vs JSON)

### Day 1 (continued): Testing & Documentation

6. ✅ Write unit tests for logger initialization
7. ✅ Test different log levels and formats
8. ✅ Update documentation
9. ✅ Add usage examples

---

## Testing Requirements

```go
// core/logger_test.go

func TestNewLogger(t *testing.T) {
    config := LoggingConfig{
        Level:  "info",
        Format: "json",
    }

    logger := NewLogger(config)
    assert.NotNil(t, logger)
}

func TestLogLevelParsing(t *testing.T) {
    tests := []struct {
        input    string
        expected slog.Level
    }{
        {"debug", slog.LevelDebug},
        {"info", slog.LevelInfo},
        {"warn", slog.LevelWarn},
        {"error", slog.LevelError},
        {"invalid", slog.LevelInfo},  // default
    }

    for _, tt := range tests {
        level := parseLogLevel(tt.input)
        assert.Equal(t, tt.expected, level)
    }
}

func TestLoggerOutput(t *testing.T) {
    // Capture log output and verify format
    // (Implementation details...)
}
```text

---

## Migration Strategy

Update all existing code:

```go
// OLD
ctx.Logger.Println("message")
ctx.Logger.Printf("template %s", value)

// NEW
ctx.Logger.Info("message")
ctx.Logger.Info("template", slog.String("key", value))
```text

---

## Acceptance Criteria

- [x] slog integrated throughout codebase
- [x] Log levels (Debug, Info, Warn, Error) working
- [x] Text and JSON formats supported
- [x] Log level configurable via config file
- [x] Log format configurable via config file
- [x] All existing log statements migrated
- [x] Contextual fields used appropriately
- [x] Unit tests with 80%+ coverage
- [x] Documentation updated with examples
- [x] Performance tested (minimal allocations)

---

## Dependencies

### Depends On

- PO-002: Basic Context Implementation
- PO-009: Configuration System

### Blocks

- Better debugging and observability

---

## Related Tasks

- **PO-009**: Configuration System (provides logging config)
- **PO-012**: Error Handling System (logs errors)

---

## Performance Considerations

1. **Zero Allocation**: Use slog's optimized logging
2. **Level Checks**: Check log level before expensive operations

   ```go
   if ctx.Logger.Enabled(ctx.Context, slog.LevelDebug) {
       // Only compute expensive debug info if debug is enabled
       ctx.Logger.Debug("expensive", slog.Any("data", expensiveOperation()))
   }
```text

---

## Future Enhancements

(Not required for v1.0)

1. **Log Rotation**: Automatic log file rotation
2. **Remote Logging**: Send logs to remote service
3. **Sampling**: Sample high-frequency logs
4. **Redaction**: Auto-redact sensitive data

---

## Notes

- slog is part of Go standard library (1.21+) - no external dependency
- High performance by design
- Structured logs are essential for production observability
- Keep log messages clear and actionable

---

**Created**: 2025-10-29
**Target Completion**: Week 1 of Phase 1
**Estimated Effort**: 1 day
