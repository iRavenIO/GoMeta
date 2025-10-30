---
title: TECH 2025 10 29 003 EVENT PUBSUB DESIGN
type: technical-reference
description: Comprehensive documentation for tech
audience:
- developers
- architects
- ai-systems
tags:
- tech
- '2025'
- '10'
- '29'
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - 1. Complete Type Definitions
  - 2. Core Implementation
  - 3. Context Integration
  - 4. Module Integration Patterns
  - 5. Predefined Events
  - 6. Test Implementation Strategy
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for tech
language: go
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - 1. Complete Type Definitions
  - 2. Core Implementation
  - 3. Context Integration
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Technical Design Document: Event Pub/Sub Implementation

**Document ID:** TECH-2025-10-29-003
**Task:** PO-005 - Event Pub/Sub Mechanism
**Date:** October 29, 2025
**Designer:** @agent-architecture-advisor

---

## 1. Complete Type Definitions

### Event Structure

```go
package core

import (
    "context"
    "log"
    "sync"
    "time"
)

// Event represents a published event with metadata
type Event struct {
    Name      string        // Event identifier (e.g., "before.parse")
    Timestamp time.Time     // When the event was published
    Source    string        // Module/component that published
    Data      interface{}   // Event-specific payload
}
```text

### EventHandler Type

```go
// EventHandler is a function that processes events
type EventHandler func(event Event)
```text

### EventBus Structure

```go
// EventBus manages event publishing and subscription
type EventBus struct {
    handlers map[string][]EventHandler // Event name -> handlers
    mu       sync.RWMutex              // Protects handlers map
    logger   *log.Logger               // For logging errors/debug
    metrics  *EventMetrics             // Optional: track metrics
}

// EventMetrics tracks event system performance (optional for v1)
type EventMetrics struct {
    PublishCount   int64
    DeliveryCount  int64
    TimeoutCount   int64
    PanicCount     int64
}
```text

---

## 2. Core Implementation

### Constructor

```go
// NewEventBus creates a new event bus instance
func NewEventBus(logger *log.Logger) *EventBus {
    if logger == nil {
        logger = log.New(log.Writer(), "[EventBus] ", log.LstdFlags)
    }

    return &EventBus{
        handlers: make(map[string][]EventHandler),
        logger:   logger,
        metrics:  &EventMetrics{},
    }
}
```text

### Subscribe Method

```go
// Subscribe registers a handler for an event
func (eb *EventBus) Subscribe(eventName string, handler EventHandler) {
    if handler == nil {
        eb.logger.Printf("Warning: nil handler for event %s", eventName)
        return
    }

    eb.mu.Lock()
    defer eb.mu.Unlock()

    // Initialize slice if needed
    if eb.handlers[eventName] == nil {
        eb.handlers[eventName] = make([]EventHandler, 0, 4) // Pre-allocate
    }

    eb.handlers[eventName] = append(eb.handlers[eventName], handler)
    eb.logger.Printf("Subscribed to %s (total: %d)", eventName, len(eb.handlers[eventName]))
}
```text

### Publish Method

```go
// Publish sends an event to all registered handlers
func (eb *EventBus) Publish(eventName string, source string, data interface{}) {
    event := Event{
        Name:      eventName,
        Timestamp: time.Now(),
        Source:    source,
        Data:      data,
    }

    // Get handlers with read lock
    eb.mu.RLock()
    handlers := eb.handlers[eventName]
    // Make a copy to avoid holding lock during execution
    handlersCopy := make([]EventHandler, len(handlers))
    copy(handlersCopy, handlers)
    eb.mu.RUnlock()

    if len(handlersCopy) == 0 {
        eb.logger.Printf("No handlers for event %s", eventName)
        return
    }

    // Update metrics
    atomic.AddInt64(&eb.metrics.PublishCount, 1)

    // Dispatch to handlers asynchronously
    for i, handler := range handlersCopy {
        go eb.invokeHandler(handler, event, i)
    }
}
```text

### Safe Invocation with Timeout

```go
// invokeHandler safely invokes a handler with timeout and panic recovery
func (eb *EventBus) invokeHandler(handler EventHandler, event Event, index int) {
    // Create timeout context
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    done := make(chan struct{})

    go func() {
        defer close(done)

        // Panic recovery
        defer func() {
            if r := recover(); r != nil {
                atomic.AddInt64(&eb.metrics.PanicCount, 1)
                eb.logger.Printf("PANIC in handler %d for %s from %s: %v",
                    index, event.Name, event.Source, r)
            }
        }()

        // Execute handler
        handler(event)
        atomic.AddInt64(&eb.metrics.DeliveryCount, 1)
    }()

    // Wait for completion or timeout
    select {
    case <-done:
        // Handler completed successfully
    case <-ctx.Done():
        atomic.AddInt64(&eb.metrics.TimeoutCount, 1)
        eb.logger.Printf("TIMEOUT: Handler %d for %s from %s exceeded 5s",
            index, event.Name, event.Source)
    }
}
```text

### Utility Methods

```go
// UnsubscribeAll removes all handlers for an event
func (eb *EventBus) UnsubscribeAll(eventName string) {
    eb.mu.Lock()
    defer eb.mu.Unlock()

    delete(eb.handlers, eventName)
    eb.logger.Printf("Unsubscribed all handlers for %s", eventName)
}

// GetHandlerCount returns the number of handlers for an event
func (eb *EventBus) GetHandlerCount(eventName string) int {
    eb.mu.RLock()
    defer eb.mu.RUnlock()

    return len(eb.handlers[eventName])
}

// GetMetrics returns current event metrics
func (eb *EventBus) GetMetrics() EventMetrics {
    return EventMetrics{
        PublishCount:  atomic.LoadInt64(&eb.metrics.PublishCount),
        DeliveryCount: atomic.LoadInt64(&eb.metrics.DeliveryCount),
        TimeoutCount:  atomic.LoadInt64(&eb.metrics.TimeoutCount),
        PanicCount:    atomic.LoadInt64(&eb.metrics.PanicCount),
    }
}
```text

---

## 3. Context Integration

### Updated Context Structure

```go
// In core/context.go - Add EventBus field

type Context struct {
    mu       sync.RWMutex
    Data     map[string]interface{}
    Config   *Config
    Logger   *log.Logger
    EventBus *EventBus // NEW: Event bus for pub/sub
}

// Update NewContext to initialize EventBus
func NewContext(config *Config, logger *log.Logger) *Context {
    return &Context{
        Data:     make(map[string]interface{}),
        Config:   config,
        Logger:   logger,
        EventBus: NewEventBus(logger), // NEW: Initialize event bus
    }
}
```text

---

## 4. Module Integration Patterns

### Parser Module Integration

```go
// In modules/parser/parser.go

func (p *ParserModule) Process(ctx *core.Context) error {
    // Publish before event
    ctx.EventBus.Publish("before.parse", p.Name(), nil)

    // Do parsing work
    startTime := time.Now()
    models, err := p.parseModels(ctx)

    if err != nil {
        // Publish error event
        ctx.EventBus.Publish("module.error", p.Name(), err)
        return err
    }

    // Publish success event with data
    result := map[string]interface{}{
        "models":   models,
        "duration": time.Since(startTime),
        "count":    len(models),
    }
    ctx.EventBus.Publish("after.parse", p.Name(), result)
    ctx.EventBus.Publish("module.complete", p.Name(), result)

    return nil
}
```text

### Runtime Module Integration

```go
// In core/runtime.go

func (r *Runtime) executeModule(ctx *Context, module Module) error {
    moduleName := module.Name()

    // Publish module start event
    ctx.EventBus.Publish("module.start", "runtime", moduleName)

    // Execute module
    err := module.Process(ctx)

    if err != nil {
        // Publish error event
        ctx.EventBus.Publish("module.error", "runtime", map[string]interface{}{
            "module": moduleName,
            "error":  err,
        })
        return err
    }

    // Publish completion event
    ctx.EventBus.Publish("module.complete", "runtime", moduleName)
    return nil
}
```text

---

## 5. Predefined Events

```go
// In core/events.go - Define constants for event names

const (
    // Lifecycle events
    EventBeforeParse    = "before.parse"
    EventAfterParse     = "after.parse"
    EventBeforeGenerate = "before.generate"
    EventAfterGenerate  = "after.generate"
    EventBeforeBuild    = "before.build"
    EventAfterBuild     = "after.build"

    // Module events
    EventModuleStart    = "module.start"
    EventModuleComplete = "module.complete"
    EventModuleError    = "module.error"

    // System events
    EventSystemStart    = "system.start"
    EventSystemShutdown = "system.shutdown"
)
```text

---

## 6. Test Implementation Strategy

### Unit Test Structure

```go
// In core/eventbus_test.go

func TestEventBusSubscribe(t *testing.T) {
    // Test single subscription
    // Test multiple subscriptions
    // Test nil handler
}

func TestEventBusPublish(t *testing.T) {
    // Test delivery to single handler
    // Test delivery to multiple handlers
    // Test no handlers case
    // Test event metadata
}

func TestEventBusConcurrency(t *testing.T) {
    // Run with: go test -race
    // Test concurrent subscribes
    // Test concurrent publishes
    // Test mixed operations
}

func TestEventBusPanicRecovery(t *testing.T) {
    // Test handler panic doesn't crash
    // Test other handlers execute
    // Test panic logged
}

func TestEventBusTimeout(t *testing.T) {
    // Test 5-second timeout
    // Test timeout doesn't affect others
    // Test timeout logged
}

func TestEventBusIntegration(t *testing.T) {
    // Test with real modules
    // Test event flow
    // Test lifecycle events
}
```text

### Benchmark Tests

```go
func BenchmarkEventBusPublishNoSubscribers(b *testing.B)
func BenchmarkEventBusPublishSingleSubscriber(b *testing.B)
func BenchmarkEventBusPublishTenSubscribers(b *testing.B)
func BenchmarkEventBusSubscribe(b *testing.B)
func BenchmarkEventBusConcurrentPublish(b *testing.B)
```text

---

## 7. Implementation Subtasks

### Subtask 1: Core EventBus Implementation (2 hours)

**File:** `GoMeta-HTTP/core/eventbus.go`
**Developer:** @agent-go-backend-developer
**Deliverables:**

- Event struct
- EventHandler type
- EventBus struct with NewEventBus
- Subscribe method
- Basic Publish (no timeout yet)

### Subtask 2: Safe Invocation with Timeout (1 hour)

**File:** `GoMeta-HTTP/core/eventbus.go`
**Developer:** @agent-go-backend-developer
**Deliverables:**

- invokeHandler method with timeout
- Panic recovery logic
- Proper context usage
- Logging integration

### Subtask 3: Context Integration (30 min)

**File:** `GoMeta-HTTP/core/context.go`
**Developer:** @agent-go-backend-developer
**Deliverables:**

- Add EventBus field to Context
- Update NewContext
- Verify backward compatibility

### Subtask 4: Event Constants (15 min)

**File:** `GoMeta-HTTP/core/events.go`
**Developer:** @agent-go-backend-developer
**Deliverables:**

- Define event name constants
- Document each event type

### Subtask 5: Basic Unit Tests (2 hours)

**File:** `GoMeta-HTTP/core/eventbus_test.go`
**Developer:** @agent-go-backend-developer
**Deliverables:**

- Subscribe tests
- Publish tests
- Basic integration test

### Subtask 6: Concurrency & Edge Case Tests (2 hours)

**File:** `GoMeta-HTTP/core/eventbus_test.go`
**Developer:** @agent-go-backend-developer
**Deliverables:**

- Concurrency tests with -race
- Panic recovery tests
- Timeout tests
- Memory leak tests

### Subtask 7: Benchmarks (1 hour)

**File:** `GoMeta-HTTP/core/eventbus_test.go`
**Developer:** @agent-go-backend-developer
**Deliverables:**

- All benchmark functions
- Performance baseline documentation

### Subtask 8: Module Integration (1 hour)

**Files:** Various module files
**Developer:** @agent-go-backend-developer
**Deliverables:**

- Update parser module (if exists)
- Update runtime module
- Add example subscriber

### Subtask 9: Documentation (30 min)

**File:** `GoMeta-HTTP/core/README_EVENTBUS.md`
**Developer:** @agent-go-backend-developer
**Deliverables:**

- API documentation
- Usage examples
- Best practices

---

## 8. Success Criteria

### Functional

- ✅ All predefined events working
- ✅ Async delivery verified
- ✅ Panic recovery functional
- ✅ Timeout at 5 seconds
- ✅ Multiple subscribers working
- ✅ Thread-safe operations

### Performance

- ✅ Publish < 1µs (10 subscribers)
- ✅ Subscribe < 500ns
- ✅ No goroutine leaks
- ✅ Memory usage < 1MB

### Quality

- ✅ Test coverage ≥ 85%
- ✅ Zero race conditions
- ✅ All tests passing
- ✅ Benchmarks documented

---

## 9. Risk Mitigations

| Risk | Mitigation |
|------|------------|
| Goroutine leak | Context with timeout, proper cleanup |
| Memory leak | Copy handlers, benchmark memory |
| Race condition | RWMutex, extensive -race testing |
| Panic cascade | Defer recover in every handler |
| Slow handlers | 5-second timeout protection |

---

## Approval

**Designer:** @agent-architecture-advisor
**Date:** October 29, 2025
**Status:** READY FOR IMPLEMENTATION
**Next:** Implementation by @agent-go-backend-developer
