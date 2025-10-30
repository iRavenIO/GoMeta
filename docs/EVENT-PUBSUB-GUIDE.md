---
title: EVENT PUBSUB GUIDE
type: feature-guide
description: Comprehensive documentation for event
audience:
- developers
- architects
- advanced-users
tags:
- event
- pubsub
- guide
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Table of Contents
  - Getting Started
  - Core Concepts
  - Common Patterns
  - Integration Examples
  - Testing Event-Driven Code
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for event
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
  - Table of Contents
  - Getting Started
  - Core Concepts
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# EventBus Developer Guide

**Project:** GoMeta
**Component:** Event Pub/Sub System
**Version:** 1.0.0
**Audience:** Go Backend Developers
**Last Updated:** October 29, 2025

---

## Table of Contents

1. [Getting Started](#getting-started)
2. [Core Concepts](#core-concepts)
3. [Common Patterns](#common-patterns)
4. [Integration Examples](#integration-examples)
5. [Testing Event-Driven Code](#testing-event-driven-code)
6. [Troubleshooting](#troubleshooting)
7. [Performance Tuning](#performance-tuning)

---

## Getting Started

### Quick Start: Your First Event

The EventBus is automatically initialized in the Context, so you can start using it immediately.

```go
package main

import (
    "fmt"
    "log/slog"
    "os"
    "time"

    "github.com/kousha/gometa/core"
)

func main() {
    // Create context (EventBus is automatically initialized)
    logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
    ctx := core.NewContext(&core.Config{}, logger)

    // Step 1: Subscribe to an event
    ctx.EventBus.Subscribe("greeting", func(event core.Event) {
        name := event.Data.(string)
        fmt.Printf("Hello, %s!\n", name)
    })

    // Step 2: Publish the event
    ctx.EventBus.Publish("greeting", "app", "World")

    // Step 3: Wait for async delivery
    time.Sleep(10 * time.Millisecond)

    // Output: Hello, World!
}
```text

### Understanding Async Delivery

The EventBus publishes events asynchronously using goroutines. This means `Publish()` returns immediately before handlers execute.

```go
// This is NON-BLOCKING
ctx.EventBus.Publish("event", "source", data)
fmt.Println("Published!") // Prints immediately

// But handlers execute asynchronously
ctx.EventBus.Subscribe("event", func(e core.Event) {
    time.Sleep(1 * time.Second) // Slow handler
})

// So when you publish, the slow handler doesn't block
ctx.EventBus.Publish("event", "source", nil)
fmt.Println("This prints immediately, not after 1 second")

// If you need to wait, use channels
done := make(chan bool)
ctx.EventBus.Subscribe("event", func(e core.Event) {
    // ... handler logic ...
    done <- true
})
ctx.EventBus.Publish("event", "source", nil)
<-done // Now we wait for the handler
```text

---

## Core Concepts

### Events

An Event represents a point in time in your application with associated data.

```go
type Event struct {
    Name      string        // What happened ("after.parse")
    Timestamp time.Time     // When it happened
    Source    string        // Which module published it
    Data      interface{}   // What data comes with it
}
```text

**Event Names** follow a pattern:

- `before.<action>` - Starting something (e.g., `"before.parse"`)
- `after.<action>` - Completed something (e.g., `"after.parse"`)
- `<resource>.<action>` - Status changes (e.g., `"module.error"`)

**Good Event Names:**

```go
"before.parse"          // Clear action
"after.validation"      // Clear completion
"module.error"         // Clear status
"config.reloaded"      // Clear state change
```text

**Avoid:**

```go
"event"                // Too vague
"do_something"         // Not following pattern
"evt"                  // Abbreviation
"ParseCompletedEvent"  // Too verbose for a string
```text

### Handlers

A handler is a function that processes events. Think of it as an event listener or observer.

```go
// Type: EventHandler is func(Event)
handler := func(event core.Event) {
    fmt.Printf("Got event: %s\n", event.Name)
}

ctx.EventBus.Subscribe("my.event", handler)
```text

**Handler Characteristics:**

- Runs in its own goroutine (concurrent execution)
- Runs in subscription order (FIFO)
- Has 5-second execution time limit (configurable)
- Panic is caught and logged (won't crash app)
- Can access the Context indirectly through closures

```go
// Capturing context in handler closure
ctx.EventBus.Subscribe("after.parse", func(event core.Event) {
    // Can access 'ctx' here via closure
    models := event.Data.([]Model)
    ctx.Logger.Info("parsed", "count", len(models))
})
```text

### Subscriptions

A subscription connects a handler to an event name. Multiple handlers can subscribe to the same event.

```go
// First handler
ctx.EventBus.Subscribe("order.placed", func(e core.Event) {
    fmt.Println("Handler 1: Sending confirmation email")
})

// Second handler (runs after first)
ctx.EventBus.Subscribe("order.placed", func(e core.Event) {
    fmt.Println("Handler 2: Updating inventory")
})

// Third handler (runs after second)
ctx.EventBus.Subscribe("order.placed", func(e core.Event) {
    fmt.Println("Handler 3: Recording metrics")
})

// When you publish:
ctx.EventBus.Publish("order.placed", "api", order)

// All three handlers execute in order, each in their own goroutine
// Output order is deterministic: 1, 2, 3
```text

### Metrics

The EventBus tracks what's happening:

```go
published, delivered, errors, timeouts := ctx.EventBus.GetMetrics()

// Example output:
// published=150  (150 events published)
// delivered=145  (145 handlers completed)
// errors=3       (3 handler panics)
// timeouts=2     (2 handlers exceeded timeout)
```text

Use metrics to monitor system health:

- `published vs delivered` - Are handlers completing?
- `errors > 0` - Are handlers panicking?
- `timeouts > 0` - Are handlers too slow?

---

## Common Patterns

### Pattern 1: Module Lifecycle Instrumentation

Publish events at module lifecycle boundaries.

```go
func (m *MyModule) Process(ctx *core.Context) error {
    // Signal that work is starting
    ctx.EventBus.Publish("before.mymodule", m.Name(), nil)

    // Track start time for metrics
    start := time.Now()

    // Do work
    result, err := m.doWork(ctx)
    if err != nil {
        // Signal error occurred
        ctx.EventBus.Publish(core.EventModuleError, m.Name(), err)
        return err
    }

    // Signal successful completion
    ctx.EventBus.Publish("after.mymodule", m.Name(), map[string]interface{}{
        "result":   result,
        "duration": time.Since(start),
    })

    return nil
}
```text

**Benefits:**

- Other modules know when you're working
- Progress is visible through events
- Plugins can hook into your lifecycle

### Pattern 2: Event-Driven Workflows

Chain modules through events instead of direct calls.

```go
// Parser publishes after.parse event
func (p *Parser) Process(ctx *core.Context) error {
    models := p.parse()
    ctx.EventBus.Publish(core.EventAfterParse, "parser", models)
    return nil
}

// Generator subscribes to parser completion
func (g *Generator) Init(ctx *core.Context) error {
    ctx.EventBus.Subscribe(core.EventAfterParse, func(event core.Event) {
        models := event.Data.([]Model)
        g.generateCode(models)  // Automatically triggered
    })
    return nil
}

// Builder subscribes to generator completion
func (b *Builder) Init(ctx *core.Context) error {
    ctx.EventBus.Subscribe(core.EventAfterGenerate, func(event core.Event) {
        files := event.Data.([]File)
        b.compileCode(files)  // Automatically triggered
    })
    return nil
}
```text

**Benefits:**

- Loose coupling (modules don't know about each other)
- Automatic workflow orchestration
- Easy to add new steps without changing existing modules

### Pattern 3: Cross-Cutting Concerns

Use events to implement logging, metrics, and monitoring without modifying module code.

```go
// Monitoring plugin
func setupMonitoring(ctx *core.Context) {
    // Track all module activity
    for _, eventName := range []string{
        core.EventBeforeParse, core.EventAfterParse,
        core.EventBeforeGenerate, core.EventAfterGenerate,
        core.EventBeforeBuild, core.EventAfterBuild,
        core.EventModuleError,
    } {
        ctx.EventBus.Subscribe(eventName, func(event core.Event) {
            logEvent(event)
            recordMetric(event)
            alertIfError(event)
        })
    }
}

func logEvent(event core.Event) {
    ctx.Logger.Info("event",
        "name", event.Name,
        "source", event.Source,
        "timestamp", event.Timestamp,
    )
}

func recordMetric(event core.Event) {
    // Send to monitoring system
    metrics.Increment("gometa.event", map[string]string{
        "event": event.Name,
        "module": event.Source,
    })
}

func alertIfError(event core.Event) {
    if event.Name == core.EventModuleError {
        if err, ok := event.Data.(error); ok {
            alerts.SendError(err)
        }
    }
}
```text

**Benefits:**

- Monitoring code is separate from business logic
- Easy to enable/disable monitoring
- No changes needed to modules

### Pattern 4: Conditional Event Handling

Subscribe only when conditions are met.

```go
func (m *Module) Init(ctx *core.Context) error {
    if ctx.Config.EnableValidation {
        ctx.EventBus.Subscribe(core.EventAfterParse, func(event core.Event) {
            m.validateModels(event.Data.([]Model))
        })
    }
    return nil
}
```text

### Pattern 5: Event Data Extraction

Safely extract and use event data.

```go
ctx.EventBus.Subscribe(core.EventAfterParse, func(event core.Event) {
    // Type assert safely
    models, ok := event.Data.([]Model)
    if !ok {
        ctx.Logger.Warn("unexpected event data type",
            "expected", "[]Model",
            "got", fmt.Sprintf("%T", event.Data),
        )
        return
    }

    // Now use models safely
    for _, model := range models {
        process(model)
    }
})
```text

### Pattern 6: Error Event Publishing

Publish errors for centralized error handling.

```go
func (m *Module) Process(ctx *core.Context) error {
    data, err := loadData()
    if err != nil {
        // Publish error event for monitoring
        ctx.EventBus.Publish(core.EventModuleError, m.Name(), err)
        return fmt.Errorf("failed to load data: %w", err)
    }
    return nil
}

// Central error listener
func setupErrorHandling(ctx *core.Context) {
    errorCount := 0
    ctx.EventBus.Subscribe(core.EventModuleError, func(event core.Event) {
        if err, ok := event.Data.(error); ok {
            errorCount++
            ctx.Logger.Error("module error",
                "module", event.Source,
                "error", err.Error(),
                "total_errors", errorCount,
            )

            if errorCount > 5 {
                // Stop processing if too many errors
                ctx.Logger.Error("too many errors, stopping")
                // Signal to runtime to stop
            }
        }
    })
}
```text

---

## Integration Examples

### Example 1: Integrating a New Module

```go
package modules

import (
    "fmt"
    "github.com/kousha/gometa/core"
)

type ValidationModule struct {
    config *ValidationConfig
}

func (m *ValidationModule) Name() string {
    return "validator"
}

func (m *ValidationModule) Init(ctx *core.Context) error {
    // Subscribe to parser completion
    ctx.EventBus.Subscribe(core.EventAfterParse, func(event core.Event) {
        if models, ok := event.Data.([]core.Model); ok {
            m.validateModels(ctx, models)
        }
    })
    return nil
}

func (m *ValidationModule) Process(ctx *core.Context) error {
    // This module runs on events, not called directly in pipeline
    return nil
}

func (m *ValidationModule) Shutdown(ctx *core.Context) error {
    return nil
}

func (m *ValidationModule) validateModels(ctx *core.Context, models []core.Model) {
    // Validate each model
    for _, model := range models {
        if err := m.validate(model); err != nil {
            ctx.Logger.Error("validation failed",
                "model", model.Name,
                "error", err.Error(),
            )
            // Publish validation error
            ctx.EventBus.Publish(core.EventModuleError, m.Name(), err)
        }
    }

    ctx.Logger.Info("validation complete", "models", len(models))
}

func (m *ValidationModule) validate(model core.Model) error {
    // Validation logic
    return nil
}
```text

### Example 2: Plugin with Event Hooks

```go
package plugins

import (
    "github.com/kousha/gometa/core"
)

type DocGeneratorPlugin struct {
    config *DocConfig
}

func (p *DocGeneratorPlugin) Init(ctx *core.Context) error {
    // Hook into parser completion
    ctx.EventBus.Subscribe(core.EventAfterParse, func(event core.Event) {
        if models, ok := event.Data.([]core.Model); ok {
            p.generateDocs(ctx, models)
        }
    })

    // Hook into build completion
    ctx.EventBus.Subscribe(core.EventAfterBuild, func(event core.Event) {
        p.notifyDocGeneration(ctx)
    })

    return nil
}

func (p *DocGeneratorPlugin) generateDocs(ctx *core.Context, models []core.Model) {
    ctx.Logger.Info("generating documentation", "models", len(models))
    // Generate documentation for each model
}

func (p *DocGeneratorPlugin) notifyDocGeneration(ctx *core.Context) {
    ctx.Logger.Info("documentation generation completed")
}
```text

### Example 3: Health Check Module

```go
type HealthCheckModule struct {
    stats struct {
        lastEventTime time.Time
        eventCount    int64
        errorCount    int64
    }
}

func (m *HealthCheckModule) Init(ctx *core.Context) error {
    // Subscribe to all lifecycle events
    events := []string{
        core.EventBeforeParse, core.EventAfterParse,
        core.EventBeforeGenerate, core.EventAfterGenerate,
        core.EventBeforeBuild, core.EventAfterBuild,
        core.EventModuleError,
    }

    for _, eventName := range events {
        ctx.EventBus.Subscribe(eventName, func(event core.Event) {
            m.recordEvent(event)
        })
    }

    // Periodically check health
    go func() {
        ticker := time.NewTicker(10 * time.Second)
        defer ticker.Stop()

        for range ticker.C {
            m.checkHealth(ctx)
        }
    }()

    return nil
}

func (m *HealthCheckModule) recordEvent(event core.Event) {
    m.stats.lastEventTime = time.Now()
    m.stats.eventCount++

    if event.Name == core.EventModuleError {
        m.stats.errorCount++
    }
}

func (m *HealthCheckModule) checkHealth(ctx *core.Context) {
    _, delivered, errors, timeouts := ctx.EventBus.GetMetrics()

    health := "HEALTHY"
    if errors > 0 || timeouts > 0 {
        health = "DEGRADED"
    }

    ctx.Logger.Info("health check",
        "status", health,
        "events_delivered", delivered,
        "errors", errors,
        "timeouts", timeouts,
    )
}
```text

---

## Testing Event-Driven Code

### Test Pattern 1: Verifying Event Publishing

```go
func TestModulePublishesEvents(t *testing.T) {
    ctx := setupTestContext()

    // Track which events were published
    events := make([]string, 0)
    eventsMu := sync.Mutex{}

    // Subscribe to all events
    allEvents := []string{
        "before.work", "after.work", "work.error",
    }

    for _, eventName := range allEvents {
        eventName := eventName // Capture for closure
        ctx.EventBus.Subscribe(eventName, func(event core.Event) {
            eventsMu.Lock()
            events = append(events, event.Name)
            eventsMu.Unlock()
        })
    }

    // Run module
    module := NewMyModule()
    err := module.Process(ctx)

    // Wait for async delivery
    time.Sleep(100 * time.Millisecond)

    // Verify events
    assert.NoError(t, err)
    assert.Equal(t, []string{"before.work", "after.work"}, events)
}
```text

### Test Pattern 2: Verifying Event Data

```go
func TestEventContainsCorrectData(t *testing.T) {
    ctx := setupTestContext()

    // Capture the event
    receivedEvent := atomic.Value{}
    ctx.EventBus.Subscribe("after.parse", func(event core.Event) {
        receivedEvent.Store(event)
    })

    // Publish event
    expectedModels := []Model{{Name: "User"}}
    ctx.EventBus.Publish("after.parse", "parser", expectedModels)

    // Wait for delivery
    time.Sleep(50 * time.Millisecond)

    // Verify data
    event := receivedEvent.Load().(core.Event)
    assert.Equal(t, "after.parse", event.Name)
    assert.Equal(t, "parser", event.Source)
    assert.Equal(t, expectedModels, event.Data)
}
```text

### Test Pattern 3: Verifying Handler Order

```go
func TestHandlersExecuteInOrder(t *testing.T) {
    ctx := setupTestContext()

    execution := make([]int, 0)
    executionMu := sync.Mutex{}

    // Register handlers in specific order
    for i := 1; i <= 3; i++ {
        i := i // Capture for closure
        ctx.EventBus.Subscribe("order.test", func(event core.Event) {
            executionMu.Lock()
            execution = append(execution, i)
            executionMu.Unlock()
        })
    }

    // Publish event
    ctx.EventBus.Publish("order.test", "test", nil)

    // Wait for delivery
    time.Sleep(50 * time.Millisecond)

    // Verify order
    assert.Equal(t, []int{1, 2, 3}, execution)
}
```text

### Test Pattern 4: Testing Error Scenarios

```go
func TestErrorHandling(t *testing.T) {
    ctx := setupTestContext()

    // Subscribe to error events
    receivedError := atomic.Value{}
    ctx.EventBus.Subscribe(core.EventModuleError, func(event core.Event) {
        if err, ok := event.Data.(error); ok {
            receivedError.Store(err)
        }
    })

    // Simulate module error
    expectedErr := errors.New("test error")
    ctx.EventBus.Publish(core.EventModuleError, "testmodule", expectedErr)

    // Wait for delivery
    time.Sleep(50 * time.Millisecond)

    // Verify error
    err := receivedError.Load().(error)
    assert.Equal(t, expectedErr, err)
}
```text

### Test Pattern 5: Panic Isolation Testing

```go
func TestPanicIsolation(t *testing.T) {
    ctx := setupTestContext()

    panicHandlerCalled := atomic.Bool{}
    normalHandlerCalled := atomic.Bool{}

    // Register panicking handler
    ctx.EventBus.Subscribe("panic.test", func(event core.Event) {
        panicHandlerCalled.Store(true)
        panic("intentional panic")
    })

    // Register normal handler
    ctx.EventBus.Subscribe("panic.test", func(event core.Event) {
        normalHandlerCalled.Store(true)
    })

    // Publish event
    ctx.EventBus.Publish("panic.test", "test", nil)

    // Wait for delivery
    time.Sleep(50 * time.Millisecond)

    // Verify both handlers executed despite panic
    assert.True(t, panicHandlerCalled.Load())
    assert.True(t, normalHandlerCalled.Load())

    // Check error metrics
    _, _, errors, _ := ctx.EventBus.GetMetrics()
    assert.Equal(t, int64(1), errors)
}
```text

### Test Cleanup

Always clear the EventBus after tests:

```go
func TestSomething(t *testing.T) {
    ctx := setupTestContext()

    // Cleanup after test
    defer ctx.EventBus.Clear()

    // Test code...
}
```text

---

## Troubleshooting

### Issue: Handler Not Being Called

**Symptoms:** You published an event but the handler didn't execute.

**Common Causes:**

1. **Event name mismatch:**

   ```go
   // Wrong: Subscribed to "parse", published "after.parse"
   ctx.EventBus.Subscribe("parse", handler)
   ctx.EventBus.Publish("after.parse", "module", nil)

   // Correct:
   ctx.EventBus.Subscribe(core.EventAfterParse, handler)
   ctx.EventBus.Publish(core.EventAfterParse, "module", nil)
```text

2. **Handler registered after publish:**

   ```go
   // Wrong: Publish before subscribe
   ctx.EventBus.Publish("event", "source", nil)
   ctx.EventBus.Subscribe("event", handler)  // Too late!

   // Correct: Subscribe in Init, publish in Process
```text

3. **Not waiting for async delivery:**

   ```go
   // Wrong: No wait
   ctx.EventBus.Publish("event", "source", nil)
   // Handler might not have executed yet

   // Correct: Wait if testing
   time.Sleep(100 * time.Millisecond)
```text

4. **Handler panicking:**

   ```go
   // Wrong: Handler panics immediately
   ctx.EventBus.Subscribe("event", func(e core.Event) {
       panic("error")  // Caught, logged, metric incremented
   })

   // Check metrics to detect panics:
   _, _, errors, _ := ctx.EventBus.GetMetrics()
```text

### Issue: Handler Timeout

**Symptoms:** Handler is executing but times out.

**Solution:**

```go
// Increase timeout for slow operations
ctx.EventBus.SetTimeout(30 * time.Second)

// Or optimize your handler
ctx.EventBus.Subscribe("event", func(e core.Event) {
    // Move slow operations to background goroutine
    go func() {
        slowOperation()  // Won't be timed out
    }()
})
```text

### Issue: Event Data Type Mismatch

**Symptoms:** Type assertion fails in handler.

**Solution:**

```go
// Wrong: Assuming type without checking
handler := func(e core.Event) {
    models := e.Data.([]Model)  // Panics if wrong type
}

// Correct: Check type first
handler := func(e core.Event) {
    models, ok := e.Data.([]Model)
    if !ok {
        log.Printf("unexpected type: %T", e.Data)
        return
    }
    // Safe to use models
}
```text

### Issue: Handler Panic in Production

**Symptoms:** Error logs show handler panic, but other handlers still work.

**This is expected behavior.** Panics are caught and isolated. To prevent:

```go
// Add error handling in your handler
ctx.EventBus.Subscribe("event", func(e core.Event) {
    defer func() {
        if r := recover(); r != nil {
            log.Printf("handler panic: %v", r)
        }
    }()

    // Your code (panics will be caught by both EventBus and this defer)
})
```text

### Issue: High Timeout Count

**Symptoms:** `ctx.EventBus.GetMetrics()` shows high timeouts.

**Solution:**

```go
// Check what's timing out
ctx.EventBus.Subscribe("event", func(e core.Event) {
    start := time.Now()

    // Do work
    doWork()

    duration := time.Since(start)
    if duration > 4*time.Second {
        log.Printf("handler is slow: %v", duration)
    }
})

// Increase timeout if legitimate
ctx.EventBus.SetTimeout(10 * time.Second)

// Or optimize handler
ctx.EventBus.Subscribe("event", func(e core.Event) {
    // Move I/O to background
    go func() {
        networkCall()
    }()
})
```text

---

## Performance Tuning

### Benchmark Your Handlers

```go
func BenchmarkMyHandler(b *testing.B) {
    ctx := setupBenchContext()

    handler := func(e core.Event) {
        // Your handler code
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        handler(core.Event{
            Name: "test",
            Data: testData,
        })
    }
}
```text

### Monitor Handler Performance

```go
// Wrap handlers with timing
type TimedHandler struct {
    name     string
    handler  core.EventHandler
    logger   *slog.Logger
}

func (th *TimedHandler) Handle(e core.Event) {
    start := time.Now()

    defer func() {
        duration := time.Since(start)
        if duration > 1*time.Second {
            th.logger.Warn("slow handler",
                "handler", th.name,
                "event", e.Name,
                "duration", duration,
            )
        }
    }()

    th.handler(e)
}
```text

### Optimize Handler Throughput

```go
// Batch process events instead of one-by-one
events := make(chan core.Event, 100)

ctx.EventBus.Subscribe("item.created", func(e core.Event) {
    events <- e
})

// Process in batches
go func() {
    batch := make([]core.Event, 0, 100)
    ticker := time.NewTicker(1 * time.Second)

    for {
        select {
        case e := <-events:
            batch = append(batch, e)
            if len(batch) >= 100 {
                processBatch(batch)
                batch = batch[:0]
            }
        case <-ticker.C:
            if len(batch) > 0 {
                processBatch(batch)
                batch = batch[:0]
            }
        }
    }
}()
```text

### Metrics for Performance Analysis

```go
// Regular metrics reporting
go func() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()

    for range ticker.C {
        pub, del, err, timeout := ctx.EventBus.GetMetrics()

        deliveryRate := float64(del) / float64(pub) * 100
        errorRate := float64(err) / float64(pub) * 100

        ctx.Logger.Info("eventbus metrics",
            "published", pub,
            "delivered", del,
            "delivery_rate", fmt.Sprintf("%.1f%%", deliveryRate),
            "errors", err,
            "error_rate", fmt.Sprintf("%.1f%%", errorRate),
            "timeouts", timeout,
        )
    }
}()
```text

---

## See Also

- [EventBus API Reference](EVENT-PUBSUB-API.md) - Complete API documentation
- [EventBus Best Practices](EVENT-PUBSUB-BEST-PRACTICES.md) - Design patterns
- [Test Examples](../GoMeta-HTTP/core/eventbus_test.go) - Real test code
- [Benchmark Examples](../GoMeta-HTTP/core/eventbus_benchmark_test.go) - Performance testing
