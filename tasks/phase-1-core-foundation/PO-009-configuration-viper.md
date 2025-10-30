---
title: PO 009 configuration viper
type: task-definition
description: Comprehensive documentation for po
audience:
- developers
- product-managers
- ai-systems
tags:
- po-009
- task-definition
- po
- 009
- configuration
- viper
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Description
  - Requirements
  - Acceptance Criteria
  - Technical Design
  - Implementation Tasks
  - Files to Modify
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for po
language: go
complexity: intermediate
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: implementation-guide
  context_importance: 6
  key_concepts:
  - Description
  - Requirements
  - Acceptance Criteria
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# PO-009: Configuration System with Viper

**Status**: ✅ COMPLETED
**Score**: 9/10
**Priority**: P0 (Critical)
**Phase**: Phase 1 - Core Foundation
**Assigned**: Unassigned
**Created**: 2025-10-29
**Estimated**: 3 days

## Description

Integrate Viper configuration library to support multiple configuration formats (YAML, JSON, TOML), environment variable overrides, and configuration watching. Replace the simple DefaultConfig() with a robust, flexible configuration system.

## Requirements

- [ ] Integrate spf13/viper library
- [ ] Support YAML configuration files (primary)
- [ ] Support JSON and TOML formats
- [ ] Environment variable overrides (GOMETA_* prefix)
- [ ] Configuration file watching (optional)
- [ ] Default configuration values
- [ ] Configuration validation
- [ ] Multi-environment support (dev, prod)

## Acceptance Criteria

- [ ] Load configuration from gometa.yaml
- [ ] Environment variables override file config
- [ ] All existing Config fields supported
- [ ] Validation ensures required fields present
- [ ] Configuration hot-reload works (optional)
- [ ] Documentation with examples
- [ ] Test coverage >80%
- [ ] No breaking changes to existing code

## Technical Design

### Configuration File Structure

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
    exclude: ["*_test.go"]

  generator:
    enabled: true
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

### Environment Overrides

```bash
GOMETA_PROJECT_NAME=myapp
GOMETA_PATHS_MODELS=./models
GOMETA_LOGGING_LEVEL=debug
```text

### API Design

```go
// Enhanced Config struct
type Config struct {
    Version string
    Project ProjectConfig
    Paths   PathsConfig
    Modules ModulesConfig
    Logging LoggingConfig
    Plugins PluginsConfig
}

// Loading functions
func LoadConfig(path string) (*Config, error)
func LoadConfigWithDefaults() (*Config, error)
func (c *Config) Validate() error
func (c *Config) Watch(callback func(*Config)) error
```text

## Implementation Tasks

1. [ ] Add Viper dependency (go get github.com/spf13/viper)
2. [ ] Design complete Config structure
3. [ ] Implement LoadConfig() with Viper
4. [ ] Add environment variable support
5. [ ] Create default configuration
6. [ ] Implement validation (PO-010)
7. [ ] Add file watching (optional)
8. [ ] Create example configuration files
9. [ ] Update documentation
10. [ ] Write tests

## Files to Modify

### Modified Files

- `GoMeta/core/config.go` - Enhance with Viper
- `GoMeta/core/config_test.go` - Add tests
- `GoMeta/go.mod` - Add viper dependency

### New Files

- `gometa.example.yaml` - Example config
- `gometa.dev.yaml` - Development config
- `gometa.prod.yaml` - Production config
- `docs/CONFIGURATION.md` - Config documentation

## Dependencies

**Depends On**:

- None (standalone enhancement)

**Blocks**:

- PO-010: Configuration Validation (extends this)
- All modules (need config to run)

## Testing Requirements

### Unit Tests

- [ ] Load YAML configuration
- [ ] Load JSON configuration
- [ ] Environment variable overrides
- [ ] Default values
- [ ] Invalid configuration
- [ ] Missing configuration file
- [ ] Configuration merging

### Integration Tests

- [ ] Runtime uses loaded configuration
- [ ] Modules access configuration
- [ ] Hot reload (if implemented)

## External Dependencies

```go
// Add to go.mod
require (
    github.com/spf13/viper v1.18.2
)
```text

## Migration Strategy

### Backward Compatibility

Ensure existing code using DefaultConfig() continues to work:

```go
// Old way (still works)
config := core.DefaultConfig()

// New way (recommended)
config, err := core.LoadConfigWithDefaults()
if err != nil {
    config = core.DefaultConfig() // fallback
}
```text

### Migration Steps

1. Add Viper without breaking changes
2. Update main.go to use new config loading
3. Create example configuration files
4. Document migration path
5. Deprecate DefaultConfig() (Phase 2)

## Success Metrics

- [ ] All configuration formats load correctly
- [ ] Environment overrides work
- [ ] No regression in existing functionality
- [ ] Test coverage >85%
- [ ] Documentation complete

## Documentation Needs

- [ ] Configuration reference (all fields)
- [ ] Environment variable list
- [ ] Examples for common scenarios
- [ ] Migration guide
- [ ] Best practices

## Example Usage

```go
// In main.go
func main() {
    // Load configuration
    config, err := core.LoadConfig("gometa.yaml")
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // Validate
    if err := config.Validate(); err != nil {
        log.Fatalf("Invalid config: %v", err)
    }

    // Create runtime
    runtime := core.NewRuntime(config)

    // Optional: Watch for changes
    config.Watch(func(newConfig *Config) {
        log.Println("Configuration reloaded")
    })

    // Run
    runtime.Init()
    runtime.Run()
    runtime.Shutdown()
}
```text

## Risks & Considerations

### Risks

- **Breaking Changes**: Changing config structure could break existing code
- **Complexity**: Viper adds complexity
- **Dependencies**: New external dependency

### Mitigation

- Maintain backward compatibility
- Provide clear migration path
- Keep configuration simple initially
- Document thoroughly

## Notes

Viper is the de-facto standard for Go configuration management. It's used by major projects like:

- Hugo
- Kubernetes
- Docker CLI

This will provide a solid foundation for all configuration needs.

## Related Tasks

- PO-010: Configuration Validation (next step)
- PO-014: Structured Logging (uses log config)
- Phase 2: All modules will use configuration
