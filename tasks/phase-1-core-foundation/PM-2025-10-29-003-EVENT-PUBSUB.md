---
title: PM 2025 10 29 003 EVENT PUBSUB
type: technical-reference
description: Comprehensive documentation for pm
audience:
- developers
- architects
- ai-systems
tags:
- pm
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
  - User Stories
  - Technical Requirements
  - Performance Requirements
  - Success Metrics
  - Testing Requirements
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for pm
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
  - User Stories
  - Technical Requirements
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Product Specification: Event Pub/Sub Mechanism

**Task ID:** PM-2025-10-29-003
**Parent Task:** PO-005
**Date:** October 29, 2025
**Priority:** P1 (High)
**Estimated Effort:** 3 days

---

## Executive Summary

Implement a robust, thread-safe, and performant event-driven publish/subscribe system within the GoMeta framework. This system will enable loose coupling between modules, support lifecycle hooks for the future plugin system, and provide observability into the module execution pipeline.

---

## User Stories

### Story 1: Module Event Publishing

**As a** module developer
**I want to** publish named events with payload data when significant actions occur
**So that** other modules and plugins can react to state changes without direct dependencies

**Acceptance Criteria:**

- Modules can publish events with a simple API: `ctx.EventBus.Publish(name, source, data)`
- Publishing is non-blocking and returns immediately
- Events include timestamp, source module name, and arbitrary payload data
- Publishing to non-existent event names does not cause errors

### Story 2: Event Subscription

**As a** module developer
**I want to** subscribe to specific events and receive notifications
**So that** my module can react to system state changes and extend functionality

**Acceptance Criteria:**

- Modules can subscribe with: `ctx.EventBus.Subscribe(eventName, handler)`
- Multiple subscribers per event are supported
- Subscription order is preserved for deterministic behavior
- Handlers receive complete Event struct with all metadata

### Story 3: Async Event Delivery

**As a** system operator
**I want** events to be delivered asynchronously
**So that** slow event handlers don't block module execution

**Acceptance Criteria:**

- Events are dispatched in separate goroutines
- Publishing returns immediately without waiting for handlers
- Handler execution has 5-second timeout protection
- Slow handlers are logged but don't affect other subscribers

### Story 4: Error Resilience

**As a** system operator
**I want** the event system to handle handler failures gracefully
**So that** one misbehaving handler doesn't crash the entire system

**Acceptance Criteria:**

- Handler panics are recovered and logged
- Failed handlers don't prevent other handlers from executing
- System continues operating normally after handler failures
- Error details are logged for debugging

---

## Technical Requirements

### Event Structure

```go
type Event struct {
    Name      string        // Event name (e.g., "before.parse")
    Timestamp time.Time     // When event was published
    Source    string        // Module that published event
    Data      interface{}   // Event-specific payload
}
```text

### EventBus Interface

```go
type EventHandler func(event Event)

type EventBus struct {
    handlers map[string][]EventHandler  // Event name to handlers mapping
    mu       sync.RWMutex               // Thread-safe access
    logger   *log.Logger                // For error/debug logging
}

// Core Methods
func NewEventBus(logger *log.Logger) *EventBus
func (eb *EventBus) Subscribe(eventName string, handler EventHandler)
func (eb *EventBus) Publish(eventName string, source string, data interface{})
func (eb *EventBus) safeInvoke(handler EventHandler, event Event)
```text

### Predefined Event Types

| Event Name | Trigger | Payload | Purpose |
|------------|---------|---------|---------|
| `before.parse` | Before parser starts | nil | Allow setup/preparation |
| `after.parse` | After parser completes | []Model | Share parsed models |
| `before.generate` | Before generator starts | GeneratorConfig | Allow config modification |
| `after.generate` | After generator completes | []GeneratedFile | Share generated files |
| `before.build` | Before builder starts | BuildConfig | Allow build customization |
| `after.build` | After builder completes | BuildResult | Share build artifacts |
| `module.error` | When module errors | error | Error notification |
| `module.complete` | When module succeeds | ModuleResult | Success notification |

### Integration Requirements

1. **Context Integration**
   - Add EventBus field to Context struct
   - Initialize EventBus in NewContext()
   - EventBus shares logger with Context

2. **Module Integration**
   - Parser publishes before.parse/after.parse
   - Runtime publishes module lifecycle events
   - All modules can subscribe during Init()

3. **Thread Safety**
   - All public methods must be thread-safe
   - Use sync.RWMutex for handler map access
   - No data races under concurrent access

---

## Performance Requirements

### Benchmarks

| Operation | Target | Maximum |
|-----------|--------|---------|
| Publish (no subscribers) | < 100ns | 500ns |
| Publish (10 subscribers) | < 1µs | 5µs |
| Subscribe | < 500ns | 2µs |
| Handler timeout | 5s exact | 5.1s |
| Concurrent publish (1000 goroutines) | < 10ms total | 50ms |

### Scalability

- Support up to 1000 concurrent publishers
- Support up to 100 subscribers per event
- Handle 10,000 events/second throughput
- Memory usage < 1MB for event system

---

## Success Metrics

### Functional Metrics

- ✅ All 8 predefined event types implemented
- ✅ Async delivery verified with timing tests
- ✅ Panic recovery tested and working
- ✅ Timeout protection at 5 seconds
- ✅ Multiple subscribers per event working
- ✅ Subscription order preserved

### Quality Metrics

- ✅ Test coverage ≥ 85%
- ✅ Zero race conditions (go test -race)
- ✅ All benchmarks meet targets
- ✅ Code review score ≥ 8.0/10.0
- ✅ Zero memory leaks
- ✅ Documentation complete

### Integration Metrics

- ✅ Context integration complete
- ✅ Parser module publishing events
- ✅ Runtime module publishing events
- ✅ Example subscriber implemented
- ✅ Plugin hook points verified

---

## Testing Requirements

### Unit Tests (eventbus_test.go)

1. **TestEventBusSubscribe**
   - Single subscription
   - Multiple subscriptions
   - Duplicate subscriptions

2. **TestEventBusPublish**
   - Event delivery to single handler
   - Event delivery to multiple handlers
   - Publishing with no subscribers
   - Event metadata correctness

3. **TestEventBusConcurrency**
   - Concurrent Subscribe calls
   - Concurrent Publish calls
   - Mixed concurrent operations
   - Run with: `go test -race`

4. **TestEventBusPanicRecovery**
   - Handler panic doesn't crash system
   - Other handlers still execute
   - Panic details logged

5. **TestEventBusTimeout**
   - Slow handler times out at 5s
   - Timeout doesn't affect other handlers
   - Timeout logged properly

6. **TestEventBusIntegration**
   - Full module lifecycle events
   - Cross-module event flow
   - Real-world usage patterns

### Benchmarks

```go
BenchmarkEventBusPublishNoSubscribers
BenchmarkEventBusPublishSingleSubscriber
BenchmarkEventBusPublishMultipleSubscribers
BenchmarkEventBusSubscribe
BenchmarkEventBusConcurrentPublish
```text

---

## Security Considerations

1. **Data Validation**
   - Subscribers must validate event data
   - No assumptions about data types
   - Defensive programming required

2. **Resource Limits**
   - Timeout protection prevents DoS
   - Consider rate limiting (future)
   - Monitor memory usage

3. **Information Disclosure**
   - Don't publish sensitive data
   - Log carefully (no secrets)
   - Consider event access control (future)

---

## Implementation Plan

### Day 1: Core Implementation

- Create eventbus.go with EventBus struct
- Implement Subscribe/Publish/safeInvoke
- Add EventBus to Context
- Basic unit tests

### Day 2: Integration

- Update parser module
- Update runtime module
- Add lifecycle events
- Integration tests

### Day 3: Hardening

- Concurrent tests
- Panic recovery tests
- Timeout tests
- Benchmarks
- Documentation

---

## Definition of Done

- [ ] EventBus implementation complete
- [ ] Context integration complete
- [ ] All predefined events documented
- [ ] Parser module publishing events
- [ ] Runtime module publishing events
- [ ] Unit tests passing (≥85% coverage)
- [ ] Concurrent tests passing (no races)
- [ ] Panic recovery working
- [ ] Timeout protection working
- [ ] Benchmarks meeting targets
- [ ] Code review approved (≥8.0/10.0)
- [ ] Documentation complete
- [ ] Example usage provided

---

## Risk Mitigation

| Risk | Impact | Mitigation |
|------|--------|------------|
| Memory leaks | High | Careful goroutine management, testing |
| Race conditions | High | sync.RWMutex, extensive race testing |
| Handler deadlocks | Medium | Timeout protection, async delivery |
| Performance regression | Medium | Benchmarks, profiling |
| Breaking changes | Low | Backward compatible API design |

---

## Future Enhancements

Not required for v1.0:

- Event filtering/wildcards
- Event replay capability
- Persistent event storage
- Distributed events
- Event prioritization
- Rate limiting
- Access control

---

## Approval

**Product Manager:** @agent-product-manager
**Date:** October 29, 2025
**Status:** APPROVED for implementation
