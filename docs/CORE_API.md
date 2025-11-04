---
title: "Core API Reference"
type: "api-reference"
description: "Detailed API reference for GoMeta-HTTP core components including Module interface, Context, EventBus, Registry, Runtime, and error handling"
audience:
  - "developers"
  - "module-authors"
  - "integrators"
tags:
  - "api"
  - "core"
  - "reference"
  - "module-interface"
status: "published"
structure:
  has_toc: true
  sections:
    - "Module Interface"
    - "Context"
    - "EventBus"
    - "Registry"
    - "Runtime"
    - "Configuration"
    - "Logging"
    - "Error Handling"
  has_code_examples: true
  has_diagrams: false
  has_tables: true
coverage: "Complete core API reference with detailed examples"
language: "go"
complexity: "intermediate"
version: "1.0"
last_updated: "2025-11-04"
maintainer: "GoMeta Development Team"
---

# Core API Reference

Comprehensive API reference for the GoMeta-HTTP core package. This document provides detailed documentation for all core components including interfaces, types, functions, and usage patterns.

**Package**: `github.com/kousha/gometa/core`

**Import**: `import "github.com/kousha/gometa/core"`

---

## Table of Contents

- [Module Interface](#module-interface)
- [Context](#context)
- [EventBus](#eventbus)
- [Registry](#registry)
- [Runtime](#runtime)
- [DAG (Dependency Graph)](#dag-dependency-graph)
- [Configuration](#configuration)
- [Logger](#logger)
- [Transaction](#transaction)
- [Error Handling](#error-handling)
- [Priority System](#priority-system)
- [Helper Functions](#helper-functions)

---

## Module Interface

The Module interface is the core contract that all pipeline components must implement.

### Interface Definition

```go
type Module interface {
    // Name returns the unique identifier for this module
    Name() string

    // DependsOn returns the list of module names that must execute before this module
    DependsOn() []string

    // Priority returns the execution priority (P0-P3) for tie-breaking
    Priority() int

    // Init initializes the module before pipeline execution
    Init(ctx *Context) error

    // Process executes the module's main work
    Process(ctx *Context) error

    // Shutdown performs cleanup after pipeline execution
    Shutdown(ctx *Context) error
}
```

### Method Specifications

#### Name() string

Returns the unique identifier for the module.

**Requirements**:
- Must be unique across all registered modules
- Should be lowercase, alphanumeric (e.g., "parser", "generator")
- Used for dependency references and logging

**Example**:
```go
func (m *MyModule) Name() string {
    return "mymodule"
}
```

#### DependsOn() []string

Returns the list of module names that must execute before this module.

**Requirements**:
- Module names must match registered modules exactly
- Empty slice if no dependencies
- Circular dependencies will be detected and rejected

**Example**:
```go
func (m *MyModule) DependsOn() []string {
    return []string{"parser", "generator"}
}

// No dependencies
func (m *MyModule) DependsOn() []string {
    return core.NoDependencies() // or return []string{}
}
```

#### Priority() int

Returns the execution priority for tie-breaking when modules have no dependency relationship.

**Priority Levels**:
- `PriorityP0` (0) - Highest priority, critical modules
- `PriorityP1` (1) - High priority, important modules
- `PriorityP2` (2) - Normal priority, standard modules
- `PriorityP3` (3) - Low priority, optional modules

**Legacy Aliases**:
- `PriorityCritical` = `PriorityP0`
- `PriorityHigh` = `PriorityP1`
- `PriorityNormal` = `PriorityP2`
- `PriorityLow` = `PriorityP3`

**Example**:
```go
func (m *MyModule) Priority() int {
    return core.PriorityP1 // High priority
}
```

#### Init(ctx *Context) error

Initializes the module before pipeline execution starts.

**Purpose**:
- Validate configuration
- Setup internal state
- Verify dependencies
- Allocate resources

**Called**: Once per pipeline execution, before any Process() calls

**Example**:
```go
func (m *MyModule) Init(ctx *Context) error {
    ctx.Logger.Info("initializing mymodule", "version", "1.0.0")

    // Validate configuration
    if ctx.Config.MyModule.Enabled == false {
        return fmt.Errorf("mymodule is disabled")
    }

    // Initialize internal state
    m.cache = make(map[string]interface{})

    return nil
}
```

#### Process(ctx *Context) error

Executes the module's main work.

**Purpose**:
- Retrieve input data from Context
- Perform module-specific processing
- Store output data in Context
- Publish events

**Called**: Once per pipeline execution, after all dependencies complete

**Example**:
```go
func (m *MyModule) Process(ctx *Context) error {
    ctx.Logger.Info("processing mymodule")

    // Get input from dependency
    input, ok := ctx.Get("parser.output")
    if !ok {
        return fmt.Errorf("required input not found")
    }

    // Process data
    result := m.process(input)

    // Store output
    ctx.Set("mymodule.output", result)

    // Publish event
    ctx.EventBus.Publish("mymodule.complete", map[string]interface{}{
        "result_count": len(result),
    })

    ctx.Logger.Info("mymodule completed", "results", len(result))
    return nil
}
```

#### Shutdown(ctx *Context) error

Performs cleanup after pipeline execution completes.

**Purpose**:
- Release resources
- Close connections
- Flush buffers
- Log final statistics

**Called**: Once per pipeline execution, in reverse dependency order

**Example**:
```go
func (m *MyModule) Shutdown(ctx *Context) error {
    ctx.Logger.Info("shutting down mymodule")

    // Release resources
    if m.cache != nil {
        m.cache = nil
    }

    // Flush any pending operations
    if err := m.flush(); err != nil {
        ctx.Logger.Error("flush failed during shutdown", "error", err)
        return err
    }

    return nil
}
```

### Module Lifecycle

```
1. Registration    → runtime.Register(module)
2. Validation      → registry.Validate()
3. Ordering        → registry.GetExecutionOrder()
4. Initialization  → module.Init(ctx)
5. Processing      → module.Process(ctx)
6. Shutdown        → module.Shutdown(ctx)
```

---

## Context

Thread-safe shared state for inter-module communication.

### Type Definition

```go
type Context struct {
    data     map[string]interface{}
    mu       sync.RWMutex
    EventBus *EventBus
    Logger   *Logger
    Config   *Config
}
```

### Constructor

#### NewContext(cfg `*Config`, logger `*Logger`) `*Context`

Creates a new Context instance.

**Parameters**:
- `cfg` - Configuration instance
- `logger` - Logger instance

**Returns**: Initialized Context pointer

**Example**:
```go
cfg := core.DefaultConfig()
logger := core.NewLogger(cfg.Logging)
ctx := core.NewContext(cfg, logger)
```

### Data Storage Methods

#### Set(key string, value interface{})

Stores a key-value pair in the Context.

**Thread-Safe**: Yes (write lock)

**Convention**: Use "module.key" naming (e.g., "parser.structs")

**Example**:
```go
ctx.Set("parser.structs", parsedStructs)
ctx.Set("generator.file_count", 42)
```

#### Get(key string) (interface{}, bool)

Retrieves a value from the Context.

**Thread-Safe**: Yes (read lock)

**Returns**:
- Value (if exists)
- Boolean indicating presence

**Example**:
```go
data, ok := ctx.Get("parser.structs")
if !ok {
    return fmt.Errorf("parser data not found")
}

structs := data.([]*parser.Struct)
```

#### Has(key string) bool

Checks if a key exists in the Context.

**Thread-Safe**: Yes (read lock)

**Example**:
```go
if ctx.Has("parser.structs") {
    // Use parser data
}
```

#### Delete(key string)

Removes a key from the Context.

**Thread-Safe**: Yes (write lock)

**Example**:
```go
// Clean up temporary data
ctx.Delete("temp.cache")
```

#### Clear()

Removes all data from the Context.

**Thread-Safe**: Yes (write lock)

**Use Case**: Testing, reset between runs

**Example**:
```go
// Reset context for new execution
ctx.Clear()
```

### Transaction Methods

#### BeginTransaction() *Transaction

Creates a new transaction for atomic updates.

**Returns**: Transaction instance

**Example**:
```go
tx := ctx.BeginTransaction()
tx.Set("key1", value1)
tx.Set("key2", value2)

if err := validate(tx.Data); err != nil {
    tx.Rollback()
    return err
}

tx.Commit() // Apply atomically
```

### Context Fields

#### EventBus *EventBus

Pub/sub event system for module communication.

**Access**: Direct field access

**Example**:
```go
ctx.EventBus.Publish("module.complete", data)
```

#### Logger *Logger

Structured logging instance.

**Access**: Direct field access

**Example**:
```go
ctx.Logger.Info("operation complete", "count", 42)
```

#### Config *Config

Configuration instance.

**Access**: Direct field access

**Example**:
```go
outputDir := ctx.Config.Paths.Generated
```

### Usage Patterns

#### Passing Data Between Modules

```go
// Module A stores data
func (a *ModuleA) Process(ctx *core.Context) error {
    result := a.generateData()
    ctx.Set("moduleA.result", result)
    return nil
}

// Module B consumes data
func (b *ModuleB) Process(ctx *core.Context) error {
    data, ok := ctx.Get("moduleA.result")
    if !ok {
        return fmt.Errorf("moduleA data not found")
    }
    return b.process(data)
}
```

#### Type Assertion

```go
// Store typed data
ctx.Set("parser.structs", []*parser.Struct{...})

// Retrieve with type assertion
dataRaw, ok := ctx.Get("parser.structs")
if !ok {
    return fmt.Errorf("structs not found")
}

structs, ok := dataRaw.([]*parser.Struct)
if !ok {
    return fmt.Errorf("invalid type for parser.structs")
}
```

---

## EventBus

Publish-subscribe event system for loose coupling between modules.

### Type Definition

```go
type EventBus struct {
    subscribers map[string][]EventHandler
    mu          sync.RWMutex
}

type EventHandler func(data interface{})
```

### Constructor

#### NewEventBus() *EventBus

Creates a new EventBus instance.

**Example**:
```go
bus := core.NewEventBus()
```

### Methods

#### Subscribe(event string, handler EventHandler)

Registers a handler for an event.

**Thread-Safe**: Yes (write lock)

**Parameters**:
- `event` - Event name
- `handler` - Callback function

**Example**:
```go
ctx.EventBus.Subscribe("module.complete", func(data interface{}) {
    eventData := data.(map[string]interface{})
    count := eventData["count"].(int)
    fmt.Printf("Module completed with %d results\n", count)
})
```

#### Unsubscribe(event string, handler EventHandler)

Removes a handler from an event.

**Thread-Safe**: Yes (write lock)

**Note**: Handler comparison uses function pointer equality

**Example**:
```go
handler := func(data interface{}) {
    fmt.Println("Event received")
}

ctx.EventBus.Subscribe("module.complete", handler)
// Later...
ctx.EventBus.Unsubscribe("module.complete", handler)
```

#### Publish(event string, data interface{})

Publishes an event to all subscribers.

**Thread-Safe**: Yes (read lock)

**Execution**: Handlers called synchronously in subscription order

**Example**:
```go
ctx.EventBus.Publish("module.complete", map[string]interface{}{
    "module": "parser",
    "count":  42,
    "status": "success",
})
```

### Standard Events

#### Module Lifecycle Events

| Event | When | Data |
|-------|------|------|
| `module.init` | After module.Init() | `{module: string}` |
| `module.process.start` | Before module.Process() | `{module: string}` |
| `module.process.complete` | After module.Process() | `{module: string, duration: time.Duration}` |
| `module.process.failed` | module.Process() error | `{module: string, error: string}` |
| `module.shutdown` | After module.Shutdown() | `{module: string}` |

#### Pipeline Events

| Event | When | Data |
|-------|------|------|
| `pipeline.start` | Before execution | `{modules: []string}` |
| `pipeline.complete` | After successful execution | `{duration: time.Duration}` |
| `pipeline.failed` | Execution error | `{error: string}` |

#### Module-Specific Events

| Event | Module | Data |
|-------|--------|------|
| `before.parse` | parser | `{model_dir: string}` |
| `after.parse` | parser | `{struct_count: int}` |
| `before.generate` | generator | `{targets: []string}` |
| `after.generate` | generator | `{file_count: int}` |
| `before.migrate` | migration | `{migration_count: int}` |
| `after.migrate` | migration | `{applied_count: int}` |
| `policy.parsed` | policy | `{policy_count: int}` |

### Event Patterns

#### Logging Events

```go
ctx.EventBus.Subscribe("module.process.complete", func(data interface{}) {
    eventData := data.(map[string]interface{})
    module := eventData["module"].(string)
    duration := eventData["duration"].(time.Duration)
    ctx.Logger.Info("module completed", "module", module, "duration", duration)
})
```

#### Metrics Collection

```go
type MetricsCollector struct {
    moduleDurations map[string]time.Duration
    mu              sync.Mutex
}

collector := &MetricsCollector{
    moduleDurations: make(map[string]time.Duration),
}

ctx.EventBus.Subscribe("module.process.complete", func(data interface{}) {
    eventData := data.(map[string]interface{})
    module := eventData["module"].(string)
    duration := eventData["duration"].(time.Duration)

    collector.mu.Lock()
    collector.moduleDurations[module] = duration
    collector.mu.Unlock()
})
```

#### Error Handling

```go
ctx.EventBus.Subscribe("module.process.failed", func(data interface{}) {
    eventData := data.(map[string]interface{})
    module := eventData["module"].(string)
    errorMsg := eventData["error"].(string)

    // Send alert
    sendAlert(fmt.Sprintf("Module %s failed: %s", module, errorMsg))

    // Log detailed error
    ctx.Logger.Error("module execution failed",
        "module", module,
        "error", errorMsg,
        "timestamp", time.Now())
})
```

---

## Registry

DAG-based dependency resolution and module ordering.

### Type Definition

```go
type Registry struct {
    modules    map[string]Module
    dag        *DAG
    mu         sync.RWMutex
    validated  bool
}
```

### Constructor

#### NewRegistry() *Registry

Creates a new Registry instance.

**Example**:
```go
registry := core.NewRegistry()
```

### Methods

#### Register(module Module) error

Registers a module in the registry.

**Thread-Safe**: Yes (write lock)

**Validation**:
- Module name must be unique
- Module must not be nil

**Example**:
```go
if err := registry.Register(parser.New()); err != nil {
    log.Fatal(err)
}
```

#### Get(name string) (Module, bool)

Retrieves a module by name.

**Thread-Safe**: Yes (read lock)

**Returns**:
- Module (if found)
- Boolean indicating presence

**Example**:
```go
module, ok := registry.Get("parser")
if !ok {
    return fmt.Errorf("parser module not found")
}
```

#### Has(name string) bool

Checks if a module is registered.

**Thread-Safe**: Yes (read lock)

**Example**:
```go
if registry.Has("parser") {
    // Parser is available
}
```

#### List() []Module

Returns all registered modules.

**Thread-Safe**: Yes (read lock)

**Order**: Undefined (use GetExecutionOrder for ordered list)

**Example**:
```go
modules := registry.List()
for _, module := range modules {
    fmt.Printf("Registered: %s\n", module.Name())
}
```

#### Count() int

Returns the number of registered modules.

**Thread-Safe**: Yes (read lock)

**Example**:
```go
count := registry.Count()
fmt.Printf("Registered %d modules\n", count)
```

#### Validate() error

Validates the dependency graph.

**Thread-Safe**: Yes (write lock)

**Checks**:
- No circular dependencies
- All declared dependencies exist
- No self-references

**Example**:
```go
if err := registry.Validate(); err != nil {
    log.Fatalf("Invalid module configuration: %v", err)
}
```

#### GetExecutionOrder() ([]Module, error)

Returns modules in dependency-respecting execution order.

**Thread-Safe**: Yes (read lock)

**Algorithm**: Kahn's topological sort with priority tie-breaking

**Example**:
```go
modules, err := registry.GetExecutionOrder()
if err != nil {
    log.Fatal(err)
}

for i, module := range modules {
    fmt.Printf("%d. %s (priority: %d)\n", i+1, module.Name(), module.Priority())
}
```

### Usage Example

```go
// Create registry
registry := core.NewRegistry()

// Register modules
registry.Register(parser.New())
registry.Register(generator.New())
registry.Register(migration.New())

// Validate dependencies
if err := registry.Validate(); err != nil {
    log.Fatalf("Validation failed: %v", err)
}

// Get execution order
modules, err := registry.GetExecutionOrder()
if err != nil {
    log.Fatalf("Failed to determine order: %v", err)
}

// Execute in order
for _, module := range modules {
    if err := module.Process(ctx); err != nil {
        log.Fatalf("Module %s failed: %v", module.Name(), err)
    }
}
```

---

## Runtime

Pipeline execution engine with stage management and error handling.

### Type Definition

```go
type Runtime struct {
    registry *Registry
    ctx      *Context
    cfg      *Config
    logger   *Logger
}
```

### Constructor

#### NewRuntime(cfg `*Config`, logger `*Logger`) `*Runtime`

Creates a new Runtime instance.

**Parameters**:
- `cfg` - Configuration
- `logger` - Logger instance

**Example**:
```go
cfg := core.DefaultConfig()
logger := core.NewLogger(cfg.Logging)
runtime := core.NewRuntime(cfg, logger)
```

### Methods

#### Register(module Module) error

Registers a module with the runtime.

**Delegates to**: Registry.Register()

**Example**:
```go
runtime.Register(parser.New())
runtime.Register(generator.New())
```

#### Run() error

Executes the complete pipeline.

**Flow**:
1. Create Context
2. Validate dependencies
3. Get execution order
4. Initialize modules
5. Process modules
6. Shutdown modules

**Example**:
```go
if err := runtime.Run(); err != nil {
    log.Fatalf("Pipeline failed: %v", err)
}
```

#### RunWithContext(ctx *Context) error

Executes pipeline with provided Context.

**Use Case**: Reuse Context across multiple runs

**Example**:
```go
ctx := core.NewContext(cfg, logger)

// First run
if err := runtime.RunWithContext(ctx); err != nil {
    log.Fatal(err)
}

// Second run (reuses context)
if err := runtime.RunWithContext(ctx); err != nil {
    log.Fatal(err)
}
```

#### GetContext() *Context

Returns the Runtime's Context.

**Available After**: Run() or RunWithContext()

**Example**:
```go
runtime.Run()
ctx := runtime.GetContext()

// Access results
results, _ := ctx.Get("generator.results")
```

### Execution Flow

```
1. Register(module1)
2. Register(module2)
3. Register(module3)
   ↓
4. Run()
   ├─ Validate()
   ├─ GetExecutionOrder()
   ├─ module1.Init(ctx)
   ├─ module2.Init(ctx)
   ├─ module3.Init(ctx)
   ├─ module1.Process(ctx)
   ├─ module2.Process(ctx)
   ├─ module3.Process(ctx)
   ├─ module3.Shutdown(ctx)
   ├─ module2.Shutdown(ctx)
   └─ module1.Shutdown(ctx)
```

### Error Handling

If any stage fails:
- Init error: Stop before processing
- Process error: Stop immediately, call Shutdown on completed modules
- Shutdown error: Log but continue shutdown of remaining modules

**Example**:
```go
if err := runtime.Run(); err != nil {
    switch e := err.(type) {
    case *core.ModuleError:
        log.Printf("Module %s failed in %s phase: %v",
            e.Module, e.Phase, e.Err)
    case *core.CircularDependencyError:
        log.Printf("Circular dependency detected: %v", e.Cycle)
    default:
        log.Printf("Runtime error: %v", err)
    }
}
```

---

## DAG (Dependency Graph)

Directed Acyclic Graph for dependency resolution.

### Type Definition

```go
type DAG struct {
    nodes map[string]*DAGNode
    edges map[string][]string
    mu    sync.RWMutex
}

type DAGNode struct {
    Name     string
    Priority int
    InDegree int
}
```

### Methods

#### AddNode(name string, priority int) error

Adds a node to the graph.

**Example**:
```go
dag.AddNode("parser", core.PriorityP1)
```

#### AddEdge(from, to string) error

Adds a directed edge (dependency).

**Semantics**: `from` depends on `to` (to must run before from)

**Example**:
```go
dag.AddEdge("generator", "parser") // generator depends on parser
```

#### DetectCycle() ([]string, bool)

Detects circular dependencies.

**Returns**:
- Cycle path (if found)
- Boolean indicating presence

**Example**:
```go
if cycle, hasCycle := dag.DetectCycle(); hasCycle {
    return fmt.Errorf("circular dependency: %v", cycle)
}
```

#### TopologicalSort() ([]string, error)

Returns nodes in dependency-respecting order.

**Algorithm**: Kahn's algorithm with priority tie-breaking

**Example**:
```go
order, err := dag.TopologicalSort()
if err != nil {
    log.Fatal(err)
}

for i, name := range order {
    fmt.Printf("%d. %s\n", i+1, name)
}
```

---

## Configuration

Configuration management with validation.

### Type Definition

```go
type Config struct {
    Project ProjectConfig
    Paths   PathsConfig
    Logging LoggingConfig
    // Module-specific configs
}

type ProjectConfig struct {
    Name        string
    Version     string
    Description string
}

type PathsConfig struct {
    Models     string
    Generated  string
    Templates  string
}

type LoggingConfig struct {
    Level  string
    Format string
    Output string
}
```

### Constructor

#### DefaultConfig() *Config

Returns configuration with sensible defaults.

**Example**:
```go
cfg := core.DefaultConfig()
cfg.Paths.Models = "./models"
cfg.Paths.Generated = "./generated"
```

#### LoadConfig(path string) (*Config, error)

Loads configuration from file (YAML, JSON, TOML).

**Example**:
```go
cfg, err := core.LoadConfig("gometa.yaml")
if err != nil {
    log.Fatal(err)
}
```

### Validation

#### Validate() error

Validates configuration.

**Checks**:
- Required fields populated
- Paths exist and are accessible
- Values within valid ranges

**Example**:
```go
if err := cfg.Validate(); err != nil {
    log.Fatalf("Invalid configuration: %v", err)
}
```

---

## Logger

Structured logging with multiple output formats.

### Type Definition

```go
type Logger struct {
    *slog.Logger
}
```

### Constructor

#### NewLogger(cfg LoggingConfig) *Logger

Creates a new logger.

**Example**:
```go
logger := core.NewLogger(core.LoggingConfig{
    Level:  "info",
    Format: "json",
    Output: "stdout",
})
```

### Methods

#### Info(msg string, args ...interface{})

Logs informational message.

**Example**:
```go
logger.Info("operation complete", "count", 42, "duration", "100ms")
```

#### Debug(msg string, args ...interface{})

Logs debug message.

**Example**:
```go
logger.Debug("processing item", "id", 123, "data", item)
```

#### Warn(msg string, args ...interface{})

Logs warning message.

**Example**:
```go
logger.Warn("deprecated feature used", "feature", "old_api")
```

#### Error(msg string, args ...interface{})

Logs error message.

**Example**:
```go
logger.Error("operation failed", "error", err, "context", ctx)
```

---

## Transaction

Atomic updates to Context.

### Type Definition

```go
type Transaction struct {
    Data      map[string]interface{}
    ctx       *Context
    committed bool
}
```

### Methods

#### Set(key string, value interface{})

Stages a key-value pair.

**Example**:
```go
tx := ctx.BeginTransaction()
tx.Set("key1", value1)
tx.Set("key2", value2)
```

#### Get(key string) (interface{}, bool)

Retrieves staged value.

**Example**:
```go
value, ok := tx.Get("key1")
```

#### Commit()

Applies all changes atomically.

**Example**:
```go
tx.Commit()
```

#### Rollback()

Discards all changes.

**Example**:
```go
if err != nil {
    tx.Rollback()
    return err
}
```

---

## Error Handling

Comprehensive error types for runtime failures.

### Error Types

#### ModuleError

Error during module execution.

```go
type ModuleError struct {
    Module string
    Phase  string  // "init", "process", "shutdown"
    Err    error
}
```

#### CircularDependencyError

Circular dependency detected.

```go
type CircularDependencyError struct {
    Cycle []string
}
```

#### ValidationError

Configuration or module validation failed.

```go
type ValidationError struct {
    Field   string
    Message string
}
```

### Helper Functions

#### NoDependencies() []string

Returns empty dependency list.

**Example**:
```go
func (m *MyModule) DependsOn() []string {
    return core.NoDependencies()
}
```

---

## Priority System

Four-level priority system for module ordering.

### Priority Constants

```go
const (
    PriorityP0 = 0  // Critical (highest)
    PriorityP1 = 1  // High
    PriorityP2 = 2  // Normal
    PriorityP3 = 3  // Low
)

// Legacy aliases
const (
    PriorityCritical = PriorityP0
    PriorityHigh     = PriorityP1
    PriorityNormal   = PriorityP2
    PriorityLow      = PriorityP3
)
```

### Usage

When modules have no dependency relationship, higher priority (lower number) executes first.

**Example**:
```go
// Both modules have no dependencies
// Parser runs first (P0 > P2)
type Parser struct{}
func (p *Parser) Priority() int { return core.PriorityP0 }

type Formatter struct{}
func (f *Formatter) Priority() int { return core.PriorityP2 }
```

---

## Helper Functions

### NoDependencies() []string

Returns empty slice for modules with no dependencies.

**Example**:
```go
func (m *Parser) DependsOn() []string {
    return core.NoDependencies()
}
```

### Priority Helpers

#### IsValidPriority(p int) bool

Checks if priority is valid (P0-P3).

**Example**:
```go
if !core.IsValidPriority(priority) {
    return fmt.Errorf("invalid priority: %d", priority)
}
```

---

## See Also

- [API Reference](API_REFERENCE.md) - Master API index
- [Module API Reference](MODULE_API.md) - Module-specific APIs
- [core/doc.go](../GoMeta-HTTP/core/doc.go) - Package documentation
- [errors/doc.go](../GoMeta-HTTP/errors/doc.go) - Error handling documentation
- [ARCHITECTURE.md](../ARCHITECTURE.md) - System architecture
- [CLAUDE.md](../CLAUDE.md) - Development patterns

---

**Document Version**: 1.0
**Last Updated**: 2025-11-04
**Maintained By**: GoMeta Development Team

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
