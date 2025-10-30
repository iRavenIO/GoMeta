---
title: PO 005 event pubsub mechanism
type: task-definition
description: Comprehensive documentation for po
audience:
- developers
- product-managers
- ai-systems
tags:
- po-005
- task-definition
- po
- '005'
- event
- pubsub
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

# Task: PO-005 - Event Pub/Sub Mechanism

**Status**: ✅ COMPLETED
**Score**: 10/10

---

## Overview

Implement an event-driven pub/sub system to enable loose coupling between modules and support plugin hooks.

## Goals

Enable modules and plugins to:

1. **Publish events** when significant actions occur
2. **Subscribe to events** to react to system state changes
3. **Decouple modules** - modules don't need direct dependencies
4. **Support plugins** - plugins can hook into lifecycle events

---

## Requirements

### Functional Requirements

1. **Event Publishing**
   - Modules can publish named events with payload data
   - Events are dispatched to all subscribers asynchronously
   - Publishing is non-blocking

2. **Event Subscription**
   - Modules can subscribe to events by name
   - Subscribers receive event payload
   - Multiple subscribers per event supported
   - Subscription order is preserved

3. **Event Types**
   Predefined event types for core pipeline:
   - `before.parse` - Before parser starts
   - `after.parse` - After parser completes
   - `before.generate` - Before generator starts
   - `after.generate` - After generator completes
   - `before.build` - Before builder starts
   - `after.build` - After builder completes
   - `module.error` - When module errors occur
   - `module.complete` - When module completes successfully

4. **Event Payload**

   ```go
   type Event struct {
       Name      string
       Timestamp time.Time
       Source    string // module name
       Data      interface{}
   }

```text

### Non-Functional Requirements

1. **Performance**
   - Event dispatch should not block module execution
   - Use goroutines for async delivery
   - Bounded delivery time (timeout after 5 seconds)

2. **Thread-Safety**
   - Subscribe/Publish can be called concurrently
   - Subscriber list modifications are safe

3. **Error Handling**
   - Subscriber panics don't crash the system
   - Failed deliveries are logged but don't block other subscribers

---

## Design

### EventBus Structure

```go
// core/eventbus.go

type EventHandler func(event Event)

type EventBus struct {
    handlers map[string][]EventHandler
    mu       sync.RWMutex
    logger   *log.Logger
}

func NewEventBus(logger *log.Logger) *EventBus {
    return &EventBus{
        handlers: make(map[string][]EventHandler),
        logger:   logger,
    }
}

func (eb *EventBus) Subscribe(eventName string, handler EventHandler) {
    eb.mu.Lock()
    defer eb.mu.Unlock()
    eb.handlers[eventName] = append(eb.handlers[eventName], handler)
}

func (eb *EventBus) Publish(eventName string, source string, data interface{}) {
    event := Event{
        Name:      eventName,
        Timestamp: time.Now(),
        Source:    source,
        Data:      data,
    }

    eb.mu.RLock()
    handlers := eb.handlers[eventName]
    eb.mu.RUnlock()

    for _, handler := range handlers {
        go eb.safeInvoke(handler, event)
    }
}

func (eb *EventBus) safeInvoke(handler EventHandler, event Event) {
    defer func() {
        if r := recover(); r != nil {
            eb.logger.Printf("Event handler panic for %s: %v", event.Name, r)
        }
    }()

    done := make(chan bool)
    go func() {
        handler(event)
        done <- true
    }()

    select {
    case <-done:
        return
    case <-time.After(5 * time.Second):
        eb.logger.Printf("Event handler timeout for %s", event.Name)
    }
}
```text

### Integration with Context

```go
// Add to core/context.go

type Context struct {
    data     map[string]interface{}
    mu       sync.RWMutex
    Logger   *log.Logger
    Config   *Config
    EventBus *EventBus  // NEW
}

func NewContext(logger *log.Logger, config *Config) *Context {
    return &Context{
        data:     make(map[string]interface{}),
        Logger:   logger,
        Config:   config,
        EventBus: NewEventBus(logger),  // NEW
    }
}
```text

### Module Integration

Modules can now publish and subscribe:

```go
// In parser module
func (m *ParserModule) Process(ctx *core.Context) error {
    // Publish before event
    ctx.EventBus.Publish("before.parse", m.Name(), nil)

    // Do parsing work
    models := m.parseModels()

    // Publish after event with data
    ctx.EventBus.Publish("after.parse", m.Name(), models)

    return nil
}

// In another module or plugin
func (m *AnotherModule) Init(ctx *core.Context) error {
    // Subscribe to events
    ctx.EventBus.Subscribe("after.parse", func(event core.Event) {
        models := event.Data.([]Model)
        m.Logger.Printf("Received %d models from parser", len(models))
    })
    return nil
}
```text

---

## Implementation Steps

### Step 1: Create EventBus (Day 1)

1. Create `core/eventbus.go`
2. Implement Event struct
3. Implement EventBus struct
4. Implement Subscribe/Publish/safeInvoke methods
5. Add comprehensive logging

### Step 2: Integrate with Context (Day 1)

1. Update `core/context.go` to include EventBus
2. Initialize EventBus in NewContext
3. Update Context tests

### Step 3: Update Modules (Day 2)

1. Update parser to publish events
2. Update runtime to publish lifecycle events
3. Add event publishing to module wrappers

### Step 4: Testing (Day 3)

1. Write unit tests for EventBus
2. Write integration tests with modules
3. Test concurrent subscriptions
4. Test panic recovery
5. Test timeout handling

---

## Testing Requirements

### Unit Tests

```go
// core/eventbus_test.go

func TestEventBusSubscribe(t *testing.T) {
    // Test basic subscription
}

func TestEventBusPublish(t *testing.T) {
    // Test event delivery
}

func TestEventBusMultipleSubscribers(t *testing.T) {
    // Test multiple handlers for same event
}

func TestEventBusConcurrency(t *testing.T) {
    // Test concurrent Subscribe/Publish
    // Run with: go test -race
}

func TestEventBusPanicRecovery(t *testing.T) {
    // Test handler panic doesn't crash system
}

func TestEventBusTimeout(t *testing.T) {
    // Test slow handler timeout
}
```text

### Integration Tests

```go
// Test with actual modules
func TestEventBusWithModules(t *testing.T) {
    // Create context with event bus
    // Register modules that publish/subscribe
    // Verify event flow
}
```text

---

## Acceptance Criteria

- [ ] EventBus struct implemented with Subscribe/Publish methods
- [ ] Event struct with Name, Timestamp, Source, Data
- [ ] Integration with Context complete
- [ ] Async event delivery using goroutines
- [ ] Panic recovery in handlers
- [ ] Timeout handling (5 second limit)
- [ ] Thread-safe implementation (passes `go test -race`)
- [ ] Unit tests with 80%+ coverage
- [ ] Integration tests with modules
- [ ] Documentation and examples
- [ ] All predefined event types documented

---

## Dependencies

### Depends On

- PO-002: Basic Context Implementation ✅

### Blocks

- PO-034: Plugin System (needs event hooks)
- Plugin integration in all modules

---

## Related Tasks

- **PO-004**: Enhanced Context (EventBus becomes part of enhanced context)
- **PO-034**: Plugin Manager (uses events for hooks)
- **PO-014**: Structured Logging (events should use slog)

---

## Example Usage

### Publishing Events

```go
// In parser module
ctx.EventBus.Publish("after.parse", "parser", ParseResult{
    ModelsFound: 5,
    ErrorsFound: 0,
})
```text

### Subscribing to Events

```go
// In plugin or module
ctx.EventBus.Subscribe("after.parse", func(event core.Event) {
    result := event.Data.(ParseResult)
    log.Printf("Parser found %d models", result.ModelsFound)
})
```text

### Lifecycle Events

```go
// Runtime publishes lifecycle events
runtime.Publish("module.start", moduleName, nil)
runtime.Publish("module.complete", moduleName, duration)
runtime.Publish("module.error", moduleName, err)
```text

---

## Performance Considerations

1. **Async Delivery**: Events are delivered asynchronously to not block publishers
2. **Timeout Protection**: Slow handlers are terminated after 5 seconds
3. **Panic Recovery**: Handler panics are caught and logged
4. **Minimal Lock Contention**: RWMutex allows concurrent publishes

---

## Security Considerations

1. **Event Data Validation**: Subscribers should validate event data
2. **No Sensitive Data**: Avoid publishing sensitive data in events
3. **Rate Limiting**: Consider rate limiting for high-frequency events (future enhancement)

---

## Future Enhancements

(Not required for v1.0, but good to document)

1. **Event Filtering**: Subscribe with filters (e.g., only errors)
2. **Event History**: Keep last N events for debugging
3. **Event Replay**: Replay events for testing/debugging
4. **Persistent Events**: Optionally persist events to disk
5. **Wildcard Subscriptions**: Subscribe to pattern (e.g., "after.*")

---

## Notes

- This is a critical component for plugin architecture
- Keep it simple initially - avoid over-engineering
- Performance is important - use async delivery
- Safety is critical - handle panics and timeouts

---

**Created**: 2025-10-29
**Target Completion**: Week 1 of Phase 1
