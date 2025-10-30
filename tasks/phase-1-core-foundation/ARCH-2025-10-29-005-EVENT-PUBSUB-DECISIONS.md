---
title: ARCH 2025 10 29 005 EVENT PUBSUB DECISIONS
type: technical-reference
description: Comprehensive documentation for arch
audience:
- developers
- architects
- ai-systems
tags:
- arch
- '2025'
- '10'
- '29'
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Executive Summary
  - Architecture Decision Records (ADRs)
  - EventBus Structure Design
  - Core Method Implementations
  - Context Integration
  - Performance Optimization Strategy
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for arch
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
  - Executive Summary
  - Architecture Decision Records (ADRs)
  - EventBus Structure Design
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Technical Architecture Design: Event Pub/Sub System for GoMeta

**Architecture Review ID:** ARCH-2025-10-29-005
**Original Task ID:** PM-2025-10-29-005
**Created:** October 29, 2025
**Architect:** Software Architect Agent
**Status:** APPROVED

---

## Executive Summary

This document provides the technical design for GoMeta's Event Pub/Sub system, addressing all 10 architecture questions raised by the Product Manager and establishing the implementation approach for a thread-safe, performant, and resilient event-driven communication mechanism between modules.

The EventBus will use an asynchronous, goroutine-based delivery model with panic recovery and configurable timeouts, integrated directly into the shared Context for seamless module access. The design prioritizes simplicity, performance, and safety while laying the foundation for the future plugin architecture.

---

## Architecture Decision Records (ADRs)

### ADR-001: Unsubscribe Method Support

**Decision:** NO Unsubscribe() method in v1.0

**Rationale:**

- Modules in GoMeta have a fixed lifecycle - they don't dynamically load/unload during runtime
- Subscriptions are registered during Init() and persist for the application lifetime
- Simplifies memory management and avoids handler list modification during iteration
- Reduces API surface area and complexity

**Trade-offs:**

- (+) Simpler implementation, no need for handler tracking or ID generation
- (+) No risk of use-after-unsubscribe bugs
- (+) Thread-safety is easier without dynamic handler removal
- (-) Cannot reclaim memory from unused handlers (minimal impact for module count)
- (-) Test cleanup requires process restart

**Future Migration:** Can add `Unsubscribe() string` returning handler ID without breaking changes

---

### ADR-002: Event Validation Enforcement

**Decision:** Allow empty event names and sources in v1.0, log warnings

**Rationale:**

- Defensive programming - don't crash on bad input
- Easier debugging when events flow despite minor issues
- Validation can be added later without breaking changes
- Logging provides visibility into potential problems

**Implementation:**

```go
func (eb *EventBus) Publish(eventName string, source string, data interface{}) {
    if eventName == "" {
        eb.logger.Printf("WARNING: Publishing event with empty name from source: %s", source)
    }
    if source == "" {
        eb.logger.Printf("WARNING: Publishing event '%s' with empty source", eventName)
    }
    // Continue with publish...
}
```text

**Trade-offs:**

- (+) System remains operational with bad input
- (+) Gradual migration path to strict validation
- (-) May hide bugs in module code
- (-) Empty events could cause confusion

---

### ADR-003: Configurable Timeout vs Fixed 5 Seconds

**Decision:** Configurable timeout with 5-second default, configured via Context

**Rationale:**

- Different environments need different timeouts (CI vs production)
- Some handlers legitimately need more time (e.g., network calls)
- Configuration through Context maintains consistency with other settings
- Default of 5 seconds is reasonable for most cases

**Implementation:**

```go
// In Context.Config
type Config struct {
    EventHandlerTimeout time.Duration `json:"event_handler_timeout"`
    // ... other fields
}

// In EventBus
func (eb *EventBus) safeInvoke(handler EventHandler, event Event, timeout time.Duration) {
    // Use configured timeout
    case <-time.After(timeout):
        eb.logger.Printf("Event handler timeout for %s after %v", event.Name, timeout)
}
```text

**Trade-offs:**

- (+) Flexibility for different deployment scenarios
- (+) Can be tuned without code changes
- (-) Additional configuration surface area
- (-) Risk of misconfiguration (too short/long timeouts)

---

### ADR-004: Publish Return Value

**Decision:** Publish returns void, no error on zero subscribers

**Rationale:**

- Event publishing is fire-and-forget by design
- Zero subscribers is a valid state (especially during startup)
- Returning errors would force callers to handle non-actionable conditions
- Logging provides sufficient visibility for debugging

**Implementation:**

```go
func (eb *EventBus) Publish(eventName string, source string, data interface{}) {
    // No return value
    handlers := eb.getHandlers(eventName)
    if len(handlers) == 0 {
        eb.logger.Printf("DEBUG: Event '%s' published with no subscribers", eventName)
        return // Silent no-op
    }
    // Dispatch to handlers...
}
```text

**Trade-offs:**

- (+) Clean API without error handling burden
- (+) Publishers don't need to know about subscribers
- (-) No feedback if events are being consumed
- (-) Harder to test if events were delivered

---

### ADR-005: Type-Safe Event Helpers

**Decision:** Provide optional generic wrappers in addition to interface{} API

**Rationale:**

- Core API remains simple with interface{} for Go 1.17 compatibility
- Generic helpers provide type safety for Go 1.18+ users
- Both APIs can coexist without conflict
- Gradual adoption path for type safety

**Implementation:**

```go
// Core API (Go 1.17+)
func (eb *EventBus) Publish(eventName string, source string, data interface{})

// Generic helpers (Go 1.18+, in eventbus_generics.go with build tag)
// +build go1.18

func PublishTyped[T any](eb *EventBus, eventName string, source string, data T) {
    eb.Publish(eventName, source, data)
}

func SubscribeTyped[T any](eb *EventBus, eventName string, handler func(Event, T)) {
    eb.Subscribe(eventName, func(event Event) {
        if typed, ok := event.Data.(T); ok {
            handler(event, typed)
        }
    })
}
```text

**Trade-offs:**

- (+) Type safety for modern Go versions
- (+) Backward compatibility maintained
- (+) Clear migration path
- (-) Two APIs to maintain
- (-) Documentation complexity

---

### ADR-006: Event Metrics Tracking

**Decision:** Basic metrics via atomic counters, detailed metrics deferred

**Rationale:**

- Essential metrics (publish count, handler count) have minimal overhead
- Atomic operations avoid lock contention
- Detailed metrics (latency histograms) deferred to observability module
- Metrics exposed via GetMetrics() method for monitoring

**Implementation:**

```go
type EventBus struct {
    // ... existing fields
    metrics struct {
        published   uint64 // atomic
        delivered   uint64 // atomic
        panics      uint64 // atomic
        timeouts    uint64 // atomic
    }
}

func (eb *EventBus) GetMetrics() EventMetrics {
    return EventMetrics{
        Published: atomic.LoadUint64(&eb.metrics.published),
        Delivered: atomic.LoadUint64(&eb.metrics.delivered),
        Panics:    atomic.LoadUint64(&eb.metrics.panics),
        Timeouts:  atomic.LoadUint64(&eb.metrics.timeouts),
    }
}
```text

**Trade-offs:**

- (+) Near-zero performance impact
- (+) Essential visibility for production
- (+) Foundation for future observability
- (-) Limited granularity
- (-) No per-event-type metrics

---

### ADR-007: Event Name Constants

**Decision:** Define constants for core lifecycle events, string literals for custom events

**Rationale:**

- Core events are part of the API contract and benefit from constants
- Module-specific events should use descriptive strings
- Constants prevent typos in critical event names
- IDE support for autocomplete and refactoring

**Implementation:**

```go
// core/events.go
package core

// Core lifecycle events
const (
    EventBeforeParse    = "before.parse"
    EventAfterParse     = "after.parse"
    EventBeforeGenerate = "before.generate"
    EventAfterGenerate  = "after.generate"
    EventBeforeBuild    = "before.build"
    EventAfterBuild     = "after.build"
    EventModuleError    = "module.error"
    EventModuleComplete = "module.complete"
)

// Usage
ctx.EventBus.Publish(core.EventAfterParse, "parser", models)
```text

**Trade-offs:**

- (+) Type safety for core events
- (+) Refactoring support
- (+) Clear API contract
- (-) Cannot enforce constant usage
- (-) Module-specific events still use strings

---

### ADR-008: Recursive Subscription Handling

**Decision:** Allow recursive subscription with copy-on-write handler list

**Rationale:**

- Handlers may legitimately need to register additional handlers
- Copy-on-write prevents modification during iteration
- No risk of infinite loops (new handlers don't receive current event)
- Clean semantics: handlers see consistent handler list

**Implementation:**

```go
func (eb *EventBus) Publish(eventName string, source string, data interface{}) {
    // Get snapshot of handlers under read lock
    eb.mu.RLock()
    handlers := eb.handlers[eventName]
    handlersSnapshot := make([]EventHandler, len(handlers))
    copy(handlersSnapshot, handlers)
    eb.mu.RUnlock()

    // Iterate over snapshot (safe from concurrent modifications)
    for _, handler := range handlersSnapshot {
        go eb.safeInvoke(handler, event, eb.timeout)
    }
}
```text

**Trade-offs:**

- (+) Natural API behavior
- (+) No deadlock risk
- (+) Predictable handler execution
- (-) Small memory overhead for snapshot
- (-) New subscriptions don't receive current event

---

### ADR-009: Timeout Configuration Approach

**Decision:** Three-tier timeout configuration hierarchy

**Rationale:**

- Global default (5 seconds) for most handlers
- Per-event-type override for known slow operations
- Environment variable override for deployment flexibility
- Follows principle of least surprise

**Implementation:**

```go
type EventBusConfig struct {
    DefaultTimeout time.Duration                    // Global default: 5s
    TimeoutOverrides map[string]time.Duration       // Per event type
}

func (eb *EventBus) getTimeout(eventName string) time.Duration {
    // Check environment override first
    if env := os.Getenv("GOMETA_EVENT_TIMEOUT"); env != "" {
        if d, err := time.ParseDuration(env); err == nil {
            return d
        }
    }

    // Check per-event override
    if timeout, ok := eb.config.TimeoutOverrides[eventName]; ok {
        return timeout
    }

    // Use default
    return eb.config.DefaultTimeout
}
```text

**Trade-offs:**

- (+) Maximum flexibility
- (+) Production tuning without code changes
- (+) Backward compatible defaults
- (-) Configuration complexity
- (-) Multiple override sources

---

### ADR-010: Synchronous Publish Variant

**Decision:** NO synchronous publish in v1.0, revisit if needed

**Rationale:**

- Async-only keeps API simple and consistent
- Synchronous behavior can be achieved with channels if needed
- Most use cases don't require synchronous delivery
- Can be added later as PublishSync() without breaking changes

**Alternative Pattern for Synchronous Behavior:**

```go
// User code can implement sync behavior when needed
done := make(chan bool)
ctx.EventBus.Subscribe("test.event", func(event Event) {
    // Handle event
    done <- true
})
ctx.EventBus.Publish("test.event", "source", data)
<-done // Wait for handler
```text

**Trade-offs:**

- (+) Simpler API surface
- (+) Consistent async mental model
- (+) No confusion about which method to use
- (-) Extra boilerplate for sync cases
- (-) No built-in wait mechanism

---

## EventBus Structure Design

### Core Data Structures

```go
// core/eventbus.go
package core

import (
    "log"
    "sync"
    "sync/atomic"
    "time"
)

// Event represents a published event with metadata
type Event struct {
    Name      string      // Event identifier (e.g., "after.parse")
    Timestamp time.Time   // When the event was created
    Source    string      // Module or component that published the event
    Data      interface{} // Arbitrary payload data
}

// EventHandler is a function that processes events
type EventHandler func(Event)

// EventMetrics tracks event bus statistics
type EventMetrics struct {
    EventsPublished   uint64
    EventsDelivered   uint64
    HandlerPanics     uint64
    HandlerTimeouts   uint64
    RegisteredHandlers int
}

// EventBusConfig holds configuration for the event bus
type EventBusConfig struct {
    DefaultTimeout   time.Duration              // Default: 5 seconds
    TimeoutOverrides map[string]time.Duration   // Per-event overrides
    EnableMetrics    bool                       // Default: true
    LogLevel         string                     // "debug", "info", "warn", "error"
}

// EventBus manages event publishing and subscription
type EventBus struct {
    handlers map[string][]EventHandler  // Event name → handler slice
    mu       sync.RWMutex              // Protects handlers map
    logger   *log.Logger                // For logging events and errors
    config   *EventBusConfig            // Configuration

    // Metrics (atomic operations)
    metrics struct {
        published uint64
        delivered uint64
        panics    uint64
        timeouts  uint64
    }
}
```text

### Internal State Management

The EventBus maintains:

1. **Handler Registry**: Map of event names to handler slices (preserves order)
2. **Read-Write Mutex**: Optimized for read-heavy workload (many publishes, few subscribes)
3. **Metrics Counters**: Atomic uint64 values for lock-free metric updates
4. **Configuration**: Immutable after initialization

### Memory Management Considerations

1. **Handler Slices**: Pre-allocate with capacity hint if subscriber count known
2. **Event Copying**: Events are passed by value to prevent mutation
3. **Goroutine Pool**: Not used in v1.0, each handler gets new goroutine
4. **String Interning**: Event names could be interned for memory savings (future)

---

## Core Method Implementations

### Constructor

```go
// NewEventBus creates a new event bus instance
func NewEventBus(logger *log.Logger, config *EventBusConfig) *EventBus {
    if config == nil {
        config = &EventBusConfig{
            DefaultTimeout: 5 * time.Second,
            EnableMetrics:  true,
            LogLevel:      "info",
        }
    }

    if config.TimeoutOverrides == nil {
        config.TimeoutOverrides = make(map[string]time.Duration)
    }

    return &EventBus{
        handlers: make(map[string][]EventHandler),
        logger:   logger,
        config:   config,
    }
}
```text

### Subscribe Method

```go
// Subscribe registers a handler for specific events
func (eb *EventBus) Subscribe(eventName string, handler EventHandler) {
    if handler == nil {
        eb.logger.Printf("WARNING: Attempted to subscribe nil handler for event '%s'", eventName)
        return
    }

    eb.mu.Lock()
    defer eb.mu.Unlock()

    // Initialize slice if first handler for this event
    if _, exists := eb.handlers[eventName]; !exists {
        eb.handlers[eventName] = make([]EventHandler, 0, 4) // Capacity hint
    }

    eb.handlers[eventName] = append(eb.handlers[eventName], handler)

    if eb.config.LogLevel == "debug" {
        eb.logger.Printf("DEBUG: Subscribed handler for event '%s' (total: %d)",
            eventName, len(eb.handlers[eventName]))
    }
}
```text

### Publish Method

```go
// Publish dispatches an event to all registered handlers asynchronously
func (eb *EventBus) Publish(eventName string, source string, data interface{}) {
    // Input validation with warnings
    if eventName == "" {
        eb.logger.Printf("WARNING: Publishing event with empty name from source: %s", source)
    }
    if source == "" {
        eb.logger.Printf("WARNING: Publishing event '%s' with empty source", eventName)
    }

    // Create event with current timestamp
    event := Event{
        Name:      eventName,
        Timestamp: time.Now(),
        Source:    source,
        Data:      data,
    }

    // Update metrics
    if eb.config.EnableMetrics {
        atomic.AddUint64(&eb.metrics.published, 1)
    }

    // Get handler snapshot under read lock
    eb.mu.RLock()
    handlers := eb.handlers[eventName]
    if len(handlers) == 0 {
        eb.mu.RUnlock()
        if eb.config.LogLevel == "debug" {
            eb.logger.Printf("DEBUG: Event '%s' published with no subscribers", eventName)
        }
        return
    }

    // Copy handlers to avoid holding lock during dispatch
    handlersCopy := make([]EventHandler, len(handlers))
    copy(handlersCopy, handlers)
    eb.mu.RUnlock()

    // Get timeout for this event type
    timeout := eb.getTimeout(eventName)

    // Dispatch to all handlers asynchronously
    for i, handler := range handlersCopy {
        go func(h EventHandler, index int) {
            eb.safeInvoke(h, event, timeout)
            if eb.config.EnableMetrics {
                atomic.AddUint64(&eb.metrics.delivered, 1)
            }
        }(handler, i)
    }

    if eb.config.LogLevel == "debug" {
        eb.logger.Printf("DEBUG: Event '%s' dispatched to %d handlers", eventName, len(handlersCopy))
    }
}
```text

### SafeInvoke Method

```go
// safeInvoke executes a handler with panic recovery and timeout protection
func (eb *EventBus) safeInvoke(handler EventHandler, event Event, timeout time.Duration) {
    // Channel for completion signal
    done := make(chan bool, 1)

    // Run handler in goroutine with panic recovery
    go func() {
        defer func() {
            if r := recover(); r != nil {
                eb.logger.Printf("ERROR: Event handler panic for '%s': %v", event.Name, r)
                if eb.config.EnableMetrics {
                    atomic.AddUint64(&eb.metrics.panics, 1)
                }
            }
            done <- true
        }()

        handler(event)
    }()

    // Wait for completion or timeout
    select {
    case <-done:
        // Handler completed successfully
        return
    case <-time.After(timeout):
        // Handler exceeded timeout
        eb.logger.Printf("WARNING: Event handler timeout for '%s' after %v", event.Name, timeout)
        if eb.config.EnableMetrics {
            atomic.AddUint64(&eb.metrics.timeouts, 1)
        }
        // Note: Handler goroutine continues running (no way to safely kill it)
    }
}
```text

### Helper Methods

```go
// getTimeout returns the configured timeout for an event type
func (eb *EventBus) getTimeout(eventName string) time.Duration {
    // Check for per-event override
    if timeout, ok := eb.config.TimeoutOverrides[eventName]; ok {
        return timeout
    }
    return eb.config.DefaultTimeout
}

// GetMetrics returns current event bus statistics
func (eb *EventBus) GetMetrics() EventMetrics {
    eb.mu.RLock()
    handlerCount := 0
    for _, handlers := range eb.handlers {
        handlerCount += len(handlers)
    }
    eb.mu.RUnlock()

    return EventMetrics{
        EventsPublished:    atomic.LoadUint64(&eb.metrics.published),
        EventsDelivered:    atomic.LoadUint64(&eb.metrics.delivered),
        HandlerPanics:      atomic.LoadUint64(&eb.metrics.panics),
        HandlerTimeouts:    atomic.LoadUint64(&eb.metrics.timeouts),
        RegisteredHandlers: handlerCount,
    }
}

// Clear removes all event handlers (useful for testing)
func (eb *EventBus) Clear() {
    eb.mu.Lock()
    defer eb.mu.Unlock()
    eb.handlers = make(map[string][]EventHandler)

    // Reset metrics
    atomic.StoreUint64(&eb.metrics.published, 0)
    atomic.StoreUint64(&eb.metrics.delivered, 0)
    atomic.StoreUint64(&eb.metrics.panics, 0)
    atomic.StoreUint64(&eb.metrics.timeouts, 0)
}
```text

---

## Context Integration

### Updated Context Structure

```go
// core/context.go modifications
type Context struct {
    mu       sync.RWMutex
    Data     map[string]interface{}
    Config   *Config
    Logger   *log.Logger
    EventBus *EventBus  // NEW: Event bus for pub/sub
}

// NewContext creates a new context with event bus
func NewContext(config *Config, logger *log.Logger) *Context {
    // Create event bus config from main config
    eventConfig := &EventBusConfig{
        DefaultTimeout:   config.EventHandlerTimeout, // From config
        EnableMetrics:    true,
        LogLevel:        config.LogLevel,
    }

    return &Context{
        Data:     make(map[string]interface{}),
        Config:   config,
        Logger:   logger,
        EventBus: NewEventBus(logger, eventConfig), // NEW
    }
}
```text

### Access Patterns for Modules

```go
// Example module integration
func (m *ParserModule) Process(ctx *core.Context) error {
    // Publish before event
    ctx.EventBus.Publish(core.EventBeforeParse, m.Name(), nil)

    // Do parsing work
    models, err := m.parseModels()
    if err != nil {
        // Publish error event
        ctx.EventBus.Publish(core.EventModuleError, m.Name(), err)
        return err
    }

    // Store in context
    ctx.Set("models", models)

    // Publish after event with data
    ctx.EventBus.Publish(core.EventAfterParse, m.Name(), models)

    return nil
}

// Example subscription in another module
func (m *GeneratorModule) Init(ctx *core.Context) error {
    // Subscribe to parser completion
    ctx.EventBus.Subscribe(core.EventAfterParse, func(event core.Event) {
        if models, ok := event.Data.([]Model); ok {
            ctx.Logger.Printf("Generator: Received %d models from %s",
                len(models), event.Source)
        }
    })

    return nil
}
```text

---

## Performance Optimization Strategy

### Lock Contention Minimization

1. **RWMutex Usage**: Read locks for Publish (frequent), write locks for Subscribe (rare)
2. **Handler Snapshot**: Copy handler slice before dispatch to minimize lock hold time
3. **No Locks During Handler Execution**: Handlers run outside critical section

### Goroutine Management

1. **Spawn-per-Publish Model**: Each handler gets new goroutine (simple, no pool overhead)
2. **Future Enhancement**: Consider worker pool for high-frequency events
3. **Stack Size**: Default goroutine stack (2KB) is sufficient for most handlers

### Memory Allocation Optimization

1. **Pre-allocated Slices**: Use capacity hints when handler count is predictable
2. **Event Structure Copying**: Pass Event by value (small struct, prevents mutation)
3. **Avoid Closures in Hot Path**: Direct function calls where possible

### Benchmark Targets

```go
// Benchmark implementation
func BenchmarkEventBusPublish(b *testing.B) {
    eb := NewEventBus(log.New(io.Discard, "", 0), nil)
    eb.Subscribe("test", func(e Event) {})

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        eb.Publish("test", "bench", nil)
    }
}

// Expected results:
// BenchmarkEventBusPublish-8    1,500,000    750 ns/op    (Target: <1000 ns/op)
// BenchmarkEventBusSubscribe-8  20,000,000   85 ns/op     (Target: <100 ns/op)
```text

---

## Error Handling Strategy

### Handler Panic Recovery

```go
// Comprehensive panic recovery with stack trace
defer func() {
    if r := recover(); r != nil {
        // Get stack trace for debugging
        buf := make([]byte, 4096)
        n := runtime.Stack(buf, false)

        eb.logger.Printf("ERROR: Event handler panic for '%s'\n"+
            "Panic: %v\n"+
            "Stack:\n%s",
            event.Name, r, string(buf[:n]))

        // Update metrics
        atomic.AddUint64(&eb.metrics.panics, 1)

        // Could send to monitoring system here
    }
}()
```text

### Timeout Detection

```go
// Enhanced timeout handling with context
func (eb *EventBus) safeInvokeWithContext(handler EventHandler, event Event, timeout time.Duration) {
    ctx, cancel := context.WithTimeout(context.Background(), timeout)
    defer cancel()

    done := make(chan bool, 1)

    go func() {
        // Pass context to handler (future enhancement)
        handler(event)
        done <- true
    }()

    select {
    case <-done:
        return
    case <-ctx.Done():
        eb.logger.Printf("WARNING: Handler timeout for '%s': %v",
            event.Name, ctx.Err())
    }
}
```text

### Invalid Event Handling

```go
// Validation with structured errors
type EventValidationError struct {
    Field   string
    Value   string
    Message string
}

func validateEvent(eventName, source string) []EventValidationError {
    var errors []EventValidationError

    if eventName == "" {
        errors = append(errors, EventValidationError{
            Field:   "eventName",
            Value:   eventName,
            Message: "Event name cannot be empty",
        })
    }

    if source == "" {
        errors = append(errors, EventValidationError{
            Field:   "source",
            Value:   source,
            Message: "Event source cannot be empty",
        })
    }

    return errors
}
```text

---

## Testing Architecture

### Unit Test Structure

```go
// core/eventbus_test.go

// Test basic subscription
func TestEventBusSubscribe(t *testing.T) {
    eb := NewEventBus(log.New(io.Discard, "", 0), nil)

    var received bool
    eb.Subscribe("test.event", func(e Event) {
        received = true
    })

    eb.Publish("test.event", "test", nil)
    time.Sleep(10 * time.Millisecond) // Allow async delivery

    if !received {
        t.Error("Handler not invoked")
    }
}

// Test concurrent operations
func TestEventBusConcurrency(t *testing.T) {
    eb := NewEventBus(log.New(io.Discard, "", 0), nil)

    // 100 concurrent subscribers
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            eb.Subscribe("test", func(e Event) {
                // Handler logic
            })
        }(i)
    }

    // 1000 concurrent publishers
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            eb.Publish("test", "concurrent", id)
        }(i)
    }

    wg.Wait()

    // Verify no race conditions (run with -race flag)
}

// Test panic recovery
func TestEventBusPanicRecovery(t *testing.T) {
    var logBuf bytes.Buffer
    logger := log.New(&logBuf, "", 0)
    eb := NewEventBus(logger, nil)

    // Handler that panics
    eb.Subscribe("panic.test", func(e Event) {
        panic("intentional panic")
    })

    // Handler that should still run
    var received bool
    eb.Subscribe("panic.test", func(e Event) {
        received = true
    })

    eb.Publish("panic.test", "test", nil)
    time.Sleep(50 * time.Millisecond)

    if !received {
        t.Error("Second handler not invoked after first handler panic")
    }

    if !strings.Contains(logBuf.String(), "panic") {
        t.Error("Panic not logged")
    }
}
```text

### Integration Test Strategy

```go
// Test with actual modules
func TestEventBusModuleIntegration(t *testing.T) {
    config := &Config{EventHandlerTimeout: 1 * time.Second}
    logger := log.New(os.Stdout, "", log.LstdFlags)
    ctx := NewContext(config, logger)

    // Module A publishes
    moduleA := &TestModuleA{}
    moduleA.Init(ctx)

    // Module B subscribes
    moduleB := &TestModuleB{}
    moduleB.Init(ctx)

    // Verify event flow
    moduleA.Process(ctx)

    time.Sleep(100 * time.Millisecond)

    if !moduleB.ReceivedEvent {
        t.Error("Module B did not receive event from Module A")
    }
}
```text

### Benchmark Design

```go
// Performance benchmarks
func BenchmarkEventBusSubscribe(b *testing.B) {
    eb := NewEventBus(log.New(io.Discard, "", 0), nil)

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        eb.Subscribe("bench.event", func(e Event) {})
    }
}

func BenchmarkEventBusPublishNoSubscribers(b *testing.B) {
    eb := NewEventBus(log.New(io.Discard, "", 0), nil)

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        eb.Publish("bench.event", "bench", nil)
    }
}

func BenchmarkEventBusPublishWithHandlers(b *testing.B) {
    eb := NewEventBus(log.New(io.Discard, "", 0), nil)

    // Add 10 handlers
    for i := 0; i < 10; i++ {
        eb.Subscribe("bench.event", func(e Event) {
            // Minimal work
            _ = e.Data
        })
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        eb.Publish("bench.event", "bench", i)
    }
}

func BenchmarkEventBusConcurrentPublish(b *testing.B) {
    eb := NewEventBus(log.New(io.Discard, "", 0), nil)
    eb.Subscribe("bench.event", func(e Event) {})

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            eb.Publish("bench.event", "bench", nil)
        }
    })
}
```text

---

## Implementation Roadmap

### Day 1: Core Implementation (6-8 hours)

1. **Hour 1-2**: Create `core/eventbus.go` with basic structures
2. **Hour 3-4**: Implement Subscribe, Publish, and safeInvoke methods
3. **Hour 5-6**: Add metrics, logging, and configuration
4. **Hour 7-8**: Write comprehensive godoc documentation

### Day 2: Integration (6-8 hours)

1. **Hour 1-2**: Update `core/context.go` with EventBus field
2. **Hour 3-4**: Define event constants in `core/events.go`
3. **Hour 5-6**: Instrument parser or runtime module with events
4. **Hour 7-8**: Create integration examples and verify functionality

### Day 3: Testing (8-10 hours)

1. **Hour 1-3**: Write comprehensive unit tests (13+ test cases)
2. **Hour 4-5**: Implement concurrency tests with race detector
3. **Hour 6-7**: Create benchmarks and establish baselines
4. **Hour 8-9**: Integration tests with modules
5. **Hour 10**: Documentation updates and review

---

## Risk Mitigation

### Technical Risks

| Risk | Impact | Mitigation Strategy |
|------|--------|-------------------|
| Goroutine leaks | HIGH | Timeout mechanism, monitoring metrics |
| Race conditions | HIGH | Extensive race testing, careful mutex usage |
| Memory leaks | MEDIUM | Bounded handler storage, no unbounded growth |
| Handler deadlocks | MEDIUM | Timeout protection, no nested locks |
| Panic propagation | HIGH | Comprehensive panic recovery |

### Operational Risks

| Risk | Impact | Mitigation Strategy |
|------|--------|-------------------|
| Performance degradation | MEDIUM | Benchmarks, metrics monitoring |
| Configuration errors | LOW | Validation, sensible defaults |
| Integration conflicts | LOW | Gradual rollout, feature flags |

---

## Success Criteria

### Quantitative Metrics

- ✅ Subscribe latency: <100 ns/op
- ✅ Publish latency: <1 μs/op
- ✅ Concurrent throughput: >10,000 ops/sec
- ✅ Test coverage: >80% (target 90%)
- ✅ Zero race conditions with -race flag
- ✅ 100% panic recovery rate
- ✅ All tests pass consistently (no flakes)

### Qualitative Metrics

- ✅ Clean, idiomatic Go code
- ✅ Comprehensive documentation
- ✅ Clear error messages
- ✅ Intuitive API design
- ✅ Easy module integration

---

## Conclusion

This technical design provides a robust, performant, and maintainable Event Pub/Sub system for GoMeta. The architecture decisions prioritize simplicity and safety while providing the flexibility needed for future enhancements. The implementation follows Go best practices and integrates seamlessly with the existing module system.

The EventBus will serve as a critical foundation for the plugin architecture, enabling loose coupling between modules and providing essential extension points for customization without modifying core code.

---

**Approved by:** Software Architect Agent
**Date:** October 29, 2025
**Next Steps:** Implementation by Go Backend Developer following this specification
