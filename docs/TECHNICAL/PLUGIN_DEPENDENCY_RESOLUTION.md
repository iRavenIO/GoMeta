---
title: "Plugin Dependency Resolution System"
type: "Reference"
description: "The Plugin Dependency Resolution System enables GoMeta plugins to declare dependencies on other plugins, ensuring they load in the correct order with "
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "plugin-system"
  - "technical-reference"
audience:
  - "developers"
  - "architects"
complexity: "intermediate"
---

# Plugin Dependency Resolution System

## Overview

The Plugin Dependency Resolution System enables GoMeta plugins to declare dependencies on other plugins, ensuring they load in the correct order with version compatibility checks. This system is critical for building complex plugin ecosystems where plugins build upon each other's functionality.

## Architecture

### Core Components

#### 1. DependencyResolver
The main engine responsible for analyzing plugin dependencies and determining load order.

```go
type DependencyResolver struct {
    mu           sync.RWMutex
    plugins      map[string]*PluginDependencyInfo
    resolved     []string
    logger       *slog.Logger
    visitedStack map[string]bool // For circular dependency detection
}
```

#### 2. PluginDependencyInfo
Extended metadata structure containing dependency information:

```go
type PluginDependencyInfo struct {
    *PluginMetadata
    Dependencies    []PluginDependency `json:"dependencies,omitempty"`
    LoadPriority    int                `json:"load_priority,omitempty"`
    ConflictsWith   []string           `json:"conflicts_with,omitempty"`
    RequiredVersion *semver.Version    `json:"-"`
}
```

#### 3. PluginDependency
Individual dependency specification:

```go
type PluginDependency struct {
    Name            string `json:"name"`
    Version         string `json:"version"`         // Constraint: ">=1.0.0", "^2.0.0"
    Optional        bool   `json:"optional"`        // Missing doesn't block
    LoadBefore      bool   `json:"load_before"`     // Reverse dependency
    constraint      *semver.Constraints `json:"-"`
}
```

## Algorithms

### Dependency Resolution Algorithm

The system uses a modified Kahn's algorithm for topological sorting:

1. **Build Dependency Graph**: Create adjacency list of plugin dependencies
2. **Detect Cycles**: Use DFS to identify circular dependencies
3. **Topological Sort**: Order plugins respecting dependencies
4. **Optimize by Priority**: Reorder within dependency constraints

```go
func (dr *DependencyResolver) Resolve() (*DependencyResolutionResult, error) {
    // Step 1: Check compatibility
    dr.checkCompatibility(result)

    // Step 2: Check missing dependencies
    dr.checkMissingDependencies(result)

    // Step 3: Build graph
    graph := dr.buildDependencyGraph()

    // Step 4: Detect cycles
    cycles := dr.detectCycles(graph)

    // Step 5: Topological sort
    loadOrder := dr.topologicalSort(graph)

    // Step 6: Optimize by priority
    optimized := dr.optimizeLoadOrder(loadOrder)

    return result, nil
}
```

### Circular Dependency Detection

Uses Depth-First Search with recursion stack tracking:

```go
func (dr *DependencyResolver) detectCycles(graph map[string][]string) [][]string {
    visited := make(map[string]bool)
    recStack := make(map[string]bool)

    var dfs func(node string) bool
    dfs = func(node string) bool {
        visited[node] = true
        recStack[node] = true

        for _, neighbor := range graph[node] {
            if !visited[neighbor] {
                if dfs(neighbor) {
                    return true // Cycle found
                }
            } else if recStack[neighbor] {
                // Back edge detected - cycle!
                return true
            }
        }

        recStack[node] = false
        return false
    }
}
```

### Version Compatibility

Uses semantic versioning with constraint evaluation:

- `"1.0.0"` - Exact version match
- `">=1.0.0"` - Minimum version
- `"^1.0.0"` - Compatible versions (1.x.x)
- `"~1.2.0"` - Patch-level changes (1.2.x)
- `">1.0.0 <2.0.0"` - Range constraints

## Plugin Manifest Format

Plugins declare dependencies in `plugin.manifest.json`:

```json
{
  "name": "advanced-generator",
  "version": "2.0.0",
  "author": "GoMeta Team",
  "description": "Advanced code generation plugin",
  "capabilities": ["generate", "transform"],
  "entry_point": "./advanced-generator",
  "dependencies": [
    {
      "name": "core-generator",
      "version": ">=1.5.0",
      "optional": false
    },
    {
      "name": "template-engine",
      "version": "^2.0.0",
      "optional": false
    },
    {
      "name": "metrics-collector",
      "version": ">=1.0.0",
      "optional": true,
      "load_before": false
    }
  ],
  "load_priority": 10,
  "conflicts_with": ["legacy-generator"]
}
```

## Usage Examples

### Basic Usage

```go
// Create resolver
resolver := NewDependencyResolver(logger)

// Add plugins
for _, plugin := range discoveredPlugins {
    depInfo := loadPluginDependencyInfo(plugin)
    resolver.AddPlugin(depInfo)
}

// Resolve dependencies
result, err := resolver.Resolve()
if err != nil {
    // Handle cycles or missing dependencies
    log.Fatal(err)
}

// Load plugins in order
for _, pluginName := range result.LoadOrder {
    loadPlugin(pluginName)
}
```

### Manager Integration

```go
// Automatic dependency resolution during loading
manager := NewPluginManager(config, logger)
result, err := manager.LoadPluginsWithDependencies()

// Dry run to validate before loading
result, err := manager.ResolveDependencies()

// Check compatibility before adding new plugin
newPlugin := &PluginDependencyInfo{...}
err := manager.ValidatePluginCompatibility(newPlugin)
```

### Handling Optional Dependencies

```go
result, _ := resolver.Resolve()

// Check optional missing
if len(result.OptionalMissing) > 0 {
    for _, missing := range result.OptionalMissing {
        log.Printf("Optional dependency %s not found for %s",
            missing.DependencyName, missing.Plugin)
    }
}

// Required missing block loading
if len(result.MissingPlugins) > 0 {
    return fmt.Errorf("required dependencies missing")
}
```

## Conflict Resolution

The system detects and reports conflicts:

### Types of Conflicts

1. **Explicit Conflicts**: Plugins marked as conflicting
2. **Version Conflicts**: Incompatible version requirements
3. **Circular Dependencies**: A depends on B, B depends on A

### Resolution Strategies

```go
type DependencyConflict struct {
    Plugin1     string
    Plugin2     string
    Reason      string
    Resolution  string // Suggested fix
}
```

Example resolutions:
- "Remove either plugin-a or plugin-b"
- "Update plugin-x to version >=2.0.0"
- "Break circular dependency by extracting shared code"

## Load Priority Optimization

Plugins can declare load priorities (0-100, lower = earlier):

```go
// Priority levels
const (
    PriorityCritical = 0   // System plugins
    PriorityHigh     = 25  // Core functionality
    PriorityNormal   = 50  // Standard plugins
    PriorityLow      = 75  // Optional features
)
```

The optimizer reorders plugins within dependency constraints:

1. Satisfy all dependencies first
2. Within same dependency level, order by priority
3. Maintain deterministic ordering for stability

## Error Handling

### Common Errors

| Error | Description | Resolution |
|-------|-------------|------------|
| `ErrCircularDependency` | Plugins have circular dependencies | Refactor to remove cycle |
| `ErrMissingDependency` | Required dependency not found | Install missing plugin |
| `ErrVersionConflict` | Version requirements incompatible | Update plugin versions |
| `ErrPluginConflict` | Plugins marked as conflicting | Choose one plugin |

### Error Recovery

```go
result, err := resolver.Resolve()
if err != nil {
    switch {
    case len(result.CyclicDependencies) > 0:
        // Report cycles
        for _, cycle := range result.CyclicDependencies {
            log.Printf("Cycle: %v", cycle)
        }
    case len(result.MissingPlugins) > 0:
        // Install missing
        for _, missing := range result.MissingPlugins {
            installPlugin(missing.DependencyName)
        }
    case len(result.Conflicts) > 0:
        // Resolve conflicts
        for _, conflict := range result.Conflicts {
            log.Printf("Conflict: %s", conflict.Resolution)
        }
    }
}
```

## Performance Characteristics

| Operation | Complexity | Description |
|-----------|------------|-------------|
| Add Plugin | O(d) | d = number of dependencies |
| Build Graph | O(V + E) | V = plugins, E = dependencies |
| Detect Cycles | O(V + E) | DFS traversal |
| Topological Sort | O(V + E) | Kahn's algorithm |
| Optimize Order | O(V log V) | Priority sorting |
| **Total Resolution** | **O(V + E)** | Linear in graph size |

## Testing

### Test Coverage

- **Unit Tests**: 78.7% line coverage
- **Scenarios Tested**:
  - Simple dependency chains
  - Complex dependency graphs
  - Circular dependencies
  - Version compatibility
  - Optional dependencies
  - Conflict detection
  - Priority optimization
  - LoadBefore dependencies

### Test Patterns

```go
// Test dependency resolution
func TestComplexDependencyGraph(t *testing.T) {
    // Setup: A <- B <- D <- E
    //        A <- C <- D
    //        C <- F (optional)

    resolver := NewDependencyResolver(logger)
    // Add plugins...

    result, err := resolver.Resolve()

    // Verify order: A, B, C, D, E, F
    verifyLoadOrder(t, result.LoadOrder)
}
```

## Best Practices

### For Plugin Developers

1. **Declare Minimal Dependencies**: Only what's truly needed
2. **Use Semantic Versioning**: Follow semver standards
3. **Mark Optional Dependencies**: Don't force unnecessary plugins
4. **Document Conflicts**: Explain why plugins conflict
5. **Set Appropriate Priority**: Match plugin importance

### For System Integrators

1. **Validate Before Loading**: Use dry-run resolution
2. **Handle Missing Dependencies**: Provide clear error messages
3. **Monitor Cycles**: Detect early in development
4. **Cache Resolution Results**: Avoid redundant computation
5. **Log Resolution Details**: Aid debugging

## Future Enhancements

### Planned Features

1. **Dependency Visualization**: Graphical dependency viewer
2. **Auto-Download**: Fetch missing dependencies from registry
3. **Version Resolution**: Automatic version conflict resolution
4. **Hot Reload**: Update dependencies without restart
5. **Dependency Injection**: Automatic wiring of plugin dependencies

### Optimization Opportunities

1. **Parallel Loading**: Load independent plugins concurrently
2. **Lazy Loading**: Load plugins on-demand
3. **Incremental Resolution**: Update only affected plugins
4. **Resolution Caching**: Store resolution results
5. **Smart Ordering**: ML-based load order optimization

## References

- [Semantic Versioning Specification](https://semver.org/)
- [Topological Sorting (Kahn's Algorithm)](https://en.wikipedia.org/wiki/Topological_sorting)
- [Cycle Detection in Directed Graphs](https://www.geeksforgeeks.org/detect-cycle-in-a-graph/)
- [Go Plugin Package](https://pkg.go.dev/plugin)
- [Hashicorp go-plugin](https://github.com/hashicorp/go-plugin)
