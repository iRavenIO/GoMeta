---
title: ARCH 2025 10 29 003 EVENT PUBSUB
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
  - Architectural Decisions
  - Design Patterns
  - Performance Considerations
  - Risk Analysis
  - Implementation Checklist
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
  - Architectural Decisions
  - Design Patterns
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Architecture Decision Record: Event Pub/Sub System

**ADR ID:** ARCH-2025-10-29-003
**Task:** PO-005 - Event Pub/Sub Mechanism
**Date:** October 29, 2025
**Status:** APPROVED
**Architect:** @agent-software-architect

---

## Executive Summary

This document outlines the architectural decisions for implementing a robust event-driven pub/sub system in GoMeta. The design prioritizes simplicity, thread-safety, and performance while avoiding common pitfalls like goroutine leaks and event storms.

---

## Architectural Decisions

### 1. EventBus Instance Model

**Decision:** EventBus as a Context-scoped instance (not singleton)

**Rationale:**

- Each pipeline execution gets its own EventBus via Context
- Enables parallel pipeline execution without event collision
- Simplifies testing with isolated instances
- Avoids global state anti-pattern

**Implementation:**

```go
// Each Context gets its own EventBus
ctx := NewContext(config, logger)
// ctx.EventBus is automatically initialized
```text

### 2. Event Ordering and Delivery

**Decision:** Best-effort ordered delivery with async execution

**Rationale:**

- Preserve subscription order for predictable behavior
- Don't guarantee cross-event ordering (not needed)
- Async delivery prevents blocking
- Simple implementation without complex queuing

**Implementation:**

- Store handlers in slice to preserve order
- Launch handlers in order (but execute async)
- No delivery acknowledgment required

### 3. Timeout Handling

**Decision:** Context-based timeout with proper cleanup

**Rationale:**

- Prevents goroutine leaks
- Clean cancellation pattern
- Follows Go best practices

**Implementation:**

```go
func (eb *EventBus) safeInvoke(handler EventHandler, event Event) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    done := make(chan struct{})
    go func() {
        defer close(done)
        defer eb.recoverPanic(event)
        handler(event)
    }()

    select {
    case <-done:
        // Handler completed
    case <-ctx.Done():
        eb.logger.Printf("Handler timeout for %s", event.Name)
    }
}
```text

### 4. Event Buffering

**Decision:** No buffering - direct goroutine dispatch

**Rationale:**

- Simpler implementation
- No buffer size tuning needed
- No risk of buffer overflow
- Lower memory footprint
- Publishing remains non-blocking

**Implementation:**

- Each Publish() immediately spawns goroutines
- No channels or queues needed
- Handlers execute independently

### 5. Memory Leak Prevention

**Decision:** Structured goroutine management with proper cleanup

**Strategies:**

- Always use defer for cleanup
- Context cancellation for timeouts
- No long-lived goroutines
- Panic recovery in all handlers
- Clear documentation on handler lifecycle

**Monitoring:**

- Include goroutine leak test
- Benchmark memory usage
- Test with pprof profiling

### 6. Concurrency Model

**Decision:** One goroutine per handler invocation

**Rationale:**

- Maximum parallelism for handlers
- Simple to reason about
- No thread pool complexity
- Go runtime handles scheduling

**Limits:**

- Rely on Go runtime for goroutine management
- No artificial throttling (unnecessary complexity)
- System resources provide natural backpressure

### 7. Event Type System

**Decision:** Untyped events with interface{} payload

**Rationale:**

- Maximum flexibility for modules
- No need for event registration
- Simpler implementation
- Type assertions in handlers (Go idiom)
- Supports any payload type

**Best Practice:**

```go
// Publishers document expected types
ctx.EventBus.Publish("after.parse", "parser", []Model{...})

// Subscribers do type assertion
handler := func(event Event) {
    models, ok := event.Data.([]Model)
    if !ok {
        return // or log error
    }
    // Process models
}
```text

### 8. Event Storm Prevention

**Decision:** No built-in recursion prevention (rely on good design)

**Rationale:**

- Adds complexity for rare problem
- Modules should be designed to avoid recursion
- Can add monitoring/logging if needed
- Trust module developers

**Guidelines:**

- Handlers should not publish same event type
- Document anti-patterns
- Log event metrics for monitoring

### 9. Module Interface Integration

**Decision:** EventBus access through Context only

**Rationale:**

- No changes to Module interface needed
- Modules already have Context access
- Keeps Module interface minimal
- EventBus is optional (modules work without it)

**Pattern:**

```go
func (m *ParserModule) Init(ctx *core.Context) error {
    // Subscribe during init
    ctx.EventBus.Subscribe("config.updated", m.handleConfigUpdate)
    return nil
}

func (m *ParserModule) Process(ctx *core.Context) error {
    ctx.EventBus.Publish("before.parse", m.Name(), nil)
    // Do work
    ctx.EventBus.Publish("after.parse", m.Name(), result)
    return nil
}
```text

### 10. Event Namespacing

**Decision:** Flat event namespace with naming conventions

**Rationale:**

- Simplicity over complexity
- No multi-tenancy requirement currently
- Can use prefixes if needed (e.g., "system.", "user.")
- Easy to add namespacing later if needed

**Convention:**

- System events: `module.event` (e.g., "parser.complete")
- Lifecycle events: `before.action`, `after.action`
- Error events: `error.module`
- Custom events: `custom.module.event`

---

## Design Patterns

### Publisher Pattern

```go
// Simple publish
ctx.EventBus.Publish("event.name", "source", data)

// With error handling
if err := doWork(); err != nil {
    ctx.EventBus.Publish("module.error", "mymodule", err)
    return err
}
ctx.EventBus.Publish("module.complete", "mymodule", result)
```text

### Subscriber Pattern

```go
// Type-safe handler
func handleParseComplete(event Event) {
    if result, ok := event.Data.(ParseResult); ok {
        // Process result
    }
}

// Subscribe during init
ctx.EventBus.Subscribe("after.parse", handleParseComplete)
```text

### Error Recovery Pattern

```go
func (eb *EventBus) recoverPanic(event Event) {
    if r := recover(); r != nil {
        eb.logger.Printf("Panic in handler for %s: %v", event.Name, r)
        // Could publish error event here
    }
}
```text

---

## Performance Considerations

### Optimization Strategies

1. **RWMutex** for concurrent reads during publish
2. **Copy handler slice** to avoid holding lock during execution
3. **Pre-allocate** handler slices with capacity hints
4. **Benchmark** all critical paths
5. **Profile** for memory/CPU hotspots

### Expected Performance

- Publish: O(n) where n = number of subscribers
- Subscribe: O(1) amortized
- Memory: O(s*h) where s = subscriptions, h = handlers
- Goroutines: Bounded by handler execution time

---

## Risk Analysis

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| Goroutine leak | Low | High | Timeout + cleanup pattern |
| Memory leak | Low | High | Testing + profiling |
| Event storm | Low | Medium | Documentation + monitoring |
| Panic cascade | Low | High | Recovery in all handlers |
| Performance degradation | Medium | Medium | Benchmarks + limits |

---

## Implementation Checklist

- [ ] EventBus struct with handler map
- [ ] Thread-safe Subscribe/Publish
- [ ] Context integration
- [ ] Timeout handling with context
- [ ] Panic recovery
- [ ] Comprehensive tests
- [ ] Race condition tests
- [ ] Benchmarks
- [ ] Memory leak tests
- [ ] Documentation

---

## Alternatives Considered

### 1. Channel-Based Implementation

**Rejected:** More complex, buffer sizing issues, harder to debug

### 2. Actor Model

**Rejected:** Overkill for our use case, adds complexity

### 3. Third-Party Libraries

**Rejected:** Unnecessary dependency, simple enough to implement

### 4. Synchronous Delivery

**Rejected:** Would block module execution, poor performance

---

## References

- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [Context Package](https://pkg.go.dev/context)
- [Effective Go - Goroutines](https://go.dev/doc/effective_go#goroutines)

---

## Approval

**Architect:** @agent-software-architect
**Date:** October 29, 2025
**Status:** APPROVED for implementation
**Next Step:** Detailed implementation by @agent-go-backend-developer
