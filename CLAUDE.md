# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

GoMeta is a Go code generation framework that automatically generates boilerplate code (handlers, services, repositories, tests, migrations) from annotated Go struct models. The framework uses a modular, plugin-based architecture with DAG-based dependency resolution and comprehensive error handling.

**Key Metrics:**
- 91.4% test coverage across core packages
- Zero known vulnerabilities
- Production-ready quality (Phase 5 complete)

## Essential Commands

### Build and Development
```bash
# Build the GoMeta CLI binary
go build -o bin/gometa .

# Build with version info (production)
go build -ldflags="-s -w -X main.version=<version>" -o bin/gometa .

# Install dependencies
go mod tidy
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run tests with race detection
go test -race ./...

# Run specific package tests
go test ./core/...
go test ./modules/parser/...
go test ./internal/runtime/...

# Run integration tests
go test ./tests/integration/...

# Run E2E tests
go test ./tests/e2e/...
go test ./cmd/*/e2e_test.go
```

### Code Quality
```bash
# Lint with golangci-lint
golangci-lint run

# Format code
go fmt ./...

# Vet code
go vet ./...

# View documentation locally
godoc -http=:6060
# Then visit: http://localhost:6060/pkg/github.com/kousha/gometa/
```

### Using GoMeta CLI
```bash
# Initialize a new project
./bin/gometa app init <project-name> --module <module-path> --dialect sqlite

# Create application within project
./bin/gometa app create <app-name> --description "Description" --port 8080

# Manage model manifests (create models)
./bin/gometa app manifest add <ModelName>
./bin/gometa app manifest list
./bin/gometa app manifest remove <ModelName>

# Generate code from models and build
./bin/gometa build

# Generate code without building binary
./bin/gometa build --no-build

# Manage plugins
./bin/gometa plugin list
./bin/gometa plugin install <plugin-path>

# Show version
./bin/gometa --version
```

## Architecture Overview

### Core Module System

GoMeta follows a **modular pipeline architecture** where each component implements the `core.Module` interface:

```go
type Module interface {
    Name() string           // Unique module identifier
    DependsOn() []string    // Module dependencies
    Priority() int          // Execution priority
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

**Key architectural components:**
1. **Runtime** (`internal/runtime/`) - Orchestrates module execution with DAG-based dependency resolution
2. **Context** (`internal/context/`) - Thread-safe shared state carrier with transaction support
3. **Registry** (`core/registry.go`) - Module registration with circular dependency detection via topological sort
4. **Event Bus** (`internal/events/`) - Pub/sub system for inter-module communication
5. **Pipeline** (`internal/pipeline/`) - Staged execution grouping modules by priority

### Module Priority Levels

Modules execute in priority order (when no dependencies exist):
- **PriorityCritical (0)**: Infrastructure (logging, config)
- **PriorityHigh (1)**: Core business logic (parser, generator)
- **PriorityNormal (2)**: Extensions (policy, admin, CLI)
- **PriorityLow (3)**: Optional features (metrics)

### Code Generation Pipeline

```
User Models (Go structs with @gometa annotations)
    ↓
PARSER (modules/parser/)
    - Parses Go source files using go/ast
    - Extracts struct metadata
    - Processes @model, @http, @policy annotations
    ↓
TEMPLATE (modules/template/)
    - Loads template files from templates/ directory
    - Uses Go's text/template engine
    ↓
GENERATOR (modules/generator/)
    - Generates handlers, services, repositories, tests
    - Creates migrations
    ↓
SCAFFOLD (modules/scaffold/)
    - Generates main.go with Echo server setup
    - Creates route registration code
    ↓
BUILDER (modules/builder/)
    - Compiles Go binary: go build -o bin/<app-name>
```

### Key Packages

| Package | Purpose | Key Files |
|---------|---------|-----------|
| `core/` | Base module interfaces, registry, error types | `module.go`, `base_module.go`, `registry.go` |
| `internal/runtime/` | Module orchestration and execution | `runtime.go`, `executor.go` |
| `internal/context/` | Shared state with transactions | `context.go` |
| `internal/config/` | Configuration loading (YAML/JSON/TOML) | `config.go` |
| `internal/events/` | Event bus for pub/sub | `events.go` |
| `modules/parser/` | Go AST parsing and metadata extraction | `parser.go` (392KB) |
| `modules/generator/` | Code generation from templates | `generator.go` |
| `modules/scaffold/` | Project structure generation | `scaffold.go` |
| `modules/builder/` | Binary compilation | `builder.go` |
| `modules/plugin/` | Plugin system (HashiCorp go-plugin) | `manager.go`, `module.go` |

## Key Design Patterns

### 1. Module Pattern
All components implement `core.Module`. Use `BaseModule` for standard lifecycle:

```go
type MyModule struct {
    *core.BaseModule
}

func New() *MyModule {
    return &MyModule{
        BaseModule: core.NewBaseModule("mymodule").
            WithDependencies("parser").
            WithPriority(core.PriorityHigh),
    }
}

func (m *MyModule) Process(ctx *core.Context) error {
    // Implementation
    return nil
}
```

### 2. Fluent/Builder Pattern
Configuration uses method chaining:

```go
module := NewBaseModule("parser").
    WithDependencies("config").
    WithPriority(PriorityHigh).
    WithTimeout(30 * time.Second)
```

### 3. Context Pattern
Thread-safe data sharing between modules:

```go
// Store data
ctx.Set("models", parsedStructs)

// Retrieve data
models, ok := ctx.Get("models")

// Transactions
tx := ctx.BeginTransaction()
tx.Set("key", value)
if err != nil {
    tx.Rollback()
} else {
    tx.Commit()
}
```

### 4. Event Bus Pattern
Decoupled inter-module communication:

```go
// Subscribe
ctx.EventBus.Subscribe("parser.after", func(topic string, data interface{}) {
    // Handle event
})

// Publish
ctx.EventBus.Publish("parser.after", map[string]interface{}{
    "struct_count": len(structs),
})
```

### 5. Functional Options Pattern
Standard for all constructors:

```go
func NewRetryStrategy(opts ...retryOption) *RetryStrategy {
    rs := &RetryStrategy{maxAttempts: 3} // defaults
    for _, opt := range opts {
        opt(rs)
    }
    return rs
}

// Usage
retry := NewRetryStrategy(
    WithMaxAttempts(5),
    WithJitter(true),
)
```

## Error Handling Strategy

GoMeta uses **structured error types** with context chaining:

```go
// Create structured error
err := errors.NewModuleError("parser", "Process", "failed to parse", cause).
    WithContext("file", filename)

// Error wrapping (Go 1.13+)
return fmt.Errorf("operation failed: %w", err)

// Recovery patterns
retry := errors.NewRetryStrategy(
    errors.WithMaxAttempts(3),
    errors.WithInitialBackoff(100*time.Millisecond),
)
```

**Error Categories:**
- **Operational**: Transient failures (use Retry)
- **Configuration**: Invalid config (use Fallback)
- **Logical**: Business rule violations (fail fast)
- **External**: External service failures (use Circuit Breaker)
- **Internal**: Programming errors (panic recovery)

See `errors/README.md` for comprehensive error handling documentation.

## Testing Strategy

### Test Organization
- **Unit Tests**: `*_test.go` (same package) - Test individual functions
- **Integration Tests**: `tests/integration/` - Multi-module interactions
- **E2E Tests**: `tests/e2e/`, `cmd/*/e2e_test.go` - Full pipeline execution
- **Mock Helpers**: Standardized test fixtures (MockModule, MockService, etc.)

### Key Test Files
- `internal/runtime/runtime_test.go` (61KB) - Module execution, dependencies, error recovery
- `modules/parser/parser_integration_test.go` - AST parsing, annotations
- `modules/generator/e2e_test.go` - Code generation end-to-end
- `tests/integration/complete_pipeline_integration_test.go` - Full workflow

### Test Patterns
```go
// Table-driven tests (preferred)
tests := []struct {
    name    string
    input   interface{}
    want    interface{}
    wantErr bool
}{
    {"success case", validInput, expectedOutput, false},
    {"error case", invalidInput, nil, true},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        got, err := functionUnderTest(tt.input)
        if tt.wantErr {
            assert.Error(t, err)
        } else {
            assert.NoError(t, err)
            assert.Equal(t, tt.want, got)
        }
    })
}
```

## Shared Packages Architecture

### Overview

GoMeta uses a **shared packages architecture** to reduce code duplication. Runtime packages (database, logger, provider) live in `pkg/shared/` and are imported by generated projects.

**Benefits**:
- No code duplication across projects
- Smaller generated projects
- Easier maintenance (update once, affects all projects)
- Optional vendoring for customization

### Shared Packages

| Package | Path | Purpose |
|---------|------|---------|
| `database` | `github.com/kousha/gometa/pkg/shared/database` | Database connection management |
| `logger` | `github.com/kousha/gometa/pkg/shared/logger` | Structured logging |
| `provider` | `github.com/kousha/gometa/pkg/shared/provider` | Application bootstrapping, Echo server, middleware |

### Default Usage (Recommended)

Projects import shared packages directly:

```go
import (
    "github.com/kousha/gometa/pkg/shared/database"
    "github.com/kousha/gometa/pkg/shared/logger"
    "github.com/kousha/gometa/pkg/shared/provider"
)
```

### Vendoring (Optional)

Copy packages locally for customization:

```bash
# Copy shared packages to app/pkg/
gometa vendor

# Now customize app/pkg/database/, app/pkg/logger/, etc.
# Recompile to use local versions
gometa compile
```

**When to vendor**:
- Need project-specific customizations
- Production apps requiring stability
- Custom database pooling or logging formats
- Air-gapped deployments

See [SHARED_PACKAGES.md](SHARED_PACKAGES.md) for complete documentation.

## Configuration

### Project Configuration (`gometa.yaml`)
```yaml
project:
  name: "my-project"
  module: "github.com/user/project"
  root: "."

paths:
  models: "./app/pkg/model"
  generated: "./app/domain"
  templates: "./templates"
  plugins: "./plugins"

database:
  dialect: "sqlite3"  # sqlite3, postgres, mysql
  dsn: "./database/app.db"

logging:
  level: "info"    # debug, info, warn, error
  format: "text"   # text, json
  output: "stdout" # stdout, stderr

server:
  host: "0.0.0.0"
  port: 8080
```

### Environment-Specific Configs
- `gometa.dev.yaml` - Development settings
- `gometa.prod.yaml` - Production settings
- `gometa.example.yaml` - Example template

Use `GOMETA_ENV=prod` to load specific config.

## Plugin System

Located in `modules/plugin/` - production-ready extensibility:

**Key Features:**
- Process isolation (separate process per plugin)
- RPC communication (HashiCorp go-plugin)
- Hot reload support
- Health monitoring with crash detection
- Resource limiting (memory, CPU)
- Security sandboxing

**Plugin Interface:**
```go
type Plugin interface {
    Name() string
    Version() string
    Execute(ctx context.Context, input interface{}) (interface{}, error)
}
```

See `plugins/README.md` and `modules/plugin/README.md` for plugin development.

## Common Development Tasks

### Adding a New Module

1. Create module file:
```go
// modules/mymodule/mymodule.go
package mymodule

import "github.com/kousha/gometa/core"

type MyModule struct {
    *core.BaseModule
}

func New() *MyModule {
    return &MyModule{
        BaseModule: core.NewBaseModule("mymodule").
            WithDependencies("parser"). // Depends on parser
            WithPriority(core.PriorityNormal),
    }
}

func (m *MyModule) Process(ctx *core.Context) error {
    ctx.Logger.Info("Processing", "module", m.Name())

    // Get data from context
    data, ok := ctx.Get("key")
    if !ok {
        return fmt.Errorf("required data not found")
    }

    // Process...

    // Store results
    ctx.Set("result", result)

    return nil
}
```

2. Register in runtime:
```go
// cmd/compile.go
rt.RegisterModule(mymodule.New())
```

3. Add tests:
```go
// modules/mymodule/mymodule_test.go
func TestMyModule_Process(t *testing.T) {
    ctx := core.NewContext()
    ctx.Set("key", "value")

    module := New()
    err := module.Process(ctx)

    assert.NoError(t, err)
    result, ok := ctx.Get("result")
    assert.True(t, ok)
    // assertions...
}
```

### Modifying Code Generation

1. **Add Template**: Create template in appropriate directory
2. **Update Generator**: Modify `modules/generator/generator.go` to include template
3. **Test**: Add test case in `modules/generator/generator_test.go`
4. **Integration Test**: Update `tests/integration/` if needed

### Debugging

```bash
# Enable verbose logging
go build -o bin/gometa .
./bin/gometa compile --verbose

# Run with debug logging
GOMETA_LOG_LEVEL=debug ./bin/gometa compile

# Profile execution
go build -o bin/gometa .
./bin/gometa compile --profile

# Trace module execution
GOMETA_TRACE=1 ./bin/gometa compile
```

## Code Style Guidelines

### From .github/copilot-instructions.md

**Critical Rules:**
1. **Explicit Pattern Naming**: When documenting architectural patterns, use clear headings (e.g., `### Strategy Pattern`)
2. **Error Handling**: Always check errors, use `%w` for wrapping
3. **Context Usage**: Context always as first parameter (except receivers)
4. **Interface Design**: Small interfaces (1-3 methods), compose for complexity
5. **No Globals**: Pass dependencies through constructors
6. **No Panics**: Return errors, let caller decide (except in init/must functions)
7. **Thread Safety**: Protect shared state with mutexes or use atomics

**Function Naming:**
- Descriptive: `resolveModuleDependencies` not `resolve`
- Booleans: `isInitialized`, `hasRetried`, `canProcess`
- Context last in parameters (except for methods)

**Comments:**
- Document WHY, not WHAT
- Package-level doc.go for each major package
- Exported functions must have godoc comments

### Testing Requirements
- Table-driven tests for multiple cases
- Error path testing (100% coverage required)
- Mock dependencies, not concrete implementations
- Use `testify/assert` for assertions

## Related Documentation

### Architecture & Design
- [ARCHITECTURE.md](ARCHITECTURE.md) - Comprehensive system architecture
- [README.md](README.md) - Project overview with 64-line frontmatter
- [QUICK_START.md](QUICK_START.md) - Complete tutorial (850 lines)
- [SHARED_PACKAGES.md](SHARED_PACKAGES.md) - Shared packages architecture and vendor command

### Implementation Details
- [core/doc.go](core/doc.go) - Core package documentation
- [errors/README.md](errors/README.md) - Error handling system (12 error types)
- [modules/parser/doc.go](modules/parser/doc.go) - Parser module API
- [modules/generator/doc.go](modules/generator/doc.go) - Generator module API
- [modules/plugin/README.md](modules/plugin/README.md) - Plugin system guide
- [internal/dag/README.md](internal/dag/README.md) - DAG dependency resolution

### Testing & Quality
- [TESTING_SUMMARY.md](TESTING_SUMMARY.md) - Test suite overview (91.4% coverage)
- [errors/TESTING.md](errors/TESTING.md) - Error handling test strategy
- [tests/integration/README.md](tests/integration/README.md) - Integration test guide
- [tests/e2e/README.md](tests/e2e/README.md) - E2E test documentation

### Configuration & Operations
- [internal/config/README.md](internal/config/README.md) - Configuration system
- [LOGGING.md](LOGGING.md) - Logging standards and usage
- [internal/observability/PROMETHEUS_EXPORT.md](internal/observability/PROMETHEUS_EXPORT.md) - Metrics

### Project Management
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contribution guidelines (21KB)
- [CHANGELOG.md](CHANGELOG.md) - Version history
- [reports/](reports/) - Development progress reports

## Important Notes for AI Systems

### Context Priority
The following files have **high AI context priority** (should be loaded first):
1. This file (CLAUDE.md)
2. README.md (comprehensive frontmatter with ai_hints)
3. ARCHITECTURE.md (system design)
4. .github/copilot-instructions.md (coding standards)
5. core/doc.go, errors/doc.go (package overviews)

### Framework Understanding
- GoMeta uses **Go 1.24.0** with toolchain go1.24.9
- Main web framework: **Echo v4** (labstack/echo/v4)
- Plugin system: **HashiCorp go-plugin v1.7.0**
- Configuration: **Viper v1.21.0** (spf13/viper)
- Validation: **go-playground/validator v10.28.0**

### Common Queries (from README.md ai_hints)
- "How do I configure GoMeta?" → See gometa.yaml and internal/config/README.md
- "How do I add a new module?" → See "Adding a New Module" section above
- "What is the testing strategy?" → See "Testing Strategy" section
- "How does dependency resolution work?" → See internal/dag/README.md

### Quality Standards
- Completeness: 95%
- Test coverage: 91.4% (target: >90%)
- Zero vulnerabilities (verified)
- Production-ready (Phase 5 complete)
- Last reviewed: 2025-10-30, Score: 9.5/10
