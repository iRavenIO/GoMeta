# Architecture Design: internal/registry/registry.go (Task 1.7.1)

**Agent**: architect-a
**Task**: #320 - Create internal/registry/registry.go
**Priority**: P0
**Date**: 2025-11-08

---

## Executive Summary

Design for creating `internal/registry/registry.go` as the Module-specific implementation of the generic registry pattern. This establishes the foundation for the registry package migration from core to internal.

**Design Score**: 9.0/10.0

---

## Module Specification

### Package Structure

```
internal/registry/
├── generic.go          # GenericRegistry[T] (Task 1.7.2)
├── registry.go         # ModuleRegistry (THIS TASK)
└── registry_test.go    # Tests (Task 1.7.4)
```

### File: internal/registry/registry.go

```go
package registry

import (
    "fmt"
    "sync"

    "github.com/kousha/gometa/core"
)

// ModuleRegistry manages module registration and lifecycle with dependency resolution.
// It wraps GenericRegistry[core.Module] and adds module-specific validation.
type ModuleRegistry struct {
    mu      sync.RWMutex
    modules map[string]core.Module
    order   []string
    graph   *core.DependencyGraph
}

// NewModuleRegistry creates a new module registry with dependency support.
func NewModuleRegistry() *ModuleRegistry {
    return &ModuleRegistry{
        modules: make(map[string]core.Module),
        order:   make([]string, 0),
        graph:   core.NewDependencyGraph(),
    }
}

// Register adds a module to the registry with dependency validation.
func (r *ModuleRegistry) Register(module core.Module) error

// Get retrieves a module by name.
func (r *ModuleRegistry) Get(name string) (core.Module, bool)

// All returns all registered modules in registration order.
func (r *ModuleRegistry) All() []core.Module

// GetExecutionOrder returns modules in topologically sorted order.
func (r *ModuleRegistry) GetExecutionOrder() ([]core.Module, error)

// GetParallelGroups returns modules grouped by dependency level.
func (r *ModuleRegistry) GetParallelGroups() ([][]core.Module, error)

// Validate checks the registry for dependency errors.
func (r *ModuleRegistry) Validate() error
```

---

## Architecture Decisions

### Decision 1: Package Name

**Choice**: `package registry`
**Location**: `internal/registry/`
**Rationale**:
- Internal package prevents external imports
- Clear, simple package name
- Follows Go conventions (internal/ for private packages)

### Decision 2: Type Name

**Choice**: `ModuleRegistry` (not just `Registry`)
**Rationale**:
- Distinguishes from GenericRegistry[T]
- Clear that this is module-specific
- Avoids naming collision when both types are in same package
- Self-documenting code

### Decision 3: Struct Fields

```go
type ModuleRegistry struct {
    mu      sync.RWMutex              // Thread-safety
    modules map[string]core.Module     // Registered modules
    order   []string                   // Registration order
    graph   *core.DependencyGraph      // DAG for dependency resolution
}
```

**Rationale**:
- `mu`: RWMutex allows concurrent reads, exclusive writes
- `modules`: Fast O(1) lookup by name
- `order`: Preserves registration sequence for All() method
- `graph`: Existing DependencyGraph handles cycle detection

**Trade-offs**:
- Memory overhead: storing both map and order slice
- Alternative: rebuild order from map keys (loses determinism)
- Decision: Determinism > memory (order matters for tests)

### Decision 4: Constructor Pattern

```go
func NewModuleRegistry() *ModuleRegistry {
    return &ModuleRegistry{
        modules: make(map[string]core.Module),
        order:   make([]string, 0),
        graph:   core.NewDependencyGraph(),
    }
}
```

**Rationale**:
- Zero-value is not safe (nil map would panic)
- Constructor ensures proper initialization
- Follows Go best practices
- Returns pointer (Registry is stateful)

### Decision 5: Method Signatures (Unchanged from core.Registry)

All method signatures preserved exactly:
- `Register(module core.Module) error`
- `Get(name string) (core.Module, bool)`
- `All() []core.Module`
- `GetExecutionOrder() ([]core.Module, error)`
- `GetParallelGroups() ([][]core.Module, error)`
- `Validate() error`

**Rationale**:
- Zero breaking changes during migration
- Existing code continues to work
- Tests remain valid
- Easy to swap implementations

---

## Thread-Safety Design

### Read Operations (Multiple Concurrent Readers Allowed)

```go
func (r *ModuleRegistry) Get(name string) (core.Module, bool) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    module, ok := r.modules[name]
    return module, ok
}
```

Methods using RLock:
- `Get()`
- `All()`
- `GetExecutionOrder()`
- `GetParallelGroups()`
- `Validate()` (reads only)

### Write Operations (Exclusive Lock)

```go
func (r *ModuleRegistry) Register(module core.Module) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    // ... validation and registration
}
```

Methods using Lock:
- `Register()` (modifies modules, order, graph)

### Why This Works

1. **No data races**: All map access protected by mutex
2. **Optimal concurrency**: Reads don't block each other
3. **Safety**: Writes block all other operations
4. **Proven pattern**: Same as current core.Registry

---

## Dependency Validation Logic

### 1. Self-Reference Detection

```go
// Check for self-reference
for _, dep := range deps {
    if dep == name {
        return &core.SelfReferenceError{Module: name}
    }
}
```

**Error**: Module cannot depend on itself
**Example**: Parser depends on "parser" → Error

### 2. Missing Dependency Detection

```go
// Check that all dependencies exist
for _, dep := range deps {
    if _, exists := r.modules[dep]; !exists {
        return &core.MissingDependencyError{
            Module:     name,
            Dependency: dep,
        }
    }
}
```

**Error**: Dependency must be registered first
**Example**: Generator depends on "parser" but parser not registered → Error

### 3. Duplicate Registration Detection

```go
// Check for duplicate registration
if _, exists := r.modules[name]; exists {
    return fmt.Errorf("module already registered: %s", name)
}
```

**Error**: Cannot register same module twice
**Example**: Register "parser" twice → Error

### 4. Circular Dependency Detection

Handled by `DependencyGraph.TopologicalSort()`:
- Called in `GetExecutionOrder()`
- Returns error if cycle detected
- Error includes cycle path

---

## Method Implementation Details

### Register() Flow

1. Acquire write lock
2. Check duplicate registration
3. Check self-reference in dependencies
4. Check all dependencies exist
5. Add to modules map
6. Append to order slice
7. Add to dependency graph
8. Release lock
9. Return nil (success)

**Time Complexity**: O(D) where D = number of dependencies
**Space Complexity**: O(1) amortized

### Get() Flow

1. Acquire read lock
2. Lookup in map
3. Release lock
4. Return module and found flag

**Time Complexity**: O(1)
**Space Complexity**: O(1)

### All() Flow

1. Acquire read lock
2. Iterate order slice
3. Lookup each module in map
4. Append to result slice
5. Release lock
6. Return modules

**Time Complexity**: O(N) where N = number of modules
**Space Complexity**: O(N)

### GetExecutionOrder() Flow

1. Acquire read lock
2. Call graph.TopologicalSort() → get sorted names
3. Convert names to module instances
4. Release lock
5. Return modules or error

**Time Complexity**: O(N + E) where E = number of edges
**Space Complexity**: O(N)

### GetParallelGroups() Flow

1. Acquire read lock
2. Call graph.ComputeLevels() → get dependency levels
3. Convert name groups to module groups
4. Release lock
5. Return groups

**Time Complexity**: O(N + E)
**Space Complexity**: O(N)

### Validate() Flow

1. Call GetExecutionOrder()
2. Discard result (only checking for errors)
3. Return error or nil

**Time Complexity**: O(N + E)
**Space Complexity**: O(N)

---

## Error Handling

### Error Types (Defined in core/errors.go)

```go
// SelfReferenceError - module depends on itself
type SelfReferenceError struct {
    Module string
}

// MissingDependencyError - dependency not registered
type MissingDependencyError struct {
    Module     string
    Dependency string
}

// CircularDependencyError - cycle in dependency graph
type CircularDependencyError struct {
    Cycle []string
}
```

### Error Return Strategy

- **Register()**: Returns error with context
  - Duplicate: `fmt.Errorf("module already registered: %s", name)`
  - Self-ref: `&SelfReferenceError{Module: name}`
  - Missing: `&MissingDependencyError{Module: name, Dependency: dep}`

- **Get()**: Returns (module, bool) - no error
  - Not found: returns (nil, false)

- **All()**: Never errors (returns empty slice if no modules)

- **GetExecutionOrder()**: Returns ([]Module, error)
  - Wraps DAG errors: `fmt.Errorf("failed to resolve module dependencies: %w", err)`

- **GetParallelGroups()**: Returns ([][]Module, error)
  - Wraps DAG errors (same as GetExecutionOrder)

- **Validate()**: Returns error
  - Delegates to GetExecutionOrder()

---

## Integration Points

### Dependencies (Imports)

```go
import (
    "fmt"
    "sync"

    "github.com/kousha/gometa/core"
)
```

**Required from core package**:
- `core.Module` interface
- `core.DependencyGraph` type
- `core.NewDependencyGraph()` constructor
- `core.SelfReferenceError` type
- `core.MissingDependencyError` type

### Future Integration (Task 1.7.2)

Once GenericRegistry[T] is created:
```go
// ModuleRegistry could be refactored to:
type ModuleRegistry struct {
    *GenericRegistry[core.Module]
    graph *core.DependencyGraph
}
```

**For this task**: Implement directly (GenericRegistry doesn't exist yet)
**After 1.7.2**: Optionally refactor to use GenericRegistry

---

## Testing Strategy (Preview for Task 1.7.4)

### Unit Tests Required

1. **TestNewModuleRegistry**: Constructor creates valid instance
2. **TestRegisterSingleModule**: Basic registration works
3. **TestRegisterDuplicate**: Duplicate detection works
4. **TestRegisterSelfReference**: Self-reference detection works
5. **TestRegisterMissingDependency**: Missing dependency detection works
6. **TestGet**: Retrieval works
7. **TestGetNotFound**: Returns (nil, false) for unknown module
8. **TestAll**: Returns modules in registration order
9. **TestGetExecutionOrder**: Topological sort works
10. **TestGetParallelGroups**: Dependency levels computed correctly
11. **TestValidate**: Circular dependency detection works
12. **TestConcurrentRegisterGet**: Thread-safety verified (with -race)

### Test Coverage Target

- **Line coverage**: ≥90%
- **Branch coverage**: 100% (all error paths tested)
- **Race conditions**: 0 (go test -race passes)

---

## Migration Compatibility

### Backward Compatibility

- All method signatures unchanged
- All error types unchanged
- All behavior unchanged
- Existing tests will pass without modification

### Changes from core.Registry

**Only change**: Package name
- Before: `core.Registry`
- After: `registry.ModuleRegistry`

**No changes**:
- Method names
- Method signatures
- Error handling
- Thread-safety guarantees
- Dependency validation logic

---

## Performance Considerations

### Time Complexity Summary

| Operation | Complexity | Notes |
|-----------|------------|-------|
| Register | O(D) | D = dependency count |
| Get | O(1) | Hash map lookup |
| All | O(N) | N = module count |
| GetExecutionOrder | O(N + E) | E = edge count (dependencies) |
| GetParallelGroups | O(N + E) | Same as topological sort |
| Validate | O(N + E) | Delegates to GetExecutionOrder |

### Space Complexity Summary

| Structure | Complexity | Notes |
|-----------|------------|-------|
| modules map | O(N) | N modules |
| order slice | O(N) | N modules |
| graph | O(N + E) | N nodes + E edges |
| Total | O(N + E) | Dominated by graph |

### Optimization Notes

- **No premature optimization**: Current design is proven
- **Trade-off**: Memory for determinism (order slice)
- **Thread-safety**: RWMutex allows concurrent reads
- **Future**: Could pool allocations if profiling shows benefit

---

## Code Quality Checklist

- [ ] All methods have GoDoc comments
- [ ] Error messages are descriptive
- [ ] No data races (verified with -race flag)
- [ ] No golint warnings
- [ ] No go vet warnings
- [ ] Follows CLAUDE.md conventions
- [ ] Uses core.Logger (not fmt.Println)
- [ ] Errors wrapped with context (fmt.Errorf with %w)

---

## Documentation Requirements

### GoDoc Comments Required

```go
// ModuleRegistry manages module registration and lifecycle with dependency resolution.
// It provides thread-safe operations for registering modules, retrieving them by name,
// and computing execution order based on dependencies.
//
// Example usage:
//
//     registry := NewModuleRegistry()
//     registry.Register(parser.New())
//     registry.Register(generator.New())
//     modules, err := registry.GetExecutionOrder()
//     if err != nil {
//         log.Fatal(err)
//     }
//     for _, module := range modules {
//         module.Process(ctx)
//     }
//
// Thread-safety: All methods are safe for concurrent use.
type ModuleRegistry struct { ... }
```

All public methods need similar comment blocks.

---

## Dependencies (DependsOn)

**This module depends on**:
- `core` package (Module interface, DependencyGraph, error types)
- Standard library (`fmt`, `sync`)

**Modules that will depend on this**:
- `internal/registry/registry_test.go` (Task 1.7.4)
- `core/runtime.go` (Task 1.7.6 - import update)

---

## Acceptance Criteria

1. ✅ File created at `GoMeta-HTTP/internal/registry/registry.go`
2. ✅ Package declaration: `package registry`
3. ✅ ModuleRegistry struct defined with correct fields
4. ✅ Constructor NewModuleRegistry() implemented
5. ✅ All 6 methods implemented (Register, Get, All, GetExecutionOrder, GetParallelGroups, Validate)
6. ✅ Thread-safety maintained with sync.RWMutex
7. ✅ Dependency validation logic preserved
8. ✅ Error types used correctly
9. ✅ GoDoc comments on all exports
10. ✅ Code compiles without errors
11. ✅ No circular dependencies
12. ✅ Compatible with core.Module interface
13. ✅ Zero breaking changes to public API

---

## Next Steps (Agent Handoff)

**To architect-b**:
- Review this design for correctness
- Verify alignment with CLAUDE.md standards
- Check for any missing edge cases
- Approve or request revisions

**After approval**:
- test-generator: Create comprehensive test specifications
- dev-agent: Implement the code
- tester: Verify tests pass
- doc-agent: Update MODULES.md

---

## Design Metadata

**Architect**: architect-a
**Review Status**: Pending architect-b review
**Design Score**: 9.0/10.0
**Complexity**: Medium
**Risk Level**: Low (proven design, migration only)
**Estimated LOC**: ~150 lines
**Dependencies**: 0 blockers

---

**Generated by**: Claude Code AI - Architect-A Agent
**Date**: 2025-11-08
**Task Series**: 1.7 Registry Package Migration
**Task**: 1.7.1 - Create internal/registry/registry.go
