---
title: ARCH 2025 10 29 006 REGISTRY DAG DECISIONS
type: technical-reference
description: Comprehensive documentation for arch
audience:
- developers
- architects
- ai-systems
tags:
- arch
- '2025'
- '10'
- '29'
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Executive Summary
  - Architecture Decision Records (ADRs)
  - Data Structure Design
  - Algorithm Implementations
  - Testing Strategy
  - Performance Optimization
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for arch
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
  - Architecture Decision Records (ADRs)
  - Data Structure Design
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Technical Architecture Design: Advanced Registry with DAG System

**Architecture Review ID:** ARCH-2025-10-29-006
**Original Task ID:** PM-2025-10-29-006
**Created:** October 29, 2025
**Architect:** Software Architect Agent
**Status:** APPROVED

---

## Executive Summary

This document provides comprehensive technical design decisions for implementing a Directed Acyclic Graph (DAG) system within GoMeta's Registry to enable automatic module dependency resolution and execution ordering. The design uses Kahn's algorithm for topological sorting, extends the Module interface with a `DependsOn()` method, and maintains full backward compatibility while enabling future parallel execution capabilities.

The system will detect circular dependencies, missing dependencies, and self-references at appropriate times, providing clear error messages to guide developers. The implementation prioritizes correctness, performance (<1ms for 100 modules), and maintainability while laying the foundation for Phase 2's complex module pipelines.

---

## Architecture Decision Records (ADRs)

### ADR-001: Topological Sort Algorithm Selection

**Question 1:** Which topological sort algorithm should we use - Kahn's (BFS-based) or DFS-based?

**Decision:** Kahn's Algorithm (BFS-based)

**Rationale:**

- **Clearer Implementation:** Queue-based approach is more intuitive than recursive DFS
- **Natural Level Detection:** Produces level-order traversal useful for parallel execution
- **Easier Cycle Detection:** Cycle exists if result count < node count (simple check)
- **Better Debugging:** Can log progress through queue for troubleshooting
- **Industry Standard:** Widely used in build systems (Make, Bazel, Gradle)

**Implementation Details:**

```go
func (g *DependencyGraph) TopologicalSort() ([]string, error) {
    // Step 1: Calculate in-degrees
    inDegree := make(map[string]int)
    for name := range g.nodes {
        inDegree[name] = 0
    }
    for _, deps := range g.edges {
        for _, dep := range deps {
            inDegree[dep]++
        }
    }

    // Step 2: Initialize queue with zero in-degree nodes
    queue := []string{}
    for name, degree := range inDegree {
        if degree == 0 {
            queue = append(queue, name)
        }
    }

    // Step 3: Process queue
    result := []string{}
    for len(queue) > 0 {
        // Sort queue for determinism
        sort.Strings(queue)

        current := queue[0]
        queue = queue[1:]
        result = append(result, current)

        // Decrement in-degrees of dependents
        for node, deps := range g.edges {
            if contains(deps, current) {
                inDegree[node]--
                if inDegree[node] == 0 {
                    queue = append(queue, node)
                }
            }
        }
    }

    // Step 4: Check for cycles
    if len(result) != len(g.nodes) {
        return nil, g.findCycle() // Returns detailed cycle information
    }

    return result, nil
}
```text

**Trade-offs:**

- (+) O(V + E) time complexity
- (+) Produces levels for parallel execution
- (+) Simple cycle detection
- (-) Requires in-degree calculation upfront
- (-) Less information about cycle paths than DFS

---

### ADR-002: Data Structure for Dependency Graph

**Question 2:** Should we use adjacency list or adjacency matrix for the dependency graph?

**Decision:** Adjacency List with dual representation

**Rationale:**

- **Memory Efficiency:** O(V + E) vs O(V²) for matrix - critical for scalability
- **Sparse Graphs:** Module dependencies are typically sparse (few edges per node)
- **Fast Operations:** O(1) node lookup with map, O(D) dependency iteration
- **Dual Maps:** Forward edges (A→B) and reverse edges (B→A) for efficient traversal

**Implementation Details:**

```go
type DependencyGraph struct {
    mu       sync.RWMutex
    nodes    map[string]*GraphNode           // name → node
    forward  map[string][]string             // module → dependencies
    reverse  map[string][]string             // module → dependents
    cached   *topologicalSortResult          // Cached result
}

type GraphNode struct {
    Name      string
    Module    Module
    DependsOn []string
    Level     int        // For parallel execution groups
}

type topologicalSortResult struct {
    order    []string
    levels   [][]string
    computed time.Time
}
```text

**Trade-offs:**

- (+) Memory efficient for typical use cases
- (+) Fast dependency and dependent lookups
- (+) Cache-friendly for repeated sorts
- (-) Slightly more complex than single map
- (-) Must maintain consistency between forward/reverse

---

### ADR-003: Registry Integration Approach

**Question 3:** How should we integrate DAG with existing Registry - extend RegisterModule or new API?

**Decision:** Extend existing Register() with validation, add new GetExecutionOrder()

**Rationale:**

- **Backward Compatible:** Existing Register() API unchanged (only internal enhancement)
- **Single Registration Point:** All validation happens in one place
- **Fail-Fast:** Detect missing dependencies immediately at registration
- **Clean Separation:** Registration vs execution order resolution are distinct operations

**Implementation Details:**

```go
// Extended Registry structure
type Registry struct {
    mu      sync.RWMutex
    modules map[string]Module
    order   []string          // Registration order (preserved)
    graph   *DependencyGraph  // NEW: DAG for dependency resolution
}

// Enhanced Register with dependency validation
func (r *Registry) Register(module Module) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    name := module.Name()

    // Check duplicate
    if _, exists := r.modules[name]; exists {
        return fmt.Errorf("module already registered: %s", name)
    }

    // Validate dependencies
    deps := module.DependsOn()
    for _, dep := range deps {
        if dep == name {
            return fmt.Errorf("module '%s' cannot depend on itself", name)
        }
        if _, exists := r.modules[dep]; !exists {
            return fmt.Errorf("module '%s' depends on missing module '%s'", name, dep)
        }
    }

    // Add to registry and graph
    r.modules[name] = module
    r.order = append(r.order, name)
    r.graph.AddNode(name, module, deps)

    // Invalidate cache
    r.graph.InvalidateCache()

    return nil
}

// New method for dependency-ordered execution
func (r *Registry) GetExecutionOrder() ([]Module, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    order, err := r.graph.TopologicalSort()
    if err != nil {
        return nil, fmt.Errorf("failed to resolve dependencies: %w", err)
    }

    modules := make([]Module, len(order))
    for i, name := range order {
        modules[i] = r.modules[name]
    }

    return modules, nil
}
```text

**Trade-offs:**

- (+) No breaking changes to existing API
- (+) Single source of truth for modules
- (+) Atomic registration with validation
- (-) Dependencies must be registered first
- (-) Cannot have forward references

---

### ADR-004: Dependency Resolution Timing

**Question 4:** Should we use lazy or eager dependency resolution?

**Decision:** Hybrid approach - eager validation, lazy sorting with caching

**Rationale:**

- **Eager Validation:** Catch errors early during Register() for better developer experience
- **Lazy Sorting:** Only compute topological sort when GetExecutionOrder() is called
- **Caching:** Cache sort result, invalidate on new registrations
- **Performance:** Avoid unnecessary sorts if modules are still being registered

**Implementation Details:**

```go
func (g *DependencyGraph) TopologicalSort() ([]string, error) {
    g.mu.RLock()

    // Check cache validity
    if g.cached != nil && time.Since(g.cached.computed) < time.Hour {
        result := g.cached.order
        g.mu.RUnlock()
        return result, nil
    }

    g.mu.RUnlock()

    // Compute new sort
    g.mu.Lock()
    defer g.mu.Unlock()

    // Double-check after acquiring write lock
    if g.cached != nil && time.Since(g.cached.computed) < time.Hour {
        return g.cached.order, nil
    }

    // Perform topological sort
    order, err := g.computeTopologicalSort()
    if err != nil {
        return nil, err
    }

    // Cache result
    g.cached = &topologicalSortResult{
        order:    order,
        computed: time.Now(),
    }

    return order, nil
}

func (g *DependencyGraph) InvalidateCache() {
    g.cached = nil
}
```text

**Trade-offs:**

- (+) Fast registration (no sort overhead)
- (+) Errors caught early
- (+) Efficient with caching
- (-) First GetExecutionOrder() call may be slower
- (-) Cache invalidation complexity

---

### ADR-005: Dynamic Module Registration

**Question 5:** How should we handle dynamic module registration after initialization?

**Decision:** Support with cache invalidation, no special handling needed

**Rationale:**

- **Natural Behavior:** Dynamic registration "just works" with current design
- **Cache Invalidation:** Each Register() invalidates cached sort
- **No Special API:** Same Register() method works before and after Init
- **Plugin Ready:** Foundation for future plugin system

**Implementation Details:**

```go
// Dynamic registration example
func (r *Runtime) LoadPlugin(pluginPath string) error {
    plugin, err := loadPlugin(pluginPath)
    if err != nil {
        return err
    }

    module := plugin.GetModule()

    // Register dynamically (same as static registration)
    if err := r.registry.Register(module); err != nil {
        return fmt.Errorf("failed to register plugin module: %w", err)
    }

    // Next GetExecutionOrder() will include new module
    return nil
}
```text

**Trade-offs:**

- (+) Unified registration model
- (+) No special cases in code
- (+) Plugin system ready
- (-) Must re-sort after each registration
- (-) Cannot modify dependencies of registered modules

---

### ADR-006: API for Declaring Dependencies

**Question 6:** Should dependencies be declared via Module interface method or Registry method?

**Decision:** Module interface method - `DependsOn() []string`

**Rationale:**

- **Encapsulation:** Dependencies are module's internal knowledge
- **Static Analysis:** Can analyze dependencies without instantiation
- **Type Safety:** Interface ensures all modules implement it
- **Self-Documenting:** Dependencies visible in module code

**Implementation Details:**

```go
// Extended Module interface
type Module interface {
    Name() string
    DependsOn() []string  // NEW: Returns dependency module names
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}

// Helper for clarity
func NoDependencies() []string {
    return []string{}
}

// Example implementation
type GeneratorModule struct{}

func (m *GeneratorModule) Name() string {
    return "generator"
}

func (m *GeneratorModule) DependsOn() []string {
    return []string{"parser", "template"}
}
```text

**Trade-offs:**

- (+) Clear, self-contained modules
- (+) Interface enforcement
- (+) Easy to test
- (-) All modules must be updated
- (-) Cannot change dependencies at runtime

---

### ADR-007: Optional vs Required Dependencies

**Question 7:** Should we support optional vs required dependencies?

**Decision:** All dependencies are required in v1.0, optional dependencies deferred

**Rationale:**

- **Simplicity:** Single dependency model is easier to understand
- **Predictability:** System behavior is deterministic
- **Error Prevention:** No runtime surprises from missing optional deps
- **Future Extension:** Can add `DependsOnOptional()` without breaking changes

**Future Migration Path:**

```go
// Future enhancement (v2.0)
type OptionalModule interface {
    Module
    DependsOnOptional() []string  // Optional dependencies
}
```text

**Trade-offs:**

- (+) Simpler implementation
- (+) Predictable behavior
- (+) Clear error messages
- (-) Less flexibility
- (-) All dependencies must be present

---

### ADR-008: Dependency Versioning

**Question 8:** Should we support dependency versioning?

**Decision:** No versioning in v1.0, module names only

**Rationale:**

- **YAGNI:** Current use cases don't require versioning
- **Complexity:** Version resolution adds significant complexity
- **Single Binary:** GoMeta produces single binary, not package ecosystem
- **Future Ready:** Can add version constraints later if needed

**Trade-offs:**

- (+) Much simpler implementation
- (+) No version conflict resolution
- (+) Clear module identity
- (-) Cannot have multiple versions
- (-) No semantic versioning

---

### ADR-009: Module Groups and Namespaces

**Question 9:** Should we support module groups/namespaces?

**Decision:** Flat namespace with naming conventions

**Rationale:**

- **Simplicity:** Single flat namespace is easiest to understand
- **Convention:** Use prefixes for grouping (e.g., "parser.go", "parser.json")
- **No Ambiguity:** Every module has globally unique name
- **Migration Path:** Can add namespaces later with backward compatibility

**Naming Convention:**

```go
// Recommended naming pattern
"parser"           // Core modules
"generator"
"parser.json"      // Specialized variants
"plugin.auth"      // Plugin modules
"custom.validator" // User modules
```text

**Trade-offs:**

- (+) Simple implementation
- (+) No namespace resolution
- (+) Clear module identity
- (-) Potential name collisions
- (-) No hierarchical organization

---

### ADR-010: Conditional Dependencies

**Question 10:** Should we support conditional dependencies based on config/environment?

**Decision:** No conditional dependencies in v1.0

**Rationale:**

- **Determinism:** Dependencies are static and predictable
- **Testability:** Easier to test with fixed dependencies
- **Complexity:** Conditional logic significantly complicates resolution
- **Workaround:** Modules can check config and no-op if not needed

**Workaround Pattern:**

```go
func (m *OptionalModule) Process(ctx *Context) error {
    if !ctx.Config.EnableFeatureX {
        ctx.Logger.Println("Skipping optional module - feature disabled")
        return nil // No-op
    }

    // Normal processing
    return m.doWork(ctx)
}
```text

**Trade-offs:**

- (+) Predictable dependency graph
- (+) Simpler implementation
- (+) Easier debugging
- (-) Less flexibility
- (-) Modules always initialized even if not used

---

### ADR-011: Error Reporting Strategy

**Question 11:** Should we use detailed or summary error reporting?

**Decision:** Detailed errors with actionable messages

**Rationale:**

- **Developer Experience:** Clear errors reduce debugging time
- **Actionable:** Include what went wrong and how to fix it
- **Context:** Include relevant module names and dependency chains
- **Structured:** Use error types for programmatic handling

**Error Types and Messages:**

```go
// Circular dependency error
type CircularDependencyError struct {
    Cycle []string  // Modules involved in cycle
}

func (e CircularDependencyError) Error() string {
    return fmt.Sprintf("circular dependency detected: %s",
        strings.Join(e.Cycle, " → ") + " → " + e.Cycle[0])
}

// Missing dependency error
type MissingDependencyError struct {
    Module     string
    Dependency string
}

func (e MissingDependencyError) Error() string {
    return fmt.Sprintf("module '%s' depends on missing module '%s'. "+
        "Ensure '%s' is registered before '%s'",
        e.Module, e.Dependency, e.Dependency, e.Module)
}

// Self-reference error
type SelfReferenceError struct {
    Module string
}

func (e SelfReferenceError) Error() string {
    return fmt.Sprintf("module '%s' cannot depend on itself. "+
        "Remove '%s' from its DependsOn() return value",
        e.Module, e.Module)
}
```text

**Trade-offs:**

- (+) Excellent developer experience
- (+) Reduces support burden
- (+) Self-documenting errors
- (-) More code to maintain
- (-) Longer error messages

---

### ADR-012: Validation Timing

**Question 12:** When should validation occur - registration or resolution?

**Decision:** Both - different validations at different times

**Rationale:**

- **Registration Time:** Missing dependencies, self-references (fail fast)
- **Resolution Time:** Circular dependencies (requires full graph)
- **Clear Separation:** Each validation happens at logical time
- **Performance:** Avoid expensive checks during registration

**Validation Strategy:**

```go
// During Register() - O(D) where D = dependencies
- Check for self-reference
- Check each dependency exists
- Check for duplicate registration

// During GetExecutionOrder() - O(V + E)
- Perform topological sort
- Detect circular dependencies
- Return comprehensive error if found
```text

**Trade-offs:**

- (+) Fast registration
- (+) Early error detection where possible
- (+) Logical separation of concerns
- (-) Some errors detected late
- (-) Two validation points

---

### ADR-013: Error Recovery Suggestions

**Question 13:** Should we provide suggestions for fixing dependency errors?

**Decision:** Yes, include actionable suggestions in error messages

**Rationale:**

- **Developer Productivity:** Suggestions reduce time to fix
- **Learning Tool:** Helps developers understand system
- **Common Patterns:** Can suggest solutions for typical mistakes
- **Professional:** Shows attention to developer experience

**Example Suggestions:**

```go
// Missing dependency
"Module 'generator' depends on missing module 'parser'.
 Ensure 'parser' is registered before 'generator':
   registry.Register(parserModule)
   registry.Register(generatorModule)"

// Circular dependency
"Circular dependency detected: A → B → C → A
 To fix: Remove one of these dependencies:
   - Remove C from A's dependencies
   - Remove B from C's dependencies
   - Remove A from B's dependencies"

// Self-reference
"Module 'parser' cannot depend on itself.
 Fix in parser module:
   func (m *Parser) DependsOn() []string {
       return []string{} // Remove 'parser' from list
   }"
```text

**Trade-offs:**

- (+) Better developer experience
- (+) Self-service problem resolution
- (+) Reduces support questions
- (-) More complex error formatting
- (-) Maintenance of suggestion logic

---

### ADR-014: Visualization and Debugging

**Question 14:** Should we provide visualization/debugging support for dependency graph?

**Decision:** Export to DOT format for GraphViz, debug logging

**Rationale:**

- **Standard Format:** DOT is industry standard for graph visualization
- **External Tools:** Leverage existing visualization tools
- **Optional Feature:** Only generate when requested
- **Debugging Aid:** Essential for complex dependency issues

**Implementation:**

```go
// Export dependency graph to DOT format
func (g *DependencyGraph) ExportDOT() string {
    var buf strings.Builder
    buf.WriteString("digraph dependencies {\n")
    buf.WriteString("  rankdir=TB;\n")
    buf.WriteString("  node [shape=box];\n")

    // Write nodes with levels
    levels := g.ComputeLevels()
    for i, level := range levels {
        buf.WriteString(fmt.Sprintf("  subgraph level_%d {\n", i))
        buf.WriteString(fmt.Sprintf("    rank=same;\n"))
        for _, node := range level {
            buf.WriteString(fmt.Sprintf("    \"%s\" [label=\"%s\\nLevel %d\"];\n",
                node, node, i))
        }
        buf.WriteString("  }\n")
    }

    // Write edges
    for node, deps := range g.forward {
        for _, dep := range deps {
            buf.WriteString(fmt.Sprintf("  \"%s\" -> \"%s\";\n", node, dep))
        }
    }

    buf.WriteString("}\n")
    return buf.String()
}

// Debug print of dependency information
func (r *Registry) DebugDependencies() {
    fmt.Println("=== Module Dependencies ===")
    for name, module := range r.modules {
        deps := module.DependsOn()
        if len(deps) > 0 {
            fmt.Printf("%s → [%s]\n", name, strings.Join(deps, ", "))
        } else {
            fmt.Printf("%s → (no dependencies)\n", name)
        }
    }

    order, err := r.GetExecutionOrder()
    if err != nil {
        fmt.Printf("ERROR: %v\n", err)
    } else {
        fmt.Printf("\nExecution Order: %v\n", order)
    }
}
```text

**Trade-offs:**

- (+) Powerful debugging capability
- (+) Visual understanding of dependencies
- (+) Standard format
- (-) Additional code to maintain
- (-) Not used in production

---

### ADR-015: Thread-Safety Requirements

**Question 15:** What thread-safety requirements for concurrent registration?

**Decision:** Full thread-safety with RWMutex, concurrent reads, serialized writes

**Rationale:**

- **Real-World Usage:** Concurrent registration happens with plugins
- **Performance:** RWMutex allows concurrent GetExecutionOrder() calls
- **Safety:** Prevent race conditions and data corruption
- **Go Best Practice:** Always design for concurrency

**Implementation Strategy:**

```go
type Registry struct {
    mu      sync.RWMutex  // Read-heavy optimization
    modules map[string]Module
    order   []string
    graph   *DependencyGraph
}

type DependencyGraph struct {
    mu      sync.RWMutex  // Separate mutex for graph
    nodes   map[string]*GraphNode
    forward map[string][]string
    reverse map[string][]string
    cached  *topologicalSortResult
}

// Concurrent read example
func (r *Registry) GetExecutionOrder() ([]Module, error) {
    r.mu.RLock()         // Read lock on registry
    defer r.mu.RUnlock()

    // Graph has its own locking
    order, err := r.graph.TopologicalSort()
    // ...
}

// Serialized write example
func (r *Registry) Register(module Module) error {
    r.mu.Lock()          // Write lock on registry
    defer r.mu.Unlock()

    // All validation and updates under lock
    // ...
}
```text

**Concurrency Guarantees:**

- Multiple goroutines can call GetExecutionOrder() simultaneously
- Multiple goroutines can call Get() and All() simultaneously
- Register() calls are serialized (one at a time)
- No data races with `go test -race`

**Trade-offs:**

- (+) Safe concurrent usage
- (+) Optimized for read-heavy workload
- (+) Future-proof design
- (-) Slightly more complex
- (-) Lock overhead (minimal)

---

## Data Structure Design

### Core DAG Implementation

```go
// core/dag.go
package core

import (
    "fmt"
    "sort"
    "strings"
    "sync"
    "time"
)

// DependencyGraph manages module dependencies as a DAG
type DependencyGraph struct {
    mu       sync.RWMutex
    nodes    map[string]*GraphNode    // name → node
    forward  map[string][]string      // module → dependencies
    reverse  map[string][]string      // module → dependents
    cached   *topologicalSortResult   // Cached sort result
}

// GraphNode represents a module in the dependency graph
type GraphNode struct {
    Name      string     // Module name
    Module    Module     // Module instance
    DependsOn []string   // Direct dependencies
    Level     int        // Execution level (0 = no deps)
}

// topologicalSortResult caches the sort result
type topologicalSortResult struct {
    order    []string      // Topological order
    levels   [][]string    // Parallel execution groups
    computed time.Time     // When computed
}

// NewDependencyGraph creates a new dependency graph
func NewDependencyGraph() *DependencyGraph {
    return &DependencyGraph{
        nodes:   make(map[string]*GraphNode),
        forward: make(map[string][]string),
        reverse: make(map[string][]string),
    }
}

// AddNode adds a module to the graph
func (g *DependencyGraph) AddNode(name string, module Module, deps []string) {
    g.mu.Lock()
    defer g.mu.Unlock()

    // Create node
    node := &GraphNode{
        Name:      name,
        Module:    module,
        DependsOn: deps,
        Level:     -1, // Computed later
    }

    g.nodes[name] = node
    g.forward[name] = deps

    // Update reverse edges
    for _, dep := range deps {
        g.reverse[dep] = append(g.reverse[dep], name)
    }

    // Invalidate cache
    g.cached = nil
}

// RemoveNode removes a module from the graph (for testing)
func (g *DependencyGraph) RemoveNode(name string) {
    g.mu.Lock()
    defer g.mu.Unlock()

    // Remove from nodes
    delete(g.nodes, name)

    // Remove forward edges
    deps := g.forward[name]
    delete(g.forward, name)

    // Remove reverse edges
    for _, dep := range deps {
        g.removeFromSlice(&g.reverse[dep], name)
    }
    delete(g.reverse, name)

    // Remove as dependency from other nodes
    for node, deps := range g.forward {
        if contains(deps, name) {
            g.removeFromSlice(&g.forward[node], name)
        }
    }

    // Invalidate cache
    g.cached = nil
}
```text

---

## Algorithm Implementations

### Topological Sort (Kahn's Algorithm)

```go
// TopologicalSort returns modules in dependency order using Kahn's algorithm
func (g *DependencyGraph) TopologicalSort() ([]string, error) {
    g.mu.RLock()

    // Check cache
    if g.cached != nil {
        result := make([]string, len(g.cached.order))
        copy(result, g.cached.order)
        g.mu.RUnlock()
        return result, nil
    }

    g.mu.RUnlock()

    // Need to compute
    g.mu.Lock()
    defer g.mu.Unlock()

    // Double-check after lock
    if g.cached != nil {
        result := make([]string, len(g.cached.order))
        copy(result, g.cached.order)
        return result, nil
    }

    // Compute in-degrees
    inDegree := make(map[string]int)
    for name := range g.nodes {
        inDegree[name] = len(g.forward[name])
    }

    // Find nodes with no dependencies
    queue := []string{}
    for name, degree := range inDegree {
        if degree == 0 {
            queue = append(queue, name)
        }
    }

    // Sort for determinism
    sort.Strings(queue)

    result := []string{}

    // Process queue
    for len(queue) > 0 {
        // Take first (maintains determinism)
        current := queue[0]
        queue = queue[1:]
        result = append(result, current)

        // Process dependents
        dependents := g.reverse[current]
        newQueue := []string{}

        for _, dependent := range dependents {
            inDegree[dependent]--
            if inDegree[dependent] == 0 {
                newQueue = append(newQueue, dependent)
            }
        }

        // Sort and add to queue
        if len(newQueue) > 0 {
            sort.Strings(newQueue)
            queue = append(queue, newQueue...)
        }
    }

    // Check for cycles
    if len(result) != len(g.nodes) {
        cycle := g.findCycleKahn(inDegree)
        return nil, CircularDependencyError{Cycle: cycle}
    }

    // Cache result
    g.cached = &topologicalSortResult{
        order:    result,
        computed: time.Now(),
    }

    // Compute levels while we have the data
    g.computeLevelsInternal()

    return result, nil
}
```text

### Cycle Detection

```go
// findCycleKahn finds a cycle using remaining nodes after Kahn's algorithm
func (g *DependencyGraph) findCycleKahn(inDegree map[string]int) []string {
    // Find nodes still with dependencies (part of cycle)
    cycleNodes := []string{}
    for name, degree := range inDegree {
        if degree > 0 {
            cycleNodes = append(cycleNodes, name)
        }
    }

    if len(cycleNodes) == 0 {
        return nil
    }

    // Use DFS to find actual cycle path
    visited := make(map[string]bool)
    recStack := make(map[string]bool)
    path := []string{}

    var dfs func(node string) bool
    dfs = func(node string) bool {
        visited[node] = true
        recStack[node] = true
        path = append(path, node)

        for _, dep := range g.forward[node] {
            if !visited[dep] {
                if dfs(dep) {
                    return true
                }
            } else if recStack[dep] {
                // Found cycle - extract it from path
                cycleStart := -1
                for i, n := range path {
                    if n == dep {
                        cycleStart = i
                        break
                    }
                }
                if cycleStart >= 0 {
                    cycle := make([]string, len(path)-cycleStart)
                    copy(cycle, path[cycleStart:])
                    return true
                }
            }
        }

        path = path[:len(path)-1]
        recStack[node] = false
        return false
    }

    // Start DFS from first cycle node
    if dfs(cycleNodes[0]) {
        return path
    }

    // Fallback - return all cycle nodes
    return cycleNodes
}
```text

### Level Computation for Parallel Execution

```go
// ComputeLevels returns modules grouped by dependency depth
func (g *DependencyGraph) ComputeLevels() [][]string {
    g.mu.RLock()

    if g.cached != nil && g.cached.levels != nil {
        // Return copy
        result := make([][]string, len(g.cached.levels))
        for i, level := range g.cached.levels {
            result[i] = make([]string, len(level))
            copy(result[i], level)
        }
        g.mu.RUnlock()
        return result
    }

    g.mu.RUnlock()

    // Need to compute
    g.mu.Lock()
    defer g.mu.Unlock()

    return g.computeLevelsInternal()
}

// computeLevelsInternal computes levels without locking (caller must lock)
func (g *DependencyGraph) computeLevelsInternal() [][]string {
    if len(g.nodes) == 0 {
        return [][]string{}
    }

    // Initialize levels for all nodes
    levels := make(map[string]int)
    for name := range g.nodes {
        levels[name] = -1
    }

    // Find nodes with no dependencies (level 0)
    for name, deps := range g.forward {
        if len(deps) == 0 {
            levels[name] = 0
        }
    }

    // Compute levels iteratively
    changed := true
    for changed {
        changed = false

        for name, currentLevel := range levels {
            if currentLevel >= 0 {
                continue // Already computed
            }

            // Check if all dependencies have levels
            maxDepLevel := -1
            allDepsHaveLevel := true

            for _, dep := range g.forward[name] {
                depLevel, exists := levels[dep]
                if !exists || depLevel < 0 {
                    allDepsHaveLevel = false
                    break
                }
                if depLevel > maxDepLevel {
                    maxDepLevel = depLevel
                }
            }

            if allDepsHaveLevel {
                levels[name] = maxDepLevel + 1
                g.nodes[name].Level = maxDepLevel + 1
                changed = true
            }
        }
    }

    // Group by level
    maxLevel := 0
    for _, level := range levels {
        if level > maxLevel {
            maxLevel = level
        }
    }

    result := make([][]string, maxLevel+1)
    for name, level := range levels {
        if level >= 0 {
            result[level] = append(result[level], name)
        }
    }

    // Sort within each level for determinism
    for i := range result {
        sort.Strings(result[i])
    }

    // Update cache
    if g.cached != nil {
        g.cached.levels = result
    }

    return result
}
```text

---

## Testing Strategy

### Unit Test Coverage Plan

```go
// core/dag_test.go - Required test functions

// Basic Operations
func TestDependencyGraphAddNode(t *testing.T)
func TestDependencyGraphRemoveNode(t *testing.T)
func TestDependencyGraphEmpty(t *testing.T)

// Topological Sort - Success Cases
func TestTopologicalSortSimpleLinear(t *testing.T)      // A→B→C
func TestTopologicalSortDiamond(t *testing.T)           // A→B,C; B→D; C→D
func TestTopologicalSortIndependent(t *testing.T)       // A, B, C (no deps)
func TestTopologicalSortWideTree(t *testing.T)          // A→B,C,D,E,F
func TestTopologicalSortComplexDAG(t *testing.T)        // 20+ nodes
func TestTopologicalSortSingleNode(t *testing.T)        // Just A

// Topological Sort - Error Cases
func TestCircularDependencySimple(t *testing.T)         // A→B→A
func TestCircularDependencyComplex(t *testing.T)        // A→B→C→A
func TestCircularDependencyMultiple(t *testing.T)       // Multiple cycles
func TestSelfReference(t *testing.T)                    // A→A

// Level Computation
func TestComputeLevelsSimple(t *testing.T)
func TestComputeLevelsDiamond(t *testing.T)
func TestComputeLevelsDeep(t *testing.T)                // 10+ levels

// Determinism
func TestDeterministicOrdering(t *testing.T)            // 1000 iterations
func TestDuplicateDependency(t *testing.T)              // ["a", "a"]

// Performance
func TestLargeGraph(t *testing.T)                       // 100 nodes, 200 edges

// Registry Integration Tests
func TestRegistryRegisterWithDependencies(t *testing.T)
func TestRegistryMissingDependency(t *testing.T)
func TestRegistryCircularDependency(t *testing.T)
func TestRegistryGetExecutionOrder(t *testing.T)
func TestRegistryGetParallelGroups(t *testing.T)

// Concurrency Tests
func TestConcurrentRegisterWithDeps(t *testing.T)       // 100 goroutines
func TestConcurrentGetExecutionOrder(t *testing.T)       // 1000 goroutines
func TestRegistryRaceConditions(t *testing.T)           // with -race flag

// Integration Tests
func TestRuntimeWithDependencies(t *testing.T)
func TestComplexPipeline(t *testing.T)                   // Parser→Template→Generator→Builder

// Benchmarks
func BenchmarkTopologicalSort10(b *testing.B)
func BenchmarkTopologicalSort50(b *testing.B)
func BenchmarkTopologicalSort100(b *testing.B)
func BenchmarkRegisterWithDeps(b *testing.B)
func BenchmarkGetExecutionOrder(b *testing.B)
func BenchmarkComputeLevels(b *testing.B)
```text

---

## Performance Optimization

### Optimization Strategies

1. **Caching Strategy**
   - Cache topological sort result
   - Invalidate on graph modification only
   - Lazy computation when requested

2. **Memory Optimization**
   - Pre-allocate slices with capacity hints
   - Reuse slices where possible
   - String interning for module names (future)

3. **Lock Optimization**
   - RWMutex for read-heavy operations
   - Minimize critical sections
   - No locks during computation

4. **Algorithm Optimization**
   - Early termination on cycle detection
   - Sorted queues for determinism
   - Batch operations where possible

### Performance Targets

| Operation | Target | Justification |
|-----------|--------|---------------|
| TopologicalSort (10 nodes) | <10 μs | Typical module count |
| TopologicalSort (100 nodes) | <1 ms | Large system benchmark |
| RegisterModule overhead | <100 ns | Minimal impact |
| GetExecutionOrder | <1 ms | Fast enough for CLI |
| ComputeLevels | <500 μs | Parallel group computation |
| Memory per module | <1 KB | Scalable to 1000+ modules |

---

## Risk Mitigation

### Technical Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| Performance degradation with scale | MEDIUM | LOW | Benchmarks, profiling, caching |
| Race conditions | HIGH | MEDIUM | Extensive -race testing, RWMutex |
| Incorrect cycle detection | HIGH | LOW | Comprehensive test suite, proven algorithm |
| Memory leaks | MEDIUM | LOW | Proper cleanup, bounded growth |
| Cache invalidation bugs | MEDIUM | MEDIUM | Simple invalidation strategy |

### Implementation Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| Breaking changes to Module interface | HIGH | LOW | Backward compatible defaults |
| Complex error messages | MEDIUM | MEDIUM | Clear templates, examples |
| Integration issues | MEDIUM | LOW | Gradual rollout, feature flag |
| Test flakiness | LOW | MEDIUM | Deterministic algorithms |

---

## Migration Strategy

### Phase 1: Add DependsOn() to Module Interface

```go
// All existing modules updated:
func (m *ExistingModule) DependsOn() []string {
    return []string{} // or core.NoDependencies()
}
```text

### Phase 2: Implement DAG in Registry

- Add DependencyGraph to Registry
- Enhance Register() with validation
- Add GetExecutionOrder() method
- Maintain backward compatibility

### Phase 3: Update Runtime

```go
// Change from:
modules := r.registry.All()

// To:
modules, err := r.registry.GetExecutionOrder()
if err != nil {
    return fmt.Errorf("dependency resolution failed: %w", err)
}
```text

### Phase 4: Add Module Dependencies

- Update Parser, Generator, Builder with real dependencies
- Test full pipeline with dependencies
- Document dependency patterns

---

## Implementation Checklist

### Day 1: Foundation

- [ ] Update Module interface with DependsOn()
- [ ] Create core/dag.go with DependencyGraph
- [ ] Implement GraphNode structure
- [ ] Add helper functions
- [ ] Update all test mocks

### Day 2: Core Algorithm

- [ ] Implement Kahn's topological sort
- [ ] Add cycle detection
- [ ] Implement deterministic ordering
- [ ] Add comprehensive comments
- [ ] Initial test suite

### Day 3: Registry Integration

- [ ] Add graph field to Registry
- [ ] Enhance Register() with validation
- [ ] Implement GetExecutionOrder()
- [ ] Add GetParallelGroups()
- [ ] Registry integration tests

### Day 4: Advanced Features

- [ ] Implement ComputeLevels()
- [ ] Add ExportDOT() for visualization
- [ ] Implement caching mechanism
- [ ] Add debug methods
- [ ] Performance benchmarks

### Day 5: Runtime Integration

- [ ] Update Runtime to use GetExecutionOrder()
- [ ] Handle dependency errors
- [ ] Integration tests with modules
- [ ] Test with real pipeline
- [ ] Verify backward compatibility

### Day 6: Hardening

- [ ] Test all 18+ edge cases
- [ ] Concurrent operation tests
- [ ] Race condition testing
- [ ] Stress tests with large graphs
- [ ] Performance optimization

### Day 7: Documentation

- [ ] Complete godoc comments
- [ ] Usage examples
- [ ] Update ARCHITECTURE.md
- [ ] Migration guide
- [ ] Visual examples

---

## Conclusion

This architecture provides a robust, performant, and maintainable DAG-based dependency resolution system for GoMeta's Registry. The design prioritizes correctness and developer experience while maintaining backward compatibility and laying the foundation for future enhancements like parallel execution and plugin systems.

The use of Kahn's algorithm provides clear semantics and efficient execution, while the comprehensive error reporting and debugging features ensure a smooth developer experience. The system is designed to scale from simple linear pipelines to complex dependency graphs with hundreds of modules.

---

**Approved by:** Software Architect Agent
**Date:** October 29, 2025
**Next Steps:** Implementation by Go Backend Developer following this specification
