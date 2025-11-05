---
title: ARCHITECTURE
type: technical-reference
description: Comprehensive documentation for architecture
audience:
- developers
- architects
- ai-systems
tags:
- architecture
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Architecture Diagram
  - Core Components
  - Module Pipeline
  - Plugin System
  - Metadata Schema
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for architecture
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
  - Overview
  - Architecture Diagram
  - Core Components
version: '1.0'
last_updated: '2025-11-05'
maintainer: Claude Code AI
dependencies:
- CLAUDE.md
related_documents:
- docs/PIPELINE_STAGES.md
- docs/MODULE_PRIORITY_SYSTEM.md
- docs/CIRCULAR_DEPENDENCY_DETECTION.md
---








# GoMeta Architecture Specification

## Overview

GoMeta uses a **Pipeline-Based Modular Architecture** where code generation flows through sequential stages. Each module transforms metadata and passes it to the next stage via a shared, thread-safe Context.

## Architecture Diagram

```text
User Models (Go structs with annotations)
            ↓
    ┌───────────────┐
    │ Core Runtime  │
    │ - Registry    │
    │ - Context     │
    │ - Config      │
    └───────────────┘
            ↓
    Pipeline Execution
            ↓
┌─────────────────────────────────┐
│     Module Pipeline             │
│                                 │
│  Parser → Template → Generator  │
│     ↓        ↓          ↓      │
│  ┌──────────────────────┐      │
│  │  Shared Context      │      │
│  │  (Metadata Store)    │      │
│  └──────────────────────┘      │
│                                 │
│  Extension Modules:             │
│  Migration│Policy│Admin│CLI     │
└─────────────────────────────────┘
            ↓
    Plugin Extension Points
            ↓
┌─────────────────────────────────┐
│    Plugin System (RPC)          │
│  Plugin1 │ Plugin2 │ Plugin3    │
└─────────────────────────────────┘
            ↓
    Generated Output
```text

## Core Components

### 1. Runtime

**File**: `core/runtime.go`

Manages the complete lifecycle:

- Module registration and dependency resolution
- Pipeline execution (Init → Process → Shutdown)
- Error handling and recovery
- Logging and metrics

### 2. Context

**File**: `core/context.go`

Thread-safe shared state with:

- Versioned data storage
- Transaction support for atomic updates
- Event publishing/subscription
- Metadata management

### 3. Registry

**File**: `core/registry.go`

Module management:

- Module registration with dependency checking
- Execution order resolution (DAG-based)
- Circular dependency detection
- Module lifecycle coordination

### 4. Module Interface

**File**: `core/module.go`

All modules implement:

```go
type Module interface {
    Name() string
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```text

## Module Pipeline

### Stage 1: Parser

- Reads Go source files
- Extracts struct definitions using `go/ast`
- Parses annotations and tags
- Outputs: Model metadata as JSON

### Stage 2: Template Engine

- Loads template definitions
- Resolves template inheritance
- Prepares template context
- Outputs: Compiled templates

### Stage 3: Generator

- Applies templates to metadata
- Uses `dave/jennifer` for complex Go code
- Formats with `goimports`
- Outputs: Generated Go files

### Stage 4: Builder

- Compiles generated code
- Runs validation
- Creates binary artifacts
- Outputs: Executable or library

## Plugin System

### Architecture

Uses `hashicorp/go-plugin` for RPC-based plugins:

- Process isolation (plugins can't crash host)
- Version negotiation
- Hot reload support
- Security through interface constraints

### Plugin Interface

```go
type Plugin interface {
    Module
    Version() string
    Dependencies() []string
    Capabilities() []Capability

    // Lifecycle hooks
    OnBeforeParse(ctx *Context) error
    OnAfterParse(ctx *Context, models []Model) error
    OnBeforeGenerate(ctx *Context) error
    OnAfterGenerate(ctx *Context, files []GeneratedFile) error
}
```text

### Extension Points

1. `before.parse` - Modify parser configuration
2. `after.parse` - Transform model metadata
3. `before.generate` - Inject templates
4. `after.generate` - Post-process files
5. `before.build` - Modify build configuration
6. `after.build` - Validate output

## Metadata Schema

Models are represented as JSON:

```json
{
  "version": "1.0.0",
  "models": [
    {
      "name": "User",
      "package": "user",
      "table": "users",
      "annotations": {
        "http": {"base": "/api/users"},
        "policy": "owner"
      },
      "fields": [
        {
          "name": "ID",
          "type": "uint",
          "tags": {"db": "id", "gorm": "primaryKey"},
          "validation": []
        }
      ]
    }
  ]
}
```text

## Template System

### Template Hierarchy

```text
base.tmpl (common structure)
  ├── http.tmpl (HTTP-specific)
  │   ├── gin.tmpl
  │   └── echo.tmpl
  └── db.tmpl (Database-specific)
      ├── gorm.tmpl
      └── sqlx.tmpl
```text

### Composition

Templates support:

- Inheritance (`{{ extends "base" }}`)
- Blocks (`{{ block "content" }}`)
- Partials (`{{ include "header" }}`)
- Custom functions

## Error Handling

### Error Types

```go
type Error struct {
    Code     string              // ERR_PARSE_001
    Message  string              // Human readable
    Module   string              // Source module
    Stage    string              // Pipeline stage
    Cause    error               // Root cause
    Context  map[string]interface{}
    Recovery RecoveryStrategy
}
```text

### Recovery Strategies

- Retry with backoff
- Skip and continue
- Use default values
- Fail fast

## Configuration

### Configuration Files

```yaml
# gometa.yaml
version: "1.0"
project:
  name: myapp
  module: github.com/user/myapp

modules:
  parser:
    enabled: true
    paths: ["./models"]

  generator:
    enabled: true
    output: "./generated"
    templates: ["./templates"]

plugins:
  - name: "auth"
    version: "^1.0.0"
```text

### Environment Overrides

- `GOMETA_MODULE_DIR` - Override module directory
- `GOMETA_PLUGIN_DIR` - Plugin search path
- `GOMETA_VERBOSE` - Enable debug logging

## Data Flow

1. **Parse**: Go files → AST → Model metadata
2. **Validate**: Metadata → Validation → Validated metadata
3. **Transform**: Metadata → Templates → Code structures
4. **Generate**: Code structures → Files → Formatted code
5. **Build**: Source files → Compiler → Executable

## Extension Modules

### Migration Module

Generates database migrations from model definitions:

- Schema creation
- Index generation
- Foreign key constraints
- Version tracking

### Policy Module

Manages Role-Based Access Control (RBAC) policies:

**Core Components**:
- PolicyStore: Thread-safe policy registry
- PolicyEngine: Authorization request evaluation
- RBACExporter: Policy export to YAML/JSON (PO-054)

**Features**:
- Role-based access control
- Field-level permissions
- Custom policy rules with conditions
- RBAC rule file export for external systems
- Multi-format support (YAML, JSON)
- Per-policy or consolidated export modes

### Admin Module

Generates admin panel metadata:

- CRUD interfaces
- Field configurations
- Action definitions

### CLI Module

Creates CLI commands:

- Command registration
- Flag parsing
- Help text generation

## Architectural Patterns

GoMeta employs several key architectural patterns throughout its implementation:

### Strategy Pattern

The **Strategy Pattern** is used extensively for pluggable behavior:

**Implementation in Error Recovery** (`errors/recovery.go`):
```go
// Strategy interface for recovery mechanisms
type RecoveryStrategy interface {
    Recover(fn func() error) error
}

// Concrete strategies
type RetryStrategy struct { /* ... */ }
type FallbackStrategy struct { /* ... */ }
type CircuitBreaker struct { /* ... */ }
```

**Benefits:**
- Interchangeable recovery mechanisms
- Easy to add new strategies without modifying existing code
- Testable in isolation
- Runtime strategy selection based on context

**Used In:**
- Error recovery strategies (retry, fallback, circuit breaker)
- Module implementations (each module is a strategy)
- Plugin system (plugins are strategies for code generation)

### Functional Options Pattern

The **Functional Options Pattern** is used for configuration throughout the codebase:

**Implementation Example** (`errors/recovery.go`):
```go
type retryOption func(*RetryStrategy)

// Option functions
func WithMaxAttempts(max int) retryOption {
    return func(rs *RetryStrategy) {
        rs.maxAttempts = max
    }
}

func WithJitter(enable bool) retryOption {
    return func(rs *RetryStrategy) {
        rs.useJitter = enable
    }
}

// Constructor using options
func NewRetryStrategy(opts ...retryOption) *RetryStrategy {
    rs := &RetryStrategy{
        maxAttempts: 3,  // defaults
        initialBackoff: 100 * time.Millisecond,
    }
    for _, opt := range opts {
        opt(rs)
    }
    return rs
}
```

**Usage:**
```go
retry := NewRetryStrategy(
    WithMaxAttempts(5),
    WithJitter(true),
    WithInitialBackoff(200*time.Millisecond),
)
```

**Benefits:**
- Clear default values
- Optional parameters without many constructors
- Backward compatible when adding new options
- Self-documenting API
- Compile-time type safety

**Used In:**
- All module constructors
- Configuration builders
- Recovery strategy initialization
- Plugin configuration

### Dependency Injection

**Dependency Injection** is used throughout to avoid global state and improve testability:

**Implementation** (Module Interface):
```go
type Module interface {
    Name() string
    DependsOn() []string  // Declare dependencies
    Init(ctx *Context) error    // Receive injected context
    Process(ctx *Context) error // All dependencies available
    Shutdown(ctx *Context) error
}
```

**Benefits:**
- No global state
- Easy to mock dependencies in tests
- Clear dependency graph
- Explicit contracts between components

**Used In:**
- Module system (Context injected to all modules)
- Registry (modules declare dependencies)
- Event bus (subscribers receive context)
- Plugin system (plugins receive runtime context)

### Observer Pattern (Event Bus)

The **Observer Pattern** via Event Bus enables decoupled communication:

**Implementation** (`core/eventbus.go`):
```go
// Subscribe to events
eventBus.Subscribe("parser.complete", func(ctx context.Context, data interface{}) error {
    // React to parser completion
    return nil
})

// Publish events
eventBus.Publish(ctx, "parser.complete", metadata)
```

**Benefits:**
- Modules don't need to know about each other
- Easy to add new listeners without changing publishers
- Asynchronous event processing
- Testable event flows

**Used In:**
- Inter-module communication
- Progress reporting
- Error notification
- Plugin lifecycle events

### Factory Pattern

The **Factory Pattern** is used for creating modules and strategies:

**Implementation:**
```go
// Module factories
func NewParserModule() Module { return &Parser{} }
func NewGeneratorModule() Module { return &Generator{} }

// Strategy factories
func NewRetryStrategy(opts ...retryOption) RecoveryStrategy
func NewCircuitBreaker(name string, opts ...cbOption) RecoveryStrategy
```

**Benefits:**
- Consistent creation interface
- Easy to add new implementations
- Testable with mock factories
- Encapsulates creation logic

---

## Design Principles

1. **Deterministic**: Same input always produces same output
2. **Incremental**: Only regenerate what changed
3. **Composable**: Modules work independently
4. **Extensible**: Plugins add functionality without core changes
5. **AI-Friendly**: All metadata is structured JSON/YAML
6. **Type-Safe**: Leverage Go's type system
7. **Testable**: Each module independently testable

## Performance Considerations

- **Caching**: AST parsing results cached between runs
- **Parallelization**: Independent modules can run concurrently
- **Lazy Loading**: Templates loaded on-demand
- **Incremental Generation**: Track file checksums
- **Memory Management**: Stream large files, don't load entirely

## Security

- **Plugin Isolation**: RPC-based plugins in separate processes
- **Template Safety**: Auto-escape in HTML templates
- **Input Validation**: All user input validated
- **File Permissions**: Generated files with appropriate modes
- **Dependency Scanning**: Check plugin dependencies

## Testing Strategy

- **Unit Tests**: Each module tested independently
- **Integration Tests**: Full pipeline execution
- **Golden Files**: Expected output stored in version control
- **Fuzz Testing**: Random model generation
- **Performance Tests**: Benchmark critical paths

## Future Enhancements

- GraphQL schema generation
- OpenAPI/Swagger documentation
- gRPC service generation
- Event sourcing support
- WebAssembly plugins
- Distributed tracing
