---
title: ARCHITECTURE PO 009
type: technical-reference
description: Comprehensive documentation for architecture
audience:
- developers
- architects
- ai-systems
tags:
- architecture
- po
- 009
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Executive Summary
  - Design Goals
  - High-Level Architecture
  - Enhanced Configuration Structure
  - Configuration File Format
  - API Design
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for architecture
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
  - Executive Summary
  - Design Goals
  - High-Level Architecture
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Architecture Design: PO-009 - Configuration System with Viper

**Design Date**: 2025-10-29
**Task**: PO-009 - Configuration System with Viper
**Status**: Architecture Complete
**Review**: Approved

## Executive Summary

This document provides the complete technical architecture for integrating spf13/viper into GoMeta's configuration system. The design maintains backward compatibility while providing a modern, flexible configuration management approach supporting multiple formats, environment overrides, and validation.

## Design Goals

1. **Backward Compatibility**: Existing DefaultConfig() must continue to work
2. **Flexibility**: Support multiple configuration sources (file, environment, defaults)
3. **Type Safety**: Leverage Go's type system for configuration validation
4. **Simplicity**: Keep configuration logic clean and maintainable
5. **Extensibility**: Support future modules' configuration needs

## High-Level Architecture

```text
Configuration Loading Flow:
────────────────────────────

Environment Variables (GOMETA_*)
         ↓
    Viper Service
         ↓
  Config File (YAML/JSON/TOML)
         ↓
   Default Values
         ↓
   Config Struct (Type-safe)
         ↓
   Validation Rules
         ↓
   Runtime Context
         ↓
   Modules Access Config
```text

**Key Principles**:

- Environment variables have highest priority (overrides everything)
- File-based configuration comes next
- Default values provide fallbacks
- All configuration is type-safe
- Validation is explicit and comprehensive

## Enhanced Configuration Structure

### Current Config (Existing)

```go
type Config struct {
    ProjectRoot  string
    ModelDir     string
    GeneratedDir string
    TemplatesDir string
    Verbose      bool
}
```text

### Enhanced Config (Proposed)

```go
type Config struct {
    // Version of the configuration format
    Version string

    // Project configuration
    Project ProjectConfig

    // Path configuration
    Paths PathsConfig

    // Module configuration
    Modules ModulesConfig

    // Logging configuration
    Logging LoggingConfig

    // Plugin system configuration
    Plugins PluginsConfig
}

// ProjectConfig contains project-level settings
type ProjectConfig struct {
    Name   string // Project name
    Module string // Go module name (e.g., github.com/user/myapp)
    Root   string // Project root directory
}

// PathsConfig contains all path configurations
type PathsConfig struct {
    Models    string // Model files directory
    Generated string // Generated output directory
    Templates string // Templates directory
    Plugins   string // Plugins directory
}

// ModulesConfig contains module-specific settings
type ModulesConfig struct {
    Parser    ModuleConfig
    Generator ModuleConfig
    Builder   ModuleConfig
}

// ModuleConfig represents configuration for a single module
type ModuleConfig struct {
    Enabled bool
    Config  map[string]interface{}
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
    Level  string // log level (debug, info, warn, error)
    Format string // log format (json, text)
}

// PluginsConfig contains plugin system settings
type PluginsConfig struct {
    Enabled  bool
    Autoload bool
}
```text

## Configuration File Format

### YAML Format (Primary)

```yaml
# gometa.yaml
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

### Environment Variable Overrides

```bash
# Single value override
GOMETA_PROJECT_NAME=myapp

# Nested path override
GOMETA_PATHS_MODELS=./models

# Boolean override
GOMETA_MODULES_PARSER_ENABLED=true

# Complex override
GOMETA_LOGGING_LEVEL=debug
```text

## API Design

### Configuration Loading Functions

#### 1. LoadConfig(path string) (*Config, error)

**Purpose**: Load configuration from specific file path
**Parameters**:

- path: File path to configuration file
**Returns**:
- *Config: Loaded configuration
- error: Error if loading fails
**Behavior**:
- Reads YAML/JSON/TOML based on file extension
- Applies environment variable overrides
- Returns error if file not found or malformed

#### 2. LoadConfigWithDefaults() (*Config, error)

**Purpose**: Load configuration with fallback to defaults
**Parameters**: None
**Returns**:

- *Config: Loaded configuration
- error: Error if loading fails (non-critical)
**Behavior**:
- Attempts to load gometa.yaml
- Falls back to defaults if file not found
- Applies environment variable overrides
- Never fails due to missing file

#### 3. (c *Config) Validate() error

**Purpose**: Validate configuration values
**Parameters**: Receiver Config
**Returns**:

- error: nil if valid, error with details if invalid
**Validation Rules**:
- ProjectRoot must not be empty
- Paths must be valid (absolute or relative to ProjectRoot)
- No circular path references
- Module config must have valid structure

#### 4. (c *Config) Watch(callback func(*Config)) error

**Purpose**: Watch for configuration file changes (optional)
**Parameters**:

- callback: Function to call when config changes
**Returns**:
- error: Error if watching fails
**Behavior**:
- Uses Viper's watch feature
- Calls callback with new config on changes
- Non-blocking callback execution
- Can be called multiple times to add multiple callbacks

#### 5. DefaultConfig() *Config

**Purpose**: Backward compatibility function
**Returns**:

- *Config: Default configuration
**Behavior**:
- Unchanged behavior (returns sensible defaults)
- Still available for existing code
- Documented as legacy (for migration to LoadConfigWithDefaults)

## Implementation Details

### Module 1: Configuration Structures

**File**: `GoMeta-HTTP/core/config.go`

**Components**:

1. Config struct - Main configuration object
2. ProjectConfig struct - Project metadata
3. PathsConfig struct - Path configuration
4. ModulesConfig struct - Module settings
5. LoggingConfig struct - Logging configuration
6. PluginsConfig struct - Plugin settings

**Key Functions**:

- `DefaultConfig() *Config` - Return defaults
- `LoadConfig(path string) (*Config, error)` - Load from file
- `LoadConfigWithDefaults() (*Config, error)` - Load with defaults
- `(c *Config) Validate() error` - Validate configuration
- `(c *Config) Watch(callback) error` - Watch for changes

### Module 2: Viper Integration

**Responsibility**: Viper service initialization and configuration

**Implementation Strategy**:

1. Create viper instance per configuration load
2. Set all defaults in Viper
3. Read environment variables with GOMETA_ prefix
4. Read configuration file
5. Unmarshal to Config struct

**Code Pattern**:

```go
func LoadConfig(path string) (*Config, error) {
    v := viper.New()

    // Set all defaults
    setDefaults(v)

    // Set environment variable binding
    v.SetEnvPrefix("GOMETA")
    v.AutomaticEnv()

    // Read configuration file
    v.SetConfigFile(path)
    if err := v.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    // Unmarshal to Config struct
    config := &Config{}
    if err := v.Unmarshal(config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }

    // Validate configuration
    if err := config.Validate(); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }

    return config, nil
}
```text

## Backward Compatibility Strategy

### Compatibility Layer

The existing `DefaultConfig()` function remains unchanged:

```go
func DefaultConfig() *Config {
    return &Config{
        Version: "1.0",
        Project: ProjectConfig{
            Name:   "gometa",
            Module: "github.com/kousha/gometa",
            Root:   ".",
        },
        Paths: PathsConfig{
            Models:    "./app",
            Generated: "./generated",
            Templates: "./templates",
            Plugins:   "./plugins",
        },
        Logging: LoggingConfig{
            Level:  "info",
            Format: "text",
        },
        Plugins: PluginsConfig{
            Enabled:  false,
            Autoload: false,
        },
    }
}
```text

### Migration Path

**Phase 1 (Current)**: Both systems coexist

- DefaultConfig() available
- LoadConfigWithDefaults() available
- Existing code continues to work

**Phase 2 (Future)**: Deprecation notice

- Document migration path
- Recommend LoadConfigWithDefaults()
- DefaultConfig() still works

**Phase 3 (Future)**: Removal

- DefaultConfig() removed in major version
- Migration guide provided

## Configuration File Discovery

### Search Paths (when using LoadConfigWithDefaults)

1. ./gometa.yaml (current directory)
2. ./gometa.json (if yaml not found)
3. ./gometa.toml (if json not found)
4. Use defaults if none found

### Format Detection

- Extension-based detection (.yaml, .json, .toml)
- Automatic format handling by Viper

## Environment Variable Convention

### Format

**Prefix**: GOMETA_
**Separator**:_ (underscore)
**Case**: Environment variables are case-insensitive (standard Go convention)

### Examples

```text
GOMETA_PROJECT_NAME → Config.Project.Name
GOMETA_PATHS_MODELS → Config.Paths.Models
GOMETA_LOGGING_LEVEL → Config.Logging.Level
GOMETA_MODULES_PARSER_ENABLED → Config.Modules.Parser.Enabled
```text

## Validation Design

### Validation Levels

1. **Structural**: Ensure all required fields are present
2. **Path**: Ensure paths are valid and accessible
3. **Semantic**: Ensure configuration makes logical sense
4. **Custom**: Allow modules to add custom rules

### Validation Implementation

```go
func (c *Config) Validate() error {
    var errs []string

    // Check required fields
    if c.Version == "" {
        errs = append(errs, "version field is required")
    }

    // Check paths
    if c.Paths.Models == "" {
        errs = append(errs, "paths.models is required")
    }
    if !isValidPath(c.Paths.Models) {
        errs = append(errs, fmt.Sprintf("paths.models is invalid: %s", c.Paths.Models))
    }

    // Return combined error if any
    if len(errs) > 0 {
        return fmt.Errorf("configuration validation failed:\n%s",
            strings.Join(errs, "\n"))
    }

    return nil
}
```text

## Testing Strategy

### Unit Test Coverage

1. **Loader Tests** (LoadConfig, LoadConfigWithDefaults)
   - YAML file loading
   - JSON file loading
   - TOML file loading
   - Missing file handling
   - Malformed file handling

2. **Environment Variable Tests**
   - Single variable override
   - Nested variable override
   - Multiple overrides
   - Case-insensitivity

3. **Validation Tests**
   - Valid configuration passes
   - Missing required fields detected
   - Invalid paths detected
   - Circular reference detection

4. **Compatibility Tests**
   - DefaultConfig() produces expected values
   - LoadConfigWithDefaults() matches DefaultConfig()
   - Environment variables override correctly

### Test Coverage Target

- Line coverage: >80%
- Branch coverage: >75%
- Critical paths: 100%

## Thread Safety

### Configuration Thread Safety

- Configuration objects are immutable after loading
- Safe to share across goroutines
- No locks required for read-only access

### Viper Instance Management

- Create new Viper instance per load operation
- Don't share global Viper instance
- Keep configuration loading deterministic

## Performance Characteristics

### Load Time

- Target: <100ms for typical configuration
- Measured on:
  - File read and parsing
  - Viper unmarshalling
  - Validation

### Runtime Access

- O(1) field access (Go struct fields)
- No runtime lookups after loading
- Memory overhead: ~1-2KB per Config instance

## Error Handling

### Error Categories

1. **File Not Found**: Return clear error with path

```text
   failed to read config: open gometa.yaml: no such file or directory
```text

2. **Malformed File**: Return parse error with context

```text
   failed to unmarshal config: line 5: invalid YAML syntax
```text

3. **Validation Error**: Return validation error with details

```text
   configuration validation failed:
   - paths.models is required
   - paths.models is invalid: /nonexistent/path
```text

4. **Environment Variable Error**: Return override error

```text
   invalid environment variable GOMETA_MODULES_PARSER_ENABLED: expected boolean
```text

## Example Configurations

### Development Configuration (gometa.dev.yaml)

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

modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false

logging:
  level: "debug"
  format: "text"

plugins:
  enabled: true
  autoload: false
```text

### Production Configuration (gometa.prod.yaml)

```yaml
version: "1.0"

project:
  name: "gometa"
  module: "github.com/kousha/gometa"
  root: "."

paths:
  models: "/app/models"
  generated: "/app/generated"
  templates: "/app/templates"
  plugins: "/app/plugins"

modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: true

logging:
  level: "info"
  format: "json"

plugins:
  enabled: true
  autoload: true
```text

## Integration Points

### With Runtime

- Config passed to Runtime during initialization
- Runtime provides config to modules via Context
- Modules read config via ctx.Get("config")

### With Modules

- Each module can have configuration section
- ModuleConfig struct provides flexible settings
- Modules validate their own configuration in Init()

### With CLI

- Command-line flags can override environment variables
- Configuration file specified via flag or env var
- Future integration with Cobra for full CLI support

## Risk Mitigation

### Risk 1: Version Conflicts with Viper

**Mitigation**: Use specific version constraint (v1.18.2+), test compatibility

### Risk 2: Configuration Drift Between Environments

**Mitigation**: Provide example files, documentation, validation

### Risk 3: Environment Variable Confusion

**Mitigation**: Clear naming convention, comprehensive documentation

### Risk 4: Performance Degradation

**Mitigation**: Load configuration once, reuse instance, no runtime lookups

## Future Enhancements

### Phase 2: Planned Additions

1. Configuration hot-reload with notifications
2. Configuration schema validation
3. Per-module configuration validation hooks
4. Configuration encryption for sensitive values

### Phase 3: Potential Additions

1. Configuration templating
2. Configuration inheritance/composition
3. Remote configuration support
4. Configuration audit logging

## Dependencies

### External Dependencies

- spf13/viper (v1.18.2+)

### Internal Dependencies

- core/context.go (for configuration sharing)
- None (self-contained module)

## Deployment Considerations

### Configuration File Distribution

- Include example files in repository
- Document configuration in README
- Provide environment variable reference
- Support both file and env var approaches

### Migration Strategy

- Keep DefaultConfig() available
- Document transition to LoadConfigWithDefaults()
- Provide side-by-side comparison
- Support phased migration

## Success Criteria

1. All acceptance criteria from PO-009 met
2. Test coverage >80%
3. Code review score ≥8/10
4. All example configurations load correctly
5. Environment variable overrides work as specified
6. Backward compatibility maintained
7. Documentation complete and accurate
