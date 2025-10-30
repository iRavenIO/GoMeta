---
title: REGISTRY DAG GUIDE
type: feature-guide
description: Comprehensive documentation for registry
audience:
- developers
- architects
- advanced-users
tags:
- registry
- dag
- guide
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Table of Contents
  - Overview
  - Quick Start
  - Declaring Dependencies
  - Common Patterns
  - Error Handling
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for registry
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
  - Table of Contents
  - Overview
  - Quick Start
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Registry DAG Developer Guide

**Document ID:** DOC-2025-10-29-REGISTRY-DAG-GUIDE
**Version:** 1.0.0
**Last Updated:** October 29, 2025
**Status:** PRODUCTION
**Audience:** Go developers implementing modules

---

## Table of Contents

1. [Overview](#overview)
2. [Quick Start](#quick-start)
3. [Declaring Dependencies](#declaring-dependencies)
4. [Common Patterns](#common-patterns)
5. [Error Handling](#error-handling)
6. [Best Practices](#best-practices)
7. [Troubleshooting](#troubleshooting)
8. [Performance Tips](#performance-tips)

---

## Overview

The Registry DAG (Directed Acyclic Graph) system automatically manages module execution order based on declared dependencies. Instead of manually coordinating which modules run when, you declare what your module depends on, and the system figures out the correct order.

### Key Benefits

- **Automatic Ordering**: Registry resolves correct execution order automatically
- **Fail-Fast**: Catch dependency errors at registration time, not runtime
- **Self-Documenting**: Dependencies are visible in code, not hidden in configuration
- **Scalable**: Works with 5 modules or 500 modules without complexity increase
- **Type-Safe**: Interface-based, checked by Go compiler

---

## Quick Start

### 1. Implement DependsOn() Method

Add `DependsOn()` to your module:

```go
type MyModule struct{}

func (m *MyModule) Name() string {
    return "my-module"
}

func (m *MyModule) DependsOn() []string {
    return []string{} // No dependencies
}

func (m *MyModule) Init(ctx *core.Context) error {
    // initialization
    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    // main logic
    return nil
}

func (m *MyModule) Shutdown(ctx *core.Context) error {
    // cleanup
    return nil
}
```text

### 2. Register Modules

```go
registry := core.NewRegistry()

// Register in any order - Registry handles correct ordering
registry.Register(&MyModule{})
registry.Register(&OtherModule{})
```text

### 3. Execute in Dependency Order

```go
// Get correctly ordered modules
modules, err := registry.GetExecutionOrder()
if err != nil {
    return err
}

// All dependencies guaranteed to run before dependents
for _, module := range modules {
    module.Process(ctx)
}
```text

---

## Declaring Dependencies

### No Dependencies

For modules that don't depend on anything:

```go
func (m *ParserModule) DependsOn() []string {
    return []string{}
}

// Or using the helper:
func (m *ParserModule) DependsOn() []string {
    return core.NoDependencies()
}
```text

### Single Dependency

For modules that depend on one module:

```go
func (m *GeneratorModule) DependsOn() []string {
    return []string{"parser"}
}
```text

### Multiple Dependencies

For modules that depend on multiple modules:

```go
func (m *BuilderModule) DependsOn() []string {
    return []string{"parser", "generator", "validator"}
}
```text

### Important Rules

1. **Use Exact Module Names**: Must match `Name()` return value exactly

   ```go
   // Module name
   func (m *Parser) Name() string { return "parser" }

   // Dependency must use exact same name
   func (m *Generator) DependsOn() []string {
       return []string{"parser"}  // Must be lowercase "parser"
   }
```text

2. **Only Direct Dependencies**: Only list modules you directly use

   ```go
   // GOOD: Only direct dependencies
   func (m *Builder) DependsOn() []string {
       return []string{"generator"}  // Transitively depends on parser
   }

   // BAD: Transitive dependencies not needed
   func (m *Builder) DependsOn() []string {
       return []string{"generator", "parser"}  // Don't list parser
   }
```text

3. **No Circular Dependencies**: Can't create cycles

   ```go
   // BAD: Creates cycle
   func (m *A) DependsOn() []string { return []string{"b"} }
   func (m *B) DependsOn() []string { return []string{"a"} }

   // GOOD: Linear chain
   func (m *A) DependsOn() []string { return []string{} }
   func (m *B) DependsOn() []string { return []string{"a"} }
   func (m *C) DependsOn() []string { return []string{"b"} }
```text

4. **No Self-Reference**: Can't depend on yourself

   ```go
   // BAD: Module depends on itself
   func (m *Parser) DependsOn() []string {
       return []string{"parser"}
   }

   // GOOD: No self-dependency
   func (m *Parser) DependsOn() []string {
       return []string{}
   }
```text

---

## Common Patterns

### Pattern 1: Linear Pipeline

Classic sequence where each module depends on the previous:

```text
Parser → Generator → Builder → Deployer
```text

**Implementation:**

```go
type Parser struct{}
func (p *Parser) DependsOn() []string { return []string{} }

type Generator struct{}
func (g *Generator) DependsOn() []string { return []string{"parser"} }

type Builder struct{}
func (b *Builder) DependsOn() []string { return []string{"generator"} }

type Deployer struct{}
func (d *Deployer) DependsOn() []string { return []string{"builder"} }
```text

**Execution Order:** Parser → Generator → Builder → Deployer

---

### Pattern 2: Diamond Dependencies

One module depends on multiple modules which share a common dependency:

```text
      Parser
      /    \
  Template  Validator
      \    /
    Generator
```text

**Implementation:**

```go
type Parser struct{}
func (p *Parser) DependsOn() []string { return []string{} }

type Template struct{}
func (t *Template) DependsOn() []string { return []string{"parser"} }

type Validator struct{}
func (v *Validator) DependsOn() []string { return []string{"parser"} }

type Generator struct{}
func (g *Generator) DependsOn() []string {
    return []string{"template", "validator"}
}
```text

**Execution Order:** Parser → (Template | Validator) → Generator

- Parser runs first
- Template and Validator can run in parallel (both depend only on Parser)
- Generator runs after both

---

### Pattern 3: Wide Tree (Fan-out)

One module with many dependents:

```text
       Parser
    /   |   |   \
   A    B   C    D
```text

**Implementation:**

```go
type Parser struct{}
func (p *Parser) DependsOn() []string { return []string{} }

type ModuleA struct{}
func (a *ModuleA) DependsOn() []string { return []string{"parser"} }

type ModuleB struct{}
func (b *ModuleB) DependsOn() []string { return []string{"parser"} }

// Similar for C and D
```text

**Execution Order:** Parser → (A | B | C | D)

- Parser runs first
- A, B, C, D can all run in parallel

---

### Pattern 4: Multiple Independent Chains

Several independent pipelines:

```text
A → B → C

D → E

F
```text

**Implementation:**

```go
type A struct{}
func (a *A) DependsOn() []string { return []string{} }

type B struct{}
func (b *B) DependsOn() []string { return []string{"a"} }

type C struct{}
func (c *C) DependsOn() []string { return []string{"b"} }

type D struct{}
func (d *D) DependsOn() []string { return []string{} }

type E struct{}
func (e *E) DependsOn() []string { return []string{"d"} }

type F struct{}
func (f *F) DependsOn() []string { return []string{} }
```text

**Execution Order:** (A, D, F) → (B, E) → C

- Three independent chains can progress independently
- No module from one chain waits for another

---

## Error Handling

### Missing Dependency Error

Occurs when module depends on unregistered module:

```go
registry := core.NewRegistry()

// Try to register generator before parser
gen := &GeneratorModule{}
err := registry.Register(gen)
if err != nil {
    fmt.Println(err)
    // Output: module 'generator' depends on missing module 'parser'
    // Ensure 'parser' is registered before 'generator'
}

// Fix: register parser first
registry.Register(&ParserModule{})
registry.Register(gen)  // Now succeeds
```text

**Prevention:**

- Register dependencies before dependents
- Use clear module names
- Double-check dependency name spelling

---

### Circular Dependency Error

Occurs when modules depend on each other (cycle):

```go
// Create cycle: parser → generator → validator → parser
parserMod := &ParserModule{}
genMod := &GeneratorModule{}
valMod := &ValidatorModule{}

registry.Register(parserMod)
registry.Register(genMod)
registry.Register(valMod)

// Error detected when resolving order
modules, err := registry.GetExecutionOrder()
if err != nil {
    if circErr, ok := err.(*core.CircularDependencyError); ok {
        fmt.Printf("Cycle detected: %v\n", circErr.Cycle)
        // Output: [parser, generator, validator, parser]
    }
}
```text

**Prevention:**

- Think about data flow: does A feed into B feed into C?
- Draw dependency graph on paper
- Look for any backwards arrows (those create cycles)
- Remember: dependencies should form a tree-like structure, not loops

**How to Fix:**

1. Identify modules in cycle: `[A, B, C, A]`
2. Find which dependency is unnecessary
3. Remove that dependency from `DependsOn()`
4. Consider refactoring to split responsibilities

Example fix:

```go
// Before (cycle):
func (m *Validator) DependsOn() []string {
    return []string{"parser"}  // But parser depends on validator
}

// After (no cycle):
func (m *Validator) DependsOn() []string {
    return []string{}  // Moved validation elsewhere or run independently
}
```text

---

### Self-Reference Error

Occurs when module depends on itself:

```go
type ParserModule struct{}
func (m *ParserModule) DependsOn() []string {
    return []string{"parser"}  // Depends on itself!
}

registry.Register(parserModule)
// Error: module 'parser' cannot depend on itself
```text

**Prevention:**

- Don't include module's own `Name()` in `DependsOn()`
- Review `DependsOn()` implementation
- Never hardcode your own name

---

## Best Practices

### 1. Keep Dependencies Minimal

Only declare dependencies you actually need:

```go
// GOOD: Only what's needed
func (m *Generator) DependsOn() []string {
    return []string{"parser"}
}

// BAD: Includes unnecessary dependencies
func (m *Generator) DependsOn() []string {
    return []string{"parser", "logger", "config"}
}
```text

**Why:** Fewer dependencies = more parallelization opportunities

---

### 2. Use Constants for Module Names

Avoid magic strings:

```go
// GOOD: Named constant
const (
    ParserModuleName = "parser"
    GeneratorModuleName = "generator"
)

func (m *Generator) DependsOn() []string {
    return []string{ParserModuleName}
}

// BAD: Magic string
func (m *Generator) DependsOn() []string {
    return []string{"parser"}
}
```text

**Why:** Catch typos at compile time, easier refactoring

---

### 3. Document Why Dependencies Exist

Add comments explaining the dependency:

```go
func (m *Generator) DependsOn() []string {
    return []string{
        "parser",      // Need AST from parser
        "template",    // Need template definitions
    }
}
```text

**Why:** Future maintainers understand the reasoning

---

### 4. Validate at Startup

Check for dependency errors early:

```go
func main() {
    runtime := core.NewRuntime(config)

    // Register modules
    runtime.Register(&ParserModule{})
    runtime.Register(&GeneratorModule{})
    // ... more modules

    // Validate before running
    if err := runtime.Registry.Validate(); err != nil {
        log.Fatalf("Dependency error: %v", err)
    }

    // Now safe to run
    if err := runtime.Init(); err != nil {
        log.Fatal(err)
    }
}
```text

**Why:** Fail fast with clear error message

---

### 5. Consider Execution Level

Think about dependency depth:

```go
groups, _ := registry.GetParallelGroups()
for level, modules := range groups {
    fmt.Printf("Level %d: %v\n", level, modules)
}
// Level 0: [parser]
// Level 1: [generator, validator]
// Level 2: [builder]
```text

**Why:** Understand where optimization opportunities exist

---

### 6. Test With Different Orders

Register modules in different orders to ensure correctness:

```go
func TestModuleOrder(t *testing.T) {
    // Test 1: Register parser first
    {
        r1 := core.NewRegistry()
        r1.Register(&ParserModule{})
        r1.Register(&GeneratorModule{})
        order1, _ := r1.GetExecutionOrder()
        // Verify parser before generator
    }

    // Test 2: Register in reverse order
    {
        r2 := core.NewRegistry()
        r2.Register(&GeneratorModule{})
        r2.Register(&ParserModule{})
        order2, _ := r2.GetExecutionOrder()
        // Should get same order as Test 1
    }
}
```text

**Why:** Ensure dependencies truly control order, not registration order

---

## Troubleshooting

### Issue: "module X depends on missing module Y"

**Causes:**

1. Dependency not registered
2. Dependency name typo
3. Wrong case (names are case-sensitive)

**Solutions:**

```go
// Check spelling and case
func (m *Generator) DependsOn() []string {
    return []string{"parser"}  // lowercase, exactly matches Name()
}

// Ensure dependency registered first
registry.Register(&ParserModule{})  // First
registry.Register(&GeneratorModule{})  // Then
```text

---

### Issue: "circular dependency detected"

**Causes:**

1. Two modules depend on each other
2. Chain of dependencies that loops back

**Solutions:**

```go
// Find the cycle
// If error says: A → B → C → A

// Option 1: Remove C's dependency on A
func (c *C) DependsOn() []string {
    return []string{"b"}  // Remove "a"
}

// Option 2: Refactor to break coupling
// Split C into independent parts
```text

---

### Issue: "module already registered: X"

**Causes:**

1. Module registered twice
2. Two modules with same Name()

**Solutions:**

```go
// Ensure unique names
func (m1 *ParserModule) Name() string { return "parser" }
func (m2 *OtherParser) Name() string { return "other-parser" }  // Different!

// Register once
registry.Register(m1)
registry.Register(m2)
```text

---

### Issue: Module not executing

**Causes:**

1. Not registered
2. Circular dependency (validation fails)
3. Missing dependency

**Solutions:**

```go
// Validate before running
if err := registry.Validate(); err != nil {
    log.Fatal(err)
}

// Check execution order
modules, _ := registry.GetExecutionOrder()
for i, m := range modules {
    fmt.Printf("%d: %s\n", i, m.Name())
}
```text

---

## Performance Tips

### 1. Minimize Dependency Depth

Shallow graphs execute faster:

```go
// GOOD: Depth 3
A → B → C → D

// LESS GOOD: Depth 7 (same modules)
A → B → C → B2 → D → E → F
```text

**Impact:** Execution level computation is O(depth * V + E)

---

### 2. Reuse Cached Results

`GetExecutionOrder()` caches results:

```go
// First call: ~2-10μs (depends on graph size)
modules1, _ := registry.GetExecutionOrder()

// Second call: ~200ns (cached)
modules2, _ := registry.GetExecutionOrder()

// Cache invalidated only on new Register()
registry.Register(&NewModule{})

// Next call: recomputes (~2-10μs)
modules3, _ := registry.GetExecutionOrder()
```text

**Impact:** Register all modules before repeated GetExecutionOrder calls

---

### 3. Pre-validate If Registering Dynamically

```go
// Good for plugins registered at runtime
plugins := loadPluginsFromDisk()

for _, plugin := range plugins {
    if err := runtime.Register(plugin); err != nil {
        log.Printf("Invalid plugin: %v", err)
        continue  // Skip bad plugin
    }
}

// Validate full pipeline
if err := runtime.Registry.Validate(); err != nil {
    return fmt.Errorf("invalid plugin pipeline: %w", err)
}
```text

---

### 4. Use Parallel Groups for Concurrent Execution (Future)

```go
// Future: execute in parallel
groups, _ := registry.GetParallelGroups()

for _, level := range groups {
    var wg sync.WaitGroup
    for _, module := range level {
        wg.Add(1)
        go func(m core.Module) {
            defer wg.Done()
            m.Process(ctx)
        }(module)
    }
    wg.Wait()
}
```text

---

## Related Documentation

- [Registry DAG API Reference](REGISTRY-DAG-API.md) - Complete API documentation
- [Registry DAG Algorithm](REGISTRY-DAG-ALGORITHM.md) - How topological sort works
- [Registry DAG Migration Guide](REGISTRY-DAG-MIGRATION.md) - Upgrading existing modules
- [Architecture Document](ARCHITECTURE.md) - System design
- [Code Examples](../examples/) - Working code examples
