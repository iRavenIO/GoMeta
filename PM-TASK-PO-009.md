---
title: PM TASK PO 009
type: technical-reference
description: Comprehensive documentation for pm
audience:
- developers
- architects
- ai-systems
tags:
- pm
- task
- po
- 009
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Executive Summary
  - User Stories
  - Functional Requirements
  - Non-Functional Requirements
  - Technical Requirements
  - Testing Requirements
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for pm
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
  - User Stories
  - Functional Requirements
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# PM Task Specification: PO-009 - Configuration System with Viper

**Task ID**: PO-009
**Title**: Configuration System with Viper Integration
**Phase**: Phase 1 - Core Foundation
**Priority**: P0 - Critical
**Status**: Requirements Definition
**Created**: 2025-10-29

## Executive Summary

This task establishes a production-grade configuration management system for GoMeta using the industry-standard spf13/viper library. The system replaces the basic DefaultConfig() approach with a flexible, multi-source configuration system that supports YAML, JSON, and TOML formats, environment variable overrides, and configuration validation.

## User Stories

### US-001: As a Developer, I need to load configuration from multiple file formats

**Description**: Developers should be able to define GoMeta configuration in their preferred format (YAML, JSON, or TOML) and have it automatically loaded and applied.

**Acceptance Criteria**:

- Configuration can be defined in gometa.yaml format
- Configuration can be defined in gometa.json format
- Configuration can be defined in gometa.toml format
- All formats produce identical runtime configuration objects
- File loading prioritizes YAML > JSON > TOML (if multiple exist)

### US-002: As a DevOps Engineer, I need environment variable overrides

**Description**: Environment variables should override file-based configuration for easy containerization and CI/CD pipeline integration.

**Acceptance Criteria**:

- Environment variables with GOMETA_* prefix override file configuration
- Nested configuration supports underscore-separated paths (e.g., GOMETA_PATHS_MODELS)
- Environment variable overrides work with all supported formats
- Priority order: Env Vars > File Config > Defaults

### US-003: As a Project Lead, I need sensible defaults for all configuration

**Description**: The system should provide sensible default values so developers can start quickly without configuration files.

**Acceptance Criteria**:

- DefaultConfig() continues to work for backward compatibility
- LoadConfigWithDefaults() provides same defaults as DefaultConfig()
- All required configuration fields have defined defaults
- Defaults follow GoMeta conventions (./app, ./generated, ./templates, etc.)

### US-004: As a Framework Developer, I need configuration validation

**Description**: The configuration system should validate configuration values and provide clear error messages for invalid settings.

**Acceptance Criteria**:

- Config.Validate() method checks required fields
- Validate() returns descriptive errors for missing/invalid config
- Path validation ensures specified directories are accessible or can be created
- Module configuration can be validated independently (for future modules)

### US-005: As a Release Manager, I need environment-specific configurations

**Description**: Different environments (dev, staging, prod) need different configurations without code changes.

**Acceptance Criteria**:

- Example configuration files provided for dev and prod environments
- Environment can be specified via GOMETA_ENVIRONMENT env var
- Configuration loading can merge multiple config files
- Example files demonstrate best practices for each environment

## Functional Requirements

### FR-01: Configuration File Loading

- Load configuration from file path specified by application or environment
- Support YAML, JSON, and TOML formats
- Auto-detect format from file extension
- Return useful errors if file not found or malformed

### FR-02: Environment Variable Integration

- Read environment variables with GOMETA_* prefix
- Support nested configuration access (GOMETA_PATHS_MODELS = ./app/models)
- Environment variables override file configuration
- Case-insensitive environment variable names

### FR-03: Default Values

- Provide sensible defaults for all configuration fields
- Allow application to specify custom defaults
- Ensure backward compatibility with existing DefaultConfig()
- Support optional configuration values

### FR-04: Configuration Validation

- Validate required configuration fields
- Validate path accessibility or createability
- Provide clear, actionable error messages
- Support custom validation rules via hooks

### FR-05: Configuration Structure

- Support hierarchical configuration (ProjectConfig, PathsConfig, ModulesConfig, etc.)
- Support module-specific configuration sections
- Support logging configuration
- Support plugin system configuration

## Non-Functional Requirements

### NF-01: Performance

- Configuration loading should complete in <100ms
- In-memory configuration access should be O(1)
- No performance degradation during runtime after loading

### NF-02: Code Quality

- Test coverage >80% for config package
- Follow Go conventions and best practices
- No external dependencies beyond viper and dependencies
- Backward compatible with existing code

### NF-03: Reliability

- Errors during configuration loading should be descriptive
- Invalid configurations should fail-fast with clear messages
- No silent failures or default-to-silent behavior
- Thread-safe configuration access

### NF-04: Documentation

- Document all configuration fields and their purposes
- Provide example configuration files for common scenarios
- Document environment variable naming conventions
- Document migration path from DefaultConfig()

## Technical Requirements

### TR-01: Viper Integration

- Add spf13/viper as dependency (version 1.18.2 or later)
- Use Viper's built-in environment variable support
- Leverage Viper's multi-format support
- Keep configuration loading logic clean and maintainable

### TR-02: Enhanced Config Structure

```go
type Config struct {
    Version string                 // Configuration format version
    Project ProjectConfig          // Project metadata
    Paths   PathsConfig            // Directory paths
    Modules ModulesConfig          // Module settings
    Logging LoggingConfig          // Logging configuration
    Plugins PluginsConfig          // Plugin system configuration
}
```text

### TR-03: API Functions

- `LoadConfig(path string) (*Config, error)` - Load from specific file
- `LoadConfigWithDefaults() (*Config, error)` - Load with defaults fallback
- `(c *Config) Validate() error` - Validate configuration
- `(c *Config) Watch(callback) error` - Watch for changes (optional)
- `DefaultConfig() *Config` - Keep for backward compatibility

### TR-04: Environment Variable Convention

- Prefix: `GOMETA_`
- Separator: `_` for nested levels
- Examples:
  - GOMETA_PROJECT_NAME
  - GOMETA_PATHS_MODELS
  - GOMETA_LOGGING_LEVEL
  - GOMETA_MODULES_PARSER_ENABLED

## Testing Requirements

### Unit Tests Required

- [ ] Load configuration from YAML file
- [ ] Load configuration from JSON file
- [ ] Load configuration from TOML file
- [ ] Environment variables override file configuration
- [ ] Default values apply when file not found
- [ ] Configuration validation catches missing required fields
- [ ] Configuration validation checks path accessibility
- [ ] Configuration merging works correctly
- [ ] Invalid configuration file format errors handled
- [ ] Missing configuration file falls back to defaults
- [ ] Thread-safe concurrent configuration access

### Integration Tests Required

- [ ] Runtime successfully uses loaded configuration
- [ ] Modules can access configuration via context
- [ ] Configuration changes reflect in runtime behavior
- [ ] Example configuration files load correctly

### Test Coverage Target

- Minimum: 80% line coverage
- Goal: 85% coverage with edge cases
- Critical paths: 100% coverage

## Acceptance Criteria

All of the following must be satisfied for completion:

1. **Viper Integration** - spf13/viper successfully integrated and go.mod updated
2. **Multi-Format Support** - YAML, JSON, and TOML files load correctly
3. **Environment Overrides** - GOMETA_* environment variables override file config
4. **Default Values** - All config fields have sensible defaults
5. **Configuration Validation** - Config.Validate() catches invalid configurations
6. **Backward Compatibility** - Existing code using DefaultConfig() continues to work
7. **Example Files** - gometa.example.yaml, gometa.dev.yaml, gometa.prod.yaml provided
8. **Test Coverage** - >80% coverage with comprehensive test suite
9. **Documentation** - CONFIGURATION.md with full reference and examples
10. **No Breaking Changes** - All existing tests pass without modification

## Definition of Done

- [ ] Code implemented and reviewed
- [ ] All unit and integration tests passing (>80% coverage)
- [ ] Code review score ≥8/10
- [ ] Documentation complete and accurate
- [ ] Example configuration files created
- [ ] No breaking changes to existing API
- [ ] Task marked complete in backlog

## Implementation Approach

### Phase 1: Setup and Foundation

1. Add spf13/viper to go.mod
2. Create enhanced Config struct with all required sections
3. Implement basic LoadConfig() function

### Phase 2: Feature Implementation

1. Add environment variable support
2. Implement validation logic
3. Create example configuration files
4. Add configuration watching (optional)

### Phase 3: Quality Assurance

1. Write comprehensive test suite
2. Achieve >80% test coverage
3. Code review and refinement
4. Update documentation

### Phase 4: Integration and Documentation

1. Update main.go to use new configuration system
2. Create migration guide
3. Complete all documentation
4. Final verification

## Dependencies

**Blocks**:

- PO-010: Configuration Validation (extends this task)
- All Phase 2 modules (depend on this config system)

**Depends On**:

- None (standalone enhancement)

## Risk Assessment

### Risk 1: Breaking Existing Code

**Impact**: High | **Likelihood**: Low
**Mitigation**: Maintain DefaultConfig(), provide migration guide, extensive testing

### Risk 2: Viper Dependency Complexity

**Impact**: Medium | **Likelihood**: Low
**Mitigation**: Keep configuration code clean and focused, good documentation

### Risk 3: Environment Variable Conflicts

**Impact**: Medium | **Likelihood**: Low
**Mitigation**: Use clear GOMETA_ prefix, document all environment variables

## Success Metrics

1. Configuration loads from multiple formats without errors
2. Environment variables correctly override file configuration
3. All configuration validation rules work as specified
4. Test coverage exceeds 80%
5. Code review approval score ≥8/10
6. No regression in existing functionality
7. Documentation is complete and accurate
8. Developers can easily migrate to new system

## Timeline

- **Analysis & Design**: 2 hours
- **Implementation**: 4 hours
- **Testing**: 3 hours
- **Documentation**: 2 hours
- **Review & Polish**: 1 hour
- **Total Estimated**: ~3 days (12 hours)

## References

- Task Specification: `/Users/kousha/Sites/Local/GoMeta/tasks/phase-1-core-foundation/PO-009-configuration-viper.md`
- Current Config: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/config.go`
- Test Reference: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/registry_test.go`
- Viper Documentation: <https://github.com/spf13/viper>
