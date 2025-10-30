---
title: PO 010 configuration validation
type: task-definition
description: Comprehensive documentation for po
audience:
- developers
- product-managers
- ai-systems
tags:
- po-010
- task-definition
- po
- '010'
- configuration
- validation
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Goals
  - Requirements
  - Design
  - Testing Requirements
  - Acceptance Criteria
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
  - Overview
  - Goals
  - Requirements
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Task: PO-010 - Configuration Validation

**Status**: ✅ COMPLETED
**Score**: 8/10

---

## Overview

Implement comprehensive validation for configuration values to catch errors early and provide clear feedback to users.

## Goals

1. ✅ Validate all configuration values
2. ✅ Provide clear, actionable error messages
3. ✅ Support custom validation rules
4. ✅ Validate file paths exist and are accessible
5. ✅ Integrate with go-playground/validator

---

## Requirements

### Functional Requirements

1. **Path Validation**
   - Check directories exist and are readable/writable
   - Validate relative vs absolute paths
   - Check for circular references

2. **Value Validation**
   - Enum validation (e.g., log level must be debug/info/warn/error)
   - Range validation (e.g., port numbers)
   - Pattern validation (e.g., project names)

3. **Cross-Field Validation**
   - Generated directory != Models directory
   - Template directory exists if using custom templates

4. **Error Messages**

```text
   Configuration validation failed:
     - paths.models: directory './app' does not exist
     - logging.level: must be one of [debug, info, warn, error], got 'trace'
     - paths.generated: cannot be the same as paths.models
```text

---

## Design

### Validation Implementation

```go
// core/config.go - ADD

import (
    "github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
    validate = validator.New()

    // Register custom validators
    validate.RegisterValidation("direxists", validateDirExists)
    validate.RegisterValidation("loglevel", validateLogLevel)
}

func (c *Config) Validate() error {
    // Struct validation using tags
    if err := validate.Struct(c); err != nil {
        return formatValidationError(err)
    }

    // Custom business logic validation
    if err := c.validateBusinessRules(); err != nil {
        return err
    }

    return nil
}

func (c *Config) validateBusinessRules() error {
    var errors []string

    // Generated dir cannot be same as models dir
    if c.Paths.Generated == c.Paths.Models {
        errors = append(errors, "paths.generated cannot be the same as paths.models")
    }

    // Templates dir must exist if not empty
    if c.Paths.Templates != "" {
        if !dirExists(c.Paths.Templates) {
            errors = append(errors, fmt.Sprintf("paths.templates: directory '%s' does not exist", c.Paths.Templates))
        }
    }

    if len(errors) > 0 {
        return fmt.Errorf("validation failed:\n  - %s", strings.Join(errors, "\n  - "))
    }

    return nil
}
```text

### Enhanced Config Struct with Validation Tags

```go
// core/config.go - UPDATE

type PathsConfig struct {
    Models     string `mapstructure:"models" validate:"required,direxists"`
    Generated  string `mapstructure:"generated" validate:"required"`
    Templates  string `mapstructure:"templates" validate:"direxists"`
    Migrations string `mapstructure:"migrations"`
}

type LoggingConfig struct {
    Level  string `mapstructure:"level" validate:"required,loglevel"`
    Format string `mapstructure:"format" validate:"oneof=text json"`
}

type ProjectConfig struct {
    Root string `mapstructure:"root" validate:"required,direxists"`
    Name string `mapstructure:"name" validate:"required,min=1,max=100,alphanum_dash"`
}
```text

### Custom Validators

```go
// core/validators.go - NEW FILE

func validateDirExists(fl validator.FieldLevel) bool {
    path := fl.Field().String()
    if path == "" {
        return true  // Empty is OK, caught by required
    }

    info, err := os.Stat(path)
    if os.IsNotExist(err) {
        return false
    }

    return info.IsDir()
}

func validateLogLevel(fl validator.FieldLevel) bool {
    level := fl.Field().String()
    validLevels := map[string]bool{
        "debug": true,
        "info":  true,
        "warn":  true,
        "error": true,
    }

    return validLevels[level]
}

func formatValidationError(err error) error {
    var messages []string

    for _, err := range err.(validator.ValidationErrors) {
        field := err.Field()
        tag := err.Tag()

        switch tag {
        case "required":
            messages = append(messages, fmt.Sprintf("%s is required", field))
        case "direxists":
            messages = append(messages, fmt.Sprintf("%s: directory does not exist", field))
        case "loglevel":
            messages = append(messages, fmt.Sprintf("%s: must be one of [debug, info, warn, error]", field))
        case "oneof":
            messages = append(messages, fmt.Sprintf("%s: must be one of %s", field, err.Param()))
        default:
            messages = append(messages, fmt.Sprintf("%s: validation failed (%s)", field, tag))
        }
    }

    return fmt.Errorf("configuration validation failed:\n  - %s", strings.Join(messages, "\n  - "))
}
```text

---

## Testing Requirements

```go
// core/config_test.go

func TestValidateConfig(t *testing.T) {
    config := &Config{
        Project: ProjectConfig{Root: ".", Name: "test"},
        Paths:   PathsConfig{Models: "./app", Generated: "./generated"},
        Logging: LoggingConfig{Level: "info", Format: "text"},
    }

    err := config.Validate()
    assert.NoError(t, err)
}

func TestValidateInvalidLogLevel(t *testing.T) {
    config := &Config{
        Logging: LoggingConfig{Level: "invalid"},
    }

    err := config.Validate()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "must be one of")
}

func TestValidateNonExistentDir(t *testing.T) {
    config := &Config{
        Paths: PathsConfig{Models: "./does-not-exist"},
    }

    err := config.Validate()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "does not exist")
}

func TestValidateSameGeneratedAndModelsDir(t *testing.T) {
    config := &Config{
        Paths: PathsConfig{
            Models:    "./app",
            Generated: "./app",  // Same as models
        },
    }

    err := config.Validate()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "cannot be the same")
}
```text

---

## Acceptance Criteria

- [ ] Validation using go-playground/validator
- [ ] Custom validators for directories, log levels
- [ ] Clear, multi-line error messages
- [ ] Business rule validation
- [ ] Path existence checks
- [ ] Enum value validation
- [ ] Cross-field validation
- [ ] Unit tests with 80%+ coverage
- [ ] Documentation of all validation rules

---

## Dependencies

### Depends On

- PO-009: Configuration System with Viper

### Blocks

- Safe application startup

---

**Created**: 2025-10-29
**Target Completion**: Week 1 of Phase 1
**Estimated Effort**: 1 day
## Related Tasks

### Dependencies

- [PO-009](./PO-009-*.md) - Must complete before this task


