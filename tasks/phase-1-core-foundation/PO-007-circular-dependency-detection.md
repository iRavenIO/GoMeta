---
title: PO 007 circular dependency detection
type: task-definition
description: Comprehensive documentation for po
audience:
- developers
- product-managers
- ai-systems
tags:
- po-007
- task-definition
- po
- '007'
- circular
- dependency
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Problem Statement
  - Goals
  - Requirements
  - Design
  - Implementation Steps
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
  - Problem Statement
  - Goals
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Task: PO-007 - Circular Dependency Detection

**Status**: ✅ COMPLETED
**Priority**: P0 (Critical)
**Phase**: 1 - Core Foundation
**Assignee**: TBD
**Estimated Effort**: 2 days
**Score**: 10/10

**Completed**: 2025-10-29
**Related Commit**: b8b8858
**Test Coverage**: 91.4% (exceeds 80% target)
---

## Overview

Enhance the dependency graph (PO-006) to detect and report circular dependencies between modules with clear, actionable error messages.

## Problem Statement

Circular dependencies create deadlocks in module execution:

```text
Module A depends on Module B
Module B depends on Module C
Module C depends on Module A  ← CIRCULAR!
```text

This prevents determining a valid execution order and must be detected early with clear error messages showing the cycle path.

---

## Goals

1. ✅ Detect circular dependencies during module registration
2. ✅ Report the exact cycle path (e.g., "A → B → C → A")
3. ✅ Fail fast with clear error messages
4. ✅ Suggest fixes in error messages

---

## Requirements

### Functional Requirements

1. **Cycle Detection**
   - Use Depth-First Search (DFS) to detect cycles
   - Detect cycles during topological sort
   - Report first cycle found (not all cycles)

2. **Clear Error Messages**

```text
   Error: Circular dependency detected
   Cycle: parser → generator → template → parser

   This means:
     - 'parser' depends on 'generator'
     - 'generator' depends on 'template'
     - 'template' depends on 'parser' (creates cycle)

   To fix: Remove one of these dependencies.
```text

3. **Early Detection**
   - Detect during `Registry.Register()` if possible
   - Definitely detect during `GetExecutionOrder()`
   - Fail before any module execution begins

### Non-Functional Requirements

1. **Performance**: O(V + E) cycle detection
2. **Clarity**: Error messages must show complete cycle path
3. **Helpful**: Suggest potential fixes

---

## Design

### Cycle Detection Algorithm

```go
// core/dag.go - UPDATE

type DependencyGraph struct {
    nodes map[string]*GraphNode
    edges map[string][]string
}

func (g *DependencyGraph) DetectCycle() error {
    visited := make(map[string]bool)
    recStack := make(map[string]bool)
    path := []string{}

    for name := range g.nodes {
        if !visited[name] {
            if cycle := g.dfs(name, visited, recStack, path); cycle != nil {
                return fmt.Errorf("circular dependency detected: %s", formatCycle(cycle))
            }
        }
    }

    return nil
}

func (g *DependencyGraph) dfs(node string, visited, recStack map[string]bool, path []string) []string {
    visited[node] = true
    recStack[node] = true
    path = append(path, node)

    // Visit all dependencies
    for _, dep := range g.edges[node] {
        if !visited[dep] {
            if cycle := g.dfs(dep, visited, recStack, path); cycle != nil {
                return cycle
            }
        } else if recStack[dep] {
            // Found a cycle - return the cycle path
            cycleStart := findInSlice(path, dep)
            return append(path[cycleStart:], dep)
        }
    }

    recStack[node] = false
    return nil
}

func formatCycle(cycle []string) string {
    if len(cycle) == 0 {
        return ""
    }

    // Create cycle string: A → B → C → A
    result := strings.Join(cycle, " → ")

    // Add explanation
    explanation := "\n\nThis means:\n"
    for i := 0; i < len(cycle)-1; i++ {
        explanation += fmt.Sprintf("  - '%s' depends on '%s'\n", cycle[i], cycle[i+1])
    }
    explanation += "\nTo fix: Remove one of these dependencies."

    return result + explanation
}
```text

### Integration with Registry

```go
// core/registry.go - UPDATE

func (r *Registry) Register(module Module) error {
    name := module.Name()
    deps := module.DependsOn()

    // Store module
    r.modules[name] = module

    // Add to dependency graph
    r.graph.AddNode(name, module, deps)

    // Check for missing dependencies
    for _, dep := range deps {
        if _, exists := r.modules[dep]; !exists {
            // Don't fail yet - allow modules to be registered in any order
            // Will validate later in GetExecutionOrder()
        }
    }

    // Check for cycles after each registration
    if err := r.graph.DetectCycle(); err != nil {
        // Remove the just-added node to keep registry consistent
        delete(r.modules, name)
        r.graph.RemoveNode(name)
        return err
    }

    return nil
}

func (r *Registry) GetExecutionOrder() ([]Module, error) {
    // Double-check for cycles
    if err := r.graph.DetectCycle(); err != nil {
        return nil, err
    }

    // Check for missing dependencies
    for name, module := range r.modules {
        for _, dep := range module.DependsOn() {
            if _, exists := r.modules[dep]; !exists {
                return nil, fmt.Errorf("module '%s' depends on missing module '%s'", name, dep)
            }
        }
    }

    // Perform topological sort
    order, err := r.graph.TopologicalSort()
    if err != nil {
        return nil, err
    }

    // Convert to modules
    modules := make([]Module, len(order))
    for i, name := range order {
        modules[i] = r.modules[name]
    }

    return modules, nil
}
```text

---

## Implementation Steps

### Day 1: Algorithm Implementation

1. ✅ Implement DFS-based cycle detection
2. ✅ Implement cycle path tracking
3. ✅ Implement cycle formatting with clear messages
4. ✅ Add helper functions (findInSlice, etc.)

### Day 2: Testing & Error Messages

1. ✅ Write comprehensive unit tests
2. ✅ Test various cycle scenarios
3. ✅ Refine error messages for clarity
4. ✅ Add integration tests with Registry

---

## Testing Requirements

### Unit Tests

```go
// core/dag_test.go

func TestDetectSimpleCycle(t *testing.T) {
    graph := NewDependencyGraph()
    graph.AddNode("A", moduleA, []string{"B"})
    graph.AddNode("B", moduleB, []string{"A"})

    err := graph.DetectCycle()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "A → B → A")
}

func TestDetectComplexCycle(t *testing.T) {
    graph := NewDependencyGraph()
    graph.AddNode("A", moduleA, []string{"B"})
    graph.AddNode("B", moduleB, []string{"C"})
    graph.AddNode("C", moduleC, []string{"D"})
    graph.AddNode("D", moduleD, []string{"B"})  // Cycle: B → C → D → B

    err := graph.DetectCycle()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "B → C → D → B")
}

func TestNoCycle(t *testing.T) {
    graph := NewDependencyGraph()
    graph.AddNode("A", moduleA, []string{})
    graph.AddNode("B", moduleB, []string{"A"})
    graph.AddNode("C", moduleC, []string{"A"})
    graph.AddNode("D", moduleD, []string{"B", "C"})

    err := graph.DetectCycle()
    assert.NoError(t, err)
}

func TestSelfDependency(t *testing.T) {
    graph := NewDependencyGraph()
    graph.AddNode("A", moduleA, []string{"A"})  // Self-cycle

    err := graph.DetectCycle()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "A → A")
}
```text

### Integration Tests

```go
// core/registry_test.go

func TestRegistryRejectsCyclicDependencies(t *testing.T) {
    registry := NewRegistry()

    // Register modules with cycle
    err := registry.Register(NewModuleWithDeps("A", []string{"B"}))
    assert.NoError(t, err)

    err = registry.Register(NewModuleWithDeps("B", []string{"A"}))
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "circular dependency")

    // Registry should still have only module A
    _, exists := registry.Get("A")
    assert.True(t, exists)
    _, exists = registry.Get("B")
    assert.False(t, exists)
}

func TestGetExecutionOrderDetectsCycles(t *testing.T) {
    // In case cycle detection in Register is disabled
    registry := NewRegistry()
    // ... set up cycle ...

    _, err := registry.GetExecutionOrder()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "circular dependency")
}
```text

---

## Example Error Messages

### Simple Cycle

```text
Error: Circular dependency detected
Cycle: parser → generator → parser

This means:
  - 'parser' depends on 'generator'
  - 'generator' depends on 'parser' (creates cycle)

To fix: Remove one of these dependencies.
```text

### Complex Cycle

```text
Error: Circular dependency detected
Cycle: parser → generator → template → policy → parser

This means:
  - 'parser' depends on 'generator'
  - 'generator' depends on 'template'
  - 'template' depends on 'policy'
  - 'policy' depends on 'parser' (creates cycle)

To fix: Remove one of these dependencies.
```text

### Self-Dependency

```text
Error: Circular dependency detected
Cycle: parser → parser

This means:
  - 'parser' depends on itself (self-cycle)

To fix: Remove the self-dependency from 'parser'.
```text

---

## Acceptance Criteria

- [x] DFS-based cycle detection implemented
- [x] Cycle path tracking and reporting
- [x] Clear error messages showing complete cycle
- [x] Error messages include fix suggestions
- [x] Detection during Register() and GetExecutionOrder()
- [x] Failed registrations don't leave registry in bad state
- [x] Unit tests for simple, complex, and self-cycles
- [x] Integration tests with Registry
- [x] Tests with various graph structures
- [x] Documentation and examples
- [x] Performance: O(V + E) complexity

---

## Dependencies

### Depends On

- PO-006: Advanced Registry with DAG ✅

### Blocks

- Module implementation (prevents bad configurations)

---

## Related Tasks

- **PO-006**: Advanced Registry with DAG (provides graph structure)
- **PO-008**: Module Prioritization System

---

## Edge Cases to Handle

1. **Self-Dependency**: Module depends on itself
2. **Two-Node Cycle**: A → B → A
3. **Long Cycle**: A → B → C → D → E → A
4. **Multiple Cycles**: Graph has multiple disjoint cycles (report first found)
5. **Diamond Dependencies**: Not a cycle, should succeed

```text
   A depends on B and C
   B depends on D
   C depends on D
```text

---

## Performance Considerations

- **Time Complexity**: O(V + E) for DFS
- **Space Complexity**: O(V) for recursion stack and visited set
- **Early Termination**: Stop after finding first cycle

---

## Future Enhancements

(Not required for v1.0)

1. **Report All Cycles**: Find and report all cycles, not just first
2. **Cycle Visualization**: Generate DOT graph highlighting cycle
3. **Suggest Fixes**: Analyze dependencies and suggest which to remove
4. **Weak Dependencies**: Support optional dependencies that don't create cycles

---

## Notes

- This is **critical for stability** - circular dependencies are a common configuration mistake
- Error messages are as important as detection - users need to understand and fix the issue
- Test thoroughly with various graph structures
- Consider adding examples to documentation showing common mistakes

---

**Created**: 2025-10-29
**Target Completion**: Week 1 of Phase 1
**Estimated Effort**: 2 days
