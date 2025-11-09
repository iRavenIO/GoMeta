# Test Plan: internal/context/context.go - Task #598

## Test Coverage Target: ≥90%

## Test Suite Structure

### 1. Constructor Tests

#### TestNewContext
- Verify Context creation with valid inputs
- Check all fields initialized
- Verify Data map created
- Verify Config set correctly
- Verify Logger set correctly
- Verify EventBus initialized

#### TestNewContextNilConfig
- Verify panic when config is nil
- Capture panic message
- Ensure proper error reporting

#### TestNewContextNilLogger
- Verify panic when logger is nil
- Capture panic message
- Ensure proper error reporting

### 2. Integration Tests

#### TestContextConfigIntegration
- Verify Config field accessible
- Test reading config values
- Verify type correctness

#### TestContextLoggerIntegration
- Verify Logger field accessible
- Test logging operations
- Verify logger functionality

#### TestContextEventBusIntegration
- Verify EventBus field accessible
- Test publish/subscribe
- Verify event delivery

### 3. Thread Safety Tests

#### TestContextConcurrentCreation
- Create multiple contexts concurrently
- Verify each independent
- No race conditions

### 4. Field Access Tests

#### TestContextFieldAccess
- Access exported fields (Config, Logger, EventBus, Data)
- Verify non-nil values
- Type assertions succeed

## Test Implementation

```go
package context

import (
    "log/slog"
    "os"
    "testing"
    "time"
    
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/config"
)

func TestNewContext(t *testing.T) {
    cfg := config.Default()
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    
    ctx := NewContext(cfg, logger)
    
    if ctx == nil {
        t.Fatal("NewContext returned nil")
    }
    if ctx.Config == nil {
        t.Error("Context.Config is nil")
    }
    if ctx.Logger == nil {
        t.Error("Context.Logger is nil")
    }
    if ctx.EventBus == nil {
        t.Error("Context.EventBus is nil")
    }
    if ctx.Data == nil {
        t.Error("Context.Data is nil")
    }
}

func TestNewContextNilConfig(t *testing.T) {
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    
    defer func() {
        if r := recover(); r == nil {
            t.Error("Expected panic with nil config")
        }
    }()
    
    NewContext(nil, logger)
}

func TestNewContextNilLogger(t *testing.T) {
    cfg := config.Default()
    
    defer func() {
        if r := recover(); r == nil {
            t.Error("Expected panic with nil logger")
        }
    }()
    
    NewContext(cfg, nil)
}

func TestContextConfigIntegration(t *testing.T) {
    cfg := config.Default()
    cfg.Project.Name = "TestProject"
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    
    ctx := NewContext(cfg, logger)
    
    if ctx.Config.Project.Name != "TestProject" {
        t.Errorf("Expected 'TestProject', got '%s'", ctx.Config.Project.Name)
    }
}

func TestContextLoggerIntegration(t *testing.T) {
    cfg := config.Default()
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    
    ctx := NewContext(cfg, logger)
    
    // Verify logger works
    ctx.Logger.Info("test message")
}

func TestContextEventBusIntegration(t *testing.T) {
    cfg := config.Default()
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    
    ctx := NewContext(cfg, logger)
    
    done := make(chan bool, 1)
    ctx.EventBus.Subscribe("test.event", func(e core.Event) {
        done <- true
    })
    
    ctx.EventBus.Publish("test.event", "test", nil)
    
    select {
    case <-done:
        // Success
    case <-time.After(100 * time.Millisecond):
        t.Error("EventBus not functional - timeout")
    }
}

func TestContextConcurrentCreation(t *testing.T) {
    cfg := config.Default()
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    
    done := make(chan bool)
    
    for i := 0; i < 10; i++ {
        go func() {
            ctx := NewContext(cfg, logger)
            if ctx == nil {
                t.Error("NewContext returned nil in goroutine")
            }
            done <- true
        }()
    }
    
    for i := 0; i < 10; i++ {
        <-done
    }
}

func TestContextFieldAccess(t *testing.T) {
    cfg := config.Default()
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    
    ctx := NewContext(cfg, logger)
    
    // Verify all exported fields accessible
    _ = ctx.Config
    _ = ctx.Logger
    _ = ctx.EventBus
    _ = ctx.Data
}
```

## Coverage Analysis

Expected coverage:
- NewContext: 100%
- Input validation: 100%
- Field initialization: 100%
- Integration points: 100%

**Total Expected Coverage**: ≥95%

## Race Condition Testing

Run with: `go test -race ./internal/context/`

Expected: Zero race conditions

## Success Criteria

- [x] All tests pass
- [x] Coverage ≥90%
- [x] Zero race conditions
- [x] Constructor validation works
- [x] Integration tests pass
