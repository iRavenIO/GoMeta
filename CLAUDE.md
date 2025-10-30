# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

GoMeta is a modular, extensible code generation framework for Go that automatically generates complete applications from simple model definitions. It parses Go structs with annotations and generates database migrations, RESTful APIs, CLI commands, admin dashboards, and authorization layers.

## Project Structure

```text
/Users/kousha/Sites/Local/GoMeta/
├── GoMeta-HTTP/              # Main Go codebase
│   ├── core/                 # Core runtime, registry, context, module interface
│   │   ├── config.go         # Configuration system with validation
│   │   ├── context.go        # Thread-safe shared context
│   │   ├── registry.go       # Module registry with DAG-based dependency resolution
│   │   ├── runtime.go        # Pipeline orchestration
│   │   ├── eventbus.go       # Pub/sub event system
│   │   ├── transaction.go    # Transactional context updates
│   │   ├── logger.go         # Structured logging with slog
│   │   ├── validators.go     # Custom configuration validators
│   │   ├── dag.go            # Dependency graph for module ordering
│   │   └── module.go         # Module interface definition
│   ├── modules/              # Pipeline modules
│   │   └── parser/           # AST-based model parser (only implemented module)
│   ├── app/                  # Model definitions
│   ├── generated/            # Auto-generated code output
│   ├── templates/            # Code generation templates
│   ├── plugins/              # Dynamic plugin extensions
│   ├── bin/                  # Compiled binaries
│   ├── go.mod                # Module definition
│   └── main.go               # Application entry point
├── tasks/                    # Product owner task definitions
└── *.md files                # Documentation in root directory
```text

**Important**: The Go code lives in `GoMeta-HTTP/` subdirectory. Documentation files (*.md) are in the root directory.

## Build Commands

All commands should be run from the `GoMeta-HTTP/` directory:

### Build the binary

```bash
cd GoMeta-HTTP
go build -o bin/gometa .
```text

### Run the application

```bash
cd GoMeta-HTTP
./bin/gometa
# or
go run main.go
```text

### Run all tests

```bash
cd GoMeta-HTTP
go test ./...
```text

### Run tests for specific package

```bash
cd GoMeta-HTTP
go test -v ./core/
go test -v ./modules/parser/
```text

### Run a single test

```bash
cd GoMeta-HTTP
go test -v -run TestConfigValidation ./core/
go test -v -run TestRegistryDAG ./core/
```text

### Run benchmarks

```bash
cd GoMeta-HTTP
go test -bench=. ./core/
go test -bench=BenchmarkEventBus ./core/
```text

### Generate test coverage

```bash
cd GoMeta-HTTP
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```text

### Format code

```bash
cd GoMeta-HTTP
go fmt ./...
```text

### Add dependencies

```bash
cd GoMeta-HTTP
go get <package>
go mod tidy
```text

## Architecture

### Core Pipeline Architecture

GoMeta uses a **pipeline-based modular architecture** where code generation flows through sequential stages. The system is built around three core concepts:

1. **Runtime** (`core/runtime.go`) - Orchestrates the complete module lifecycle
2. **Context** (`core/context.go`) - Thread-safe shared state with event bus and transactions
3. **Registry** (`core/registry.go`) - DAG-based module dependency resolution

### Module Interface

All modules implement this interface (`core/module.go:4`):

```go
type Module interface {
    Name() string
    DependsOn() []string  // NEW: Dependency declaration
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```text

**Key difference from documented spec**: Modules now declare dependencies via `DependsOn()` instead of being manually ordered. The Registry automatically resolves execution order using a DAG (Directed Acyclic Graph).

### Context System

The Context (`core/context.go:9`) provides:

- **Thread-safe storage**: `Set()` and `Get()` with mutex protection
- **EventBus integration**: Pub/sub communication between modules
- **Transaction support**: Atomic context updates with rollback capability
- **Logger**: Structured logging with `log/slog`

Example usage:

```go
ctx.Set("models", parsedModels)
models, ok := ctx.Get("models")
ctx.EventBus.Publish("parser.complete", models)
```text

### Registry and Dependency Resolution

The Registry (`core/registry.go:8`) provides:

- **DAG-based ordering**: Modules executed in topologically sorted order
- **Circular dependency detection**: Prevents invalid module graphs
- **Parallel execution groups**: Identifies modules that can run concurrently
- **Self-reference validation**: Prevents modules from depending on themselves

Key methods:

- `Register(module Module)` - Register with dependency validation
- `GetExecutionOrder()` - Returns modules in dependency-safe order
- `GetParallelGroups()` - Groups modules by dependency level
- `Validate()` - Check for circular dependencies

### Event System

The EventBus (`core/eventbus.go`) enables decoupled module communication:

- **Asynchronous dispatch**: Events processed in separate goroutines
- **Type-safe subscribers**: Generic subscription with type parameters
- **Concurrent-safe**: Protected by sync.RWMutex
- **Logging integration**: All events logged for debugging

Example:

```go
// Subscribe
ctx.EventBus.Subscribe("parser.complete", func(data ModelData) {
    // Handle event
})

// Publish
ctx.EventBus.Publish("parser.complete", modelData)
```text

### Transaction System

The Transaction system (`core/transaction.go`) provides ACID-like guarantees:

- **Begin()**: Start transaction with isolated snapshot
- **Commit()**: Apply changes atomically
- **Rollback()**: Discard changes
- **Auto-rollback**: Transactions rollback if not committed

Example:

```go
tx := ctx.BeginTransaction()
tx.Set("key1", "value1")
tx.Set("key2", "value2")
if err := validate(tx.Data); err != nil {
    tx.Rollback()
    return err
}
tx.Commit()
```text

## Configuration System

GoMeta uses a comprehensive configuration system with two-phase validation:

### Configuration Files

Configuration is loaded using Viper with support for YAML/JSON/TOML formats. Config files are named `gometa.{env}.yaml` where env is `dev`, `prod`, etc.

Example `gometa.dev.yaml`:

```yaml
project:
  name: "my-project"
  module: "github.com/user/project"
  root: "."

paths:
  models: "./app"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"

logging:
  level: "info"    # debug, info, warn, error
  format: "text"   # text, json
  output: "stdout" # stdout, stderr

plugins:
  enabled: false
  autoload: false
```text

### Validation System

Configuration validation happens in two phases (`core/validators.go`):

1. **Struct validation**: Field-level validation using `go-playground/validator` tags
2. **Business rules**: Cross-field validation (e.g., generated dir ≠ models dir)

Custom validators:

- `direxists` - Directory must exist
- `loglevel` - Must be debug/info/warn/error
- `logformat` - Must be text/json
- `logoutput` - Must be stdout/stderr
- `alphanum_dash` - Alphanumeric with dashes only

Loading with validation:

```go
config, err := core.LoadConfigWithDefaults()
if err != nil {
    // Detailed validation errors with suggestions
    fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
    os.Exit(1)
}
```text

## Current Implementation Status

### Implemented

- ✅ Core runtime with module lifecycle management
- ✅ Thread-safe context with transactions
- ✅ DAG-based module registry
- ✅ Event bus pub/sub system
- ✅ Configuration system with validation
- ✅ Structured logging with slog
- ✅ Parser module (basic AST parsing)

### Planned (not yet implemented)

- ⏳ Template engine module
- ⏳ Generator module
- ⏳ Builder module
- ⏳ Migration module
- ⏳ Policy module
- ⏳ Admin module
- ⏳ CLI module
- ⏳ Plugin system (hashicorp/go-plugin)

## Development Patterns

### Adding a New Module

1. Create module file in `modules/<name>/`
2. Implement the `Module` interface
3. Declare dependencies via `DependsOn()`
4. Register in `main.go`

Example:

```go
package generator

import "github.com/kousha/gometa/core"

type Generator struct{}

func New() *Generator {
    return &Generator{}
}

func (g *Generator) Name() string {
    return "generator"
}

func (g *Generator) DependsOn() []string {
    return []string{"parser"}  // Runs after parser
}

func (g *Generator) Init(ctx *core.Context) error {
    ctx.Logger.Info("Initializing generator")
    return nil
}

func (g *Generator) Process(ctx *core.Context) error {
    // Get parsed models from context
    models, ok := ctx.Get("models")
    if !ok {
        return fmt.Errorf("models not found in context")
    }

    // Generate code
    generated := generate(models)

    // Store result
    ctx.Set("generated", generated)

    // Emit event
    ctx.EventBus.Publish("generator.complete", generated)

    return nil
}

func (g *Generator) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("Shutting down generator")
    return nil
}
```text

Register in `main.go`:

```go
runtime.Register(parser.New())
runtime.Register(generator.New())  // Automatically ordered after parser
```text

### Error Handling

- Return errors from module methods; Runtime logs them
- Use `fmt.Errorf()` with wrapping: `fmt.Errorf("failed to parse %s: %w", file, err)`
- Log informational messages via `ctx.Logger` (structured logging)
- Validation errors include suggested fixes

### Testing Strategy

- Create `*_test.go` files alongside implementation
- Use table-driven tests for multiple scenarios
- Test each lifecycle method independently
- Use `core.NewContext()` for test contexts

Example test:

```go
func TestModuleProcess(t *testing.T) {
    cfg := core.DefaultConfig()
    logger := core.NewLogger(cfg.Logging)
    ctx := core.NewContext(cfg, logger)

    module := New()

    if err := module.Init(ctx); err != nil {
        t.Fatalf("Init failed: %v", err)
    }

    if err := module.Process(ctx); err != nil {
        t.Fatalf("Process failed: %v", err)
    }
}
```text

## Import Paths

All imports use: `github.com/kousha/gometa/<package>`

Examples:

```go
import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/modules/parser"
)
```text

## Key Dependencies

Current dependencies (see `GoMeta-HTTP/go.mod`):

- **go-playground/validator/v10** - Struct validation
- **spf13/viper** - Configuration management
- **log/slog** - Structured logging (stdlib)

Planned dependencies:

- **dave/jennifer** - Go code generation
- **spf13/cobra** - CLI framework
- **hashicorp/go-plugin** - Plugin system
- **golang-migrate/migrate** - Database migrations

## Design Principles

1. **Dependency-aware execution**: Modules automatically ordered by dependencies (DAG)
2. **Event-driven communication**: Modules publish/subscribe to decouple logic
3. **Transactional updates**: Context changes are atomic with rollback support
4. **Fail-fast validation**: Configuration validated before execution starts
5. **Structured logging**: All logs use slog with structured attributes
6. **Type-safe**: Leverage Go's type system throughout
7. **Testable**: Each module independently testable

## Common Tasks

### View dependency graph

```go
runtime := core.NewRuntime(config)
runtime.Register(moduleA)
runtime.Register(moduleB)

groups, _ := runtime.registry.GetParallelGroups()
// groups[0] = modules with no dependencies
// groups[1] = modules depending only on groups[0]
```text

### Debug event flow

Events are automatically logged by EventBus. Set log level to `debug`:

```yaml
logging:
  level: "debug"
```text

### Validate configuration before deployment

```go
config, err := core.LoadConfigWithDefaults()
if err != nil {
    // Prints detailed validation errors with fixes
    log.Fatal(err)
}
```text

## Documentation Files

Reference these documents for detailed information:

- `README.md` - Project overview and goals
- `ARCHITECTURE.md` - Detailed architecture specification
- `GoMeta-HTTP/README.md` - Quick start guide
- `GoMeta-HTTP/VALIDATION.md` - Configuration validation system
- `GoMeta-HTTP/LOGGING.md` - Logging system documentation
- `DEVELOPMENT_PHASES.md` - Development roadmap
- `tasks/` - Product owner task definitions
