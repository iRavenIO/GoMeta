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
last_updated: '2025-10-30'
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

Creates authorization middleware:

- Role-based access control
- Field-level permissions
- Custom policy rules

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
