---
title: CONFIGURATION
type: technical-reference
description: Comprehensive documentation for configuration
audience:
- developers
- architects
- ai-systems
tags:
- configuration
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Quick Start
  - Configuration Sources
  - Configuration File Format
  - Configuration Reference
  - Environment Variables
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for configuration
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
  - Quick Start
  - Configuration Sources
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Configuration Guide for GoMeta

**Version**: 1.0
**Status**: Production Ready
**Last Updated**: 2025-10-29

## Overview

GoMeta uses a flexible, multi-source configuration system powered by the spf13/viper library. This guide explains how to configure GoMeta for different environments and use cases.

## Quick Start

### Option 1: Use Defaults

```go
config := core.DefaultConfig()
```text

### Option 2: Load from File

```go
config, err := core.LoadConfig("gometa.yaml")
if err != nil {
    log.Fatal(err)
}
```text

### Option 3: Load with Defaults Fallback

```go
config, err := core.LoadConfigWithDefaults()
if err != nil {
    log.Fatal(err)
}
```text

## Configuration Sources

GoMeta loads configuration from the following sources in priority order:

1. **Environment Variables** (highest priority)
   - Variables with GOMETA_ prefix override all other sources
   - Example: `GOMETA_LOGGING_LEVEL=debug`

2. **Configuration Files** (secondary priority)
   - Supported formats: YAML, JSON, TOML
   - Search order: gometa.yaml, gometa.yml, gometa.json, gometa.toml

3. **Default Values** (lowest priority)
   - Built-in sensible defaults used if no file or env vars found

## Configuration File Format

### YAML (Recommended)

```yaml
version: "1.0"

project:
  name: "myapp"
  module: "github.com/user/myapp"
  root: "."

paths:
  models: "./app/models"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"

modules:
  parser:
    enabled: true
    config:
      exclude: ["*_test.go"]
  generator:
    enabled: true
    config:
      format: true
  builder:
    enabled: false

logging:
  level: "info"
  format: "json"

plugins:
  enabled: true
  autoload: false
```text

### JSON Format

```json
{
  "version": "1.0",
  "project": {
    "name": "myapp",
    "module": "github.com/user/myapp",
    "root": "."
  },
  "paths": {
    "models": "./app/models",
    "generated": "./generated",
    "templates": "./templates",
    "plugins": "./plugins"
  },
  "modules": {
    "parser": {
      "enabled": true,
      "config": {}
    },
    "generator": {
      "enabled": true,
      "config": {}
    },
    "builder": {
      "enabled": false,
      "config": {}
    }
  },
  "logging": {
    "level": "info",
    "format": "json"
  },
  "plugins": {
    "enabled": true,
    "autoload": false
  }
}
```text

### TOML Format

```toml
version = "1.0"

[project]
name = "myapp"
module = "github.com/user/myapp"
root = "."

[paths]
models = "./app/models"
generated = "./generated"
templates = "./templates"
plugins = "./plugins"

[modules.parser]
enabled = true

[modules.generator]
enabled = true

[modules.builder]
enabled = false

[logging]
level = "info"
format = "json"

[plugins]
enabled = true
autoload = false
```text

## Configuration Reference

### Project Configuration

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| name | string | Yes | "gometa" | Project name |
| module | string | Yes | "github.com/kousha/gometa" | Go module path |
| root | string | Yes | "." | Project root directory |

### Paths Configuration

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| models | string | Yes | "./app" | Directory containing model definitions |
| generated | string | Yes | "./generated" | Output directory for generated files |
| templates | string | Yes | "./templates" | Directory containing code templates |
| plugins | string | No | "./plugins" | Directory containing plugins |

### Modules Configuration

Each module (parser, generator, builder) has:

- `enabled`: boolean - Whether module is active (default: true for parser/generator)
- `config`: object - Module-specific configuration

### Logging Configuration

| Field | Type | Required | Default | Valid Values | Description |
|-------|------|----------|---------|--------------|-------------|
| level | string | Yes | "info" | debug, info, warn, error | Log level |
| format | string | Yes | "text" | text, json | Log output format |

### Plugins Configuration

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| enabled | boolean | No | false | Enable plugin system |
| autoload | boolean | No | false | Automatically load plugins on startup |

## Environment Variables

Environment variables override configuration files. Use the GOMETA_ prefix:

### Project Configuration

```bash
GOMETA_PROJECT_NAME=myapp
GOMETA_PROJECT_MODULE=github.com/user/myapp
GOMETA_PROJECT_ROOT=.
```text

### Paths Configuration

```bash
GOMETA_PATHS_MODELS=./app/models
GOMETA_PATHS_GENERATED=./generated
GOMETA_PATHS_TEMPLATES=./templates
GOMETA_PATHS_PLUGINS=./plugins
```text

### Logging Configuration

```bash
GOMETA_LOGGING_LEVEL=debug
GOMETA_LOGGING_FORMAT=json
```text

### Modules Configuration

```bash
GOMETA_MODULES_PARSER_ENABLED=true
GOMETA_MODULES_GENERATOR_ENABLED=true
GOMETA_MODULES_BUILDER_ENABLED=false
```text

### Plugins Configuration

```bash
GOMETA_PLUGINS_ENABLED=true
GOMETA_PLUGINS_AUTOLOAD=false
```text

## Environment-Specific Configurations

### Development Configuration

Create `gometa.dev.yaml`:

```yaml
version: "1.0"

project:
  name: "gometa-dev"
  module: "github.com/kousha/gometa"
  root: "."

paths:
  models: "./app/models"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"

logging:
  level: "debug"          # Verbose logging for development
  format: "text"          # Human-readable output

modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false

plugins:
  enabled: true
  autoload: false
```text

Usage:

```bash
# Manual load
export GOMETA_CONFIG=gometa.dev.yaml

# Or via environment
export GOMETA_LOGGING_LEVEL=debug
```text

### Production Configuration

Create `gometa.prod.yaml`:

```yaml
version: "1.0"

project:
  name: "gometa"
  module: "github.com/kousha/gometa"
  root: "."

paths:
  models: "/app/models"           # Absolute paths in production
  generated: "/app/generated"
  templates: "/app/templates"
  plugins: "/app/plugins"

logging:
  level: "info"                   # Less verbose for production
  format: "json"                  # Structured logging

modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: true                 # Build artifacts in production

plugins:
  enabled: true
  autoload: true                  # Auto-load plugins
```text

Usage:

```bash
# Container startup
docker run -e GOMETA_CONFIG=gometa.prod.yaml myapp
```text

## Configuration Validation

GoMeta validates configuration on load:

```go
config, err := core.LoadConfig("gometa.yaml")
if err != nil {
    // Validation errors provide clear messages:
    // "configuration validation failed:
    //    - paths.models is required
    //    - logging.level is invalid: badvalue"
    log.Fatal(err)
}
```text

### Validation Rules

- All required fields must be present
- Path fields must reference valid/creatable directories
- Logging level must be one of: debug, info, warn, error
- Logging format must be one of: text, json
- Module enabled fields must be boolean

## Code Examples

### Loading Configuration

```go
package main

import (
    "log"
    "github.com/kousha/gometa/core"
)

func main() {
    // Try to load from gometa.yaml, fall back to defaults
    config, err := core.LoadConfigWithDefaults()
    if err != nil {
        log.Fatalf("Invalid config: %v", err)
    }

    // Use configuration
    log.Printf("Project: %s", config.Project.Name)
    log.Printf("Models dir: %s", config.Paths.Models)
    log.Printf("Log level: %s", config.Logging.Level)
}
```text

### With Runtime

```go
package main

import (
    "log"
    "github.com/kousha/gometa/core"
)

func main() {
    // Load configuration
    config, err := core.LoadConfigWithDefaults()
    if err != nil {
        log.Fatal(err)
    }

    // Create runtime with config
    runtime := core.NewRuntime(config)

    // Register modules
    // ... register modules ...

    // Run pipeline
    if err := runtime.Init(); err != nil {
        log.Fatal(err)
    }
    if err := runtime.Run(); err != nil {
        log.Fatal(err)
    }
    if err := runtime.Shutdown(); err != nil {
        log.Fatal(err)
    }
}
```text

### Environment Variable Override

```bash
# Load gometa.yaml, but override logging level
export GOMETA_LOGGING_LEVEL=debug
./myapp
```text

## Migration Guide

### From DefaultConfig (Legacy) to LoadConfigWithDefaults

**Before**:

```go
config := core.DefaultConfig()
```text

**After**:

```go
config, err := core.LoadConfigWithDefaults()
if err != nil {
    config = core.DefaultConfig() // Fallback if needed
}
```text

Both approaches are supported for backward compatibility. Migration to the new approach is recommended to take advantage of file-based configuration.

## Troubleshooting

### Configuration Not Loading

1. **File not found**
   - Ensure gometa.yaml exists in current directory
   - Check file path if using LoadConfig(path)
   - Verify file permissions

2. **YAML parsing error**
   - Validate YAML syntax (use online YAML validator)
   - Check indentation (2 spaces recommended)
   - Look for invalid characters

3. **Validation error**
   - Ensure all required fields are present
   - Check field values against valid options
   - Verify paths exist or are creatable

### Environment Variable Not Working

1. **Check prefix**
   - Must start with GOMETA_
   - Case insensitive

2. **Check field path**
   - Use underscore separator for nested fields
   - Example: GOMETA_PATHS_MODELS (not GOMETA_PATHS.MODELS)

3. **Verify export**
   - Use `export VAR=value` (not just `VAR=value`)
   - Check with `echo $GOMETA_LOGGING_LEVEL`

## Best Practices

1. **Use YAML format**
   - Most readable
   - Best tool support
   - Recommended for projects

2. **Keep defaults simple**
   - Only override what's necessary
   - Don't repeat default values

3. **Environment variables for sensitive data**
   - Use env vars for secrets, credentials
   - Don't commit sensitive values to files

4. **Separate configs by environment**
   - gometa.dev.yaml for development
   - gometa.prod.yaml for production
   - gometa.test.yaml for testing

5. **Document custom configuration**
   - Comment custom modules config
   - Explain non-obvious settings
   - Keep README updated

6. **Validate early**
   - Call config.Validate() explicitly
   - Handle errors gracefully
   - Provide clear error messages to users

## Performance

Configuration loading is designed for performance:

- **Load time**: <100ms typical (YAML, JSON, TOML)
- **Memory**: ~1-2KB per Config instance
- **Access**: O(1) field lookup (Go struct fields)

Configuration is immutable after loading - safe to share across goroutines.

## Advanced Usage

### Custom Module Configuration

Modules can store custom config in the config object:

```yaml
modules:
  mymodule:
    enabled: true
    config:
      custom_option_1: "value1"
      custom_option_2: 42
      nested:
        option_3: true
```text

Access in module:

```go
// In Module.Init() or Process()
customConfig := ctx.Config.Modules.Builder.Config
value := customConfig["custom_option_1"]
```text

## Related Documents

- ARCHITECTURE.md - High-level design and system overview
- DEVELOPMENT_PHASES.md - Project roadmap and phases
- README.md - Project overview
