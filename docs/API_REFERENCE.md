---
title: "GoMeta API Reference"
type: "api-reference"
description: "Complete API reference for the GoMeta-HTTP code generation framework covering core components, modules, and plugin system"
audience:
  - "developers"
  - "api-consumers"
  - "integrators"
tags:
  - "api"
  - "reference"
  - "documentation"
  - "godoc"
status: "published"
structure:
  has_toc: true
  sections:
    - "Overview"
    - "Core APIs"
    - "Module APIs"
    - "Plugin SDK"
    - "Quick Start"
    - "Common Patterns"
  has_code_examples: true
  has_diagrams: false
  has_tables: true
coverage: "Complete API reference with navigation to detailed documentation"
language: "go"
complexity: "intermediate"
version: "1.0"
last_updated: "2025-11-04"
maintainer: "GoMeta Development Team"
---

# GoMeta API Reference

Complete API reference for the GoMeta-HTTP code generation framework. This document provides navigation to detailed API documentation for all public packages, modules, and interfaces.

## Table of Contents

- [Overview](#overview)
- [API Categories](#api-categories)
  - [Core APIs](#core-apis)
  - [Module APIs](#module-apis)
  - [Plugin SDK](#plugin-sdk)
- [Quick Start](#quick-start)
- [Common Patterns](#common-patterns)
- [API Documentation Formats](#api-documentation-formats)
- [Related Documentation](#related-documentation)

---

## Overview

GoMeta-HTTP provides a comprehensive API for building modular code generation pipelines. The API is organized into three main categories:

1. **Core APIs**: Fundamental building blocks (Module, Context, EventBus, Registry, Runtime)
2. **Module APIs**: Specialized modules for parsing, generation, migration, policy, etc.
3. **Plugin SDK**: Interface for extending GoMeta with custom plugins

All APIs are documented using godoc-compliant comments and can be browsed using the godoc server or at pkg.go.dev.

---

## API Categories

### Core APIs

The core package provides the foundation for the GoMeta module system.

**[📘 Detailed Core API Reference →](CORE_API.md)**

#### Module Interface

The Module interface defines the contract for all pipeline components.

```go
type Module interface {
    Name() string
    DependsOn() []string
    Priority() int
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

**Key Methods**:
- `Name()` - Returns unique module identifier
- `DependsOn()` - Declares module dependencies for automatic ordering
- `Priority()` - Sets execution priority (P0-P3)
- `Init()` - Initializes module before pipeline execution
- `Process()` - Executes module's main work
- `Shutdown()` - Cleanup after pipeline completion

**Documentation**: See [core/doc.go](../GoMeta-HTTP/core/doc.go) for complete API reference.

**Godoc**: `go doc github.com/kousha/gometa/core.Module`

#### Context

Thread-safe shared state for inter-module communication.

```go
type Context struct {
    // Thread-safe data storage
    Set(key string, value interface{})
    Get(key string) (interface{}, bool)

    // Transaction support
    BeginTransaction() *Transaction

    // Event publishing
    EventBus *EventBus

    // Structured logging
    Logger *Logger

    // Configuration
    Config *Config
}
```

**Key Features**:
- Thread-safe data storage with RW mutex
- Transaction support for atomic updates
- Integrated event bus for pub/sub
- Structured logging integration

**Documentation**: See [CORE_API.md](CORE_API.md#context) for detailed API.

**Godoc**: `go doc github.com/kousha/gometa/core.Context`

#### EventBus

Publish-subscribe event system for loose coupling.

```go
type EventBus struct {
    Subscribe(event string, handler EventHandler)
    Unsubscribe(event string, handler EventHandler)
    Publish(event string, data interface{})
}
```

**Standard Events**:
- `before.parse` - Before parser starts
- `after.parse` - After parser completes
- `before.generate` - Before generator starts
- `after.generate` - After generator completes
- `module.init` - Module initialized
- `module.complete` - Module completed successfully
- `module.failed` - Module execution failed

**Documentation**: See [CORE_API.md](CORE_API.md#eventbus) for complete event reference.

**Godoc**: `go doc github.com/kousha/gometa/core.EventBus`

#### Registry

DAG-based dependency resolution and module ordering.

```go
type Registry struct {
    Register(module Module) error
    Validate() error
    GetExecutionOrder() ([]Module, error)
    Get(name string) (Module, bool)
    List() []Module
}
```

**Key Features**:
- Automatic dependency ordering via topological sort
- Circular dependency detection
- Priority-based tie-breaking
- Module lifecycle management

**Documentation**: See [CORE_API.md](CORE_API.md#registry) for detailed API.

**Godoc**: `go doc github.com/kousha/gometa/core.Registry`

#### Runtime

Pipeline execution engine with stage management.

```go
type Runtime struct {
    Register(module Module) error
    Run() error
    RunWithContext(ctx *Context) error
    GetContext() *Context
}
```

**Execution Flow**:
1. Module registration and validation
2. Dependency graph construction
3. Execution order determination
4. Module initialization (Init)
5. Module processing (Process)
6. Module shutdown (Shutdown)

**Documentation**: See [CORE_API.md](CORE_API.md#runtime) for complete lifecycle.

**Godoc**: `go doc github.com/kousha/gometa/core.Runtime`

#### Error Handling

Comprehensive error types and recovery strategies.

```go
// Error types
type ModuleError struct {
    Module  string
    Phase   string
    Err     error
}

type CircularDependencyError struct {
    Cycle []string
}

// Recovery functions
func Recover() error
func RecoverWithRetry(maxRetries int) error
```

**Documentation**: See [errors/doc.go](../GoMeta-HTTP/errors/doc.go) for error handling patterns.

**Godoc**: `go doc github.com/kousha/gometa/errors`

---

### Module APIs

Specialized modules for code generation pipeline stages.

**[📗 Detailed Module API Reference →](MODULE_API.md)**

#### Parser Module

Go source code parsing and metadata extraction.

**Package**: `github.com/kousha/gometa/modules/parser`

**Key Functions**:
- `NewParser() *Parser` - Create parser instance
- `ExtractStructsFromPackage(path string) ([]*Struct, error)` - Extract structs
- `ParseAnnotations(comments []string) *AnnotationSet` - Parse directives
- `DetectRelationships(structs []*EnrichedStruct) map[string][]Relationship` - Find relationships

**Key Types**:
- `Struct` - Parsed Go struct with fields and annotations
- `Annotation` - Directive comment (@model, @table, @http, @policy)
- `AnnotationSet` - Grouped annotations by type
- `Relationship` - Inter-struct relationship (one-to-one, one-to-many, many-to-many)
- `StructMetadata` - Complete struct info with relationships

**Context Data**:
- **Stores**: `parser.structs`, `parser.enriched_structs`, `parser.struct_metadata`, `parser.relationships`
- **Requires**: None (no dependencies)

**Documentation**: See [modules/parser/doc.go](../GoMeta-HTTP/modules/parser/doc.go)

**Godoc**: `go doc github.com/kousha/gometa/modules/parser`

#### Generator Module

Template-based code generation from metadata.

**Package**: `github.com/kousha/gometa/modules/generator`

**Key Functions**:
- `New() *GeneratorModule` - Create generator instance
- `NewWithConfig(config *GeneratorConfig) *GeneratorModule` - Custom config

**Key Types**:
- `GeneratorModule` - Main generator implementation
- `GeneratorConfig` - Configuration (targets, formatting, overwrite)
- `GenerationTarget` - Target type (model, handler, service, migration, etc.)
- `ResultCollector` - Aggregates generation results

**Generation Targets**:
- `TargetModel` - Model structs
- `TargetHandler` - HTTP handlers
- `TargetService` - Business logic services
- `TargetMigration` - Database migrations
- `TargetRepository` - Data access layer
- `TargetValidator` - Validation logic
- `TargetDTO` - Data transfer objects
- `TargetTest` - Test suites

**Context Data**:
- **Requires**: `parser.enriched_structs`, `template.registry`
- **Stores**: `generator.config`, `generator.results`, `generator.file_count`

**Documentation**: See [modules/generator/doc.go](../GoMeta-HTTP/modules/generator/doc.go)

**Godoc**: `go doc github.com/kousha/gometa/modules/generator`

#### Migration Module

Database migration management with versioning and rollback.

**Package**: `github.com/kousha/gometa/modules/migration`

**Key Functions**:
- `NewMigrationModule() *MigrationModule` - Create migration module
- `NewVersionManager() *VersionManager` - Version tracking (PO-051)
- `NewRollbackManager(registry, vm) *RollbackManager` - Rollback support (PO-052)
- `NewSQLGenerator() *SQLGenerator` - SQL generation

**Key Types**:
- `Migration` - Single migration with up/down functions
- `MigrationRegistry` - Thread-safe migration storage
- `VersionManager` - Version state tracking (PO-051)
- `RollbackManager` - Safe rollback operations (PO-052)
- `MigrationPlan` - Execution strategy

**Version Management (PO-051)**:
- Track applied migrations with timestamps
- Query current database version
- Get migration history
- Mark migrations as applied/failed/rolled back

**Rollback Support (PO-052)**:
- Rollback to specific version
- Rollback last migration
- Rollback all migrations
- Safety validation before rollback
- Preview rollback plan

**Context Data**:
- **Requires**: `parser.struct_metadata`
- **Stores**: `migration.all`, `migration.plan`, `migration.version_manager`, `migration.rollback_manager`

**Documentation**: See [modules/migration/doc.go](../GoMeta-HTTP/modules/migration/doc.go)

**Godoc**: `go doc github.com/kousha/gometa/modules/migration`

#### Policy Module

Role-Based Access Control (RBAC) with export and middleware generation.

**Package**: `github.com/kousha/gometa/modules/policy`

**Key Functions**:
- `NewPolicyModule() *PolicyModule` - Create policy module
- `NewPolicyEngine(store, logger) *PolicyEngine` - Authorization engine
- `NewRBACExporter(store, logger) *RBACExporter` - YAML/JSON export (PO-054)
- `NewMiddlewareGenerator(config, logger) *MiddlewareGenerator` - Middleware gen (PO-055)

**Key Types**:
- `Policy` - Top-level policy with rules
- `Rule` - Individual authorization rule
- `PolicyEngine` - Evaluates authorization requests
- `Condition` - Role, owner, time, composite conditions
- `EvaluationContext` - Authorization request context
- `EvaluationResult` - Allow/deny decision

**RBAC Export (PO-054)**:
- Export policies to YAML or JSON
- Per-policy or consolidated export
- Include metadata (timestamps, version)
- Structured format for external systems

**Middleware Generation (PO-055)**:
- Generate policy enforcement middleware
- Support multiple frameworks (Echo, Gin, Chi)
- Audit logging integration
- Cache evaluation results

**Context Data**:
- **Requires**: `parser.structs`
- **Stores**: `policy.store`, `policy.engine`, `policy.generator`, `policy.parsed`

**Documentation**: See [modules/policy/doc.go](../GoMeta-HTTP/modules/policy/doc.go)

**Godoc**: `go doc github.com/kousha/gometa/modules/policy`

---

### Plugin SDK

Interface for extending GoMeta with custom plugins.

**Package**: `github.com/kousha/gometa/sdk`

**Key Interfaces**:
```go
type Plugin interface {
    Name() string
    Version() string
    Init(ctx PluginContext) error
    Execute(ctx PluginContext) error
    Shutdown() error
}

type PluginContext interface {
    GetConfig(key string) (interface{}, bool)
    SetData(key string, value interface{})
    GetData(key string) (interface{}, bool)
    Log(level, message string, fields ...interface{})
}
```

**Plugin Capabilities**:
- Custom code generation
- Data transformation
- External system integration
- Custom validation rules

**Documentation**: See [SDK documentation](PLUGIN_API.md) for plugin development guide.

**Godoc**: `go doc github.com/kousha/gometa/sdk`

---

## Quick Start

### Basic Usage

Create and run a simple pipeline:

```go
package main

import (
    "log"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/modules/parser"
    "github.com/kousha/gometa/modules/generator"
)

func main() {
    // Load configuration
    cfg := core.DefaultConfig()
    cfg.Paths.Models = "./models"
    cfg.Paths.Generated = "./generated"

    // Create logger
    logger := core.NewLogger(cfg.Logging)

    // Create runtime
    runtime := core.NewRuntime(cfg, logger)

    // Register modules
    runtime.Register(parser.NewParser())
    runtime.Register(generator.New())

    // Execute pipeline
    if err := runtime.Run(); err != nil {
        log.Fatalf("Pipeline execution failed: %v", err)
    }

    log.Println("Pipeline completed successfully")
}
```

### Module Implementation

Implement a custom module:

```go
package mymodule

import "github.com/kousha/gometa/core"

type MyModule struct{}

func New() *MyModule {
    return &MyModule{}
}

func (m *MyModule) Name() string {
    return "mymodule"
}

func (m *MyModule) DependsOn() []string {
    return []string{"parser"}
}

func (m *MyModule) Priority() int {
    return core.PriorityNormal
}

func (m *MyModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("Initializing mymodule")
    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    // Get parser output
    structs, ok := ctx.Get("parser.structs")
    if !ok {
        return fmt.Errorf("parser data not found")
    }

    // Process data
    result := m.processStructs(structs)

    // Store result
    ctx.Set("mymodule.result", result)

    // Publish event
    ctx.EventBus.Publish("mymodule.complete", result)

    ctx.Logger.Info("mymodule completed", "result_count", len(result))
    return nil
}

func (m *MyModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("Shutting down mymodule")
    return nil
}
```

### Event Subscription

Subscribe to module events:

```go
// Create context
ctx := core.NewContext(cfg, logger)

// Subscribe to parser completion
ctx.EventBus.Subscribe("after.parse", func(data interface{}) {
    eventData := data.(map[string]interface{})
    count := eventData["struct_count"].(int)
    log.Printf("Parser found %d structs\n", count)
})

// Subscribe to generator completion
ctx.EventBus.Subscribe("after.generate", func(data interface{}) {
    eventData := data.(map[string]interface{})
    fileCount := eventData["file_count"].(int)
    log.Printf("Generator created %d files\n", fileCount)
})

// Run pipeline
runtime.RunWithContext(ctx)
```

---

## Common Patterns

### Pattern 1: Data Flow Between Modules

```go
// Module A stores data
func (a *ModuleA) Process(ctx *core.Context) error {
    data := a.generateData()
    ctx.Set("moduleA.output", data)
    return nil
}

// Module B consumes data
func (b *ModuleB) Process(ctx *core.Context) error {
    data, ok := ctx.Get("moduleA.output")
    if !ok {
        return fmt.Errorf("moduleA data not found")
    }

    result := b.process(data)
    ctx.Set("moduleB.output", result)
    return nil
}
```

### Pattern 2: Transaction-Based Updates

```go
func (m *MyModule) Process(ctx *core.Context) error {
    // Begin transaction
    tx := ctx.BeginTransaction()

    // Make multiple updates
    tx.Set("key1", value1)
    tx.Set("key2", value2)
    tx.Set("key3", value3)

    // Validate all changes
    if err := m.validate(tx.Data); err != nil {
        tx.Rollback()
        return fmt.Errorf("validation failed: %w", err)
    }

    // Commit atomically
    tx.Commit()
    return nil
}
```

### Pattern 3: Error Recovery

```go
func (m *MyModule) Process(ctx *core.Context) error {
    // Execute with retry
    return errors.RecoverWithRetry(3, func() error {
        // Attempt operation
        return m.performOperation(ctx)
    })
}
```

### Pattern 4: Conditional Module Execution

```go
func (m *MyModule) Process(ctx *core.Context) error {
    // Check if feature is enabled
    enabled, _ := ctx.Get("mymodule.enabled")
    if !enabled.(bool) {
        ctx.Logger.Info("mymodule disabled, skipping")
        return nil
    }

    // Execute normal processing
    return m.doWork(ctx)
}
```

---

## API Documentation Formats

GoMeta API documentation is available in multiple formats:

### 1. Godoc Comments

All public APIs have godoc-compliant comments in source files.

**View locally**:
```bash
# Start godoc server
godoc -http=:6060

# Browse to:
# http://localhost:6060/pkg/github.com/kousha/gometa/
```

### 2. Markdown References

Structured API reference documents:
- [Core API Reference](CORE_API.md) - Detailed core component documentation
- [Module API Reference](MODULE_API.md) - All modules with examples
- [Plugin SDK Reference](PLUGIN_API.md) - Plugin development guide

### 3. Package Documentation

Each package has a `doc.go` file with comprehensive overview:
- `core/doc.go` - Core package overview
- `errors/doc.go` - Error handling overview
- `modules/parser/doc.go` - Parser module overview
- `modules/generator/doc.go` - Generator module overview
- `modules/migration/doc.go` - Migration module overview (PO-051, PO-052)
- `modules/policy/doc.go` - Policy module overview (PO-053, PO-054, PO-055)

### 4. Online Documentation

**pkg.go.dev**: Will be available after v1.0.0 release
- Full godoc rendering
- Example functions
- Cross-package navigation

---

## Related Documentation

### Architecture & Design
- [ARCHITECTURE.md](../ARCHITECTURE.md) - System architecture and design decisions
- [CLAUDE.md](../CLAUDE.md) - Development patterns and guidelines
- [MODULES.md](TECHNICAL/MODULES.md) - Module system overview

### Implementation Guides
- [Core API Reference](CORE_API.md) - Detailed core component API
- [Module API Reference](MODULE_API.md) - All module APIs
- [Plugin SDK Reference](PLUGIN_API.md) - Plugin development

### Task Specifications
- [PO-051](../tasks/phase-4-extension-modules/PO-051-Migration-Versioning.md) - Migration Versioning
- [PO-052](../tasks/phase-4-extension-modules/PO-052-Migration-Rollback-Support.md) - Rollback Support
- [PO-053](../tasks/phase-4-extension-modules/PO-053-Policy-Module-Core.md) - Policy Core
- [PO-054](../tasks/phase-4-extension-modules/PO-054-RBAC-Rule-Generation.md) - RBAC Export
- [PO-055](../tasks/phase-4-extension-modules/PO-055-Policy-Middleware-Generator.md) - Middleware Generation
- [PO-069](../tasks/phase-5-polish-testing/PO-069-API-Documentation-ENHANCED.md) - API Documentation (this task)

### External Resources
- [Go Documentation Comments](https://go.dev/doc/comment) - Official Go doc comment spec
- [Effective Go](https://golang.org/doc/effective_go.html) - Go best practices
- [Go Modules Reference](https://golang.org/ref/mod) - Go modules guide

---

## Support

For questions, issues, or contributions:

- **GitHub Issues**: [GoMeta-HTTP Issues](https://github.com/iRavenIO/GoMeta-HTTP/issues)
- **Documentation**: [GoMeta Documentation](../README.md)
- **Examples**: [examples/](../examples/)

---

**Document Version**: 1.0
**Last Updated**: 2025-11-04
**Maintained By**: GoMeta Development Team

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
