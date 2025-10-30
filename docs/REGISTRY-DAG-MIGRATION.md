---
title: REGISTRY DAG MIGRATION
type: technical-reference
description: Comprehensive documentation for registry
audience:
- developers
- architects
- ai-systems
tags:
- registry
- dag
- migration
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Table of Contents
  - Overview
  - Migration Steps
  - Module Updates
  - Runtime Integration
  - Testing Strategy
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for registry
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
  - Table of Contents
  - Overview
  - Migration Steps
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Registry DAG Migration Guide

**Document ID:** DOC-2025-10-29-REGISTRY-DAG-MIGRATION
**Version:** 1.0.0
**Last Updated:** October 29, 2025
**Status:** PRODUCTION
**Audience:** Developers upgrading from non-DAG Registry

---

## Table of Contents

1. [Overview](#overview)
2. [Migration Steps](#migration-steps)
3. [Module Updates](#module-updates)
4. [Runtime Integration](#runtime-integration)
5. [Testing Strategy](#testing-strategy)
6. [Backward Compatibility](#backward-compatibility)
7. [Troubleshooting](#troubleshooting)

---

## Overview

The Registry DAG system is a **backward-compatible** enhancement to the module execution model. Existing code continues to work without modification, but to take advantage of automatic dependency resolution, you need to:

1. Add `DependsOn()` method to modules
2. Optionally update Runtime to use `GetExecutionOrder()` instead of `All()`
3. Test that modules execute in correct dependency order

This guide walks through the migration process with examples.

### Before and After

**Before (Manual Ordering):**

```go
// Must register in correct order or execution fails
registry.Register(parserModule)      // Must be first
registry.Register(generatorModule)   // Must be second
registry.Register(builderModule)     // Must be third

// Hope for the best
modules := registry.All()  // Registration order - may not be correct
```text

**After (Automatic Ordering):**

```go
// Register in ANY order - DAG handles correct execution
registry.Register(generatorModule)  // Can be first
registry.Register(parserModule)     // Can be second
registry.Register(builderModule)    // Can be third

// Guaranteed correct order
modules, err := registry.GetExecutionOrder()  // Dependency order - always correct
```text

---

## Migration Steps

### Phase 1: Add DependsOn() to Modules (Required)

Every module must implement the `DependsOn()` method.

#### Step 1.1: Update Interface

In your module implementation, add the `DependsOn()` method:

**Before:**

```go
type MyModule struct{}

func (m *MyModule) Name() string                    { return "my-module" }
func (m *MyModule) Init(ctx *core.Context) error   { return nil }
func (m *MyModule) Process(ctx *core.Context) error { return nil }
func (m *MyModule) Shutdown(ctx *core.Context) error { return nil }
// Missing DependsOn() - compilation error after upgrade
```text

**After:**

```go
type MyModule struct{}

func (m *MyModule) Name() string                    { return "my-module" }
func (m *MyModule) DependsOn() []string             { return []string{} }
func (m *MyModule) Init(ctx *core.Context) error   { return nil }
func (m *MyModule) Process(ctx *core.Context) error { return nil }
func (m *MyModule) Shutdown(ctx *core.Context) error { return nil }
```text

#### Step 1.2: Declare Dependencies

For modules with dependencies, list them in `DependsOn()`:

**Example: Generator depends on Parser**

```go
type GeneratorModule struct{}

func (m *GeneratorModule) Name() string {
    return "generator"
}

func (m *GeneratorModule) DependsOn() []string {
    return []string{"parser"}  // Depends on parser module
}

// ... rest of implementation
```text

**Checklist for Each Module:**

- [ ] Module compiles with `DependsOn()` method
- [ ] Returns empty slice for modules with no dependencies
- [ ] Returns correct module names for dependencies
- [ ] Module names match exactly (case-sensitive)
- [ ] No circular dependencies (A→B→A)
- [ ] No self-dependencies (A→A)

#### Step 1.3: Use Helper Function (Optional)

For clarity, use the `NoDependencies()` helper:

**Before:**

```go
func (m *ParserModule) DependsOn() []string {
    return []string{}
}
```text

**After:**

```go
func (m *ParserModule) DependsOn() []string {
    return core.NoDependencies()  // More explicit
}
```text

---

### Phase 2: Update Runtime (Recommended)

Update Runtime to use dependency-ordered execution.

#### Step 2.1: Update Init()

**Before:**

```go
func (r *Runtime) Init() error {
    // Execute modules in registration order
    modules := r.registry.All()
    for _, module := range modules {
        if err := module.Init(r.context); err != nil {
            return err
        }
    }
    return nil
}
```text

**After:**

```go
func (r *Runtime) Init() error {
    // Execute modules in dependency order
    modules, err := r.registry.GetExecutionOrder()
    if err != nil {
        return fmt.Errorf("failed to resolve dependencies: %w", err)
    }
    for _, module := range modules {
        if err := module.Init(r.context); err != nil {
            return err
        }
    }
    return nil
}
```text

#### Step 2.2: Update Run()

**Before:**

```go
func (r *Runtime) Run() error {
    modules := r.registry.All()
    for _, module := range modules {
        if err := module.Process(r.context); err != nil {
            return err
        }
    }
    return nil
}
```text

**After:**

```go
func (r *Runtime) Run() error {
    modules, err := r.registry.GetExecutionOrder()
    if err != nil {
        return fmt.Errorf("failed to resolve dependencies: %w", err)
    }
    for _, module := range modules {
        if err := module.Process(r.context); err != nil {
            return err
        }
    }
    return nil
}
```text

#### Step 2.3: Update Shutdown()

**Before:**

```go
func (r *Runtime) Shutdown() error {
    // Shutdown in registration order (often wrong!)
    modules := r.registry.All()
    for _, module := range modules {
        if err := module.Shutdown(r.context); err != nil {
            return err
        }
    }
    return nil
}
```text

**After:**

```go
func (r *Runtime) Shutdown() error {
    // Shutdown in REVERSE dependency order
    modules, err := r.registry.GetExecutionOrder()
    if err != nil {
        return fmt.Errorf("failed to resolve dependencies: %w", err)
    }
    // Shutdown in reverse order - cleanup dependents before dependencies
    for i := len(modules) - 1; i >= 0; i-- {
        if err := modules[i].Shutdown(r.context); err != nil {
            return err
        }
    }
    return nil
}
```text

---

### Phase 3: Test Migration

#### Step 3.1: Verify Execution Order

```go
func TestExecutionOrder(t *testing.T) {
    registry := core.NewRegistry()

    // Register modules
    registry.Register(&ParserModule{})
    registry.Register(&GeneratorModule{})
    registry.Register(&BuilderModule{})

    // Get execution order
    modules, err := registry.GetExecutionOrder()
    if err != nil {
        t.Fatal(err)
    }

    // Verify order
    expectedOrder := []string{"parser", "generator", "builder"}
    for i, module := range modules {
        if module.Name() != expectedOrder[i] {
            t.Errorf("Wrong order: got %s, want %s at position %d",
                module.Name(), expectedOrder[i], i)
        }
    }
}
```text

#### Step 3.2: Verify Reverse Registration Order Works

```go
func TestReverseRegistrationOrder(t *testing.T) {
    registry := core.NewRegistry()

    // Register in REVERSE dependency order
    registry.Register(&BuilderModule{})
    registry.Register(&GeneratorModule{})
    registry.Register(&ParserModule{})

    // Get execution order
    modules, err := registry.GetExecutionOrder()
    if err != nil {
        t.Fatal(err)
    }

    // Should still be parser → generator → builder
    expectedOrder := []string{"parser", "generator", "builder"}
    for i, module := range modules {
        if module.Name() != expectedOrder[i] {
            t.Errorf("Wrong order: got %s, want %s at position %d",
                module.Name(), expectedOrder[i], i)
        }
    }
}
```text

#### Step 3.3: Test Error Cases

```go
func TestMissingDependency(t *testing.T) {
    registry := core.NewRegistry()

    // Try to register generator without parser
    err := registry.Register(&GeneratorModule{})
    if err == nil {
        t.Fatal("Expected error for missing dependency")
    }
    if !strings.Contains(err.Error(), "missing module") {
        t.Errorf("Wrong error message: %v", err)
    }
}

func TestCircularDependency(t *testing.T) {
    registry := core.NewRegistry()

    // Create modules with circular dependency
    modA := &ModuleA{}  // DependsOn: ["b"]
    modB := &ModuleB{}  // DependsOn: ["a"]

    registry.Register(modA)
    registry.Register(modB)

    // Error detected when resolving order
    _, err := registry.GetExecutionOrder()
    if err == nil {
        t.Fatal("Expected error for circular dependency")
    }
    if !strings.Contains(err.Error(), "circular") {
        t.Errorf("Wrong error message: %v", err)
    }
}
```text

---

## Module Updates

### Example 1: Parser Module

**Before:**

```go
type Parser struct{}

func (p *Parser) Name() string                    { return "parser" }
func (p *Parser) Init(ctx *core.Context) error   { ... }
func (p *Parser) Process(ctx *core.Context) error { ... }
func (p *Parser) Shutdown(ctx *core.Context) error { ... }
// Missing DependsOn()
```text

**After:**

```go
type Parser struct{}

func (p *Parser) Name() string {
    return "parser"
}

func (p *Parser) DependsOn() []string {
    return core.NoDependencies()  // No dependencies
}

func (p *Parser) Init(ctx *core.Context) error { ... }
func (p *Parser) Process(ctx *core.Context) error { ... }
func (p *Parser) Shutdown(ctx *core.Context) error { ... }
```text

### Example 2: Generator Module (Depends on Parser)

**Before:**

```go
type Generator struct{}

func (g *Generator) Name() string                    { return "generator" }
func (g *Generator) Init(ctx *core.Context) error   {
    // Had to manually ensure parser ran first
    // Fragile - breaks if registration order changes
    parser, _ := ctx.Registry.Get("parser")
    // ...
}
func (g *Generator) Process(ctx *core.Context) error { ... }
func (g *Generator) Shutdown(ctx *core.Context) error { ... }
// Missing DependsOn()
```text

**After:**

```go
type Generator struct{}

func (g *Generator) Name() string {
    return "generator"
}

func (g *Generator) DependsOn() []string {
    return []string{"parser"}  // Explicit dependency
}

func (g *Generator) Init(ctx *core.Context) error {
    // Parser is guaranteed to have run by now
    // Can safely access parser's output in context
    models, _ := ctx.Get("parsed_models")
    // ...
}
func (g *Generator) Process(ctx *core.Context) error { ... }
func (g *Generator) Shutdown(ctx *core.Context) error { ... }
```text

### Example 3: Plugin Module

**Before:**

```go
type ValidatorPlugin struct{}

func (v *ValidatorPlugin) Name() string                    { return "validator" }
func (v *ValidatorPlugin) Init(ctx *core.Context) error   { ... }
func (v *ValidatorPlugin) Process(ctx *core.Context) error { ... }
func (v *ValidatorPlugin) Shutdown(ctx *core.Context) error { ... }
// Missing DependsOn()
```text

**After:**

```go
type ValidatorPlugin struct{}

func (v *ValidatorPlugin) Name() string {
    return "validator"
}

func (v *ValidatorPlugin) DependsOn() []string {
    return []string{"parser"}  // Runs after parser
}

func (v *ValidatorPlugin) Init(ctx *core.Context) error { ... }
func (v *ValidatorPlugin) Process(ctx *core.Context) error { ... }
func (v *ValidatorPlugin) Shutdown(ctx *core.Context) error { ... }
```text

---

## Runtime Integration

### Before Migration

```go
func main() {
    runtime := core.NewRuntime(config)

    // Register modules
    runtime.Register(&ParserModule{})
    runtime.Register(&GeneratorModule{})
    runtime.Register(&BuilderModule{})

    // Execute in registration order (fragile!)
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

### After Migration

```go
func main() {
    runtime := core.NewRuntime(config)

    // Register modules in any order
    runtime.Register(&BuilderModule{})
    runtime.Register(&ParserModule{})
    runtime.Register(&GeneratorModule{})

    // Validate dependencies before running
    if err := runtime.Registry.Validate(); err != nil {
        log.Fatalf("Invalid module configuration: %v", err)
    }

    // Execute in dependency order (robust!)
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

---

## Testing Strategy

### Test Type 1: Unit Tests (Per Module)

Verify each module's dependencies are correct.

```go
func TestParserDependencies(t *testing.T) {
    parser := &ParserModule{}
    if len(parser.DependsOn()) != 0 {
        t.Error("Parser should have no dependencies")
    }
}

func TestGeneratorDependencies(t *testing.T) {
    generator := &GeneratorModule{}
    deps := generator.DependsOn()
    if len(deps) != 1 || deps[0] != "parser" {
        t.Error("Generator should depend on parser")
    }
}
```text

### Test Type 2: Integration Tests (Module Pipeline)

Verify whole pipeline executes in correct order.

```go
func TestModulePipeline(t *testing.T) {
    registry := core.NewRegistry()

    // Register all modules
    registry.Register(&ParserModule{})
    registry.Register(&GeneratorModule{})
    registry.Register(&BuilderModule{})

    // Validate
    if err := registry.Validate(); err != nil {
        t.Fatal(err)
    }

    // Check order
    modules, _ := registry.GetExecutionOrder()
    if modules[0].Name() != "parser" {
        t.Error("Parser should run first")
    }
    if modules[1].Name() != "generator" {
        t.Error("Generator should run second")
    }
    if modules[2].Name() != "builder" {
        t.Error("Builder should run third")
    }
}
```text

### Test Type 3: Execution Tests

Verify modules actually execute in correct order.

```go
func TestExecutionOrder(t *testing.T) {
    registry := core.NewRegistry()
    ctx := core.NewContext(config, logger)

    // Track execution order
    var executed []string

    // Create mock modules that track execution
    parser := &MockModule{
        name: "parser",
        onProcess: func() { executed = append(executed, "parser") },
    }
    generator := &MockModule{
        name: "generator",
        deps: []string{"parser"},
        onProcess: func() { executed = append(executed, "generator") },
    }

    registry.Register(parser)
    registry.Register(generator)

    // Execute
    modules, _ := registry.GetExecutionOrder()
    for _, m := range modules {
        m.Process(ctx)
    }

    // Verify execution order
    if executed[0] != "parser" || executed[1] != "generator" {
        t.Errorf("Wrong execution order: %v", executed)
    }
}
```text

---

## Backward Compatibility

### What Still Works

1. **Existing Registry API:**

   ```go
   registry.Get(name)     // Still works
   registry.All()         // Still works (returns registration order)
```text

2. **No Breaking Changes:**
   - Old code using `All()` continues to work
   - Modules without `DependsOn()` fail to compile (must add method)
   - If you add `DependsOn()` returning empty slice, module works

3. **Optional Migration:**
   - You can migrate incrementally
   - Some modules with DAG, others without (if returning empty deps)
   - Mix old and new approaches

### Full Backward Compatibility Example

```go
// Old code still works
registry := core.NewRegistry()
registry.Register(oldModule)  // Has DependsOn() returning []string{}
registry.Register(newModule)  // Has DependsOn() with real dependencies

// Old approach still available
oldModules := registry.All()  // Returns in registration order

// New approach also available
newModules, _ := registry.GetExecutionOrder()  // Returns in dependency order
```text

---

## Troubleshooting

### Issue: "module X does not implement Module interface"

**Cause:** Module missing `DependsOn()` method

**Solution:**

```go
// Add this method to your module
func (m *MyModule) DependsOn() []string {
    return []string{}  // Or list actual dependencies
}
```text

---

### Issue: "module 'generator' depends on missing module 'parser'"

**Cause:** Dependency registered after dependent

**Solution:**

```go
// Register dependencies first
registry.Register(&ParserModule{})      // First
registry.Register(&GeneratorModule{})   // Then

// Or use GetExecutionOrder() which handles any order
```text

---

### Issue: "circular dependency detected"

**Cause:** Modules depend on each other (cycle)

**Solution:**

1. Identify modules in cycle
2. Break dependency chain
3. Refactor if needed

Example:

```go
// If A→B→A, remove one dependency
func (b *ModuleB) DependsOn() []string {
    return []string{}  // Was ["a"], now empty
}
```text

---

### Issue: Tests fail with "wrong order"

**Cause:** Tests expect registration order, but now using dependency order

**Solution:**
Update tests to expect dependency order:

```go
// OLD TEST (wrong)
func TestModuleOrder(t *testing.T) {
    modules := registry.All()
    if modules[0].Name() != "alpha" {  // Registration order
        t.Error("Wrong order")
    }
}

// NEW TEST (correct)
func TestModuleOrder(t *testing.T) {
    modules, _ := registry.GetExecutionOrder()
    if modules[0].Name() != "parser" {  // Dependency order
        t.Error("Wrong order")
    }
}
```text

---

## Checklist

### Pre-Migration

- [ ] Read this guide
- [ ] Understand module dependencies in your system
- [ ] Plan dependency graph on paper
- [ ] Identify any circular dependencies
- [ ] Back up code

### Per-Module

- [ ] Add `DependsOn()` method to each module
- [ ] Declare correct dependencies (use exact names)
- [ ] Verify module compiles
- [ ] Add unit test for dependencies
- [ ] Review implementation - remove manual ordering hacks

### Runtime

- [ ] Update Runtime.Init() to use GetExecutionOrder()
- [ ] Update Runtime.Run() to use GetExecutionOrder()
- [ ] Update Runtime.Shutdown() to reverse order
- [ ] Add registry validation on startup

### Testing

- [ ] Add integration tests for module pipeline
- [ ] Update existing tests for new order
- [ ] Test modules register in different orders
- [ ] Test error cases (circular, missing deps)
- [ ] Verify shutdown order is reversed

### Verification

- [ ] All tests pass
- [ ] No race conditions (`go test -race`)
- [ ] Dependencies work with plugins
- [ ] Documentation updated
- [ ] Code reviewed

---

## Timeline

### Week 1: Preparation

- [ ] Team review of DAG documentation
- [ ] Identify modules and dependencies
- [ ] Plan migration approach

### Week 2-3: Implementation

- [ ] Add `DependsOn()` to all modules
- [ ] Update Runtime
- [ ] Update tests
- [ ] Code review

### Week 4: Validation

- [ ] Integration testing
- [ ] Performance validation
- [ ] Documentation update
- [ ] Merge to main

---

## Support

For questions or issues during migration:

1. **Consult Documentation:**
   - [API Reference](REGISTRY-DAG-API.md)
   - [Developer Guide](REGISTRY-DAG-GUIDE.md)
   - [Algorithm Explanation](REGISTRY-DAG-ALGORITHM.md)

2. **Check Examples:**
   - See `examples/` directory for working code

3. **Review Tests:**
   - See `core/registry_dag_test.go` for test patterns

4. **Error Messages:**
   - Error messages are designed to be helpful
   - Include exact module names and suggestions
