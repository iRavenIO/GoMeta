# Develop New Modules for GoMeta Core

## Purpose
Create new modules that extend GoMeta core capabilities.

## When to Use
- Creating plugin system
- Building observability
- Adding new capabilities
- Extending error handling
- Building helper systems

## Command Format
```bash
/gometa-dev-module create <module-name> [options]
```

## Options
- `--name`: Module name
- `--description`: Module purpose
- `--dependencies`: Comma-separated dependencies
- `--priority`: critical|high|normal|low
- `--type`: core|extension|internal
- `--with-cli`: Include CLI commands
- `--with-events`: Include event publishing

## Module Structure Created
```
modules/{{MODULE_NAME}}/
├── {{MODULE_NAME}}.go
├── {{MODULE_NAME}}_test.go
├── doc.go
└── README.md
```

## BaseModule Pattern Required
```go
type {{ModuleName}} struct {
    *core.BaseModule
    // fields
}

func New{{ModuleName}}() *{{ModuleName}} {
    return &{{ModuleName}}{
        BaseModule: core.NewBaseModule("module-name").
            WithDependencies("dep1", "dep2").
            WithPriority(core.PriorityHigh),
    }
}

// Must implement:
// - Init(ctx *core.Context) error
// - Process(ctx *core.Context) error
// - Shutdown(ctx *core.Context) error
```

## Agent Orchestration

### Stages

1. Planning (Architecture Designer)
2. Implementation (GoMeta Developer)
3. Testing (Test Engineer)
4. Documentation (Doc Specialist)
5. Registration (GoMeta Developer)

### Stage 1: Planning
- Agent: Architecture Designer
- Tasks:
  * Design module structure
  * Define interfaces
  * Plan dependencies
  * Validate DAG compatibility
- Duration: 1-2 hours

### Stage 2: Implementation
- Agent: GoMeta Developer
- Tasks:
  * Create module files
  * Implement BaseModule pattern
  * Add core logic
  * Implement lifecycle methods
- Duration: 3-4 hours

### Stage 3: Testing
- Agent: Test Engineer
- Tasks:
  * Create unit tests
  * Create integration tests
  * Verify lifecycle
  * Test error paths
- Coverage: >95%
- Duration: 2-3 hours

### Stage 4: Documentation
- Agent: Doc Specialist
- Tasks:
  * Create README.md
  * Add godoc comments
  * Document configuration
  * Create usage examples
- Duration: 1-2 hours

### Stage 5: Registration
- Agent: GoMeta Developer
- Tasks:
  * Update cmd/compile.go
  * Add to runtime registry
  * Verify integration
- Duration: 30 minutes

## Module Requirements

- Implement core.Module interface
- Use BaseModule
- Proper error handling
- Support event publishing
- Thread-safe
- >95% test coverage
- Comprehensive documentation
- Validate dependencies (no circular)

## Module Lifecycle Implementation

### Init Method
```go
func (m *{{ModuleName}}) Init(ctx *core.Context) error {
    // Initialize resources
    // Validate configuration
    // Setup connections

    m.logger = ctx.Logger.With("module", m.Name())

    config, ok := ctx.Get("config")
    if !ok {
        return errors.NewModuleError(m.Name(), "Init",
            "configuration not found", nil)
    }

    // Initialize module-specific resources

    m.logger.Info("Module initialized")
    return nil
}
```

### Process Method
```go
func (m *{{ModuleName}}) Process(ctx *core.Context) error {
    m.logger.Info("Processing", "stage", "start")

    // Main processing logic

    // Store results in context
    ctx.Set("{{module}}.result", result)

    // Publish event
    ctx.EventBus.Publish("{{module}}.processed", map[string]interface{}{
        "status": "success",
        "items": processed,
    })

    m.logger.Info("Processing complete")
    return nil
}
```

### Shutdown Method
```go
func (m *{{ModuleName}}) Shutdown(ctx *core.Context) error {
    m.logger.Info("Shutting down")

    // Cleanup resources
    // Close connections
    // Save state if needed

    return nil
}
```

## Validation Checklist
- [ ] Interface implemented
- [ ] BaseModule used correctly
- [ ] All methods implemented
- [ ] Tests >95% coverage
- [ ] Dependencies validated
- [ ] Documentation complete
- [ ] Event publishing configured
- [ ] Error handling comprehensive
- [ ] Thread-safety verified
- [ ] Integration verified

## Usage Examples

### Create Observability Module
```bash
/gometa-dev-module create observability \
  --description "Metrics, logging, and tracing" \
  --dependencies "config,logger" \
  --priority high \
  --with-events
```

### Create Cache Module
```bash
/gometa-dev-module create cache \
  --description "In-memory caching system" \
  --dependencies "config" \
  --priority normal \
  --type extension
```

### Create Security Module
```bash
/gometa-dev-module create security \
  --description "Security scanning and validation" \
  --dependencies "parser,config" \
  --priority critical \
  --with-cli \
  --with-events
```

## Module Types

### Core Modules
Essential to GoMeta operation:
- parser
- generator
- builder
- scaffold

### Extension Modules
Optional enhancements:
- plugin
- observability
- cache
- security

### Internal Modules
Supporting infrastructure:
- runtime
- context
- events
- dag

## Event Publishing

Modules should publish events:
```go
// Success event
ctx.EventBus.Publish("module.success", data)

// Error event
ctx.EventBus.Publish("module.error", error)

// Progress event
ctx.EventBus.Publish("module.progress", progress)
```

## Configuration

Module configuration in gometa.yaml:
```yaml
modules:
  {{module-name}}:
    enabled: true
    options:
      key: value
```

## Testing Strategy

### Unit Tests
- Test each method independently
- Mock dependencies
- Test error conditions
- Validate state changes

### Integration Tests
- Test with real dependencies
- Verify event publishing
- Check context usage
- Validate lifecycle

### Benchmark Tests
- Measure performance
- Check memory usage
- Verify no leaks
- Test concurrency

## Output Structure

Module deliverables:
```
modules/{{module-name}}/
├── {{module-name}}.go        # Main implementation
├── {{module-name}}_test.go   # Tests (>95% coverage)
├── doc.go                     # Package documentation
├── README.md                  # Module guide
├── config.go                  # Configuration
├── errors.go                  # Error definitions
└── benchmarks_test.go         # Performance tests
```