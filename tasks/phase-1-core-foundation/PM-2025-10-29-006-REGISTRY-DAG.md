---
title: PM 2025 10 29 006 REGISTRY DAG
type: technical-reference
description: Comprehensive documentation for pm
audience:
- developers
- architects
- ai-systems
tags:
- pm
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
  - User Story
  - Business Value
  - Priority Justification
  - Complexity Justification
  - Dependencies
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
  - User Story
  - Business Value
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Product Requirements: DAG-Based Module Dependency Resolution

**Task ID:** PM-2025-10-29-006
**Original Task:** PO-006
**Created:** October 29, 2025
**Priority:** P0 (Critical - NOW #1 PRIORITY)
**Estimated Effort:** 5-7 days (Large complexity)
**Phase:** 1 - Core Foundation

---

## Executive Summary

Implement a robust Directed Acyclic Graph (DAG) system within the existing Registry to automatically resolve module execution order based on declared dependencies. This system will enable modules to specify dependencies via a `DependsOn()` method, detect circular dependencies and missing dependencies at registration time, and provide the Runtime with a guaranteed-correct execution sequence using topological sorting. This is **the #1 critical blocker** for Phase 2 development, as Parser must execute before Generator, Generator before Builder, and Template Engine before Generator.

---

## User Story

**As a** GoMeta module developer
**I want** to declare explicit dependencies between modules
**So that** the Runtime executes modules in the correct order automatically, preventing initialization errors and ensuring data dependencies are satisfied

---

## Business Value

### Strategic Importance

The DAG system is **critical infrastructure** that transforms GoMeta from a manually-ordered pipeline to an intelligent, self-organizing system. This addresses fundamental scalability and maintainability challenges:

1. **Developer Productivity:** Eliminates manual ordering burden - developers declare "what depends on what" and the system figures out "what runs when"
2. **Error Prevention:** Catches dependency errors at registration time (fail-fast) instead of runtime failures
3. **Scalability:** Supports growing from 5 modules to 50+ modules without increasing complexity
4. **Extensibility:** Third-party plugins can declare dependencies on core modules without coordination
5. **Documentation:** Dependencies become self-documenting code instead of implicit knowledge

### User Impact

**Without DAG:**

- User registers Parser, Generator, and Builder in wrong order → Runtime fails with cryptic error "models not found in context"
- User adds custom validation module → Must determine where in sequence it fits, easy to get wrong
- Plugin developer wants to extend pipeline → Must read all code to understand ordering requirements

**With DAG:**

- User registers modules in any order → System automatically determines correct execution sequence
- User adds custom validation → Declares dependency on Parser, system places it correctly
- Plugin developer → Declares dependencies in code, system handles ordering automatically

### Business Metrics

- **Reduced Support Burden:** Eliminates entire class of "wrong order" support tickets
- **Faster Onboarding:** New developers don't need to understand execution order upfront
- **Plugin Ecosystem:** Enables third-party plugins, expanding GoMeta's reach
- **Maintenance Cost:** Changes to pipeline don't require manually adjusting order everywhere

---

## Priority Justification

**P0 (Critical - NOW #1 PRIORITY)** because:

1. **Blocks entire Phase 2:** Parser, Generator, Template Engine, Builder all require dependency ordering
2. **High Risk of Incorrect Implementation:** Complex algorithms (topological sort, cycle detection) need time to get right
3. **Foundation for Plugin System:** PO-034 (Plugin System) cannot proceed without DAG
4. **Handover Document Priority:** Explicitly listed as "NOW #1 PRIORITY" after Runtime testing completion
5. **User-Facing Impact:** Incorrect ordering causes user-facing failures, not internal bugs
6. **Phase 1 Completion Blocker:** One of only 2 remaining P0 risks preventing Phase 1 completion

**Estimated Impact:**

- **If Implemented:** Phase 2 can proceed safely, plugin ecosystem becomes viable
- **If Delayed:** Phase 2 blocked, manual ordering brittle, plugin system impossible

---

## Complexity Justification

**Large (5-7 days)** based on:

### Complexity Factors

- **Algorithm Implementation:** Topological sort is non-trivial (100-150 lines of careful code)
- **Cycle Detection:** Must correctly identify all circular dependency patterns
- **Thread Safety:** Concurrent Register and GetExecutionOrder require careful lock management
- **Edge Cases:** 18+ edge cases identified, each requiring tests
- **Integration:** Affects Registry, Runtime, and all module implementations
- **Testing:** Requires comprehensive tests (30+ test functions, multiple benchmarks)

### Day-by-Day Breakdown

- **Day 1:** Interface changes, basic graph structure (foundation)
- **Day 2:** Topological sort implementation (algorithm)
- **Day 3:** Registry integration, dependency validation (core functionality)
- **Day 4:** Parallel groups, advanced features (future-proofing)
- **Day 5:** Runtime integration, integration testing (system-wide impact)
- **Day 6:** Edge cases, thread-safety, stress testing (hardening)
- **Day 7:** Documentation, examples, polish (production-ready)

---

## Dependencies

### Required (Must be completed first)

- ✅ **PO-003:** Basic Registry Implementation - DAG extends existing Registry structure
- ✅ **PO-002:** Basic Context Implementation - Modules access Context during execution
- ✅ **PO-001:** Core Module Interface - Interface will be extended with DependsOn() method
- ✅ **PM-2025-10-29-002:** Runtime Testing - Ensures Runtime can leverage dependency-ordered execution

### Blocks (Cannot start until this is complete)

- ❌ **PO-007:** Circular Dependency Detection - Builds on DAG error detection
- ❌ **All Phase 2 modules:** Parser, Generator, Template Engine, Builder require dependency ordering
- ❌ **PO-011:** Pipeline Stages - Pipeline execution depends on correct module ordering
- ❌ **PO-034:** Plugin System - Plugins will declare dependencies on core modules
- ❌ **Future parallel execution:** DAG levels enable concurrent execution of independent modules

---

## Functional Requirements

### 1. Module Interface Extension

**Current Interface:**

```go
type Module interface {
    Name() string
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```text

**Enhanced Interface:**

```go
type Module interface {
    Name() string
    DependsOn() []string  // NEW: Return names of dependencies
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```text

**Requirements:**

- DependsOn() returns slice of module names this module depends on
- Return empty slice `[]string{}` (not nil) for modules with no dependencies
- Dependencies are module names as returned by Name() method
- Dependencies are static (declared in code, not computed dynamically)

**Example Usage:**

```go
// Module with no dependencies
func (m *ParserModule) DependsOn() []string {
    return []string{}
}

// Module with dependencies
func (m *GeneratorModule) DependsOn() []string {
    return []string{"parser", "template"}
}

// Helper for clarity
func (m *ParserModule) DependsOn() []string {
    return core.NoDependencies()
}
```text

**Migration Path:**
All existing modules must be updated to implement DependsOn() returning `[]string{}`.

---

### 2. Dependency Graph Structure

**Internal Representation:**

```go
type DependencyGraph struct {
    nodes map[string]*GraphNode
    edges map[string][]string  // adjacency list: node -> dependencies
    mu    sync.RWMutex
}

type GraphNode struct {
    Name      string
    Module    Module
    DependsOn []string
}
```text

**Design Rationale:**

- **Adjacency list** (not matrix) for memory efficiency: O(V + E) vs O(V²)
- **Map-based** for O(1) lookup by module name
- **RWMutex** for concurrent read access (GetExecutionOrder) and serialized writes (Register)

**Graph Properties:**

- **Directed:** Edge A→B means "A depends on B" (B must run before A)
- **Acyclic:** Cycles are errors, not supported
- **Node identity:** Module name (unique, enforced by Registry)

---

### 3. Topological Sort Algorithm

**Method:** `TopologicalSort() ([]string, error)`

**Algorithm Choice:** Kahn's Algorithm (BFS-based)

**Rationale:**

- Easier to understand than DFS-based approach
- Naturally detects cycles (result length < node count)
- Produces level-order traversal (useful for parallel execution)
- Well-established, proven correct

**Algorithm Steps:**

```text
1. Compute in-degree for each node (count incoming edges)
2. Initialize queue with all zero in-degree nodes (no dependencies)
3. While queue not empty:
   a. Dequeue node, add to result
   b. For each neighbor depending on this node:
      - Decrement neighbor's in-degree
      - If in-degree reaches zero, enqueue neighbor
4. If result length < node count:
   - Cycle detected, return error
5. Otherwise, return result (valid topological order)
```text

**Complexity:** O(V + E) where V = modules, E = dependencies

**Determinism:** When multiple nodes have same in-degree, sort by name to ensure consistent ordering.

**Example:**

```text
Graph: A→B→C, A→D, B→D, C→E, D→E

In-degrees: A=0, B=1, C=1, D=2, E=3

Execution:
  Start: Queue=[A] (A has in-degree 0)
  Step 1: Dequeue A, result=[A], decrement B and D, Queue=[B,C]
  Step 2: Dequeue B, result=[A,B], decrement D, Queue=[C]
  Step 3: Dequeue C, result=[A,B,C], decrement E, Queue=[D]
  Step 4: Dequeue D, result=[A,B,C,D], decrement E, Queue=[E]
  Step 5: Dequeue E, result=[A,B,C,D,E], Queue=[]

Final order: A, B, C, D, E (one valid topological order)
```text

---

### 4. Dependency Validation

**Validation Checks (performed during Register):**

| Check | Detection | Error Message |
|-------|-----------|---------------|
| Missing dependency | Declared dependency not registered | `"module '%s' depends on missing module '%s'"` |
| Self-reference | Module depends on itself | `"module '%s' cannot depend on itself"` |
| Circular dependency | Cycle in dependency graph | `"circular dependency detected: cannot resolve execution order"` |
| Duplicate registration | Module name already exists | `"module already registered: %s"` (existing) |

**Timing:**

- **Missing dependency, self-reference:** Detected during `Register()` call before module is added
- **Circular dependency:** Detected during `GetExecutionOrder()` call (TopologicalSort)

**Error Handling:**

- Registration failure leaves Registry in consistent state (no partial updates)
- Failed module is NOT added to Registry or graph
- Error messages include actionable information (module names, suggestions)

---

### 5. Registry Integration

**Enhanced Registry:**

```go
type Registry struct {
    mu      sync.RWMutex
    modules map[string]Module
    order   []string
    graph   *DependencyGraph  // NEW
}
```text

**Modified Methods:**

```go
// Register: Add dependency validation
func (r *Registry) Register(module Module) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    name := module.Name()

    // Existing: Check duplicate
    if _, exists := r.modules[name]; exists {
        return fmt.Errorf("module already registered: %s", name)
    }

    // NEW: Validate dependencies
    deps := module.DependsOn()
    for _, dep := range deps {
        // Check for self-reference
        if dep == name {
            return fmt.Errorf("module '%s' cannot depend on itself", name)
        }
        // Check for missing dependency
        if _, exists := r.modules[dep]; !exists {
            return fmt.Errorf("module '%s' depends on missing module '%s'", name, dep)
        }
    }

    // Add to Registry and graph
    r.modules[name] = module
    r.order = append(r.order, name)
    r.graph.AddNode(name, module, deps)

    return nil
}
```text

**New Methods:**

```go
// GetExecutionOrder: Return modules in topologically sorted order
func (r *Registry) GetExecutionOrder() ([]Module, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    // Perform topological sort
    order, err := r.graph.TopologicalSort()
    if err != nil {
        return nil, err
    }

    // Convert names to modules
    modules := make([]Module, len(order))
    for i, name := range order {
        modules[i] = r.modules[name]
    }

    return modules, nil
}

// GetParallelGroups: Return modules grouped by dependency level
func (r *Registry) GetParallelGroups() ([][]Module, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    levels := r.graph.ComputeLevels()
    groups := make([][]Module, len(levels))

    for levelNum, names := range levels {
        group := make([]Module, len(names))
        for i, name := range names {
            group[i] = r.modules[name]
        }
        groups[levelNum] = group
    }

    return groups, nil
}
```text

**Unchanged Methods:**

```go
// Get: Retrieval unchanged
func (r *Registry) Get(name string) (Module, bool)

// All: Returns modules in registration order (unchanged for backward compatibility)
func (r *Registry) All() []Module
```text

---

### 6. Execution Order Resolution

**Usage by Runtime:**

```go
// OLD: Execute in registration order
func (r *Runtime) Run() error {
    modules := r.registry.All()
    for _, module := range modules {
        if err := module.Process(r.context); err != nil {
            return err
        }
    }
    return nil
}

// NEW: Execute in dependency order
func (r *Runtime) Run() error {
    modules, err := r.registry.GetExecutionOrder()
    if err != nil {
        return fmt.Errorf("failed to resolve dependencies: %w", err)
    }

    for _, module := range modules {
        if err := module.Process(r.context); err != nil {
            return fmt.Errorf("module %s failed: %w", module.Name(), err)
        }
    }
    return nil
}
```text

**Guarantees:**

- ✅ All dependencies run before dependents
- ✅ Deterministic order (same modules → same order)
- ✅ Error on circular dependencies (fail-fast)
- ❌ No specific order within same level (could be randomized)

---

### 7. Parallel Execution Groups (Future)

**Method:** `GetParallelGroups() ([][]Module, error)`

**Algorithm:** Iterative level computation

```text
Level 0: Modules with no dependencies
Level 1: Modules depending only on Level 0
Level 2: Modules depending on Level 0 or 1
...
```text

**Output:** Slice of slices where each inner slice contains modules that can run in parallel.

**Example:**

```text
Dependencies:
  Parser → (none)
  Template → Parser
  Validator → Parser
  Generator → Template, Validator
  Builder → Generator

Levels:
  Level 0: [Parser]
  Level 1: [Template, Validator]  ← Can run in parallel
  Level 2: [Generator]
  Level 3: [Builder]
```text

**Usage:** Not used by Runtime in v1.0, but available for future optimization.

---

## Non-Functional Requirements

### Performance Targets

| Operation | Target | Measurement |
|-----------|--------|-------------|
| TopologicalSort (10 modules) | <10 μs | BenchmarkTopologicalSort10Nodes |
| TopologicalSort (100 modules) | <1 ms | BenchmarkTopologicalSort100Nodes |
| Register with validation | <500 ns overhead | BenchmarkRegisterWithDependencyValidation |
| GetExecutionOrder | <1 ms | BenchmarkGetExecutionOrder |
| Memory overhead | <10 KB for 20 modules | Memory profiling |

### Thread Safety Requirements

| Requirement | Verification |
|-------------|-------------|
| Zero race conditions | `go test -race` passes with zero warnings |
| Concurrent Register | Support 100+ concurrent Register() calls |
| Concurrent GetExecutionOrder | Support 1000+ concurrent GetExecutionOrder() calls |
| Lock strategy | RWMutex: read lock for GetExecutionOrder, write lock for Register |

### Reliability Targets

| Metric | Target | Test Method |
|--------|--------|-------------|
| Circular dependency detection | 100% (no false negatives) | Test all cycle patterns |
| Missing dependency detection | 100% | Test all missing dependency scenarios |
| False positive rate | 0% | Verify valid DAGs accepted |
| Deterministic ordering | 100% | Run 1000 times, verify same result |
| Error recovery | 100% | Verify failed registration doesn't corrupt state |

---

## Acceptance Criteria

### Core Functionality (AC1-AC10)

- [ ] **AC1:** Module interface includes `DependsOn() []string` method
- [ ] **AC2:** All existing modules implement DependsOn() returning empty slice
- [ ] **AC3:** DependencyGraph struct exists with AddNode, TopologicalSort, ComputeLevels
- [ ] **AC4:** Registry.Register() validates all declared dependencies exist
- [ ] **AC5:** Register() returns descriptive error for missing dependencies
- [ ] **AC6:** Registry.GetExecutionOrder() returns topologically sorted modules
- [ ] **AC7:** Simple linear dependencies ordered correctly (A→B→C produces A, B, C)
- [ ] **AC8:** Diamond dependencies ordered correctly (A→B,C; B→D; C→D is valid)
- [ ] **AC9:** Independent modules handled correctly (A, B with no deps)
- [ ] **AC10:** Circular dependencies detected (A→B→A)

### Error Detection (AC11-AC14)

- [ ] **AC11:** Complex cycles detected (A→B→C→A)
- [ ] **AC12:** Self-referencing modules rejected (A→A)
- [ ] **AC13:** GetExecutionOrder() is deterministic (repeated calls same result)
- [ ] **AC14:** ComputeLevels() groups by dependency depth

### Non-Functional (AC15-AC20)

- [ ] **AC15:** Thread-safe (concurrent Register and GetExecutionOrder)
- [ ] **AC16:** Performance: TopologicalSort <1ms for 100 modules
- [ ] **AC17:** All tests pass with `go test -race` (zero races)
- [ ] **AC18:** Unit test coverage ≥85% on dag.go
- [ ] **AC19:** Integration test with Runtime executing in correct order
- [ ] **AC20:** Benchmarks establish performance baselines

### Quality (AC21-AC25)

- [ ] **AC21:** Documentation includes dependency declaration examples
- [ ] **AC22:** Zero regressions in existing Registry functionality
- [ ] **AC23:** Error messages are actionable (module names, suggestions)
- [ ] **AC24:** GetExecutionOrder() returns error (not panic) for cycles
- [ ] **AC25:** Empty Registry returns empty execution order without error

---

## Success Metrics

### Quantitative Metrics

1. **Test Coverage:** 85% minimum on dag.go (target: 90%+)
2. **Test Coverage:** Maintain 100% on registry.go
3. **Overall Coverage:** Maintain or improve 92.6% on core package
4. **Race Conditions:** Zero detected with `go test -race`
5. **Performance:** TopologicalSort <1ms for 100 nodes
6. **Performance:** Register overhead <50ns
7. **Concurrency:** 100+ concurrent Register calls succeed
8. **Reliability:** 100% circular dependency detection rate
9. **Reliability:** 100% missing dependency detection rate
10. **Test Execution:** Complete suite <2 seconds
11. **Code Quality:** Review score ≥9.5/10.0
12. **Determinism:** Same order 1000 consecutive times
13. **Integration:** Zero existing Registry test failures
14. **Edge Cases:** All 18+ edge cases have tests

### Qualitative Metrics

1. Code is clean, readable, and follows Go idioms
2. Algorithm is well-commented with step-by-step explanation
3. Error messages are clear and actionable
4. Documentation includes visual examples (ASCII art graphs)
5. Test names clearly describe scenarios being tested

---

## Edge Cases to Handle

| # | Scenario | Expected Behavior |
|---|----------|------------------|
| 1 | Empty dependency list `[]string{}` | Module treated as Level 0 (no dependencies) |
| 2 | Single module, no deps | Execution order contains one module |
| 3 | Multiple independent modules | All in Level 0, any order within level acceptable |
| 4 | Long chain (A→B→C→D→E) | Order is exactly A, B, C, D, E |
| 5 | Diamond (A→B,C; B→D; C→D) | D runs after both B and C |
| 6 | Wide tree (A→B,C,D,E,F) | B-F all in Level 1, any order among them |
| 7 | Simple cycle (A→B→A) | Error during TopologicalSort |
| 8 | Complex cycle (A→B→C→D→B) | Error during TopologicalSort |
| 9 | Self-reference (A→A) | Error during Register validation |
| 10 | Missing dependency (A→B, B not registered) | Error during Register validation |
| 11 | Forward reference (A→B, B registered after A) | Error during A's registration |
| 12 | Empty Registry | GetExecutionOrder() returns empty slice |
| 13 | Only independent modules | Order is registration order or sorted by name |
| 14 | Concurrent Register and GetExecutionOrder | Both complete correctly |
| 15 | Register fails (missing dep) | Failed module not added, graph unchanged |
| 16 | Duplicate dependency (['parser', 'parser']) | Deduplicated internally, treated as single |
| 17 | Special characters in module name | Treated as opaque string |
| 18 | Large graph (100 modules, 300 deps) | Completes in <1ms |

---

## Scope Definition

### IN SCOPE (Must be implemented)

- ✅ Extend Module interface with DependsOn() method
- ✅ Implement DependencyGraph struct with graph algorithms
- ✅ Enhance Registry.Register() with dependency validation
- ✅ Implement Registry.GetExecutionOrder() using topological sort
- ✅ Implement Registry.GetParallelGroups() for future parallel execution
- ✅ Detect missing dependencies at registration time
- ✅ Detect circular dependencies during topological sort
- ✅ Detect self-referencing modules during registration
- ✅ Provide clear, actionable error messages
- ✅ Update all existing modules to implement DependsOn()
- ✅ Create core/dag.go with graph data structures
- ✅ Create core/dag_test.go with comprehensive tests
- ✅ Update core/registry_test.go with DAG integration tests
- ✅ Update Runtime to use GetExecutionOrder()
- ✅ Performance benchmarks for various graph sizes
- ✅ Documentation of dependency declaration pattern
- ✅ Maintain thread-safety with concurrent operations
- ✅ Maintain 100% backward compatibility with Registry API

### OUT OF SCOPE (Deferred to future)

- ❌ Parallel execution of independent modules (use GetParallelGroups, but Runtime doesn't execute in parallel)
- ❌ Dynamic dependency resolution at runtime
- ❌ Optional dependencies (soft dependencies)
- ❌ Conditional dependencies (if-then logic)
- ❌ Dependency versioning
- ❌ Dependency injection (auto-wiring)
- ❌ Graph visualization (export to DOT format)
- ❌ Caching of topological sort results
- ❌ Priority-based execution order
- ❌ Wildcard dependencies
- ❌ Event-based dependency waiting
- ❌ Forward references (depend on not-yet-registered modules)

---

## Testing Requirements

### Unit Tests - DAG (core/dag_test.go)

**Required Test Functions:**

1. `TestDependencyGraphAddNode` - Verify node registration
2. `TestDependencyGraphTopologicalSortSimpleLinear` - A→B→C produces A, B, C
3. `TestDependencyGraphTopologicalSortDiamond` - A→B,C; B→D; C→D
4. `TestDependencyGraphTopologicalSortIndependent` - Multiple independent modules
5. `TestDependencyGraphTopologicalSortComplexDAG` - Large graph (20+ nodes)
6. `TestDependencyGraphCircularDependencySimple` - A→B→A detected
7. `TestDependencyGraphCircularDependencyComplex` - A→B→C→A detected
8. `TestDependencyGraphSelfReference` - A→A detected
9. `TestDependencyGraphEmptyGraph` - Zero nodes returns empty order
10. `TestDependencyGraphSingleNode` - One node returns one-element order
11. `TestDependencyGraphComputeLevels` - Verify correct level assignment
12. `TestDependencyGraphComputeLevelsDiamond` - Diamond produces 3 levels
13. `TestDependencyGraphDeterministicOrdering` - Same graph 1000 times
14. `TestDependencyGraphDuplicateDependency` - ['parser', 'parser'] handled
15. `TestDependencyGraphLargeScale` - 100 nodes with 200 dependencies

**Coverage:** 85% minimum, 90% target
**Execution Time:** <500ms

### Unit Tests - Registry Integration (core/registry_test.go)

**Required Test Functions:**

1. `TestRegistryRegisterWithDependencies` - Simple A→B registration
2. `TestRegistryRegisterMissingDependency` - Error when dependency missing
3. `TestRegistryRegisterSelfReference` - Error for self-reference
4. `TestRegistryGetExecutionOrderSimple` - Correct order for A→B→C
5. `TestRegistryGetExecutionOrderDiamond` - Correct order for diamond
6. `TestRegistryGetExecutionOrderIndependent` - Multiple independent modules
7. `TestRegistryGetExecutionOrderCircular` - Circular dependency detected
8. `TestRegistryGetExecutionOrderEmpty` - Empty registry returns empty order
9. `TestRegistryGetParallelGroups` - Correct level grouping
10. `TestRegistryConcurrentRegisterWithDeps` - 100 goroutines concurrent
11. `TestRegistryConcurrentGetExecutionOrder` - 1000 goroutines concurrent
12. `TestRegistryBackwardCompatibility` - Get() and All() unchanged
13. `TestRegistryRollbackOnFailure` - Failed registration doesn't corrupt

**Coverage:** Maintain 100% on registry.go
**Execution Time:** <1 second

### Integration Tests

**Required Test Functions:**

1. `TestRuntimeWithDependencies` - Runtime executes in correct order
2. `TestModuleDependencyViolation` - Runtime reports circular dependency error
3. `TestComplexPipeline` - Parser→Template→Generator→Builder pipeline

**Execution Time:** <1 second

### Benchmarks

**Required Benchmarks:**

1. `BenchmarkTopologicalSort10Nodes` - 10 modules, 15 dependencies
2. `BenchmarkTopologicalSort50Nodes` - 50 modules, 100 dependencies
3. `BenchmarkTopologicalSort100Nodes` - 100 modules, 200 dependencies
4. `BenchmarkRegisterWithDependencyValidation` - Register() overhead
5. `BenchmarkGetExecutionOrder` - GetExecutionOrder() latency
6. `BenchmarkComputeLevels` - Parallel group computation

**Baseline Targets:**

- TopologicalSort (10 nodes): <10 μs/op
- TopologicalSort (100 nodes): <1000 μs/op
- Register with validation: <500 ns/op
- GetExecutionOrder: <1000 μs/op

---

## Implementation Plan

### Day 1: Module Interface and Basic Graph Structure

**Focus:** Foundation and interface changes

**Tasks:**

1. Update `core/module.go` to add `DependsOn() []string` method
2. Add helper: `func NoDependencies() []string { return []string{} }`
3. Update all mock modules in tests to implement DependsOn()
4. Create `core/dag.go` file
5. Define DependencyGraph struct with nodes, edges, mutex
6. Define GraphNode struct with Name, Module, DependsOn
7. Implement `NewDependencyGraph()` constructor
8. Implement `AddNode(name, module, deps)` method
9. Add comprehensive documentation

**Deliverables:**

- Updated `core/module.go`
- New `core/dag.go` (~100 lines)
- Updated test mock modules

**Success Criteria:**

- Code compiles without errors
- All existing tests still pass
- New DependencyGraph structure in place

---

### Day 2: Topological Sort Implementation

**Focus:** Core algorithm

**Tasks:**

1. Implement `TopologicalSort()` using Kahn's algorithm
2. Add detailed step-by-step comments
3. Implement in-degree computation
4. Implement queue-based processing
5. Add deterministic ordering (sort by name for same in-degree)
6. Implement cycle detection (result length < node count)
7. Return error with context if cycle detected
8. Add unit tests for TopologicalSort with various shapes

**Deliverables:**

- `TopologicalSort()` method in dag.go (~80 lines)
- Initial `core/dag_test.go` with 5-7 test functions

**Success Criteria:**

- TopologicalSort correctly orders simple DAGs
- Cycle detection works for A→B→A
- Tests pass with deterministic ordering

---

### Day 3: Registry Integration and Dependency Validation

**Focus:** Integration with existing Registry

**Tasks:**

1. Add `graph *DependencyGraph` field to Registry struct
2. Initialize graph in `NewRegistry()`
3. Update `Register()` to validate dependencies
4. Check for missing dependencies
5. Check for self-references
6. Add module to graph after validation
7. Implement `GetExecutionOrder()` method
8. Call `graph.TopologicalSort()` and convert to modules
9. Handle errors gracefully
10. Add registry integration tests

**Deliverables:**

- Updated `core/registry.go`
- Added tests to `core/registry_test.go`
- `GetExecutionOrder()` method functional

**Success Criteria:**

- Register() validates dependencies correctly
- GetExecutionOrder() returns correct order
- Missing dependency errors are clear

---

### Day 4: Parallel Groups and Advanced Features

**Focus:** Future-proofing

**Tasks:**

1. Implement `ComputeLevels()` in DependencyGraph
2. Use iterative algorithm for level assignment
3. Implement `GetParallelGroups()` in Registry
4. Convert level names to module slices
5. Add tests for ComputeLevels with various shapes
6. Add tests for GetParallelGroups
7. Document parallel execution capability
8. Benchmark topological sort with various sizes

**Deliverables:**

- `ComputeLevels()` and `GetParallelGroups()` implemented
- Benchmarks in `dag_test.go`
- Documentation of parallel design

**Success Criteria:**

- ComputeLevels correctly assigns levels
- Benchmarks show <1ms for 100 nodes
- Documentation clear on future use

---

### Day 5: Runtime Integration and Integration Testing

**Focus:** System-wide integration

**Tasks:**

1. Update `Runtime.Run()` to call `GetExecutionOrder()`
2. Handle errors from `GetExecutionOrder()`
3. Update `Runtime.Init()` similarly
4. Update `Runtime.Shutdown()` to reverse order
5. Add integration tests with Runtime
6. Test circular dependency in full pipeline
7. Test missing dependency in full pipeline
8. Update `runtime_test.go` with dependency tests
9. Verify all existing Runtime tests pass

**Deliverables:**

- Updated `core/runtime.go`
- Updated `core/runtime_test.go`
- Integration tests in place

**Success Criteria:**

- Runtime executes modules in correct order
- Circular dependency errors reported clearly
- All existing tests pass

---

### Day 6: Edge Case Testing and Thread-Safety

**Focus:** Hardening

**Tasks:**

1. Add tests for all 18 edge cases
2. Add concurrent Register tests with dependencies
3. Add concurrent GetExecutionOrder tests
4. Run `go test -race` extensively
5. Fix any race conditions found
6. Add stress tests (large graphs, many concurrent ops)
7. Test determinism (1000 repetitions)
8. Test registration rollback on failure
9. Verify zero regressions

**Deliverables:**

- Comprehensive edge case tests
- Zero race conditions
- Stress test results

**Success Criteria:**

- All edge cases covered
- `go test -race` passes
- Determinism verified

---

### Day 7: Documentation, Examples, and Polish

**Focus:** Production-ready

**Tasks:**

1. Add godoc comments to all public methods in dag.go
2. Add usage examples in module.go
3. Update `ARCHITECTURE.md` with DAG section
4. Update `MODULES.md` with dependency pattern
5. Create example modules (linear, diamond, wide)
6. Document error messages and diagnosis
7. Add complexity analysis to TopologicalSort docs
8. Run full test suite, verify all metrics met
9. Generate coverage report (>85%)
10. Prepare code for review

**Deliverables:**

- Complete documentation
- Usage examples
- Coverage report >85%
- Code ready for review

**Success Criteria:**

- All success metrics met
- Documentation comprehensive
- Examples clear and practical

---

## Questions for Architecture

These questions require architectural decisions before implementation:

1. **Q1: Algorithm Choice**
   Should we use Kahn's algorithm (BFS-based) or DFS-based topological sort? Kahn's is easier to understand, but DFS can provide more cycle information.
   **Impact:** Algorithm complexity, error reporting quality, maintainability

2. **Q2: Dependency Type**
   Should `DependsOn()` return `[]string` or `[]ModuleName` (custom type)? Custom type provides type safety but adds complexity.
   **Impact:** Type safety, API simplicity, refactoring support

3. **Q3: Caching Strategy**
   Should `GetExecutionOrder()` cache the topological sort result, or recompute each call? Caching improves performance but adds invalidation complexity.
   **Impact:** Performance vs complexity tradeoff

4. **Q4: Registration Order**
   How should we handle modules registered out of dependency order? Current design requires dependencies first (no forward references). Acceptable?
   **Impact:** User experience, implementation complexity

5. **Q5: Dynamic Dependencies**
   Should modules be able to modify dependencies after registration? Current design assumes static dependencies.
   **Impact:** Flexibility vs simplicity, graph invalidation

6. **Q6: Deterministic Levels**
   Should `ComputeLevels()` sort modules within each level by name for determinism, or leave arbitrary?
   **Impact:** Testing predictability, debugging ease

7. **Q7: Visualization**
   Should we provide graph visualization (e.g., `ExportDOT()` for GraphViz)? Useful for debugging complex pipelines.
   **Impact:** Feature scope, debugging support

8. **Q8: Error Verbosity**
   How verbose should circular dependency errors be? Include full cycle path (A→B→C→A) or just indicate cycle exists?
   **Impact:** Error message size, debugging ease

9. **Q9: Unused Module Detection**
   Should we track and report unused modules (registered but not depended on)? Could identify dead code.
   **Impact:** Feature scope, user feedback

10. **Q10: Multi-Error Handling**
    Should `Register()` return multi-error if multiple dependencies missing, or fail fast on first?
    **Impact:** User feedback quality, error handling complexity

11. **Q11: Graph Validation**
    Should we add `ValidateGraph()` method that checks integrity without registration? Useful for testing.
    **Impact:** API surface, testability

12. **Q12: Duplicate Dependencies**
    What if `DependsOn()` returns duplicates (e.g., `['parser', 'parser']`)? Deduplicate silently or error?
    **Impact:** Error handling, user experience

13. **Q13: Optional Dependencies**
    Should we support optional dependencies (soft dependencies)? If so, how declared?
    **Impact:** Feature scope, complexity, use cases

14. **Q14: Method vs Function**
    Should `GetExecutionOrder()` be a Registry method or standalone function? Method is more OOP, function more testable.
    **Impact:** API design philosophy

15. **Q15: Telemetry**
    Should we add telemetry (graph size, sort duration, levels) for monitoring?
    **Impact:** Observability vs overhead

---

## Architectural Considerations

### Design Tradeoffs

**Kahn's Algorithm vs DFS:**

- ✅ **Chosen:** Kahn's (BFS-based)
- **Rationale:** Produces level-order traversal naturally, easier to implement parallel execution later
- **Tradeoff:** DFS can provide more detailed cycle information (full path)

**Adjacency List vs Matrix:**

- ✅ **Chosen:** Adjacency list (map[string][]string)
- **Rationale:** Memory efficient O(V + E), common case is sparse graph
- **Tradeoff:** Matrix would be O(V²) memory but O(1) edge lookup

**Deterministic Ordering:**

- ✅ **Chosen:** Sort by name when in-degree equal
- **Rationale:** Aids debugging, testing, reproducibility
- **Tradeoff:** Slight performance cost (sorting), arbitrary order might be faster

**No Caching:**

- ✅ **Chosen:** Recompute topological sort each call
- **Rationale:** Simplifies invalidation, performance cost negligible (<1ms)
- **Tradeoff:** Could cache for better performance if sort becomes bottleneck

**Fail-Fast Validation:**

- ✅ **Chosen:** Detect missing dependencies at registration time
- **Rationale:** Earlier feedback, simpler for users
- **Tradeoff:** Modules must be registered in dependency order

**Read-Write Lock:**

- ✅ **Chosen:** RWMutex in DependencyGraph
- **Rationale:** Allows concurrent GetExecutionOrder (reads) while serializing Register (writes)
- **Tradeoff:** Slightly more complex than Mutex, assumes read-heavy workload

**No Forward References:**

- ✅ **Chosen:** Dependency must exist before dependent registers
- **Rationale:** Simpler implementation, avoids two-pass registration
- **Tradeoff:** Registration order matters, less flexible

**Static Dependencies:**

- ✅ **Chosen:** `DependsOn()` called once during registration, result cached
- **Rationale:** Simpler, dependencies unlikely to change at runtime
- **Tradeoff:** No support for dynamic dependency modification

---

## Risk Assessment

### High-Impact Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| Complex graphs exceed 1ms target | MEDIUM - Slower startup | LOW - Expected <20 modules | Benchmark 100-node graphs, optimize if needed, document limits |
| Race conditions in concurrent access | HIGH - Data corruption | MEDIUM - Complex concurrency | Comprehensive -race testing, careful RWMutex usage, stress tests |
| False positive cycle detection | HIGH - Blocks valid configs | LOW - Kahn's well-tested | Extensive unit tests, verify against manual sorts |
| Missing dependency false negative | CRITICAL - Runtime failures | LOW - Simple validation | Comprehensive tests for all scenarios, code review |
| DependsOn() implementation errors | MEDIUM - Wrong order | MEDIUM - Human error | Clear docs, examples, validation errors, integration tests |
| Backward compatibility broken | HIGH - Existing code breaks | LOW - All() unchanged | Regression tests, maintain All() behavior, migration docs |
| Performance regression | MEDIUM - Slower registration | LOW - Validation is O(D) | Benchmark before/after, ensure <50ns overhead |
| Insufficient error context | MEDIUM - Hard to debug | MEDIUM - Error design | Include names, suggestions in errors, test messages |

---

## Reference Implementation Quality

**Follow Quality Standards From:**

- **PM-2025-10-29-002:** Runtime testing (100% coverage, 10.0/10.0 review)
- **PM-2025-10-29-001:** Registry testing (100% coverage, perfect benchmarks)
- **PM-2025-10-29-005:** Event Pub/Sub (comprehensive specs, clear examples)

**Style References:**

- `registry.go` - Code structure, error handling
- `registry_test.go` - Testing patterns (mocks, table-driven, concurrency)
- `transaction_test.go` - Concurrent operation patterns

**Quality Checklist:**

- [ ] 90%+ test coverage on dag.go
- [ ] 100% coverage on registry.go maintained
- [ ] Zero race conditions
- [ ] Performance benchmarks with baselines
- [ ] Concurrent operation tests (100-1000 goroutines)
- [ ] Mock modules with configurable dependencies
- [ ] Table-driven tests for graph topologies
- [ ] Helper functions reduce duplication
- [ ] Clear, descriptive test names
- [ ] Visual graph representations in test comments

---

## Migration Path

### Existing Modules

**Change Required:**
Add empty DependsOn() method to all existing modules:

```go
func (m *ExistingModule) DependsOn() []string {
    return []string{}
    // Or: return core.NoDependencies()
}
```text

**Effort:** ~5 minutes per module, ~30 minutes total for existing codebase

### New Modules

**Pattern:**
Declare dependencies explicitly:

```go
func (m *GeneratorModule) DependsOn() []string {
    return []string{"parser", "template"}
}
```text

### Runtime

**Change:** Automatic after upgrade, no user action needed

Runtime will use `GetExecutionOrder()` instead of `All()`. Existing Runtime users see no API changes.

### Testing

**Existing Tests:** Continue to work unchanged

**New Tests:** Should use modules with dependencies to verify ordering

### Rollback

If needed, can rollback by reverting Runtime to use `All()` instead of `GetExecutionOrder()`. Registry changes are backward compatible.

---

## Future Enhancements

**Parallel Execution:**
Use `GetParallelGroups()` to execute all modules in same level concurrently. Requires goroutine coordination and error aggregation.

**Optional Dependencies:**
Add `DependsOnOptional() []string` method for soft dependencies that don't fail if missing. Useful for plugin systems.

**Dependency Visualization:**
Export graph to DOT format for GraphViz rendering. Helps visualize complex pipelines.

**Conditional Dependencies:**
Support dependencies that apply only under certain conditions (e.g., if config flag set). Requires richer dependency model.

**Dependency Constraints:**
Add version constraints, feature flags affecting dependencies. Useful for plugin compatibility.

**Dynamic Resolution:**
Allow modules to modify dependencies at runtime. Requires graph rebuilding and revalidation.

**Dependency Injection:**
Auto-wire dependencies instead of Context lookup. Requires reflection or code generation.

**Telemetry:**
Track graph metrics (size, depth, sort duration) for monitoring and performance analysis.

**Incremental Sort:**
Update sort result incrementally when modules added. Optimization for large, slowly-changing graphs.

**Conflict Resolution:**
Detect and resolve conflicting dependency requirements. Advanced plugin system feature.

---

## Documentation Requirements

### Code Documentation

- Godoc comments on Module interface explaining DependsOn()
- Godoc comments on DependencyGraph explaining algorithms
- Godoc comments on Registry methods explaining behavior
- Usage examples in godoc (Example functions)
- Complexity analysis in TopologicalSort documentation

### External Documentation

- Update `ARCHITECTURE.md` with DAG system section
- Update `MODULES.md` with dependency declaration pattern
- Update `README.md` with dependency example
- Document all error messages and how to diagnose
- Visual examples of common dependency patterns

### Example Code

Provide at least three examples:

1. Simple linear pipeline (Parser→Generator→Builder)
2. Diamond dependency pattern
3. Wide dependency tree (one module, many dependents)

---

## Stakeholder Sign-Off

This specification requires approval from:

- [ ] **Software Architect** - 15 technical questions answered
- [ ] **Go Backend Developer** - Implementation approach reviewed
- [ ] **Product Owner** - Business value and scope validated

---

## Next Steps

1. **Architecture Review:** Software architect answers 15 technical questions (Day 1)
2. **Implementation:** Go backend developer implements DAG following this spec (Days 1-7)
3. **Testing:** Comprehensive test suite with 85%+ coverage (Days 2-6)
4. **Code Review:** Senior code reviewer validates quality (target: 9.5/10.0) (Day 7)
5. **Integration:** Update Runtime and all modules to use DAG (Day 5)
6. **Documentation:** Complete godoc and architecture docs (Day 7)
7. **Merge:** Integrate into main branch after review approval (Day 7)

---

**Prepared by:** Product Manager Agent
**Date:** October 29, 2025
**Status:** READY FOR ARCHITECTURE REVIEW
**Next Agent:** SOFTWARE ARCHITECT
**Estimated Duration:** 5-7 days
**Blocks:** Entire Phase 2 development

---

**Priority Reminder:** This is NOW #1 PRIORITY task for Phase 1 completion.
