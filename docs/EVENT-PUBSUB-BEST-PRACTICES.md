---
title: EVENT PUBSUB BEST PRACTICES
type: technical-reference
description: Comprehensive documentation for event
audience:
- developers
- architects
- ai-systems
tags:
- event
- pubsub
- best
- practices
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Table of Contents
  - Design Principles
  - Event Design
  - Handler Design
  - Module Integration
  - Plugin Development
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for event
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
  - Table of Contents
  - Design Principles
  - Event Design
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# EventBus Best Practices & Design Patterns

**Project:** GoMeta
**Component:** Event Pub/Sub System
**Version:** 1.0.0
**Audience:** Go Backend Developers, Architects
**Last Updated:** October 29, 2025

---

## Table of Contents

1. [Design Principles](#design-principles)
2. [Event Design](#event-design)
3. [Handler Design](#handler-design)
4. [Module Integration](#module-integration)
5. [Plugin Development](#plugin-development)
6. [Production Patterns](#production-patterns)
7. [Anti-Patterns](#anti-patterns)
8. [Migration Guide](#migration-guide)

---

## Design Principles

### Principle 1: Loose Coupling

**Goal:** Modules should not depend on each other directly.

**Good Pattern:**

```go
// Parser doesn't import Generator
package parser

func (p *Parser) Process(ctx *core.Context) error {
    models := p.parse()
    // Publish event - doesn't know or care who's listening
    ctx.EventBus.Publish(core.EventAfterParse, p.Name(), models)
    return nil
}
```text

**Bad Pattern:**

```go
// Parser directly calls Generator (tight coupling)
package parser

import "github.com/kousha/gometa/modules/generator"

func (p *Parser) Process(ctx *core.Context) error {
    models := p.parse()
    // Direct dependency - hard to test, hard to replace
    gen := generator.New()
    return gen.Process(ctx)
}
```text

**Benefits:**

- Easy to test modules in isolation
- Easy to replace implementations
- Easy to add/remove pipeline stages
- Plugin-friendly architecture

### Principle 2: Event-Driven Over Request-Response

**Goal:** Use events for notifications, not requests.

**Good Pattern:**

```go
// Event: "Something happened"
ctx.EventBus.Publish("file.created", "compiler", "main.go")
```text

**Bad Pattern:**

```go
// Trying to use events like RPC requests
event.Data = map[string]interface{}{
    "request": "generate_code",
    "models": models,
    "response_channel": responseChan,
}
ctx.EventBus.Publish("please.generate", "parser", event.Data)
<-responseChan  // Waiting for response - this is RPC, not pub/sub!
```text

**Guidance:**

- Events should be notifications of things that happened
- Not requests for services
- Not queries for data
- Not remote procedure calls

### Principle 3: Single Responsibility

**Goal:** Each handler should do one thing.

**Good Pattern:**

```go
// Handler 1: Log parsing completion
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    count := len(e.Data.([]Model))
    ctx.Logger.Info("parsing complete", "models", count)
})

// Handler 2: Trigger generation
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    models := e.Data.([]Model)
    // Generate code - separate concern
})

// Handler 3: Update metrics
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    metrics.Increment("parse.complete")
})
```text

**Bad Pattern:**

```go
// Handler trying to do everything
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    // Log
    ctx.Logger.Info("parsing complete")

    // Generate
    models := e.Data.([]Model)
    generateCode(models)

    // Update metrics
    metrics.Increment("parse.complete")

    // Send notifications
    sendEmail("parsing complete")
})
```text

**Benefits:**

- Easy to understand handlers
- Easy to test handlers
- Easy to enable/disable features
- Reusable handlers

### Principle 4: Defensive Logging

**Goal:** Log at appropriate levels without noise.

**Good Pattern:**

```go
// DEBUG: Too much detail for production
ctx.Logger.Debug("event dispatched", "event", name, "handlers", count)

// INFO: Important state transitions
ctx.Logger.Info("parsing complete", "models", count)

// WARN: Something unexpected but recoverable
ctx.Logger.Warn("event published with empty name", "source", source)

// ERROR: Serious problem
ctx.Logger.Error("handler panic", "event", name, "panic", r)
```text

**Bad Pattern:**

```go
// Too verbose in production
ctx.Logger.Info("About to parse file at", filepath)
ctx.Logger.Info("Parsing line 1")
ctx.Logger.Info("Parsing line 2")
// ... thousands of log lines
```text

---

## Event Design

### Event Naming Convention

**Standard Format:** `{scope}.{action}` where:

- **scope:** `before`, `after`, `module`, `{resource}` (lowercase)
- **action:** Verb in past tense or thing that happened (lowercase)

**Good Event Names:**

```go
// Lifecycle events
"before.parse"        // Scope: before, Action: parse
"after.parse"         // Scope: after, Action: parse
"before.generate"     // Scope: before, Action: generate

// Status events
"module.error"        // Scope: module, Action: error
"module.complete"     // Scope: module, Action: complete
"config.changed"      // Scope: config, Action: changed
"file.created"        // Scope: file, Action: created
"build.failed"        // Scope: build, Action: failed
```text

**Event Names to Avoid:**

```go
"ParseEvent"          // ❌ Not lowercase
"PARSE"              // ❌ All caps
"parsed"             // ❌ Confusing scope
"do_parse"           // ❌ Wrong pattern
"evt"                // ❌ Abbreviation
"event1"             // ❌ Not descriptive
```text

### Event Payload Design

**Principle:** Make payload explicit and typed.

**Good Pattern:**

```go
// Clear what data is in the event
type ParsingResult struct {
    ModelCount int
    Duration   time.Duration
    Errors     []string
}

// Option 1: Use specific type
ctx.EventBus.Publish("after.parse", "parser", ParsingResult{
    ModelCount: 42,
    Duration:   100*time.Millisecond,
})

// Option 2: Use map with clear keys
ctx.EventBus.Publish("after.parse", "parser", map[string]interface{}{
    "model_count": 42,
    "duration":    100*time.Millisecond,
    "models":      models,
})
```text

**Better Pattern: Use typed structures**

```go
type ParseCompleteEvent struct {
    Models []Model
    Duration time.Duration
}

// Publish with clear type
ctx.EventBus.Publish(core.EventAfterParse, "parser", ParseCompleteEvent{
    Models: models,
    Duration: elapsed,
})

// Subscribe with type assertion
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    result, ok := e.Data.(ParseCompleteEvent)
    if !ok {
        return
    }
    // Type-safe access
    process(result.Models)
})
```text

**Bad Pattern:**

```go
// Unclear what's in the event
ctx.EventBus.Publish("event", "module", data)

// Handler has to guess
ctx.EventBus.Subscribe("event", func(e core.Event) {
    // What is this? Array? Map? String?
    result := e.Data
    // Have to try different types
})
```text

**Documentation in Constant Comments:**

```go
const (
    // EventAfterParse is published after parser completes successfully
    // Data payload: []Model containing parsed model definitions
    // Source: parser module
    EventAfterParse = "after.parse"
)
```text

### Nil vs Empty Data

**Guidance:**

```go
// Use nil when event carries no data
ctx.EventBus.Publish("before.parse", "parser", nil)

// Use empty map when you have optional keys
ctx.EventBus.Publish("after.parse", "parser", map[string]interface{}{
    "model_count": 0,  // Count is 0, not nil
})

// Use empty slice for collections
ctx.EventBus.Publish("after.parse", "parser", []Model{})  // Empty, not nil
```text

---

## Handler Design

### Handler Responsibilities

**What Handlers Should Do:**

- React to state changes
- Log events for debugging
- Update metrics and monitoring
- Trigger next steps in workflow
- Validate state (but don't crash)
- Send notifications

**What Handlers Should NOT Do:**

- Mutate shared state (use Context.Set)
- Block for long periods (use goroutines)
- Return values (handlers return nothing)
- Handle errors (log them, don't throw)
- Make assumptions about event data (type assert safely)

### Handler Best Practices

**1. Keep Handlers Fast**

```go
// Good: Fast handler
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    metrics.Increment("parse.complete")  // ~1ms
})

// Bad: Slow handler
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    models := e.Data.([]Model)
    for _, model := range models {
        sendNetworkRequest(model)  // ~1s per request
    }
})

// Good: Move slow work to goroutine
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    models := e.Data.([]Model)
    go func() {
        for _, model := range models {
            sendNetworkRequest(model)
        }
    }()
})
```text

**2. Handle Errors Gracefully**

```go
// Good: Don't crash on error
ctx.EventBus.Subscribe("data.received", func(e core.Event) {
    data, ok := e.Data.([]byte)
    if !ok {
        ctx.Logger.Warn("unexpected data type", "type", fmt.Sprintf("%T", e.Data))
        return
    }

    if err := processData(data); err != nil {
        ctx.Logger.Error("processing failed", "error", err)
        return
    }
})

// Bad: Panic or crash
ctx.EventBus.Subscribe("data.received", func(e core.Event) {
    data := e.Data.([]byte)  // Panics if wrong type
    processData(data)         // Doesn't check error
})
```text

**3. Use Closures for Context**

```go
// Good: Capture context in closure
func (m *Module) Init(ctx *core.Context) error {
    m.logger = ctx.Logger
    m.config = ctx.Config

    ctx.EventBus.Subscribe("event", func(e core.Event) {
        m.logger.Info("handling event")  // Can access m.logger
    })
    return nil
}

// Alternative: Use module receiver
type MyModule struct {
    logger *slog.Logger
}

func (m *MyModule) handleEvent(e core.Event) {
    m.logger.Info("handling event")
}

func (m *MyModule) Init(ctx *core.Context) error {
    m.logger = ctx.Logger
    ctx.EventBus.Subscribe("event", m.handleEvent)
    return nil
}
```text

**4. Document Handler Behavior**

```go
func (m *Module) Init(ctx *core.Context) error {
    // Listen for parser completion
    // Assumes event.Data is []Model
    // Publishes generation events on success
    // Publishes error events on failure
    ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
        models := e.Data.([]Model)
        if err := m.generate(models); err != nil {
            ctx.EventBus.Publish(core.EventModuleError, m.Name(), err)
            return
        }
        ctx.EventBus.Publish("after.generate", m.Name(), nil)
    })
    return nil
}
```text

---

## Module Integration

### Module Lifecycle

**Pattern: Publish events at boundaries**

```go
type MyModule struct {
    name string
    config *Config
}

func (m *MyModule) Name() string {
    return m.name
}

func (m *MyModule) Init(ctx *core.Context) error {
    // Subscribe to events we care about
    ctx.EventBus.Subscribe(core.EventAfterParse, m.handleParsed)

    // Initialize our state
    m.config = loadConfig(ctx)

    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    // Publish "starting" event
    ctx.EventBus.Publish("before.mymodule", m.Name(), nil)

    start := time.Now()

    // Do work
    if err := m.doWork(ctx); err != nil {
        ctx.EventBus.Publish(core.EventModuleError, m.Name(), err)
        return err
    }

    // Publish "finished" event
    ctx.EventBus.Publish("after.mymodule", m.Name(), map[string]interface{}{
        "duration": time.Since(start),
    })

    return nil
}

func (m *MyModule) Shutdown(ctx *core.Context) error {
    // Clean up
    return nil
}

func (m *MyModule) handleParsed(e core.Event) {
    // Handler called when parser completes
}

func (m *MyModule) doWork(ctx *core.Context) error {
    // Actual work
    return nil
}
```text

### Module Communication Pattern

```text
Parser Module          Generator Module       Builder Module
       |                      |                      |
       |--publish--->         |                      |
       | before.parse         |                      |
       |                      |                      |
       | (parsing)            |                      |
       |                      |                      |
       |--publish--->         |                      |
       | after.parse          |                      |
       |                      |--publish--->         |
       |                      | before.generate      |
       |                      |                      |
       |                      | (generation)         |
       |                      |                      |
       |                      |--publish--->         |
       |                      | after.generate       |
       |                      |                      |--publish--->
       |                      |                      | before.build
       |                      |                      |
       |                      |                      | (building)
       |                      |                      |
       |                      |                      |--publish--->
       |                      |                      | after.build
       |                      |                      |
```text

---

## Plugin Development

### Plugin Architecture Pattern

```go
// Plugin interface (simplified)
type Plugin interface {
    Init(ctx *core.Context) error
}

// Plugin implementation
type MyPlugin struct {
    name string
}

func (p *MyPlugin) Init(ctx *core.Context) error {
    // Subscribe to relevant events
    ctx.EventBus.Subscribe(core.EventAfterParse, p.validateModels)
    ctx.EventBus.Subscribe(core.EventAfterGenerate, p.optimizeCode)
    ctx.EventBus.Subscribe(core.EventAfterBuild, p.deployArtifacts)

    return nil
}

func (p *MyPlugin) validateModels(e core.Event) {
    models := e.Data.([]Model)
    // Validation logic
}

func (p *MyPlugin) optimizeCode(e core.Event) {
    files := e.Data.([]File)
    // Optimization logic
}

func (p *MyPlugin) deployArtifacts(e core.Event) {
    artifacts := e.Data.([]Artifact)
    // Deployment logic
}
```text

### Plugin Composition

```go
// Load multiple plugins
type PluginManager struct {
    plugins []Plugin
}

func (pm *PluginManager) LoadPlugins(ctx *core.Context, names []string) error {
    for _, name := range names {
        plugin := loadPlugin(name)
        if err := plugin.Init(ctx); err != nil {
            return fmt.Errorf("failed to load %s: %w", name, err)
        }
        pm.plugins = append(pm.plugins, plugin)
    }
    return nil
}
```text

---

## Production Patterns

### Pattern 1: Centralized Error Handling

```go
func setupErrorHandling(ctx *core.Context) {
    errorCounts := make(map[string]int)
    errorCountsMu := sync.Mutex{}

    ctx.EventBus.Subscribe(core.EventModuleError, func(e core.Event) {
        err, _ := e.Data.(error)

        errorCountsMu.Lock()
        errorCounts[e.Source]++
        count := errorCounts[e.Source]
        errorCountsMu.Unlock()

        ctx.Logger.Error("module error",
            "module", e.Source,
            "error", err.Error(),
            "error_count", count,
        )

        // Alert if too many errors
        if count > 5 {
            alertOps("Too many errors in " + e.Source)
        }
    })
}
```text

### Pattern 2: Performance Monitoring

```go
func setupMonitoring(ctx *core.Context) {
    // Track module execution times
    startTimes := make(map[string]time.Time)
    startTimesMu := sync.Mutex{}

    // Record start time
    ctx.EventBus.Subscribe("before.parse", func(e core.Event) {
        startTimesMu.Lock()
        startTimes["parse"] = time.Now()
        startTimesMu.Unlock()
    })

    // Record duration
    ctx.EventBus.Subscribe("after.parse", func(e core.Event) {
        startTimesMu.Lock()
        start, ok := startTimes["parse"]
        delete(startTimes, "parse")
        startTimesMu.Unlock()

        if ok {
            duration := time.Since(start)
            metrics.RecordDuration("parse", duration)

            if duration > 5*time.Second {
                ctx.Logger.Warn("slow parse", "duration", duration)
            }
        }
    })
}
```text

### Pattern 3: Audit Logging

```go
func setupAuditLogging(ctx *core.Context) {
    // Log all significant events for compliance
    auditLog := openAuditLog()

    events := []string{
        core.EventBeforeParse, core.EventAfterParse,
        core.EventBeforeGenerate, core.EventAfterGenerate,
        core.EventBeforeBuild, core.EventAfterBuild,
        core.EventModuleError,
    }

    for _, eventName := range events {
        ctx.EventBus.Subscribe(eventName, func(e core.Event) {
            auditLog.Log(&AuditEntry{
                Timestamp: e.Timestamp,
                Event:     e.Name,
                Source:    e.Source,
                Severity:  getSeverity(e.Name),
            })
        })
    }
}
```text

### Pattern 4: Circuit Breaker

```go
func setupCircuitBreaker(ctx *core.Context) {
    state := "closed"  // closed, open, half-open
    failureCount := 0
    failureThreshold := 5
    resetTimeout := 1 * time.Minute
    lastFailureTime := time.Time{}

    ctx.EventBus.Subscribe(core.EventModuleError, func(e core.Event) {
        lastFailureTime = time.Now()
        failureCount++

        if failureCount > failureThreshold {
            state = "open"
            ctx.Logger.Error("circuit breaker open", "module", e.Source)

            // Schedule reset
            time.AfterFunc(resetTimeout, func() {
                state = "half-open"
                failureCount = 0
                ctx.Logger.Info("circuit breaker half-open")
            })
        }
    })

    ctx.EventBus.Subscribe(core.EventModuleComplete, func(e core.Event) {
        if state == "half-open" {
            state = "closed"
            failureCount = 0
            ctx.Logger.Info("circuit breaker closed")
        }
    })
}
```text

---

## Anti-Patterns

### Anti-Pattern 1: Using Events for RPC

**Bad:**

```go
// Trying to call a function via events
responseChan := make(chan interface{})
ctx.EventBus.Publish("compute.fibonacci", "app", map[string]interface{}{
    "n": 10,
    "response_channel": responseChan,
})
result := <-responseChan  // Blocking wait - this is RPC!
```text

**Good:**

```go
// Direct function call for synchronous operations
result := fibonacci(10)
```text

### Anti-Pattern 2: Circular Dependencies

**Bad:**

```go
// Module A publishes event that triggers Module B
// Module B publishes event that triggers Module A
// Result: infinite loop

ctx.EventBus.Subscribe("module.a.done", func(e core.Event) {
    ctx.EventBus.Publish("module.b.process", "moduleB", nil)
})

ctx.EventBus.Subscribe("module.b.done", func(e core.Event) {
    ctx.EventBus.Publish("module.a.process", "moduleA", nil)  // Cycle!
})
```text

**Good:**

```go
// Linear pipeline: A → B → C
// No circular dependencies
ctx.EventBus.Subscribe(core.EventAfterParse, func(e core.Event) {
    // Generate code, don't trigger parser again
})
```text

### Anti-Pattern 3: Blocking Handlers

**Bad:**

```go
ctx.EventBus.Subscribe("quick.event", func(e core.Event) {
    time.Sleep(10 * time.Second)  // Blocks handler
    doWork()
})
```text

**Good:**

```go
ctx.EventBus.Subscribe("quick.event", func(e core.Event) {
    go func() {
        doWork()  // Non-blocking
    }()
})
```text

### Anti-Pattern 4: Ignoring Handler Errors

**Bad:**

```go
ctx.EventBus.Subscribe("event", func(e core.Event) {
    result, _ := someOperation()  // Ignoring error!
    useResult(result)             // result might be invalid
})
```text

**Good:**

```go
ctx.EventBus.Subscribe("event", func(e core.Event) {
    result, err := someOperation()
    if err != nil {
        ctx.Logger.Error("operation failed", "error", err)
        return
    }
    useResult(result)
})
```text

### Anti-Pattern 5: Storing Handlers

**Bad:**

```go
// Trying to unsubscribe later
var savedHandler core.EventHandler
savedHandler = func(e core.Event) {
    // Handler code
}

ctx.EventBus.Subscribe("event", savedHandler)

// Later: try to unsubscribe
// Can't! EventBus doesn't support unsubscribe in v1.0
```text

**Good:**

```go
// Register handlers during Init, keep them until shutdown
func (m *Module) Init(ctx *core.Context) error {
    ctx.EventBus.Subscribe("event", m.handleEvent)
    return nil
}

func (m *Module) handleEvent(e core.Event) {
    // Handler lives for entire module lifetime
}
```text

---

## Migration Guide

### Migrating from Direct Calls to Events

**Before: Direct Module Calls**

```go
parser := modules.NewParser(config)
if err := parser.Process(ctx); err != nil {
    return err
}

generator := modules.NewGenerator(config)
if err := generator.Process(ctx); err != nil {
    return err
}

builder := modules.NewBuilder(config)
if err := builder.Process(ctx); err != nil {
    return err
}
```text

**After: Event-Driven**

```go
// Register modules
runtime := core.NewRuntime()
runtime.Register(modules.NewParser(config))
runtime.Register(modules.NewGenerator(config))
runtime.Register(modules.NewBuilder(config))

// Run pipeline (modules communicate via events)
runtime.Execute(ctx)
```text

### Migrating Existing Modules

**Step 1: Add Event Publishing**

```go
func (m *MyModule) Process(ctx *core.Context) error {
    // Before
    result, err := m.doWork()
    if err != nil {
        return err
    }

    // After: Add event publishing
    ctx.EventBus.Publish("before.mywork", m.Name(), nil)

    result, err := m.doWork()
    if err != nil {
        ctx.EventBus.Publish(core.EventModuleError, m.Name(), err)
        return err
    }

    ctx.EventBus.Publish("after.mywork", m.Name(), result)
    return nil
}
```text

**Step 2: Add Event Subscriptions**

```go
func (m *MyModule) Init(ctx *core.Context) error {
    // Subscribe to dependencies
    ctx.EventBus.Subscribe(core.EventAfterParse, m.handleParsed)
    return nil
}

func (m *MyModule) handleParsed(e core.Event) {
    models := e.Data.([]Model)
    m.process(models)
}
```text

**Step 3: Test Event Flow**

```go
func TestEventIntegration(t *testing.T) {
    ctx := setupTestContext()

    eventsReceived := make([]string, 0)

    ctx.EventBus.Subscribe("before.mywork", func(e core.Event) {
        eventsReceived = append(eventsReceived, "before")
    })

    ctx.EventBus.Subscribe("after.mywork", func(e core.Event) {
        eventsReceived = append(eventsReceived, "after")
    })

    m := NewMyModule()
    err := m.Process(ctx)

    time.Sleep(100 * time.Millisecond)

    assert.NoError(t, err)
    assert.Equal(t, []string{"before", "after"}, eventsReceived)
}
```text

---

## Summary Checklist

Before deploying event-driven code, verify:

- [ ] Event names follow `{scope}.{action}` convention
- [ ] Event payload types are documented
- [ ] Handlers are fast (no blocking operations)
- [ ] Handlers gracefully handle type mismatches
- [ ] Handlers are registered in `Init()`, not `Process()`
- [ ] No circular event dependencies
- [ ] Error events are published for failures
- [ ] Metrics are being tracked appropriately
- [ ] Tests verify event publishing and handling
- [ ] Documentation explains event flow
- [ ] No anti-patterns are used

---

## See Also

- [EventBus API Reference](EVENT-PUBSUB-API.md) - Complete API documentation
- [EventBus Developer Guide](EVENT-PUBSUB-GUIDE.md) - Practical examples
- [Architecture Decision Records](ARCHITECTURE.md) - Design decisions
- [Test Examples](../GoMeta-HTTP/core/eventbus_test.go) - Real test patterns
