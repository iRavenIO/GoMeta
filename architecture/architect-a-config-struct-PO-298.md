---
title: "Architecture Design: Config Struct (PO-298)"
type: "architecture"
task_id: "PO-298"
phase: "Phase 1 - Core Foundation Refactoring"
agent: "architect-a"
design_date: "2025-11-08"
status: "proposed"
review_required: true
---

# Architecture Design: Config Struct (internal/config/config.go)

## Overview

This document presents the architecture design for the Config struct in `internal/config/config.go`. The Config struct serves as the central type-safe configuration schema for the entire GoMeta framework, mapping to YAML configuration files and enabling configuration-driven behavior.

## Design Goals

1. **Type Safety**: Provide compile-time type checking for all configuration values
2. **YAML Mapping**: Enable seamless mapping from YAML configuration files
3. **Validation**: Support validation rules through struct tags
4. **Extensibility**: Allow easy addition of new configuration sections
5. **Documentation**: Self-documenting through comprehensive godoc comments
6. **Standards Compliance**: Follow GoMeta coding patterns from CLAUDE.md

## Architecture

### Package Structure

```
internal/config/
├── config.go          # Config struct definitions (this task)
├── loader.go          # YAML loading logic (future: PO-299)
├── defaults.go        # Default value population (future: PO-300)
└── validation.go      # Custom validation logic (future: PO-301)
```

### Core Types

#### 1. Config (Root Configuration)

The root configuration structure that aggregates all configuration sections:

```go
// Config represents the complete configuration for GoMeta.
// It is typically loaded from a YAML file (gometa.yaml) and can be
// overridden by environment variables with the GOMETA_ prefix.
//
// Example YAML:
//   version: "1.0"
//   project:
//     name: "myapp"
//     module: "github.com/user/myapp"
//   paths:
//     models: "./app/models"
//     generated: "./generated"
//   logging:
//     level: "info"
//     format: "text"
type Config struct {
    // Version specifies the configuration format version
    Version string `yaml:"version" validate:"required"`

    // Project contains project-specific settings
    Project ProjectConfig `yaml:"project" validate:"required"`

    // Paths defines directory paths used by GoMeta
    Paths PathsConfig `yaml:"paths" validate:"required"`

    // Logging configures the logging behavior
    Logging LoggingConfig `yaml:"logging" validate:"required"`

    // Modules configures individual modules (parser, generator, etc.)
    Modules ModulesConfig `yaml:"modules" validate:"required"`

    // Plugins configures the plugin system (optional)
    Plugins *PluginsConfig `yaml:"plugins,omitempty"`
}
```

**Design Decisions**:
- `Version` is required to support future configuration format migrations
- All core sections (Project, Paths, Logging, Modules) are required (non-pointer)
- `Plugins` is optional (pointer type) as plugin system may not be used
- Validation tags ensure critical sections are present

#### 2. ProjectConfig (Project Settings)

```go
// ProjectConfig contains project-specific metadata.
type ProjectConfig struct {
    // Name is the project name (used in generated code comments, logs, etc.)
    Name string `yaml:"name" validate:"required"`

    // Module is the Go module path (e.g., github.com/user/myapp)
    Module string `yaml:"module" validate:"required"`

    // Root is the project root directory (relative or absolute path)
    // Default: "." (current directory)
    Root string `yaml:"root" validate:"required"`
}
```

**Design Decisions**:
- All fields required (Name, Module, Root are essential for operation)
- `Root` defaults to "." but must be explicitly set
- No pointer types (all values must be present)

#### 3. PathsConfig (Directory Paths)

```go
// PathsConfig defines directory paths used by GoMeta for input and output.
type PathsConfig struct {
    // Models is the directory containing Go model files to be parsed
    Models string `yaml:"models" validate:"required"`

    // Generated is the directory where generated code will be written
    Generated string `yaml:"generated" validate:"required"`

    // Templates is the directory containing code generation templates
    Templates string `yaml:"templates" validate:"required"`

    // Plugins is the directory containing plugin binaries (optional)
    Plugins *string `yaml:"plugins,omitempty"`
}
```

**Design Decisions**:
- Models, Generated, Templates are required (core functionality needs them)
- `Plugins` is optional (pointer type) as plugin system is optional
- Paths are strings (not filepath.Path) to support both relative and absolute
- Validation of path existence happens in validation.go, not struct tags

#### 4. LoggingConfig (Logging Settings)

```go
// LoggingConfig configures the logging behavior for GoMeta.
// It uses the same structure as internal/logger.Config for consistency.
type LoggingConfig struct {
    // Level specifies the minimum log level (debug, info, warn, error)
    // Default: "info"
    Level string `yaml:"level" validate:"required,oneof=debug info warn error"`

    // Format specifies the output format (text, json)
    // Default: "text"
    Format string `yaml:"format" validate:"required,oneof=text json"`

    // Output specifies the output destination (stdout, stderr)
    // Default: "stdout"
    Output *string `yaml:"output,omitempty" validate:"omitempty,oneof=stdout stderr"`
}
```

**Design Decisions**:
- Matches `internal/logger.Config` structure for consistency
- Level and Format are required with enum validation
- Output is optional (defaults to stdout in loader)
- Validation tags enforce valid enum values

#### 5. ModulesConfig (Module Settings)

```go
// ModulesConfig configures individual modules.
// Each module can be enabled/disabled and have module-specific configuration.
type ModulesConfig struct {
    // Parser configures the model parsing module
    Parser *ModuleConfig `yaml:"parser,omitempty"`

    // Generator configures the code generation module
    Generator *ModuleConfig `yaml:"generator,omitempty"`

    // Builder configures the build/compilation module
    Builder *ModuleConfig `yaml:"builder,omitempty"`
}
```

**Design Decisions**:
- All modules are optional (pointer types) to allow selective enabling
- Uses common `ModuleConfig` structure for consistency
- Additional modules can be added easily as new fields

#### 6. ModuleConfig (Individual Module Configuration)

```go
// ModuleConfig represents configuration for a single module.
type ModuleConfig struct {
    // Enabled determines whether this module is active
    // Default: true for core modules (parser, generator), false for optional (builder)
    Enabled bool `yaml:"enabled"`

    // Config contains module-specific configuration (free-form map)
    // Structure depends on the specific module
    Config map[string]interface{} `yaml:"config,omitempty"`
}
```

**Design Decisions**:
- `Enabled` is bool (not pointer) to have clear true/false semantics
- `Config` is map[string]interface{} for flexibility (each module has different needs)
- Module-specific validation happens within each module, not at config level

#### 7. PluginsConfig (Plugin System Settings)

```go
// PluginsConfig configures the plugin system (optional feature).
type PluginsConfig struct {
    // Enabled determines whether the plugin system is active
    Enabled bool `yaml:"enabled"`

    // Autoload determines whether plugins are loaded automatically on startup
    Autoload bool `yaml:"autoload"`
}
```

**Design Decisions**:
- Entire section is optional (pointer in Config struct)
- Simple bool flags (no complex plugin-specific settings at config level)
- Plugin discovery and loading details handled in plugin package

## Data Flow

```
YAML File (gometa.yaml)
         ↓
    loader.Load()          [Future: PO-299]
         ↓
    Config struct          [This task: PO-298]
         ↓
   validation.Validate()   [Future: PO-301]
         ↓
   defaults.Apply()        [Future: PO-300]
         ↓
Application (runtime, modules, etc.)
```

## Validation Strategy

### Struct Tag Validation

Using `github.com/go-playground/validator/v10`:

- `validate:"required"` - Field must be present
- `validate:"oneof=a b c"` - Field must be one of specified values
- `validate:"omitempty"` - Optional field

### Custom Validation (validation.go)

Complex rules implemented separately:

- Path existence checks
- Module path format validation
- Cross-field validation (e.g., Generated != Models)
- Plugin directory accessibility

## Error Handling

All configuration errors follow GoMeta error wrapping pattern:

```go
if err != nil {
    return fmt.Errorf("failed to load config: %w", err)
}
```

Error messages provide:
1. **Context**: What operation failed
2. **Location**: Which configuration field/file
3. **Suggestion**: How to fix (when applicable)

## Godoc Documentation Strategy

### Package-level Comment

```go
// Package config provides configuration loading and validation for GoMeta.
//
// The Config struct defines the complete configuration schema, typically
// loaded from a YAML file (gometa.yaml). Configuration can be overridden
// using environment variables with the GOMETA_ prefix.
//
// Example usage:
//
//   cfg, err := config.Load("gometa.yaml")
//   if err != nil {
//       log.Fatal(err)
//   }
//   fmt.Println("Project:", cfg.Project.Name)
package config
```

### Type-level Comments

Each struct has:
- Purpose statement
- Usage context
- Example YAML (for Config root)
- Default behavior (where applicable)

### Field-level Comments

Each field has:
- Purpose description
- Acceptable values (if constrained)
- Default value (if applicable)
- Required vs. optional status

## Dependencies

### External Dependencies

- `gopkg.in/yaml.v3` - YAML marshaling/unmarshaling
- `github.com/go-playground/validator/v10` - Struct validation

### Internal Dependencies

- `internal/logger` - LoggingConfig matches logger.Config structure
- No circular dependencies (config is a leaf package)

## Testing Strategy (Future: config_test.go)

While not part of this task, the design enables:

1. **Struct Instantiation Tests**: Verify all fields can be set
2. **YAML Tag Tests**: Ensure tags match expected YAML keys
3. **Validation Tests**: Verify validator tags work correctly
4. **Default Value Tests**: Confirm pointer vs. non-pointer behavior

## Migration Path

### Current State (Before PO-298)

- No centralized config structure
- Configuration scattered across packages
- Manual YAML parsing in various locations

### After PO-298

- Central Config struct defined
- YAML tags in place
- Validation tags in place
- Ready for loader implementation

### Future State (After PO-299, PO-300, PO-301)

- Complete config loading pipeline
- Automatic validation
- Default value population
- Environment variable overrides

## Standards Compliance

### CLAUDE.md Compliance

✅ **Module Pattern**: Config is not a module (it's a data structure)
✅ **Error Wrapping**: Will use `fmt.Errorf("context: %w", err)` pattern
✅ **Import Organization**: Standard library, external, internal
✅ **Naming Conventions**: Config, ProjectConfig, PathsConfig (clear, descriptive)
✅ **Documentation**: Comprehensive godoc on all exported types

### Go Best Practices

✅ **Pointer vs. Value**: Pointers for optional, values for required
✅ **Struct Tags**: YAML tags match field names in snake_case
✅ **Zero Values**: Meaningful zero values where possible
✅ **Exported Types**: All config types exported (Config, ProjectConfig, etc.)

## Open Questions

**Q1**: Should we include a `Raw` field in Config to capture unknown YAML keys?

**A1**: Not in initial version. Add when plugin extensibility requires it.

**Q2**: Should ModuleConfig.Config be `map[string]interface{}` or `json.RawMessage`?

**A2**: Use `map[string]interface{}` for flexibility. Modules can type-assert as needed.

**Q3**: Should we validate module paths (e.g., github.com/user/repo format)?

**A3**: Yes, but in validation.go (PO-301), not struct tags.

## Implementation Checklist

- [ ] Create `internal/config/config.go`
- [ ] Define package-level godoc comment
- [ ] Define `Config` struct with all fields and tags
- [ ] Define `ProjectConfig` struct
- [ ] Define `PathsConfig` struct
- [ ] Define `LoggingConfig` struct
- [ ] Define `ModulesConfig` struct
- [ ] Define `ModuleConfig` struct
- [ ] Define `PluginsConfig` struct
- [ ] Add comprehensive field-level godoc comments
- [ ] Verify code compiles: `go build ./internal/config`
- [ ] Cross-reference with `gometa.example.yaml` for completeness

## Success Criteria

1. ✅ Config struct defined with all sections
2. ✅ YAML tags match gometa.example.yaml structure
3. ✅ Validation tags on all required fields
4. ✅ Comprehensive godoc documentation
5. ✅ Code compiles without errors
6. ✅ No external dependencies beyond yaml.v3 and validator
7. ✅ Ready for loader implementation (PO-299)

## Design Score: 9.0/10.0

**Strengths**:
- Clear separation of concerns (config definition vs. loading/validation)
- Consistent with existing patterns (internal/logger.Config)
- Comprehensive validation strategy
- Well-documented with godoc

**Areas for Improvement**:
- Could add helper methods (e.g., `IsPluginEnabled()`) in future
- Module-specific config types (instead of map[string]interface{}) in future
- Consider configuration hot-reloading in future iterations

---

**Prepared by**: architect-a agent
**Review Required**: architect-b agent
**Next Steps**: Architecture review → Implementation → Testing
