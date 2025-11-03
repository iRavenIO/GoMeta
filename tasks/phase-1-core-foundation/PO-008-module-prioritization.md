---
title: PO 008 module prioritization
type: task-definition
description: Comprehensive documentation for po
audience:
- developers
- product-managers
- ai-systems
tags:
- po-008
- task-definition
- po
- 008
- module
- prioritization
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

# Task: PO-008 - Module Prioritization System

**Status**: ✅ COMPLETED
**Priority**: P2 (Medium)
**Phase**: 1 - Core Foundation
**Assignee**: TBD
**Estimated Effort**: 1 day
**Score**: 10/10

**Completed**: 2025-10-29
**Related Commit**: 6814e14
**Test Coverage**: 91.4% (exceeds 80% target)
---

## Overview

Add priority-based ordering to modules so that when multiple modules are independent (no dependency relationship), higher priority modules execute first.

## Problem Statement

With dependency resolution (PO-006), independent modules can execute in any order. Sometimes we want control over this order without creating artificial dependencies.

Example:

- `logger` module (P0 - highest priority, should init first)
- `config` module (P0 - high priority)
- `metrics` module (P1 - normal priority)
- `cleanup` module (P2 - low priority, should init last)

These are independent (no dependencies) but we want them to execute in priority order.

---

## Goals

1. ✅ Modules can declare priority: `Priority() int`
2. ✅ Higher priority modules execute first (when no dependencies conflict)
3. ✅ Dependencies take precedence over priority
4. ✅ Default priority for modules that don't implement it

---

## Requirements

### Functional Requirements

1. **Priority Declaration**

   ```go
   type Module interface {
       Name() string
       DependsOn() []string
       Priority() int  // NEW: 0 = highest, larger = lower priority
       Init(ctx *Context) error
       Process(ctx *Context) error
       Shutdown(ctx *Context) error
   }

```text

2. **Priority Levels**
   - P0 (0): Critical - execute first (logging, config)
   - P1 (1): High - core modules (parser, generator)
   - P2 (2): Normal - extension modules (policy, admin)
   - P3 (3): Low - optional modules (metrics, profiling)
   - Default: P1 if not specified

3. **Execution Order**
   - Dependencies always take precedence
   - Among independent modules, higher priority first
   - Modules with same priority execute in registration order

### Non-Functional Requirements

1. **Clarity**: Priority system should be intuitive
2. **Flexibility**: Easy to change priority without code changes
3. **Performance**: Priority sorting should be fast

---

## Design

### Enhanced Module Interface

```go
// core/module.go - UPDATE

type Module interface {
    Name() string
    DependsOn() []string
    Priority() int  // NEW: 0 = highest priority
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}

// Priority constants
const (
    PriorityCritical = 0  // Logging, config
    PriorityHigh     = 1  // Parser, generator
    PriorityNormal   = 2  // Extension modules
    PriorityLow      = 3  // Optional features
)

// Helper for default priority
func DefaultPriority() int {
    return PriorityHigh
}
```text

### Enhanced Topological Sort

```go
// core/dag.go - UPDATE

func (g *DependencyGraph) TopologicalSortWithPriority() ([]string, error) {
    // 1. Compute in-degrees (unchanged)
    inDegree := make(map[string]int)
    for name := range g.nodes {
        inDegree[name] = 0
    }
    for _, deps := range g.edges {
        for _, dep := range deps {
            inDegree[dep]++
        }
    }

    // 2. Find nodes with no incoming edges, sorted by priority
    queue := g.getNodesWithPriority(inDegree, 0)

    // 3. Process queue
    result := []string{}
    for len(queue) > 0 {
        // Dequeue highest priority node
        current := queue[0]
        queue = queue[1:]
        result = append(result, current)

        // Reduce in-degree of neighbors
        for neighbor := range g.nodes {
            if contains(g.edges[neighbor], current) {
                inDegree[neighbor]--
            }
        }

        // Add newly available nodes (sorted by priority)
        newNodes := g.getNodesWithPriority(inDegree, 0)
        for _, node := range newNodes {
            if !contains(queue, node) && !contains(result, node) {
                queue = insertByPriority(queue, node, g.nodes[node].Module.Priority())
            }
        }
    }

    // 4. Check for cycles
    if len(result) != len(g.nodes) {
        return nil, fmt.Errorf("circular dependency detected")
    }

    return result, nil
}

func (g *DependencyGraph) getNodesWithPriority(inDegree map[string]int, target int) []string {
    nodes := []string{}
    for name, degree := range inDegree {
        if degree == target {
            nodes = append(nodes, name)
        }
    }

    // Sort by priority (lower number = higher priority)
    sort.Slice(nodes, func(i, j int) bool {
        return g.nodes[nodes[i]].Module.Priority() < g.nodes[nodes[j]].Module.Priority()
    })

    return nodes
}

func insertByPriority(queue []string, node string, priority int) []string {
    // Insert node into queue maintaining priority order
    // (Implementation details...)
}
```text

---

## Implementation Steps

### Day 1: Implementation

1. ✅ Add Priority() method to Module interface
2. ✅ Define priority constants
3. ✅ Update topological sort to consider priority
4. ✅ Update all existing modules to implement Priority()
5. ✅ Write unit tests
6. ✅ Update documentation

---

## Testing Requirements

### Unit Tests

```go
// core/dag_test.go

func TestTopologicalSortWithPriority(t *testing.T) {
    graph := NewDependencyGraph()

    // Add independent modules with different priorities
    graph.AddNode("logger", loggerModule, []string{})    // Priority: 0
    graph.AddNode("config", configModule, []string{})    // Priority: 0
    graph.AddNode("parser", parserModule, []string{})    // Priority: 1
    graph.AddNode("metrics", metricsModule, []string{})  // Priority: 3

    order, err := graph.TopologicalSortWithPriority()
    assert.NoError(t, err)

    // Check order: logger and config first, then parser, then metrics
    assert.Contains(t, order[0:2], "logger")
    assert.Contains(t, order[0:2], "config")
    assert.Equal(t, "parser", order[2])
    assert.Equal(t, "metrics", order[3])
}

func TestPriorityWithDependencies(t *testing.T) {
    graph := NewDependencyGraph()

    // Low priority module with dependency on high priority
    graph.AddNode("A", moduleA, []string{})       // Priority: 3
    graph.AddNode("B", moduleB, []string{"A"})    // Priority: 0

    order, err := graph.TopologicalSortWithPriority()
    assert.NoError(t, err)

    // A must come before B due to dependency, despite B having higher priority
    assert.Equal(t, "A", order[0])
    assert.Equal(t, "B", order[1])
}

func TestSamePriorityUsesRegistrationOrder(t *testing.T) {
    graph := NewDependencyGraph()

    // Multiple modules with same priority
    graph.AddNode("X", moduleX, []string{})  // Priority: 1
    graph.AddNode("Y", moduleY, []string{})  // Priority: 1
    graph.AddNode("Z", moduleZ, []string{})  // Priority: 1

    order, err := graph.TopologicalSortWithPriority()
    assert.NoError(t, err)

    // Should maintain registration order: X, Y, Z
    assert.Equal(t, []string{"X", "Y", "Z"}, order)
}
```text

---

## Example Module Implementations

### High Priority Module (Logger)

```go
// modules/logger/logger.go

type LoggerModule struct{}

func (m *LoggerModule) Name() string {
    return "logger"
}

func (m *LoggerModule) DependsOn() []string {
    return []string{}
}

func (m *LoggerModule) Priority() int {
    return core.PriorityCritical  // 0 - execute first
}
```text

### Normal Priority Module (Parser)

```go
// modules/parser/parser.go

type ParserModule struct{}

func (m *ParserModule) Name() string {
    return "parser"
}

func (m *ParserModule) DependsOn() []string {
    return []string{}
}

func (m *ParserModule) Priority() int {
    return core.PriorityHigh  // 1 - normal execution
}
```text

### Low Priority Module (Metrics)

```go
// modules/metrics/metrics.go

type MetricsModule struct{}

func (m *MetricsModule) Name() string {
    return "metrics"
}

func (m *MetricsModule) DependsOn() []string {
    return []string{}
}

func (m *MetricsModule) Priority() int {
    return core.PriorityLow  // 3 - execute last
}
```text

---

## Acceptance Criteria

- [x] Module interface includes Priority() method
- [x] Priority constants defined
- [x] Topological sort respects priority for independent modules
- [x] Dependencies take precedence over priority
- [x] Same priority modules maintain registration order
- [x] All existing modules implement Priority()
- [x] Unit tests with 80%+ coverage
- [x] Documentation and examples
- [x] Clear comments explaining priority system

---

## Dependencies

### Depends On

- PO-006: Advanced Registry with DAG

### Blocks

- None (optional enhancement)

---

## Related Tasks

- **PO-006**: Advanced Registry with DAG
- **PO-007**: Circular Dependency Detection

---

## Priority Guidelines

### When to Use Each Priority

**P0 (Critical)** - Infrastructure modules that others depend on:

- Logging setup
- Configuration loading
- Core context initialization

**P1 (High)** - Core business logic:

- Parser
- Generator
- Template engine

**P2 (Normal)** - Extension features:

- Policy generator
- Admin UI generator
- CLI generator

**P3 (Low)** - Optional features:

- Metrics collection
- Performance profiling
- Debugging tools

---

## Notes

- This is an **optional enhancement** - not critical for v1.0
- Priority should be used sparingly - prefer explicit dependencies
- Keep priority logic simple - complex priority systems are hard to reason about
- Document priority decisions in module code

---

**Created**: 2025-10-29
**Target Completion**: Week 2 of Phase 1 (if time permits)
**Estimated Effort**: 1 day
