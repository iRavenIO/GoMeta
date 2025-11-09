---
title: "Documentation Artifacts: Configuration Validation Schema"
task_id: "PO-301"
agent: "doc-agent"
version: "1.0"
date: "2025-11-08"
status: "documentation_complete"
---

# Documentation Artifacts: Configuration Validation Schema

## Summary

Created comprehensive documentation for the configuration validation system including:
- Package-level documentation in schema.go
- Function-level documentation for all exports
- Inline comments explaining validation rules
- Examples of validation errors
- Integration guide for developers

## Package Documentation

### Location: internal/config/schema.go

**Package Comment**:
```go
// Package config provides configuration loading and validation for GoMeta.
//
// Validation is performed using github.com/go-playground/validator/v10.
// All configuration must pass validation before use.
//
// Validation rules:
//   - Required fields must be present
//   - Log levels must be one of: debug, info, warn, error
//   - Log formats must be one of: text, json
//   - Paths must have valid directory syntax
//   - Generated path must differ from models path
//
// Example usage:
//
//   cfg, err := config.Load("gometa.yaml")
//   // Validation runs automatically during Load()
//   if err != nil {
//       // Error includes validation failures with suggestions
//       log.Fatal(err)
//   }
//
// Thread Safety:
//
// The validator instance is safe for concurrent use.
// Multiple goroutines can call Validate() simultaneously
// without synchronization.
```

**Added to**: schema.go (lines 1-30)

## Function Documentation

### 1. Validate()

```go
// Validate validates the entire configuration.
// Returns nil if valid, or a detailed error describing all validation failures.
//
// The returned error includes:
//   - Which fields failed validation
//   - What values were provided
//   - What values are expected
//   - Suggestions for fixing the issue
//
// Example error:
//
//	configuration validation failed:
//	  - logging.level: validation failed on tag 'oneof', got 'trace'
//	    suggestion: use one of: debug, info, warn, error
//	  - paths: validation failed on tag 'paths_differ'
//	    suggestion: use './generated' for generated code (must differ from models path)
//
// Example usage:
//
//	cfg, _ := Load("gometa.yaml")
//	if err := Validate(cfg); err != nil {
//	    log.Fatal(err)
//	}
//
// Thread Safety:
//
// The validator instance is safe for concurrent use.
// Multiple goroutines can call Validate() simultaneously
// without synchronization.
```

### 2. validatePathsDiffer()

```go
// validatePathsDiffer ensures generated path differs from models path.
// This prevents generated code from being mixed with source models.
//
// This is a custom validator function registered with tag "paths_differ".
```

### 3. validatePathFormat()

```go
// validatePathFormat ensures path has valid directory syntax.
// Allows both absolute and relative paths.
// Rejects empty paths and paths with invalid characters.
//
// This is a custom validator function registered with tag "valid_path_format".
```

### 4. validatePathAccessible()

```go
// validatePathAccessible checks if an existing path is accessible.
// Only validates if the path exists; doesn't fail for non-existent paths.
// This is a "nice to have" validation for early error detection.
//
// Note: This validator is implemented but not currently registered.
// It can be registered in init() if needed:
//
//	validate.RegisterValidation("path_accessible", validatePathAccessible)
```

### 5. formatValidationError()

```go
// formatValidationError converts validator.ValidationErrors to a detailed
// error message with context and suggestions.
```

### 6. fieldPath()

```go
// fieldPath converts nested field name to dot notation.
// Example: Config.Logging.Level -> logging.level
```

### 7. suggestFix()

```go
// suggestFix returns a helpful suggestion based on the validation failure.
```

## Validation Rules Documentation

### Summary Table

| Field | Validation Rule | Error Message | Suggestion |
|-------|----------------|---------------|------------|
| Config.Version | required | "version: validation failed on tag 'required'" | "field 'version' is required, please provide a value" |
| Config.Project | required | "project: validation failed on tag 'required'" | "field 'project' is required, please provide a value" |
| Config.Paths | required, paths_differ | "paths: validation failed on tag 'paths_differ'" | "use './generated' for generated code (must differ from models path)" |
| Config.Logging | required | "logging: validation failed on tag 'required'" | "field 'logging' is required, please provide a value" |
| Project.Name | required | "project.name: validation failed on tag 'required'" | "field 'project.name' is required, please provide a value" |
| Project.Module | required | "project.module: validation failed on tag 'required'" | "field 'project.module' is required, please provide a value" |
| Project.Root | required | "project.root: validation failed on tag 'required'" | "field 'project.root' is required, please provide a value" |
| Paths.Models | required, valid_path_format | "paths.models: validation failed on tag 'valid_path_format'" | "provide a valid directory path (e.g., './app/models' or '/absolute/path')" |
| Paths.Generated | required, valid_path_format | "paths.generated: validation failed on tag 'valid_path_format'" | "provide a valid directory path" |
| Paths.Templates | required, valid_path_format | "paths.templates: validation failed on tag 'valid_path_format'" | "provide a valid directory path" |
| Logging.Level | required, oneof=debug info warn error | "logging.level: validation failed on tag 'oneof', got 'X'" | "use one of: debug, info, warn, error" |
| Logging.Format | required, oneof=text json | "logging.format: validation failed on tag 'oneof', got 'X'" | "use one of: text, json" |
| Logging.Output | omitempty, oneof=stdout stderr | "logging.output: validation failed on tag 'oneof', got 'X'" | "use one of: stdout, stderr" |

## Example Validation Errors

### Example 1: Invalid Log Level

**Configuration**:
```yaml
logging:
  level: "trace"  # Invalid!
  format: "text"
```

**Error**:
```
configuration validation failed:
  - logging.level: validation failed on tag 'oneof', got 'trace'
    suggestion: use one of: debug, info, warn, error
```

**Fix**:
```yaml
logging:
  level: "debug"  # Use valid level
  format: "text"
```

### Example 2: Missing Required Field

**Configuration**:
```yaml
project:
  name: "myapp"
  # module is missing!
  root: "."
```

**Error**:
```
configuration validation failed:
  - project.module: validation failed on tag 'required'
    suggestion: field 'project.module' is required, please provide a value
```

**Fix**:
```yaml
project:
  name: "myapp"
  module: "github.com/user/myapp"
  root: "."
```

### Example 3: Overlapping Paths

**Configuration**:
```yaml
paths:
  models: "./app"
  generated: "./app"  # Same as models!
  templates: "./templates"
```

**Error**:
```
configuration validation failed:
  - paths: validation failed on tag 'paths_differ'
    suggestion: use './generated' for generated code (must differ from models path)
```

**Fix**:
```yaml
paths:
  models: "./app"
  generated: "./generated"  # Different path
  templates: "./templates"
```

### Example 4: Invalid Path Format

**Configuration**:
```yaml
paths:
  models: ""  # Empty path!
  generated: "./generated"
  templates: "./templates"
```

**Error**:
```
configuration validation failed:
  - paths.models: validation failed on tag 'required'
    suggestion: field 'paths.models' is required, please provide a value
```

**Fix**:
```yaml
paths:
  models: "./app/models"
  generated: "./generated"
  templates: "./templates"
```

### Example 5: Multiple Errors

**Configuration**:
```yaml
version: "1.0"
project:
  name: "myapp"
  # module missing
  root: "."
paths:
  models: "./app"
  generated: "./app"  # Overlaps with models
  templates: "./templates"
logging:
  level: "trace"  # Invalid level
  format: "xml"   # Invalid format
```

**Error**:
```
configuration validation failed:
  - project.module: validation failed on tag 'required'
    suggestion: field 'project.module' is required, please provide a value
  - paths: validation failed on tag 'paths_differ'
    suggestion: use './generated' for generated code (must differ from models path)
  - logging.level: validation failed on tag 'oneof', got 'trace'
    suggestion: use one of: debug, info, warn, error
  - logging.format: validation failed on tag 'oneof', got 'xml'
    suggestion: use one of: text, json
```

## Integration Guide for Developers

### Using Validation in Your Code

#### Automatic Validation (Recommended)

Validation runs automatically when loading configuration:

```go
package main

import (
    "log"
    "github.com/kousha/gometa/internal/config"
)

func main() {
    // Validation runs automatically
    cfg, err := config.Load("gometa.yaml")
    if err != nil {
        // Error includes all validation failures with suggestions
        log.Fatal(err)
    }

    // Config is guaranteed to be valid here
    log.Println("Config loaded successfully:", cfg.Project.Name)
}
```

#### Manual Validation

You can also validate a config manually:

```go
package main

import (
    "log"
    "github.com/kousha/gometa/internal/config"
)

func main() {
    // Create config programmatically
    cfg := &config.Config{
        Version: "1.0",
        Project: config.ProjectConfig{
            Name:   "myapp",
            Module: "github.com/user/myapp",
            Root:   ".",
        },
        // ... more fields ...
    }

    // Validate manually
    if err := config.Validate(cfg); err != nil {
        log.Fatal("Config validation failed:", err)
    }

    log.Println("Config is valid")
}
```

### Adding Custom Validators

To add a new custom validator:

1. **Define the validator function**:

```go
// validateCustomRule checks a custom validation rule
func validateCustomRule(fl validator.FieldLevel) bool {
    value := fl.Field().String()
    // Your validation logic here
    return isValid(value)
}
```

2. **Register in init()**:

```go
func init() {
    validate = validator.New()
    validate.RegisterValidation("paths_differ", validatePathsDiffer)
    validate.RegisterValidation("valid_path_format", validatePathFormat)
    validate.RegisterValidation("custom_rule", validateCustomRule) // Add here
}
```

3. **Add struct tag**:

```go
type MyConfig struct {
    Field string `yaml:"field" validate:"required,custom_rule"`
}
```

4. **Add suggestion**:

```go
func suggestFix(field, value, tag string) string {
    switch {
    // ... existing cases ...
    case tag == "custom_rule":
        return "your helpful suggestion here"
    default:
        return ""
    }
}
```

### Handling Validation Errors

Parse validation errors in your application:

```go
_, err := config.Load("gometa.yaml")
if err != nil {
    if strings.Contains(err.Error(), "configuration validation failed") {
        // This is a validation error
        // Error message includes all failures with suggestions
        fmt.Println("Configuration is invalid:")
        fmt.Println(err.Error())
        os.Exit(1)
    }

    // Other error (e.g., file not found, parse error)
    log.Fatal(err)
}
```

## Testing Guide

### Testing Your Configuration

Create a test to verify your configuration is valid:

```go
func TestConfigIsValid(t *testing.T) {
    cfg, err := config.Load("gometa.yaml")
    if err != nil {
        t.Fatalf("Config validation failed: %v", err)
    }

    // Additional checks
    if cfg.Project.Name == "" {
        t.Error("Project name should not be empty")
    }
}
```

### Testing Validation Rules

Test that invalid configs are rejected:

```go
func TestInvalidConfigRejected(t *testing.T) {
    cfg := config.DefaultConfig()
    cfg.Logging.Level = "invalid"

    err := config.Validate(cfg)
    if err == nil {
        t.Fatal("Expected validation error, got nil")
    }

    if !strings.Contains(err.Error(), "logging.level") {
        t.Errorf("Error should mention logging.level, got: %v", err)
    }
}
```

## Troubleshooting

### Common Validation Errors

**Error**: `logging.level: validation failed on tag 'oneof'`
**Cause**: Invalid log level
**Fix**: Use one of: debug, info, warn, error

**Error**: `paths: validation failed on tag 'paths_differ'`
**Cause**: Generated path is the same as models path
**Fix**: Use different directories for models and generated code

**Error**: `field 'X' is required, please provide a value`
**Cause**: Required field is missing or empty
**Fix**: Add the required field to your configuration

**Error**: `validation failed on tag 'valid_path_format'`
**Cause**: Path contains invalid characters or is empty
**Fix**: Provide a valid directory path (e.g., './app/models')

## Performance Considerations

### Validation Performance

- **Validation time**: ~1.2μs per config (800x faster than 1ms target)
- **Error validation time**: ~1.9μs per config (1000x faster than 2ms target)
- **Thread-safe**: Safe for concurrent validation from multiple goroutines
- **Zero allocation**: Validator instance is created once at init time

### Optimization Tips

1. **Validate once**: Validation happens automatically during Load(), no need to call Validate() again
2. **Reuse configs**: Don't reload configuration on every request
3. **Cache results**: If you need the same config multiple times, load it once

## Security Considerations

### Path Validation Security

The validation system protects against:

1. **Null byte injection**: Paths with `\x00` are rejected
2. **Control characters**: Paths with `\t`, `\n`, `\r` are rejected
3. **Empty paths**: Required paths cannot be empty

**Note**: Path traversal (e.g., `../../../etc/passwd`) is NOT blocked at the config level. This is intentional - path security should be enforced at the file I/O level, not configuration level.

### Thread Safety

The validator instance is safe for concurrent use:
- Initialized once in `init()`
- No mutable shared state
- No synchronization needed

## Future Enhancements

### Planned Features (P2/P3)

1. **Path Accessibility Validation**
   - Check if paths are readable/writable
   - Register `validatePathAccessible()` validator
   - Add struct tag: `path_accessible`

2. **Validation Profiles**
   - Strict mode: All rules enforced
   - Permissive mode: Only critical rules
   - Custom mode: User-defined rules

3. **Validation Warnings**
   - Non-fatal issues (e.g., unusual paths)
   - Deprecation warnings
   - Performance warnings

4. **Field-Level Validation**
   - Validate specific fields only
   - Useful for interactive config editors

## Related Documentation

- `internal/config/config.go` - Config struct definitions
- `internal/config/loader.go` - Config loading functions
- `internal/config/defaults.go` - Default configuration values
- `CLAUDE.md` - Development patterns and best practices
- `ARCHITECTURE.md` - Overall system architecture

## API Reference

### Public Functions

```go
// Validate validates the entire configuration
func Validate(cfg *Config) error

// Thread-safe, returns detailed errors with suggestions
```

### Custom Validators

```go
// validatePathsDiffer ensures generated != models path
func validatePathsDiffer(fl validator.FieldLevel) bool

// validatePathFormat ensures valid directory syntax
func validatePathFormat(fl validator.FieldLevel) bool

// validatePathAccessible checks if path is accessible (not registered)
func validatePathAccessible(fl validator.FieldLevel) bool
```

### Helper Functions

```go
// formatValidationError formats errors with suggestions
func formatValidationError(err error) error

// fieldPath converts field name to dot notation
func fieldPath(e validator.FieldError) string

// suggestFix returns helpful suggestion for validation failure
func suggestFix(field, value, tag string) string
```

## Changelog

### Version 1.0.0 (2025-11-08)

**Added**:
- Configuration validation using go-playground/validator/v10
- Required field validation
- Log level validation (debug, info, warn, error)
- Log format validation (text, json)
- Path format validation (security-conscious)
- Cross-field validation (paths must differ)
- Detailed error messages with suggestions
- Thread-safe validation
- Comprehensive test suite (89.9% coverage)
- Performance benchmarks (< 2μs per validation)

**Documentation**:
- Package-level documentation
- Function-level documentation
- Validation rules table
- Example validation errors
- Integration guide
- Testing guide
- Troubleshooting guide

---

**Generated by**: doc-agent
**Date**: 2025-11-08
**Status**: Documentation Complete - Ready for Release
