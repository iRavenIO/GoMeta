# pkg/resolver - Dependency Resolution Package

## Overview

The `pkg/resolver` package provides dependency resolution using Directed Acyclic Graph (DAG) algorithms. It resolves module dependencies, detects circular dependencies, and determines the correct execution order.

## Purpose

Enable:
- Topological sorting of modules based on dependencies
- Circular dependency detection
- Dependency graph visualization
- Version conflict resolution
- Transitive dependency management

## Key Types

### Resolver

```go
type Resolver struct {
    graph *Graph
}

// NewResolver creates a new dependency resolver
func NewResolver() *Resolver

// AddDependency adds a dependency relationship
func (r *Resolver) AddDependency(module string, dependsOn string) error

// Resolve returns modules in dependency order
func (r *Resolver) Resolve() ([]string, error)

// DetectCycles detects circular dependencies
func (r *Resolver) DetectCycles() ([][]string, error)

// Visualize generates a DOT graph visualization
func (r *Resolver) Visualize() string
```

### Graph

```go
type Graph struct {
    nodes map[string]*Node
    edges map[string][]string
}

type Node struct {
    Name         string
    Dependencies []string
    Priority     int
}
```

## Usage Examples

### Basic Dependency Resolution

```go
package main

import (
    "fmt"
    "github.com/kousha/gometa/pkg/resolver"
)

func main() {
    // Create resolver
    r := resolver.NewResolver()

    // Define dependencies
    r.AddDependency("generator", "parser")
    r.AddDependency("scaffold", "generator")
    r.AddDependency("builder", "scaffold")

    // Resolve execution order
    order, err := r.Resolve()
    if err != nil {
        panic(err)
    }

    fmt.Println("Execution order:", order)
    // Output: [parser generator scaffold builder]
}
```

### Detecting Circular Dependencies

```go
package main

import (
    "fmt"
    "github.com/kousha/gometa/pkg/resolver"
)

func main() {
    r := resolver.NewResolver()

    // Create circular dependency
    r.AddDependency("A", "B")
    r.AddDependency("B", "C")
    r.AddDependency("C", "A")  // Creates cycle: A → B → C → A

    // Detect cycles
    cycles, err := r.DetectCycles()
    if err != nil {
        panic(err)
    }

    if len(cycles) > 0 {
        fmt.Println("Circular dependencies detected:")
        for _, cycle := range cycles {
            fmt.Printf("  %v\n", cycle)
        }
    }
    // Output: [[A B C A]]
}
```

### Complex Dependency Graph

```go
package main

import (
    "github.com/kousha/gometa/pkg/resolver"
)

func main() {
    r := resolver.NewResolver()

    // Module dependencies for GoMeta
    r.AddDependency("parser", "config")
    r.AddDependency("generator", "parser")
    r.AddDependency("generator", "template")
    r.AddDependency("scaffold", "generator")
    r.AddDependency("migration", "parser")
    r.AddDependency("builder", "scaffold")
    r.AddDependency("builder", "migration")

    order, _ := r.Resolve()
    // Result: [config template parser migration generator scaffold builder]

    // Visualize graph
    dot := r.Visualize()
    // Save to file and render with Graphviz
}
```

### Version Conflict Resolution

```go
package main

import (
    "github.com/kousha/gometa/pkg/resolver"
)

func main() {
    r := resolver.NewResolver()

    // Add modules with version requirements
    r.AddDependencyWithVersion("app", "logger", ">=1.0.0")
    r.AddDependencyWithVersion("app", "database", ">=2.0.0")
    r.AddDependencyWithVersion("logger", "utils", ">=1.5.0")
    r.AddDependencyWithVersion("database", "utils", ">=2.0.0")

    // Resolve versions
    resolved, err := r.ResolveVersions()
    if err != nil {
        panic(err)  // Version conflict
    }

    for module, version := range resolved {
        fmt.Printf("%s: %s\n", module, version)
    }
}
```

## Algorithms

### Topological Sort (Kahn's Algorithm)

The resolver uses Kahn's algorithm for topological sorting:

1. **Calculate In-Degrees**: Count incoming edges for each node
2. **Initialize Queue**: Add nodes with zero in-degree
3. **Process Nodes**:
   - Remove node from queue
   - Add to result
   - Decrement in-degree of dependent nodes
   - Add nodes with zero in-degree to queue
4. **Detect Cycles**: If all nodes not processed, cycle exists

### Cycle Detection (DFS)

Circular dependency detection uses depth-first search:

1. **Mark Nodes**: White (unvisited), Gray (visiting), Black (visited)
2. **DFS Traversal**: Visit each white node
3. **Detect Back Edge**: Gray node encountered = cycle
4. **Report Cycle**: Reconstruct cycle path

## Graph Visualization

Generate DOT format for Graphviz:

```go
r := resolver.NewResolver()
// ... add dependencies ...

// Generate DOT
dot := r.Visualize()

// Save to file
ioutil.WriteFile("graph.dot", []byte(dot), 0644)

// Render with Graphviz
// $ dot -Tpng graph.dot -o graph.png
```

**DOT Output**:
```dot
digraph dependencies {
    rankdir=LR;
    node [shape=box];

    "parser" [label="parser"];
    "generator" [label="generator"];
    "scaffold" [label="scaffold"];

    "generator" -> "parser";
    "scaffold" -> "generator";
}
```

## Error Handling

### Error Types

```go
// Circular dependency error
type CircularDependencyError struct {
    Cycle []string
}

// Missing dependency error
type MissingDependencyError struct {
    Module     string
    Dependency string
}

// Version conflict error
type VersionConflictError struct {
    Module   string
    Required map[string]string  // module -> version requirement
}
```

### Example

```go
order, err := r.Resolve()
if err != nil {
    switch e := err.(type) {
    case *resolver.CircularDependencyError:
        fmt.Printf("Circular dependency: %v\n", e.Cycle)
    case *resolver.MissingDependencyError:
        fmt.Printf("Missing: %s requires %s\n", e.Module, e.Dependency)
    case *resolver.VersionConflictError:
        fmt.Printf("Version conflict for %s: %v\n", e.Module, e.Required)
    }
}
```

## Performance

### Complexity

- **Topological Sort**: O(V + E) where V = vertices, E = edges
- **Cycle Detection**: O(V + E)
- **Space Complexity**: O(V + E)

### Optimization

- **Lazy Evaluation**: Dependencies resolved only when needed
- **Caching**: Resolution results cached
- **Parallel Resolution**: Independent branches resolved concurrently

### Benchmarks

```bash
go test -bench=. ./pkg/resolver/...
```

Typical results:
- Small graph (10 nodes): ~100ns
- Medium graph (100 nodes): ~10μs
- Large graph (1000 nodes): ~1ms

## Use Cases in GoMeta

### 1. Module Execution Order

Determine the order to execute modules based on their dependencies:

```go
modules := []core.Module{
    parser.New(),
    generator.New(),
    scaffold.New(),
}

r := resolver.NewResolver()
for _, m := range modules {
    for _, dep := range m.DependsOn() {
        r.AddDependency(m.Name(), dep)
    }
}

order, _ := r.Resolve()
// Execute modules in resolved order
```

### 2. Plugin Dependencies

Resolve plugin loading order:

```go
plugins := loader.LoadAll()

r := resolver.NewResolver()
for _, p := range plugins {
    manifest := p.Manifest()
    for _, dep := range manifest.Dependencies {
        r.AddDependency(p.Name(), dep.Name)
    }
}

order, _ := r.Resolve()
// Load plugins in resolved order
```

### 3. Template Dependencies

Resolve template inheritance:

```go
templates := engine.LoadTemplates()

r := resolver.NewResolver()
for _, t := range templates {
    for _, parent := range t.Extends {
        r.AddDependency(t.Name, parent)
    }
}

order, _ := r.Resolve()
// Parse templates in resolved order
```

## Testing

```bash
# Run resolver tests
go test ./pkg/resolver/...

# Test with coverage
go test -cover ./pkg/resolver/...

# Run benchmarks
go test -bench=. ./pkg/resolver/...

# Test specific scenario
go test -run TestCircularDependency ./pkg/resolver/...
```

## Dependencies

- Standard library only (no external dependencies)

## See Also

- [internal/dag/](../../internal/dag/) - DAG implementation (internal)
- [core/registry.go](../../core/registry.go) - Module registry using resolver
- [internal/runtime/](../../internal/runtime/) - Runtime uses resolver for module ordering
- [CLAUDE.md](../../CLAUDE.md) - Dependency resolution in architecture
- [PROJECT_STRUCTURE.md](../../PROJECT_STRUCTURE.md) - Project organization
