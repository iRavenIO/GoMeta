# Configuration Validation Guide

**Document Type**: Developer Guide
**Audience**: GoMeta Users, Developers
**Last Updated**: 2025-11-08
**Related Issue**: #302 (Task 1.5.5)

---

## Overview

GoMeta provides comprehensive configuration validation through the `Config.Validate()` method. This guide explains how validation works, what rules are enforced, and how to handle validation errors.

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [Validation Architecture](#validation-architecture)
3. [Validation Rules](#validation-rules)
4. [Error Messages](#error-messages)
5. [Custom Validators](#custom-validators)
6. [Examples](#examples)
7. [Troubleshooting](#troubleshooting)

---

## Quick Start

### Automatic Validation

Configuration validation happens **automatically** when you load configuration:

```go
package main

import (
    "log"
    "github.com/kousha/gometa/core"
)

func main() {
    // Validation happens automatically
    config, err := core.LoadConfig("gometa.yaml")
    if err != nil {
        log.Fatal(err)  // Will contain detailed validation errors
    }

    // Config is guaranteed to be valid at this point
    log.Printf("Loaded valid config for project: %s", config.Project.Name)
}
```

### Manual Validation

You can also validate configuration manually:

```go
config := core.DefaultConfig()

// Modify config...
config.Logging.Level = "trace"  // Invalid level

// Manually validate
if err := config.Validate(); err != nil {
    log.Fatal(err)
    // Error: logging.level: must be one of [debug, info, warn, error], got 'trace'
    //        Suggested fix: Change to a valid log level
}
```

---

## Validation Architecture

### Two-Phase Validation

Config.Validate() uses a two-phase approach:

```
┌─────────────────────────────────────────┐
│         Phase 1: Struct Validation      │
│  (go-playground/validator with tags)    │
│                                         │
│  - Required fields present              │
│  - Field format validation              │
│  - Type-specific rules                  │
└─────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────┐
│      Phase 2: Business Rule Validation  │
│       (Custom validation logic)         │
│                                         │
│  - Cross-field dependencies             │
│  - File system checks                   │
│  - Semantic validation                  │
└─────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────┐
│         Aggregate & Format Errors       │
│                                         │
│  - Combine all errors                   │
│  - Add actionable suggestions           │
│  - Return user-friendly message         │
└─────────────────────────────────────────┘
```

### Thread Safety

The validator is **thread-safe**. Multiple goroutines can call `Validate()` simultaneously:

```go
var wg sync.WaitGroup
configs := []*Config{config1, config2, config3}

for _, cfg := range configs {
    wg.Add(1)
    go func(c *Config) {
        defer wg.Done()
        if err := c.Validate(); err != nil {
            log.Printf("Validation error: %v", err)
        }
    }(cfg)
}
wg.Wait()
```

---

## Validation Rules

### Required Fields

All critical configuration fields must be present:

```yaml
# ✅ Valid - all required fields present
version: "1.0"
project:
  name: "my-app"        # required
  module: "github.com/user/my-app"  # required
  root: "."             # required
paths:
  models: "./app"       # required
  generated: "./gen"    # required
logging:
  level: "info"         # required
  format: "text"        # required
  output: "stdout"      # required
```

```yaml
# ❌ Invalid - missing required fields
version: ""             # Error: version field is required
project:
  name: ""              # Error: project.name field is required
```

### Path Validation

#### Directory Existence

Certain directories must exist:

```yaml
# ✅ Valid - directory exists
paths:
  models: "./app"       # Must exist
```

```yaml
# ❌ Invalid - directory doesn't exist
paths:
  models: "./nonexistent"
# Error: paths.models: directory './nonexistent' does not exist
#        Suggested fix: Create it with: mkdir -p ./nonexistent
```

#### Directory Permissions

Models directory must be readable:

```yaml
paths:
  models: "./app"       # Must be readable
```

Generated directory can be created if it doesn't exist.

### Logging Validation

#### Log Level

Must be one of: `debug`, `info`, `warn`, `error`

```yaml
# ✅ Valid
logging:
  level: "info"         # Case-insensitive: INFO, Info, info all work

# ❌ Invalid
logging:
  level: "trace"
# Error: logging.level: must be one of [debug, info, warn, error], got 'trace'
#        Suggested fix: Change to a valid log level
```

#### Log Format

Must be one of: `text`, `json`

```yaml
# ✅ Valid
logging:
  format: "json"        # Case-insensitive

# ❌ Invalid
logging:
  format: "xml"
# Error: logging.format: must be one of [text, json], got 'xml'
#        Suggested fix: Change to a valid log format
```

#### Log Output

Must be one of: `stdout`, `stderr`

```yaml
# ✅ Valid
logging:
  output: "stdout"

# ❌ Invalid
logging:
  output: "file"
# Error: logging.output: must be one of [stdout, stderr], got 'file'
#        Suggested fix: Change to a valid log output
```

### Project Name Validation

Project names must contain only alphanumeric characters and dashes:

```yaml
# ✅ Valid
project:
  name: "my-app-123"    # Alphanumeric + dashes

# ❌ Invalid
project:
  name: "my app"        # Contains space
# Error: project.name: must contain only alphanumeric characters and dashes, got 'my app'
#        Suggested fix: Use only letters, numbers, and dashes (e.g., 'my-project-123')
```

### Business Rules

#### Templates Directory

If specified, templates directory must exist:

```yaml
# ✅ Valid
paths:
  templates: "./templates"  # Directory exists

# ❌ Invalid
paths:
  templates: "./missing-templates"
# Error: paths.templates is specified ('./missing-templates') but does not exist
#        Suggested fix: Create the directory with: mkdir -p ./missing-templates
```

#### Plugins Configuration

If plugins are enabled, plugins directory must be specified and exist:

```yaml
# ✅ Valid
plugins:
  enabled: true
paths:
  plugins: "./plugins"  # Directory exists

# ❌ Invalid - missing plugins directory
plugins:
  enabled: true
paths:
  plugins: ""
# Error: plugins.enabled is true but paths.plugins is not specified
#        Suggested fix: Set paths.plugins to a valid directory path (e.g., './plugins')
```

#### Project Root

Project root must exist and be a directory:

```yaml
# ✅ Valid
project:
  root: "."             # Current directory (always exists)

# ❌ Invalid - doesn't exist
project:
  root: "./nonexistent"
# Error: project.root ('./nonexistent') does not exist
#        Suggested fix: Create the directory with: mkdir -p ./nonexistent
```

---

## Error Messages

### Single Error Format

```
logging.level: must be one of [debug, info, warn, error], got 'trace'
  Suggested fix: Change to a valid log level
```

### Multiple Errors Format

All errors are aggregated and returned together:

```
Configuration validation failed:
  - version: field is required but was not provided
    Suggested fix: Add 'version' to your configuration file
  - project.name: must contain only alphanumeric characters and dashes, got 'my app'
    Suggested fix: Use only letters, numbers, and dashes (e.g., 'my-project-123')
  - logging.level: must be one of [debug, info, warn, error], got 'trace'
    Suggested fix: Change to a valid log level
  - logging.format: must be one of [text, json], got 'xml'
    Suggested fix: Change to a valid log format
```

### Error Structure

Each error contains:
1. **Field path** - YAML path to the invalid field (e.g., `logging.level`)
2. **Problem description** - What's wrong with the value
3. **Actual value** - What value was provided (if applicable)
4. **Suggested fix** - Actionable suggestion to fix the issue

---

## Custom Validators

### Available Custom Validators

GoMeta provides these custom validation tags:

| Tag | Purpose | Example |
|-----|---------|---------|
| `direxists` | Directory must exist | `validate:"direxists"` |
| `dirreadable` | Directory must be readable | `validate:"dirreadable"` |
| `dirwritable` | Directory must be writable | `validate:"dirwritable"` |
| `loglevel` | Valid log level | `validate:"loglevel"` |
| `logformat` | Valid log format | `validate:"logformat"` |
| `logoutput` | Valid log output | `validate:"logoutput"` |
| `alphanum_dash` | Alphanumeric + dashes only | `validate:"alphanum_dash"` |

### Usage in Struct Tags

```go
type Config struct {
    Project ProjectConfig `mapstructure:"project"`
    Paths   PathsConfig   `mapstructure:"paths"`
    Logging LoggingConfig `mapstructure:"logging"`
}

type ProjectConfig struct {
    Name   string `mapstructure:"name" validate:"required,alphanum_dash"`
    Module string `mapstructure:"module" validate:"required"`
    Root   string `mapstructure:"root" validate:"required,direxists"`
}

type PathsConfig struct {
    Models    string `mapstructure:"models" validate:"required,direxists"`
    Generated string `mapstructure:"generated" validate:"required"`
    Templates string `mapstructure:"templates" validate:"omitempty,direxists"`
}

type LoggingConfig struct {
    Level  string `mapstructure:"level" validate:"required,loglevel"`
    Format string `mapstructure:"format" validate:"required,logformat"`
    Output string `mapstructure:"output" validate:"required,logoutput"`
}
```

---

## Examples

### Example 1: Valid Configuration

```yaml
# gometa.yaml
version: "1.0"

project:
  name: "blog-api"
  module: "github.com/myuser/blog-api"
  root: "."

paths:
  models: "./app/domain"
  generated: "./app/generated"
  templates: "./templates"
  plugins: "./plugins"

modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false

logging:
  level: "info"
  format: "json"
  output: "stdout"

plugins:
  enabled: false
  autoload: false

database:
  dialect: "postgres"
```

```go
config, err := core.LoadConfig("gometa.yaml")
if err != nil {
    log.Fatal(err)
}
// Success! Config is valid
```

### Example 2: Invalid Configuration (Multiple Errors)

```yaml
# gometa.yaml
version: ""                    # Error 1: Missing required field

project:
  name: "my blog"              # Error 2: Contains space
  module: "github.com/user/blog"
  root: "./nonexistent"        # Error 3: Directory doesn't exist

paths:
  models: ""                   # Error 4: Missing required field
  generated: "./gen"

logging:
  level: "trace"               # Error 5: Invalid log level
  format: "xml"                # Error 6: Invalid format
  output: "file"               # Error 7: Invalid output

plugins:
  enabled: true                # Error 8: Plugins path not specified
```

```go
config, err := core.LoadConfig("gometa.yaml")
if err != nil {
    fmt.Println(err)
}
```

**Output**:
```
Configuration validation failed:
  - version: field is required but was not provided
    Suggested fix: Add 'version' to your configuration file
  - project.name: must contain only alphanumeric characters and dashes, got 'my blog'
    Suggested fix: Use only letters, numbers, and dashes (e.g., 'my-project-123')
  - project.root: directory './nonexistent' does not exist
    Suggested fix: Create it with: mkdir -p ./nonexistent
  - paths.models: field is required but was not provided
    Suggested fix: Add 'paths.models' to your configuration file
  - logging.level: must be one of [debug, info, warn, error], got 'trace'
    Suggested fix: Change to a valid log level
  - logging.format: must be one of [text, json], got 'xml'
    Suggested fix: Change to a valid log format
  - logging.output: must be one of [stdout, stderr], got 'file'
    Suggested fix: Change to a valid log output
  - plugins.enabled is true but paths.plugins is not specified
    Suggested fix: Set paths.plugins to a valid directory path (e.g., './plugins')
```

### Example 3: Programmatic Validation

```go
package main

import (
    "fmt"
    "github.com/kousha/gometa/core"
)

func main() {
    // Start with defaults
    config := core.DefaultConfig()

    // Customize
    config.Project.Name = "my-custom-app"
    config.Logging.Level = "debug"
    config.Logging.Format = "json"

    // Validate before using
    if err := config.Validate(); err != nil {
        fmt.Printf("Invalid configuration: %v\n", err)
        return
    }

    // Config is valid, proceed
    fmt.Println("Configuration is valid!")
}
```

### Example 4: Validation in Tests

```go
func TestConfigValidation(t *testing.T) {
    tests := []struct {
        name      string
        config    *core.Config
        wantError bool
        errorMsg  string
    }{
        {
            name:      "valid config",
            config:    validConfig(),
            wantError: false,
        },
        {
            name:      "missing version",
            config:    configWithMissingVersion(),
            wantError: true,
            errorMsg:  "version: field is required",
        },
        {
            name:      "invalid log level",
            config:    configWithInvalidLogLevel(),
            wantError: true,
            errorMsg:  "logging.level: must be one of",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.config.Validate()

            if tt.wantError && err == nil {
                t.Error("expected error but got nil")
            }

            if !tt.wantError && err != nil {
                t.Errorf("unexpected error: %v", err)
            }

            if tt.wantError && err != nil {
                if !strings.Contains(err.Error(), tt.errorMsg) {
                    t.Errorf("error message should contain '%s', got: %v",
                        tt.errorMsg, err)
                }
            }
        })
    }
}
```

---

## Troubleshooting

### Common Validation Errors

#### Error: "field is required but was not provided"

**Problem**: A required configuration field is missing or empty.

**Solution**: Add the field to your configuration file:
```yaml
# Before (missing)
project:
  module: "github.com/user/app"

# After (fixed)
project:
  name: "my-app"        # Added required field
  module: "github.com/user/app"
```

#### Error: "directory does not exist"

**Problem**: A required directory doesn't exist.

**Solution**: Create the directory:
```bash
# Error says: paths.models: directory './app' does not exist
mkdir -p ./app
```

#### Error: "must be one of [...]"

**Problem**: Invalid enumeration value (log level, format, etc.).

**Solution**: Use one of the valid values:
```yaml
# Before (invalid)
logging:
  level: "trace"

# After (fixed)
logging:
  level: "debug"        # Use: debug, info, warn, or error
```

#### Error: "must contain only alphanumeric characters and dashes"

**Problem**: Project name contains invalid characters.

**Solution**: Remove spaces and special characters:
```yaml
# Before (invalid)
project:
  name: "my app!"

# After (fixed)
project:
  name: "my-app"        # Use only: a-z, A-Z, 0-9, -
```

### Debugging Validation Issues

#### Enable Debug Logging

```yaml
logging:
  level: "debug"        # Shows detailed validation information
```

#### Validate Step by Step

```go
config := core.DefaultConfig()

// Validate default config (should always pass)
if err := config.Validate(); err != nil {
    log.Printf("Default config invalid: %v", err)
}

// Modify one field at a time
config.Project.Name = "test-app"
if err := config.Validate(); err != nil {
    log.Printf("After changing project name: %v", err)
}

// Continue modifying and validating...
```

#### Check File Permissions

```bash
# Check if directory exists and is readable
ls -la ./app

# Check directory permissions
stat ./app

# Fix permissions if needed
chmod u+r ./app        # Add read permission
chmod u+w ./generated  # Add write permission
```

---

## Best Practices

### 1. Always Use LoadConfig() or LoadConfigWithDefaults()

These functions automatically validate. Don't manually unmarshal YAML:

```go
// ✅ Good - automatic validation
config, err := core.LoadConfig("gometa.yaml")

// ❌ Bad - no validation
v := viper.New()
v.ReadInConfig()
config := &core.Config{}
v.Unmarshal(config)  // No validation!
```

### 2. Validate After Programmatic Changes

If you modify config programmatically, validate before using:

```go
config := core.DefaultConfig()
config.Logging.Level = "trace"  // Invalid!

// Validate before using
if err := config.Validate(); err != nil {
    log.Fatal(err)  // Catches invalid level
}
```

### 3. Create Required Directories Early

In Makefile or setup scripts:

```makefile
setup:
	mkdir -p app
	mkdir -p generated
	mkdir -p templates
	mkdir -p plugins
	@echo "Directories created"
```

### 4. Use Environment Variables for Overrides

Environment variables are validated too:

```bash
# This will be validated
export GOMETA_LOGGING_LEVEL=trace  # Invalid! Will fail validation

# This is valid
export GOMETA_LOGGING_LEVEL=debug  # Valid
```

### 5. Test Your Configuration

Always test configuration loading in CI/CD:

```bash
# In CI pipeline
go test ./core/... -v -run TestLoadConfig
```

---

## See Also

- **Configuration Reference**: Complete list of all configuration options
- **Custom Validators Guide**: How to add custom validation rules
- **Error Handling Best Practices**: Comprehensive error handling patterns
- **CLAUDE.md**: GoMeta development patterns and standards

---

## Summary

Config.Validate() provides:

- ✅ **Automatic validation** - Runs during config loading
- ✅ **Comprehensive rules** - Struct tags + business logic
- ✅ **Aggregated errors** - See all issues at once
- ✅ **Actionable suggestions** - Clear fixes for each error
- ✅ **Thread-safe** - Safe for concurrent validation
- ✅ **User-friendly** - Descriptive error messages

**Key Takeaway**: Configuration validation happens automatically when you use `LoadConfig()` or `LoadConfigWithDefaults()`. You get clear, actionable error messages for any validation failures.

---

**Document Version**: 1.0
**Last Updated**: 2025-11-08
**Maintainer**: GoMeta Core Team
**Related**: Issue #302, Task 1.5.5
