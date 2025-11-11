# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**GoMeta** is a Go code generation framework with a modular, extensible architecture. It uses DAG-based dependency resolution to manage module execution order, implements comprehensive error handling with recovery strategies, and achieves 91.4% test coverage with production-ready quality standards.

### Core Concepts

1. **Modular Architecture**: The system is built around the `Module` interface with lifecycle methods (Init, Process, Shutdown)
2. **DAG Dependency Resolution**: Modules declare dependencies, and the Registry resolves execution order using topological sorting
3. **Pipeline Execution**: Multi-stage pipeline with coordinator for orchestrated module execution
4. **Error Recovery**: Structured error types with recovery strategies (retry, fallback, circuit breaker)
5. **Event-Driven Communication**: EventBus for inter-module communication with pub/sub pattern
6. **Plugin System**: RPC-based plugins using hashicorp/go-plugin with hot-reload capability

## Development Commands

### Building and Running

```bash
# Build the main binary
go build -o bin/gometa .

# Run with default configuration
./bin/gometa

# Run with custom config file
./bin/gometa --config gometa.dev.yaml

# Initialize a new project
./bin/gometa init

# Compile/generate code
./bin/gometa compile
```

### Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with race detection
go test -race ./...

# Run integration tests (tagged)
go test -tags=integration ./tests/integration/...

# Run e2e tests (tagged, slower)
go test -tags=e2e ./e2e/...
go test -tags=e2e ./tests/e2e/...

# Run a specific test
go test -run TestRegistryCircularDependency ./core

# Run a specific package's tests
go test ./modules/parser/...

# Run tests with verbose output
go test -v ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Linting and Code Quality

```bash
# Run golangci-lint (configured in .golangci.yml)
golangci-lint run

# Format code
go fmt ./...
# Or format and verify all Go files
find . -name "*.go" -not -path "*/testdata/*" -not -path "*/vendor/*" -print0 | xargs -0 gofmt -l

# Run go vet
go vet ./...

# Run staticcheck
go install honnef.co/go/tools/cmd/staticcheck@latest
staticcheck ./...

# Run vulnerability scan
go install golang.org/x/vuln/cmd/govulncheck@v1.0.4
govulncheck -scan=symbol ./...

# Check for go mod issues
go mod tidy
go mod verify
```

### Plugin Development

```bash
# Build example plugins
cd examples/plugins/logger
make

cd examples/plugins/validator
make

cd examples/plugins/generator
make
```

### CI/CD and Git Workflow

```bash
# Install git hooks (pre-push hook runs tests and checks)
.githooks/install.sh

# Manual pre-push checks (what the hook runs)
go test -short ./...
go vet ./...

# The CI/CD pipeline (.github/workflows/test.yml) runs on push/PR:
# 1. Code formatting check
# 2. go vet
# 3. staticcheck
# 4. Build all packages
# 5. Vulnerability scan
# 6. Unit tests with race detection
# 7. Integration tests
# 8. E2E tests
# 9. Coverage reporting

# Release process (.github/workflows/release.yml):
# Triggered by pushing a tag (e.g., v1.0.0)
git tag v1.0.0
git push origin v1.0.0
# This will:
# - Build binaries for 6 platforms (linux/darwin/windows, amd64/arm64)
# - Build and push Docker images
# - Create GitHub release with changelog
```

## Architecture

### Package Structure

```
.
├── core/                  # Core framework (Module interface, Registry, Context)
│   ├── module.go         # Module interface definition with lifecycle methods
│   ├── registry.go       # Module registry with DAG dependency resolution
│   ├── base_module.go    # BaseModule helper for embedding in modules
│   ├── base_config.go    # BaseConfig for configuration management
│   ├── errors.go         # Core error types
│   └── events.go         # Event types for pub/sub
├── internal/             # Internal packages (not for external use)
│   ├── context/         # Context implementation with transaction support
│   ├── dag/             # DAG algorithm for dependency resolution
│   ├── events/          # EventBus implementation
│   ├── pipeline/        # Pipeline and stage management
│   ├── config/          # Configuration loading with Viper
│   ├── logger/          # Structured logging adapter
│   ├── observability/   # Metrics, tracing, Prometheus integration
│   └── runtime/         # Runtime executor
├── modules/             # Feature modules
│   ├── parser/         # Go AST parser, annotation extraction, metadata
│   ├── generator/      # Template-based code generation
│   ├── builder/        # Build system with validation
│   ├── compiler/       # Compilation and dependency management
│   ├── template/       # Template engine with custom functions
│   ├── migration/      # Database migration generation
│   ├── policy/         # RBAC policy generation
│   ├── admin/          # Admin interface generation
│   ├── cli/            # CLI command generation
│   └── plugin/         # Plugin system (manager, lifecycle, RPC)
├── plugins/            # Plugin interfaces and manager
│   ├── manager/        # Plugin manager with lifecycle
│   ├── events/         # Plugin event system
│   ├── reload/         # Hot reload functionality
│   └── testing/        # Plugin testing framework
├── errors/             # Error handling and recovery
│   ├── errors.go       # Structured error types
│   ├── recovery.go     # Recovery strategies
│   ├── sampling.go     # Error sampling for high-frequency errors
│   └── observability_integration.go  # Integration with metrics
├── cmd/                # CLI commands
│   ├── root.go         # Root command
│   ├── init.go         # Init command
│   ├── compile.go      # Compile command
│   ├── make.go         # Make command
│   ├── reviewer/       # Code review tool
│   └── testgen/        # Test generation tool
├── tests/              # Test suites
│   ├── integration/    # Integration tests
│   └── e2e/           # End-to-end tests
├── e2e/               # E2E test framework
├── examples/          # Example implementations
│   └── plugins/       # Example plugins
├── pkg/               # Public utility packages
│   ├── utils/         # Utility functions
│   └── validator/     # Validation helpers
└── sdk/               # Plugin SDK
```

### Key Interfaces and Types

**Module Interface** (`core/module.go`):
```go
type Module interface {
    Name() string
    DependsOn() []string     // Returns dependencies
    Priority() int           // Execution priority
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

**Context** (`internal/context/context.go`):
- Thread-safe key-value store for passing data between modules
- Transaction support for atomic operations
- Set/Get/Delete operations with type safety

**Registry** (`core/registry.go`):
- Manages module registration with dependency validation
- Uses DAG for topological sorting
- Provides `GetExecutionOrder()` and `GetParallelGroups()`

**Pipeline** (`internal/pipeline/pipeline.go`):
- Multi-stage execution with coordinator
- Built-in metrics collection
- Error handling and recovery

**EventBus** (`internal/events/eventbus.go`):
- Publish/subscribe messaging
- Async event delivery
- Pattern-based subscriptions

### Module Development Pattern

When creating a new module:

1. **Embed BaseModule** for default implementations:
```go
type MyModule struct {
    *core.BaseModule
    // module-specific fields
}

func NewMyModule() *MyModule {
    m := &MyModule{
        BaseModule: core.NewBaseModule("mymodule"),
    }
    m.BaseModule.SetDependencies("parser", "config")
    m.BaseModule.SetPriority(core.PriorityNormal)
    return m
}
```

2. **Implement lifecycle methods**:
```go
func (m *MyModule) Init(ctx *core.Context) error {
    // Initialize resources, validate config
    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    // Main processing logic
    return nil
}

func (m *MyModule) Shutdown(ctx *core.Context) error {
    // Cleanup resources
    return nil
}
```

3. **Use context for data passing**:
```go
// Store data
ctx.Set("parsed_metadata", metadata)

// Retrieve data
if data, exists := ctx.Get("parsed_metadata"); exists {
    metadata := data.(MetadataType)
}
```

4. **Publish events**:
```go
if eventBus, exists := ctx.Get("eventbus"); exists {
    eb := eventBus.(*events.EventBus)
    eb.Publish(ctx, "module.completed", result)
}
```

### Error Handling Pattern

Use structured errors from the `errors` package:

```go
import "github.com/kousha/gometa/errors"

// Create structured error
err := errors.NewModuleError(
    "parser",
    "failed to parse file",
    originalErr,
)

// Add context
err = errors.WithContext(err, map[string]interface{}{
    "file": filename,
    "line": lineNumber,
})

// Use recovery strategies
retry := errors.NewRetryStrategy(
    errors.WithMaxAttempts(3),
    errors.WithExponentialBackoff(100*time.Millisecond),
)
err = retry.Recover(func() error {
    return riskyOperation()
})
```

### Configuration Pattern

Modules should use `BaseConfig` from `core/base_config.go`:

```go
type MyModuleConfig struct {
    *core.BaseConfig
    CustomField string `yaml:"custom_field" validate:"required"`
}

func (c *MyModuleConfig) Validate() error {
    if err := c.BaseConfig.Validate(); err != nil {
        return err
    }
    // Custom validation
    return nil
}
```

### Testing Patterns

**Unit Tests**: Table-driven tests with subtests
```go
func TestMyFunction(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        {name: "valid input", input: "test", want: "TEST"},
        {name: "empty input", input: "", wantErr: true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := MyFunction(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
            }
            if got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
```

**Integration Tests**: Tagged with `//go:build integration`
```go
//go:build integration

package integration

func TestModuleIntegration(t *testing.T) {
    // Integration test code
}
```

**E2E Tests**: Use the framework in `e2e/framework.go`
```go
//go:build e2e

package e2e

func TestFullPipeline(t *testing.T) {
    project := CreateTestProject(t, ProjectOptions{
        ModelFile: "simple_user.go",
    })
    defer project.Cleanup()

    result := project.Execute(t, ExecuteOptions{})
    if result.ExitCode != 0 {
        t.Fatalf("execution failed: %v", result.Stderr)
    }
}
```

## Important Design Principles

1. **Dependency Direction**: Lower-level packages (core, errors) should not import higher-level packages (modules)

2. **Interface-Based Design**: Accept interfaces, return concrete types

3. **Error Wrapping**: Always use `fmt.Errorf("context: %w", err)` to preserve error chains

4. **Context Propagation**: Pass `*core.Context` through the system, not `context.Context` (though Context embeds it)

5. **Thread Safety**: Registry and Context are thread-safe; ensure your modules are too if accessed concurrently

6. **Priority System**: Use constants from `core/module.go`:
   - `PriorityCritical (0)`: Infrastructure (logging, config)
   - `PriorityHigh (1)`: Core business logic (parser, generator)
   - `PriorityNormal (2)`: Extensions (policy, admin, CLI)
   - `PriorityLow (3)`: Optional features (metrics, profiling)

7. **Plugin Isolation**: Plugins run in separate processes via RPC for safety and hot-reload

## Configuration

Configuration is loaded from `gometa.yaml` (or file specified with `--config`). See `gometa.example.yaml` for structure:

- `project`: Name, module path, root directory
- `paths`: Models, generated, templates, plugins directories
- `modules`: Per-module configuration (enabled, config)
- `logging`: Level (debug/info/warn/error), format (text/json)
- `plugins`: Enable plugin system, autoload

Environment variables with `GOMETA_` prefix override config values.

**Configuration files available:**
- `gometa.example.yaml` - Example configuration with all options documented
- `gometa.dev.yaml` - Development environment configuration
- `gometa.prod.yaml` - Production environment configuration

**Configuration validation:**
The framework includes comprehensive validation that checks:
- Required fields and enum values
- Directory existence and permissions
- Business rules (e.g., generated directory cannot equal models directory)
- Provides detailed error messages with suggested fixes

## Observability

The framework includes built-in observability:

- **Metrics**: Prometheus metrics via `/metrics` endpoint (see `internal/observability/`)
- **Logging**: Structured logging with correlation IDs
- **Tracing**: Distributed tracing support (experimental)
- **Dashboards**: Grafana dashboards in `dashboards/`

## Common Issues and Solutions

1. **Circular Dependency Error**: Check module dependencies in `DependsOn()`. The DAG resolver will detect cycles.

2. **Module Not Found**: Ensure the module is registered before modules that depend on it.

3. **Context Data Missing**: Verify the module that sets the data runs before the one that reads it (check execution order).

4. **Plugin Communication Failure**: Check that plugin binary is built and executable, and RPC configuration is correct.

5. **Test Coverage Issues**: Some generated test files may have compilation errors. These are in `modules/generator/generated/` and are test fixtures, not production code.

6. **Linter Configuration**: The project uses `.golangci.yml` with specific exclusions for test files and generated code. If you encounter linter errors in test files or testdata directories, this is expected and can be ignored.

## Code Style

Follow the guidelines in `.github/copilot-instructions.md`:

- Use idiomatic Go (effective Go, Go proverbs)
- Functional options pattern for configuration
- Strategy pattern for pluggable behavior
- Table-driven tests with subtests
- Clear, descriptive names (avoid abbreviations)
- Document all exported functions/types
- Error messages should be actionable

## References

- **README.md**: Project overview, API documentation structure
- **.github/copilot-instructions.md**: Comprehensive coding standards, patterns, anti-patterns, review guidelines
- **.golangci.yml**: Linter configuration with enabled checks and exclusions
- **.github/workflows/test.yml**: Complete CI/CD test pipeline
- **.github/workflows/release.yml**: Release automation and binary builds
- **.githooks/**: Git hooks for pre-push validation
- **errors/README.md**: Error handling system details
- **modules/*/README.md**: Module-specific documentation
- **plugins/README.md**: Plugin development guide

## Key Dependencies

The project uses Go 1.24.0 with the following key dependencies:
- **Configuration**: spf13/viper (v1.21.0), go-playground/validator (v10.28.0)
- **CLI**: spf13/cobra (v1.10.1)
- **Plugins**: hashicorp/go-plugin (v1.7.0)
- **Observability**: prometheus/client_golang (v1.23.2)
- **Testing**: stretchr/testify (v1.11.1)
- **Database**: mattn/go-sqlite3 (v1.14.32) for testing
- **RPC**: google.golang.org/grpc (v1.76.0), google.golang.org/protobuf (v1.36.10)

All dependencies are tracked in `go.mod` and `go.sum`.
