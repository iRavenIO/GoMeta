# Claude Agents & Workflows for GoMeta

This document defines specialized Claude agents and workflows for developing, testing, and maintaining the GoMeta framework.

## Table of Contents
- [Specialized Agents](#specialized-agents)
- [Development Workflows](#development-workflows)
- [Testing Workflows](#testing-workflows)
- [Maintenance Workflows](#maintenance-workflows)
- [Quick Reference](#quick-reference)

---

## Specialized Agents

### 1. Module Development Agent (`gometa-module`)

**Purpose**: Create and modify GoMeta modules following the framework's patterns.

**Capabilities**:
- Implement core.Module interface correctly
- Set up proper dependencies using DAG resolution
- Configure module priority levels
- Create BaseModule implementations
- Add proper event bus integration
- Implement context transactions

**Key Commands**:
```bash
# Explore existing modules for patterns
Task subagent_type=Explore prompt="Find all modules implementing core.Module interface and their dependency patterns in modules/"

# Create new module following patterns
Task subagent_type=general-purpose prompt="Create a new GoMeta module named 'validator' that depends on 'parser' module, implements core.Module interface with BaseModule, uses PriorityHigh, and validates parsed structs for @gometa annotations"
```

**Module Creation Template**:
```go
// modules/mymodule/mymodule.go
package mymodule

import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/context"
)

type MyModule struct {
    *core.BaseModule
    // Add fields
}

func New() *MyModule {
    return &MyModule{
        BaseModule: core.NewBaseModule("mymodule").
            WithDependencies("parser", "config").
            WithPriority(core.PriorityNormal).
            WithTimeout(30 * time.Second),
    }
}

func (m *MyModule) Process(ctx *context.Context) error {
    ctx.Logger.Info("Processing", "module", m.Name())

    // Get dependencies data
    models, ok := ctx.Get("parsed_models")
    if !ok {
        return errors.NewModuleError(m.Name(), "Process",
            "required models not found", nil)
    }

    // Process...

    // Store results
    ctx.Set("mymodule_results", results)

    // Publish event
    ctx.EventBus.Publish("mymodule.completed", results)

    return nil
}
```

---

### 2. Parser Specialist Agent (`gometa-parser`)

**Purpose**: Handle Go AST parsing, struct metadata extraction, and annotation processing.

**Capabilities**:
- Parse Go source files using go/ast
- Extract struct metadata and annotations
- Process @gometa, @model, @http, @policy tags
- Handle complex struct relationships
- Generate metadata structures

**Key Commands**:
```bash
# Analyze existing parser implementation
Read modules/parser/parser.go

# Find annotation processing patterns
Grep pattern="@gometa|@model|@http|@policy" path="modules/parser"

# Extend parser for new annotations
Task subagent_type=general-purpose prompt="Add support for @cache annotation in parser module that extracts caching configuration from struct tags"
```

---

### 3. Template Engine Agent (`gometa-template`)

**Purpose**: Work with GoMeta's template system and custom functions.

**Capabilities**:
- Create and modify templates in templates/ directory
- Implement custom template functions
- Handle template inheritance and composition
- Work with builtin functions (toCamelCase, toSnakeCase, etc.)
- Debug template rendering issues

**Key Commands**:
```bash
# List all templates
Glob pattern="templates/**/*.tmpl"

# Find template function implementations
Read modules/template/functions.go

# Create new template with proper structure
Task subagent_type=general-purpose prompt="Create a new GraphQL resolver template that uses GoMeta's template functions and follows existing patterns in templates/"
```

---

### 4. Generator Agent (`gometa-generator`)

**Purpose**: Generate code from templates and metadata.

**Capabilities**:
- Generate handlers, services, repositories
- Create test files with proper coverage
- Generate migrations with rollback
- Handle multi-file generation
- Implement atomic file operations

**Key Commands**:
```bash
# Understand generation pipeline
Read modules/generator/generator.go

# Add new generator type
Task subagent_type=general-purpose prompt="Add a new generator for creating gRPC service definitions from GoMeta models with proper protobuf generation"
```

---

### 5. Testing Specialist Agent (`gometa-test`)

**Purpose**: Create and maintain comprehensive tests.

**Capabilities**:
- Write table-driven tests
- Create integration tests
- Implement E2E test scenarios
- Use mock helpers (MockModule, MockContext)
- Achieve >90% coverage
- Handle error path testing

**Key Commands**:
```bash
# Run tests with coverage
Bash command="go test -cover ./..."

# Create comprehensive module test
Task subagent_type=general-purpose prompt="Create comprehensive unit tests for the validator module with table-driven tests, error cases, and mock dependencies achieving >90% coverage"

# Run integration tests
Bash command="go test ./tests/integration/..."
```

**Test Template**:
```go
func TestModule_Process(t *testing.T) {
    tests := []struct {
        name    string
        setup   func(*context.Context)
        want    interface{}
        wantErr bool
        errMsg  string
    }{
        {
            name: "successful processing",
            setup: func(ctx *context.Context) {
                ctx.Set("input", validData)
            },
            want:    expectedOutput,
            wantErr: false,
        },
        {
            name: "missing required data",
            setup: func(ctx *context.Context) {
                // No setup
            },
            wantErr: true,
            errMsg:  "required data not found",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ctx := context.NewContext()
            tt.setup(ctx)

            module := New()
            err := module.Process(ctx)

            if tt.wantErr {
                assert.Error(t, err)
                if tt.errMsg != "" {
                    assert.Contains(t, err.Error(), tt.errMsg)
                }
            } else {
                assert.NoError(t, err)
                got, _ := ctx.Get("result")
                assert.Equal(t, tt.want, got)
            }
        })
    }
}
```

---

### 6. Plugin Developer Agent (`gometa-plugin`)

**Purpose**: Create and maintain GoMeta plugins.

**Capabilities**:
- Implement HashiCorp go-plugin interfaces
- Set up RPC communication
- Handle plugin lifecycle
- Implement health monitoring
- Create plugin tests
- Configure hot reload

**Key Commands**:
```bash
# Study plugin system
Read modules/plugin/README.md

# Create new plugin
Task subagent_type=general-purpose prompt="Create a new GoMeta plugin for Redis caching that implements the Plugin interface with proper RPC setup and health monitoring"
```

---

### 7. CLI Commander Agent (`gometa-cli`)

**Purpose**: Develop CLI commands and features.

**Capabilities**:
- Create Cobra commands
- Implement command flags and validation
- Handle interactive prompts
- Generate command documentation
- Add E2E command tests

**Key Commands**:
```bash
# Explore existing commands
Glob pattern="cmd/**/*.go"

# Add new command
Task subagent_type=general-purpose prompt="Create a new 'gometa migrate' command that handles database migrations with up/down/status subcommands using Cobra"
```

---

### 8. Runtime Orchestrator Agent (`gometa-runtime`)

**Purpose**: Work with module orchestration and DAG resolution.

**Capabilities**:
- Implement DAG-based dependency resolution
- Handle circular dependency detection
- Configure execution pipelines
- Implement retry strategies
- Handle graceful shutdowns
- Work with context transactions

**Key Commands**:
```bash
# Understand runtime implementation
Read internal/runtime/runtime.go

# Analyze DAG implementation
Read internal/dag/dag.go

# Modify execution strategy
Task subagent_type=general-purpose prompt="Implement parallel module execution for modules at the same priority level with no dependencies in the runtime"
```

---

### 9. Error Handler Agent (`gometa-errors`)

**Purpose**: Implement comprehensive error handling.

**Capabilities**:
- Create structured error types
- Implement error wrapping with context
- Set up retry strategies
- Configure circuit breakers
- Handle panic recovery
- Create error categorization

**Key Commands**:
```bash
# Study error system
Read errors/README.md

# Implement error handling
Task subagent_type=general-purpose prompt="Add comprehensive error handling to the validator module using GoMeta's structured error types with retry strategy for transient failures"
```

---

### 10. Documentation Agent (`gometa-docs`)

**Purpose**: Maintain comprehensive documentation.

**Capabilities**:
- Generate godoc comments
- Create package-level doc.go files
- Update README files
- Generate API documentation
- Create architecture diagrams
- Maintain CHANGELOG

**Key Commands**:
```bash
# Generate documentation
Task subagent_type=general-purpose prompt="Generate comprehensive godoc documentation for the validator module including package overview, examples, and API reference"
```

---

## Development Workflows

### Workflow 1: Adding a New Module

**Steps**:
1. Create module structure
2. Implement core.Module interface
3. Register in runtime
4. Add comprehensive tests
5. Update documentation

```bash
# Step 1: Create module directory
mkdir -p modules/validator

# Step 2: Implement module
cat > modules/validator/validator.go << 'EOF'
package validator

import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/context"
)

type Validator struct {
    *core.BaseModule
}

func New() *Validator {
    return &Validator{
        BaseModule: core.NewBaseModule("validator").
            WithDependencies("parser").
            WithPriority(core.PriorityHigh),
    }
}

func (v *Validator) Process(ctx *context.Context) error {
    // Implementation
    return nil
}
EOF

# Step 3: Create tests
cat > modules/validator/validator_test.go << 'EOF'
package validator

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/kousha/gometa/internal/context"
)

func TestValidator_Process(t *testing.T) {
    ctx := context.NewContext()
    v := New()
    err := v.Process(ctx)
    assert.NoError(t, err)
}
EOF

# Step 4: Register module
# Add to cmd/compile.go:
# rt.RegisterModule(validator.New())

# Step 5: Run tests
go test ./modules/validator/...

# Step 6: Update documentation
echo "## Validator Module" >> modules/validator/doc.go
```

---

### Workflow 2: Extending Code Generation

**Steps**:
1. Create new template
2. Update generator module
3. Add template functions if needed
4. Test generation
5. Create integration test

```bash
# Step 1: Create template
cat > templates/graphql/resolver.tmpl << 'EOF'
package graphql

import (
    "context"
    "{{ .Module }}/domain/{{ .Package }}"
)

type {{ .Name }}Resolver struct {
    service *{{ .Package }}.{{ .Name }}Service
}

func New{{ .Name }}Resolver(service *{{ .Package }}.{{ .Name }}Service) *{{ .Name }}Resolver {
    return &{{ .Name }}Resolver{service: service}
}

{{ range .Fields }}
func (r *{{ $.Name }}Resolver) {{ .Name }}(ctx context.Context) ({{ .Type }}, error) {
    // Implementation
    return {{ .ZeroValue }}, nil
}
{{ end }}
EOF

# Step 2: Update generator
# Edit modules/generator/generator.go to include new template

# Step 3: Test generation
./bin/gometa compile --verbose

# Step 4: Verify generated code
ls -la app/domain/*/graphql/

# Step 5: Create integration test
cat > tests/integration/graphql_generation_test.go << 'EOF'
package integration

import (
    "testing"
    "github.com/kousha/gometa/modules/generator"
)

func TestGraphQLGeneration(t *testing.T) {
    // Test implementation
}
EOF
```

---

### Workflow 3: Creating a Plugin

**Steps**:
1. Set up plugin structure
2. Implement plugin interface
3. Create plugin host
4. Add health monitoring
5. Test plugin

```bash
# Step 1: Create plugin directory
mkdir -p plugins/cache

# Step 2: Implement plugin
cat > plugins/cache/main.go << 'EOF'
package main

import (
    "github.com/hashicorp/go-plugin"
    "github.com/kousha/gometa/modules/plugin/shared"
)

type CachePlugin struct{}

func (p *CachePlugin) Name() string {
    return "cache"
}

func (p *CachePlugin) Version() string {
    return "1.0.0"
}

func (p *CachePlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
    // Implementation
    return nil, nil
}

func main() {
    plugin.Serve(&plugin.ServeConfig{
        HandshakeConfig: shared.Handshake,
        Plugins: map[string]plugin.Plugin{
            "cache": &shared.GoMetaPlugin{Impl: &CachePlugin{}},
        },
        GRPCServer: plugin.DefaultGRPCServer,
    })
}
EOF

# Step 3: Build plugin
go build -o plugins/cache/cache plugins/cache/main.go

# Step 4: Test plugin
go test ./plugins/cache/...

# Step 5: Register plugin
# Add to gometa.yaml:
# plugins:
#   cache:
#     path: "./plugins/cache/cache"
#     enabled: true
```

---

## Testing Workflows

### Workflow 1: Comprehensive Module Testing

```bash
# 1. Run unit tests with coverage
go test -coverprofile=coverage.out ./modules/validator/...
go tool cover -html=coverage.out

# 2. Run integration tests
go test ./tests/integration/... -v

# 3. Run E2E tests
go test ./tests/e2e/... -v

# 4. Run with race detection
go test -race ./modules/validator/...

# 5. Benchmark tests
go test -bench=. ./modules/validator/...

# 6. Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | grep total
```

---

### Workflow 2: Test-Driven Development (TDD)

```bash
# 1. Write failing test first
cat > modules/validator/feature_test.go << 'EOF'
func TestValidator_NewFeature(t *testing.T) {
    ctx := context.NewContext()
    ctx.Set("input", testData)

    v := New()
    err := v.ProcessFeature(ctx)

    assert.NoError(t, err)
    result, ok := ctx.Get("feature_result")
    assert.True(t, ok)
    assert.Equal(t, expected, result)
}
EOF

# 2. Run test (should fail)
go test ./modules/validator/... -run TestValidator_NewFeature

# 3. Implement feature
# Add ProcessFeature method to validator.go

# 4. Run test again (should pass)
go test ./modules/validator/... -run TestValidator_NewFeature

# 5. Refactor if needed
# Improve implementation while keeping tests green

# 6. Add edge cases
# Add more test cases for error conditions
```

---

## Maintenance Workflows

### Workflow 1: Dependency Updates

```bash
# 1. Check outdated dependencies
go list -u -m all

# 2. Update specific dependency
go get -u github.com/labstack/echo/v4@latest

# 3. Update all dependencies
go get -u ./...

# 4. Tidy modules
go mod tidy

# 5. Run tests to ensure compatibility
go test ./...

# 6. Update vendor if needed
go mod vendor

# 7. Commit changes
git add go.mod go.sum
git commit -m "chore: update dependencies"
```

---

### Workflow 2: Performance Profiling

```bash
# 1. Add profiling to main.go
import _ "net/http/pprof"
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()

# 2. Build with profiling
go build -o bin/gometa-prof .

# 3. Run with profiling
./bin/gometa-prof compile --profile

# 4. Capture CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# 5. Analyze memory
go tool pprof http://localhost:6060/debug/pprof/heap

# 6. Check goroutines
go tool pprof http://localhost:6060/debug/pprof/goroutine

# 7. Generate flame graph
go tool pprof -http=:8080 profile.pb.gz
```

---

### Workflow 3: Code Quality Maintenance

```bash
# 1. Run linter
golangci-lint run

# 2. Fix linter issues
golangci-lint run --fix

# 3. Format code
go fmt ./...
gofmt -s -w .

# 4. Run go vet
go vet ./...

# 5. Check for security issues
gosec ./...

# 6. Update documentation
go doc -all ./modules/validator > modules/validator/API.md

# 7. Check test coverage
go test -cover ./... | grep -v "100.0%"

# 8. Find dead code
deadcode ./...

# 9. Check cyclomatic complexity
gocyclo -over 10 .
```

---

## Quick Reference

### Essential Commands

```bash
# Build
go build -o bin/gometa .

# Test
go test ./...
go test -cover ./...
go test -race ./...

# Lint
golangci-lint run

# Format
go fmt ./...

# Documentation
godoc -http=:6060

# Module operations
./bin/gometa init <project>
./bin/gometa create <app>
./bin/gometa make model <Model>
./bin/gometa compile
./bin/gometa vendor
```

### Module Priority Levels

```go
const (
    PriorityCritical = 0  // Infrastructure
    PriorityHigh     = 1  // Core business logic
    PriorityNormal   = 2  // Extensions
    PriorityLow      = 3  // Optional features
)
```

### Context Operations

```go
// Store data
ctx.Set("key", value)

// Retrieve data
value, ok := ctx.Get("key")

// Transactions
tx := ctx.BeginTransaction()
tx.Set("key", value)
tx.Commit() // or tx.Rollback()

// Events
ctx.EventBus.Subscribe("event", handler)
ctx.EventBus.Publish("event", data)
```

### Error Handling

```go
// Create structured error
err := errors.NewModuleError(
    "module_name",
    "method_name",
    "error message",
    originalError,
).WithContext("key", "value")

// Retry strategy
retry := errors.NewRetryStrategy(
    errors.WithMaxAttempts(3),
    errors.WithBackoff(time.Second),
)
```

### Testing Patterns

```go
// Table-driven tests
tests := []struct {
    name    string
    input   interface{}
    want    interface{}
    wantErr bool
}{
    // Test cases
}

// Mock module
mock := &MockModule{
    BaseModule: core.NewBaseModule("mock"),
}

// Mock context
ctx := context.NewContext()
ctx.Set("test_data", data)
```

---

## Agent Activation Examples

### Using Agents in Claude

```bash
# Activate Module Development Agent
Task subagent_type=general-purpose prompt="Acting as gometa-module agent, create a new caching module that depends on config, uses PriorityNormal, and implements LRU cache with TTL support"

# Activate Parser Specialist
Task subagent_type=Explore prompt="Acting as gometa-parser agent, analyze how the parser module extracts @gometa annotations and handles nested structs"

# Activate Testing Specialist
Task subagent_type=general-purpose prompt="Acting as gometa-test agent, create comprehensive table-driven tests for the caching module with >95% coverage including error paths"

# Activate Plugin Developer
Task subagent_type=general-purpose prompt="Acting as gometa-plugin agent, create a metrics collection plugin that exports Prometheus metrics for all GoMeta operations"

# Activate Error Handler
Task subagent_type=general-purpose prompt="Acting as gometa-errors agent, implement comprehensive error handling for the caching module with retry strategies for network errors"
```

---

## Best Practices

### 1. Always Follow Module Pattern
- Implement core.Module interface
- Use BaseModule for boilerplate
- Declare dependencies explicitly
- Set appropriate priority

### 2. Context is King
- Pass context as first parameter
- Use transactions for atomicity
- Store results in context
- Publish events for decoupling

### 3. Error Handling Excellence
- Use structured errors
- Include context information
- Implement retry strategies
- Handle all error paths

### 4. Testing Discipline
- Write tests first (TDD)
- Table-driven tests
- Mock dependencies
- Achieve >90% coverage
- Test error conditions

### 5. Documentation Standards
- Package-level doc.go
- Godoc for exported functions
- Examples in _example_test.go
- Update CHANGELOG.md

---

## Monitoring & Debugging

### Debug Mode

```bash
# Enable debug logging
GOMETA_LOG_LEVEL=debug ./bin/gometa compile

# Enable tracing
GOMETA_TRACE=1 ./bin/gometa compile

# Profile execution
./bin/gometa compile --profile

# Verbose output
./bin/gometa compile --verbose
```

### Performance Monitoring

```go
// Add metrics
ctx.Metrics.Counter("module.processed").Inc()
ctx.Metrics.Histogram("processing.duration").Observe(duration.Seconds())

// Add tracing
span := ctx.Tracer.StartSpan("module.process")
defer span.Finish()
```

---

## Conclusion

These specialized agents and workflows provide Claude with the necessary context and patterns to effectively develop, test, and maintain the GoMeta framework. Each agent is designed to handle specific aspects of the codebase while following the established patterns and best practices.

Use the agents by prefixing tasks with the agent identifier (e.g., "Acting as gometa-module agent...") to ensure Claude adopts the appropriate context and expertise for the task at hand.