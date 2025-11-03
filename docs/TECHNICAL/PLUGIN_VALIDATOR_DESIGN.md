---
title: Validator Plugin Architecture & Design
type: technical-architecture
description: Comprehensive architectural design for the GoMeta Validator Plugin
audience:
  - developers
  - architects
  - ai-systems
tags:
  - plugin
  - validator
  - architecture
  - design
status: published
coverage: Complete architectural design for Validator plugin implementation
complexity: advanced
maintainer: Claude Code AI
---

# Validator Plugin Architecture & Design

## Overview

The Validator Plugin is an advanced example plugin for GoMeta that demonstrates comprehensive SDK usage while providing real-world validation capabilities for Go struct annotations and generated code.

## Architecture

### Core Components

```
validator-plugin/
├── main.go                  # Plugin entry point
├── plugin.go                # Main plugin implementation
├── validators/
│   ├── registry.go          # Validator registry
│   ├── builtin.go           # Built-in validators
│   ├── custom.go            # Custom validator framework
│   ├── chain.go             # Validation chain execution
│   └── errors.go            # Error handling and reporting
├── rules/
│   ├── engine.go            # Rules engine
│   ├── parser.go            # Rule parser
│   ├── evaluator.go         # Rule evaluator
│   └── types.go             # Rule type definitions
├── reporters/
│   ├── interface.go         # Reporter interface
│   ├── json.go              # JSON reporter
│   ├── text.go              # Text reporter
│   └── html.go              # HTML reporter
├── config/
│   ├── config.go            # Configuration structures
│   └── loader.go            # Configuration loader
└── tests/
    ├── validator_test.go    # Main tests
    ├── integration_test.go  # Integration tests
    └── fixtures/            # Test fixtures

```

### Plugin Interface Implementation

```go
type ValidatorPlugin struct {
    plugin.Base                   // Embed SDK base
    registry   *ValidatorRegistry // Validator registry
    engine     *RulesEngine       // Rules engine
    config     *ValidatorConfig   // Plugin configuration
    reporter   Reporter           // Results reporter
    metrics    *MetricsCollector  // Performance metrics
}
```

### Validation Flow

```mermaid
graph TD
    A[Input Data] --> B[Parse Configuration]
    B --> C[Load Validation Rules]
    C --> D[Build Validation Chain]
    D --> E[Execute Validators]
    E --> F{All Valid?}
    F -->|Yes| G[Return Success]
    F -->|No| H[Collect Errors]
    H --> I[Generate Report]
    I --> J[Return with Errors]
```

## Feature Specifications

### 1. Built-in Validators

#### Required Validator
- Validates that required fields are present
- Supports nested struct validation
- Custom error messages

#### Type Validators
- `string`: min/max length, pattern matching
- `int/float`: min/max values, ranges
- `bool`: allowed values
- `time`: format validation, ranges
- `array/slice`: length, unique values
- `map`: key/value validation

#### Format Validators
- Email validation
- URL validation
- UUID validation
- JSON validation
- Regex pattern matching
- Custom format definitions

#### Relationship Validators
- Cross-field validation
- Dependent field validation
- Conditional validation
- Mutual exclusivity

### 2. Custom Validator Support

```go
// CustomValidator interface for user-defined validators
type CustomValidator interface {
    Name() string
    Validate(value interface{}, params map[string]string) error
    Description() string
}

// Registration
func RegisterCustomValidator(validator CustomValidator) error

// Usage in rules
rules:
  - field: customField
    validator: custom.myValidator
    params:
      option1: value1
```

### 3. Validation Rules Engine

#### Rule Definition Format
```yaml
rules:
  - name: "user_validation"
    target: "User"
    fields:
      - name: "email"
        validators:
          - type: "required"
          - type: "email"
          - type: "unique"
            params:
              table: "users"
              column: "email"

      - name: "age"
        validators:
          - type: "range"
            params:
              min: 18
              max: 120

      - name: "password"
        validators:
          - type: "required"
          - type: "minLength"
            params:
              length: 8
          - type: "pattern"
            params:
              regex: "^(?=.*[A-Za-z])(?=.*\\d)[A-Za-z\\d]{8,}$"
              message: "Password must contain letters and numbers"
```

#### Rule Evaluation
- Sequential evaluation with early exit
- Parallel validation for independent fields
- Cached validation results
- Performance optimization

### 4. Validation Chain

```go
// Chain allows composing multiple validators
type ValidationChain struct {
    validators []Validator
    stopOnFirst bool
    parallel   bool
}

// Builder pattern for chain construction
chain := NewValidationChain().
    Add(RequiredValidator()).
    Add(EmailValidator()).
    Add(UniqueValidator(db)).
    StopOnFirstError().
    Build()
```

### 5. Error Reporting

#### Error Structure
```go
type ValidationError struct {
    Field      string      `json:"field"`
    Value      interface{} `json:"value,omitempty"`
    Validator  string      `json:"validator"`
    Message    string      `json:"message"`
    Code       string      `json:"code"`
    Severity   string      `json:"severity"` // error, warning, info
    Context    map[string]interface{} `json:"context,omitempty"`
    Location   *Location   `json:"location,omitempty"`
}

type Location struct {
    File   string `json:"file"`
    Line   int    `json:"line"`
    Column int    `json:"column"`
}
```

#### Report Formats
- **JSON**: Machine-readable, structured
- **Text**: Human-readable, formatted
- **HTML**: Browser-viewable with styling
- **SARIF**: Static Analysis Results Interchange Format
- **Custom**: Plugin-defined formats

### 6. Performance Optimization

#### Caching Strategy
```go
type ValidationCache struct {
    results map[string]*ValidationResult
    ttl     time.Duration
    mu      sync.RWMutex
}
```

#### Parallel Execution
- Field-level parallelization
- Batch validation support
- Resource pooling
- Goroutine management

#### Memory Management
- Streaming validation for large datasets
- Result buffering
- Memory limit enforcement

## Integration Points

### 1. GoMeta Parser Integration

```go
// Validate parsed models
func ValidateParsedModels(models []*parser.Model) (*ValidationReport, error) {
    validator := NewModelValidator()
    return validator.ValidateAll(models)
}
```

### 2. Code Generation Integration

```go
// Pre-generation validation
func ValidateBeforeGeneration(ctx *plugin.Context) error {
    models := ctx.Get("parser.models")
    report, err := Validate(models)
    if err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }
    ctx.Set("validator.report", report)
    return nil
}
```

### 3. CI/CD Integration

```go
// CLI mode for CI/CD pipelines
func RunCLIValidation(args []string) int {
    config := ParseArgs(args)
    validator := NewValidator(config)
    report, err := validator.Run()

    if err != nil {
        fmt.Fprintf(os.Stderr, "Validation error: %v\n", err)
        return 1
    }

    if !report.IsValid() {
        report.Print(os.Stdout)
        return 1
    }

    return 0
}
```

## Configuration Schema

```yaml
# validator.yaml
validator:
  # Enable/disable validation
  enabled: true

  # Validation mode
  mode: "strict"  # strict, permissive, custom

  # Rule files
  rules:
    - "rules/builtin.yaml"
    - "rules/custom.yaml"

  # Built-in validators configuration
  validators:
    required:
      enabled: true
      allow_empty: false

    email:
      enabled: true
      check_mx: false

    url:
      enabled: true
      schemes: ["http", "https"]

    pattern:
      enabled: true
      cache_compiled: true

  # Custom validators
  custom:
    - name: "business_logic"
      class: "com.example.BusinessValidator"
      config:
        api_endpoint: "https://api.example.com/validate"

  # Performance settings
  performance:
    parallel: true
    max_goroutines: 10
    cache_enabled: true
    cache_ttl: "5m"
    batch_size: 100

  # Reporting
  reporting:
    format: "json"  # json, text, html, sarif
    output: "validation-report.json"
    include_passed: false
    include_warnings: true
    max_errors: 100
    group_by: "field"  # field, validator, severity

  # Error handling
  errors:
    stop_on_first: false
    treat_warnings_as_errors: false
    ignore_fields: []
    custom_messages:
      required: "This field is mandatory"
      email: "Please provide a valid email address"
```

## API Specifications

### Plugin API

```go
// Main plugin interface implementation
func (v *ValidatorPlugin) Execute(ctx context.Context, input *plugin.PluginInput) (*plugin.PluginOutput, error) {
    // Parse input
    var request ValidationRequest
    if err := json.Unmarshal(input.Data, &request); err != nil {
        return nil, fmt.Errorf("invalid input: %w", err)
    }

    // Run validation
    report, err := v.Validate(ctx, request)
    if err != nil {
        return &plugin.PluginOutput{
            Success: false,
            Errors:  []string{err.Error()},
            Metrics: v.metrics.Collect(),
        }, nil
    }

    // Prepare output
    data, _ := json.Marshal(report)
    return &plugin.PluginOutput{
        Success:  report.IsValid(),
        Data:     data,
        Warnings: report.GetWarnings(),
        Metrics:  v.metrics.Collect(),
    }, nil
}
```

### Validator API

```go
// Core validation interface
type Validator interface {
    Name() string
    Validate(ctx context.Context, value interface{}, params Parameters) *ValidationResult
    Priority() int
    SupportsType(t reflect.Type) bool
}

// Validation result
type ValidationResult struct {
    Valid    bool
    Errors   []ValidationError
    Warnings []ValidationWarning
    Metadata map[string]interface{}
}
```

### Extension API

```go
// Plugin extension points
type ValidatorExtension interface {
    // Hook before validation starts
    BeforeValidation(ctx context.Context, data interface{}) error

    // Hook after validation completes
    AfterValidation(ctx context.Context, result *ValidationResult) error

    // Custom error formatter
    FormatError(err ValidationError) string

    // Custom reporter
    GenerateReport(results []*ValidationResult) ([]byte, error)
}
```

## Testing Strategy

### Unit Tests
- Each validator tested individually
- Rule engine logic testing
- Error handling verification
- Configuration parsing tests

### Integration Tests
- Full validation pipeline
- Plugin lifecycle testing
- GoMeta integration
- Performance benchmarks

### Test Coverage Target
- Line coverage: 85%+
- Branch coverage: 80%+
- Function coverage: 90%+

### Example Test

```go
func TestEmailValidator(t *testing.T) {
    validator := NewEmailValidator()

    tests := []struct {
        name     string
        input    interface{}
        expected bool
    }{
        {"valid email", "user@example.com", true},
        {"invalid email", "invalid", false},
        {"empty", "", false},
        {"with name", "User Name <user@example.com>", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := validator.Validate(context.Background(), tt.input, nil)
            assert.Equal(t, tt.expected, result.Valid)
        })
    }
}
```

## Performance Considerations

### Benchmarks

```go
// Benchmark validator performance
func BenchmarkValidation(b *testing.B) {
    validator := NewValidator(DefaultConfig())
    data := generateTestData(1000)

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        validator.Validate(data)
    }
}
```

### Expected Performance
- Single field validation: < 1ms
- Struct validation (10 fields): < 10ms
- Batch validation (100 items): < 100ms
- Parallel validation speedup: 3-5x

## Security Considerations

### Input Sanitization
- Prevent regex DoS attacks
- Limit validation depth
- Memory usage limits
- Timeout enforcement

### Safe Defaults
- Disable external validators by default
- Whitelist allowed validators
- Secure configuration loading
- Audit logging

## Documentation Requirements

### User Documentation
- Getting started guide
- Configuration reference
- Built-in validators list
- Custom validator tutorial
- Integration examples

### Developer Documentation
- API reference
- Extension guide
- Performance tuning
- Troubleshooting guide

## Success Criteria

1. **Functionality**
   - All built-in validators working
   - Custom validator support
   - Rules engine operational
   - Multiple report formats

2. **Performance**
   - Meets benchmark targets
   - Efficient memory usage
   - Parallel execution working

3. **Quality**
   - 85%+ test coverage
   - Code review score 9.0+
   - No critical bugs
   - Clear documentation

4. **Integration**
   - Works with GoMeta parser
   - Plugin lifecycle compliant
   - SDK features demonstrated

---

Generated by Claude Code AI
Last Updated: 2025-11-01
