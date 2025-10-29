# Getting Started with GoMeta Development

## Quick Reference for Developers

This guide helps you start contributing to GoMeta immediately.

## Prerequisites

- **Go**: 1.23 or higher (upgraded from 1.22)
- **Git**: For version control
- **IDE**: GoLand, VS Code, or your preferred editor
- **Tools**: goimports, golangci-lint (optional but recommended)

## Initial Setup

### 1. Clone and Install

```bash
# Navigate to project
cd /Users/kousha/Sites/Local/GoMeta

# Verify Go version
go version  # Should show 1.23 or higher

# Download dependencies
go mod download

# Verify installation
go build -o bin/gometa
./bin/gometa
```

### 2. Install Development Tools

```bash
# Code formatting
go install golang.org/x/tools/cmd/goimports@latest

# Linting
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Testing tools
go install github.com/stretchr/testify@latest
```

### 3. Verify Setup

```bash
# Run tests (should pass)
go test ./...

# Run linter (may have warnings - that's ok for now)
golangci-lint run

# Build project
go build -o bin/gometa
```

## Current Status

**Phase**: Phase 1 - Core Foundation (Week 1)
**Focus**: Enhanced core components
**Next Milestone**: Complete enhanced Context, Registry, and Config

## What to Work On

### Priority 1: Enhanced Context System 🔥
**File**: `core/context.go`

**Current State**: Basic implementation with sync.Map for thread-safe data storage

**Needed Enhancements**:
1. **Versioned Data Storage**
   ```go
   type VersionedData struct {
       Value     interface{}
       Version   int
       Timestamp time.Time
       Source    string // Module that set this
   }
   ```

2. **Transaction Support**
   ```go
   type Transaction struct {
       changes map[string]interface{}
       parent  *Context
   }

   func (c *Context) BeginTransaction() *Transaction
   func (t *Transaction) Commit() error
   func (t *Transaction) Rollback() error
   ```

3. **Event System**
   ```go
   func (c *Context) Publish(event string, data interface{})
   func (c *Context) Subscribe(event string, handler func(interface{}))
   ```

**Example Usage**:
```go
// Version tracking
ctx.Set("models", parsedModels)
version := ctx.GetVersion("models")

// Transactions
txn := ctx.BeginTransaction()
txn.Set("field1", value1)
txn.Set("field2", value2)
txn.Commit() // Atomic update

// Events
ctx.Subscribe("models.parsed", func(data interface{}) {
    models := data.([]Model)
    // Process models
})
ctx.Publish("models.parsed", models)
```

**Testing**: Create `core/context_test.go` with:
- Concurrent access tests (race detector)
- Transaction rollback tests
- Event pub/sub tests
- Version tracking tests

### Priority 2: Advanced Registry 🔥
**File**: `core/registry.go`

**Current State**: Basic registration with execution order tracking

**Needed Enhancements**:
1. **Dependency Resolution**
   ```go
   type ModuleDependencies struct {
       Name         string
       DependsOn    []string
       OptionalDeps []string
   }

   func (r *Registry) ResolveDependencies() ([]Module, error)
   ```

2. **Circular Dependency Detection**
   ```go
   func (r *Registry) detectCircularDeps() error {
       // Use DFS to detect cycles in dependency graph
   }
   ```

3. **Module States**
   ```go
   type ModuleState int
   const (
       StateIdle ModuleState = iota
       StateLoading
       StateActive
       StateError
   )
   ```

**Example DAG Resolution**:
```
Parser → Validator → Generator → Builder
         ↓            ↓
      Policy ──────→ Admin
```

**Testing**: Create `core/registry_test.go` with:
- Dependency resolution tests
- Circular dependency detection tests
- Module state transition tests
- Error handling tests

### Priority 3: Configuration with Viper 🔥
**File**: `core/config.go`

**Current State**: Simple struct with hardcoded defaults

**Needed Enhancements**:
1. **Viper Integration**
   ```go
   import "github.com/spf13/viper"

   func LoadConfig() (*Config, error) {
       viper.SetConfigName("gometa")
       viper.SetConfigType("yaml")
       viper.AddConfigPath(".")
       viper.AddConfigPath("$HOME/.gometa")

       if err := viper.ReadInConfig(); err != nil {
           return nil, err
       }

       var config Config
       if err := viper.Unmarshal(&config); err != nil {
           return nil, err
       }

       return &config, nil
   }
   ```

2. **Environment Overrides**
   ```go
   viper.SetEnvPrefix("GOMETA")
   viper.AutomaticEnv()
   // GOMETA_VERBOSE=true overrides config
   ```

3. **Configuration Validation**
   ```go
   import "github.com/go-playground/validator/v10"

   type Config struct {
       ProjectRoot  string `validate:"required,dirpath"`
       ModelDir     string `validate:"required"`
       GeneratedDir string `validate:"required"`
       Verbose      bool
   }

   func (c *Config) Validate() error {
       validate := validator.New()
       return validate.Struct(c)
   }
   ```

**Example Configuration File** (`gometa.yaml`):
```yaml
version: "1.0"

project:
  name: "myapp"
  module: "github.com/user/myapp"
  root: "."

directories:
  models: "./app"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"

modules:
  parser:
    enabled: true
    paths:
      - "./app/**/*.go"
    exclude:
      - "**/*_test.go"

  generator:
    enabled: true
    output: "./generated"

  builder:
    enabled: true
    command: "go build"

logging:
  level: "info"  # debug, info, warn, error
  format: "json"  # json, text

plugins:
  enabled: true
  directory: "./plugins"
```

**Testing**: Create `core/config_test.go` with:
- Config loading tests
- Environment override tests
- Validation tests
- Default value tests

## Development Workflow

### 1. Pick a Task
```bash
# Check current phase tasks in DEVELOPMENT_PHASES.md
cat DEVELOPMENT_PHASES.md | grep "Week 1"
```

### 2. Create a Branch (Optional)
```bash
git checkout -b feature/enhanced-context
```

### 3. Write Tests First (TDD)
```bash
# Create test file
touch core/context_test.go

# Write failing tests
# Run tests to see them fail
go test ./core -v
```

### 4. Implement Feature
```bash
# Implement in source file
# Run tests to see them pass
go test ./core -v

# Format code
goimports -w .
```

### 5. Verify Quality
```bash
# Run all tests
go test ./...

# Check for race conditions
go test -race ./...

# Run linter
golangci-lint run

# Check coverage
go test -cover ./...
```

### 6. Commit Changes
```bash
git add .
git commit -m "feat(core): add transaction support to Context"
```

## Code Style Guidelines

### Naming Conventions
- **Types**: PascalCase (e.g., `ModuleRegistry`)
- **Functions**: camelCase for private, PascalCase for public
- **Constants**: UPPER_SNAKE_CASE for exported, camelCase for private
- **Interfaces**: Usually noun or adjective (e.g., `Module`, `Validator`)

### Documentation
Every exported symbol must have a godoc comment:

```go
// Context holds shared state between all modules.
// It provides thread-safe access to data with versioning and transactions.
type Context struct {
    // ...
}

// Set stores a value in the context with version tracking.
// If a transaction is active, the change is staged until commit.
func (c *Context) Set(key string, value interface{}) {
    // ...
}
```

### Error Handling
Always wrap errors with context:

```go
if err != nil {
    return fmt.Errorf("failed to load config: %w", err)
}
```

### Testing Patterns
Use table-driven tests:

```go
func TestContext_Set(t *testing.T) {
    tests := []struct {
        name    string
        key     string
        value   interface{}
        wantErr bool
    }{
        {"basic set", "key1", "value1", false},
        {"empty key", "", "value", true},
        // ...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ctx := NewContext(nil, nil)
            ctx.Set(tt.key, tt.value)
            // assertions
        })
    }
}
```

## Common Commands

### Development
```bash
# Run tests
go test ./...

# Run specific test
go test ./core -run TestContext_Set

# Run with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run with race detector
go test -race ./...

# Benchmark
go test -bench=. ./...
```

### Code Quality
```bash
# Format code
gofmt -w .
goimports -w .

# Lint
golangci-lint run

# Vet
go vet ./...

# Static analysis
staticcheck ./...
```

### Building
```bash
# Build main binary
go build -o bin/gometa

# Build with flags
go build -ldflags="-s -w" -o bin/gometa

# Cross-compile
GOOS=linux GOARCH=amd64 go build -o bin/gometa-linux
```

## Debugging Tips

### 1. Enable Verbose Logging
```go
ctx.Config.Verbose = true
ctx.Logger.SetLevel(slog.LevelDebug)
```

### 2. Use Delve Debugger
```bash
# Install
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug tests
dlv test ./core

# Debug binary
dlv debug
```

### 3. Print Context State
```go
// Add helper method
func (c *Context) Debug() {
    c.mu.RLock()
    defer c.mu.RUnlock()
    for k, v := range c.Data {
        c.Logger.Debug("context", "key", k, "value", v)
    }
}
```

## Project-Specific Patterns

### 1. Module Implementation Template
```go
package mymodule

import "github.com/kousha/gometa/core"

type MyModule struct {
    // module-specific fields
}

func New() *MyModule {
    return &MyModule{}
}

func (m *MyModule) Name() string {
    return "mymodule"
}

func (m *MyModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("initializing", "module", m.Name())
    // initialization logic
    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    ctx.Logger.Info("processing", "module", m.Name())
    // main logic
    return nil
}

func (m *MyModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("shutting down", "module", m.Name())
    // cleanup logic
    return nil
}
```

### 2. Error Creation Pattern
```go
// core/errors.go
type Error struct {
    Code    string
    Message string
    Module  string
    Cause   error
}

func NewError(code, module, message string, cause error) *Error {
    return &Error{
        Code:    code,
        Message: message,
        Module:  module,
        Cause:   cause,
    }
}

// Usage
return NewError("CTX001", "context", "failed to set value", err)
```

### 3. Context Access Pattern
```go
// Always check if key exists
if models, ok := ctx.Get("models"); ok {
    // use models
} else {
    return errors.New("models not found in context")
}

// Or use MustGet for required values
models := ctx.MustGet("models").([]Model)
```

## Resources

### Documentation
- [ARCHITECTURE.md](./ARCHITECTURE.md) - System architecture
- [TECHNOLOGY_STACK.md](./TECHNOLOGY_STACK.md) - Libraries and tools
- [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md) - Implementation roadmap
- [PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md) - Project overview

### External References
- [Go AST Primer](https://eli.thegreenplace.net/2021/rewriting-go-source-code-with-ast-tooling/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Cobra Documentation](https://cobra.dev)
- [Viper Documentation](https://github.com/spf13/viper)

## Getting Help

### Questions?
1. Check existing documentation
2. Search GitHub issues
3. Ask in team chat/discussions
4. Create an issue with detailed context

### Found a Bug?
1. Check if it's already reported
2. Create minimal reproduction
3. Include Go version, OS, and error messages
4. Submit GitHub issue

## Next Milestones

### This Week (Week 1)
- [ ] Enhanced Context with versioning, transactions, events
- [ ] Advanced Registry with dependency resolution
- [ ] Viper-based configuration system

### Next Week (Week 2)
- [ ] Error handling system
- [ ] Structured logging with slog
- [ ] Comprehensive tests for core
- [ ] Documentation for all APIs

### Weeks 3-4 (Phase 2)
- [ ] Parser module
- [ ] Template engine
- [ ] Generator module

## Success Checklist

Before considering Phase 1 complete:

- [ ] Context supports versioning
- [ ] Context has working transactions
- [ ] Context pub/sub events working
- [ ] Registry resolves dependencies correctly
- [ ] Registry detects circular dependencies
- [ ] Config loaded from YAML with Viper
- [ ] Environment variables override config
- [ ] Config validation with go-playground/validator
- [ ] Error handling system in place
- [ ] Structured logging throughout
- [ ] 80%+ test coverage on core
- [ ] No race conditions (go test -race passes)
- [ ] All tests passing
- [ ] Documentation complete
- [ ] Code passes golangci-lint

---

**Ready to code?** Start with enhancing `core/context.go`!

**Need help?** Check [ARCHITECTURE.md](./ARCHITECTURE.md) for design decisions.

**Want the big picture?** Read [PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md).
