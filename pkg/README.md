# pkg - Public Packages

## Overview

The `pkg` directory contains public Go packages that can be imported by external projects. These packages provide core functionality for plugin management, dependency resolution, validation, and shared runtime components.

## Philosophy

Packages in `pkg/` follow the "public API" pattern:
- **Stable interfaces**: Backward compatibility guaranteed within major versions
- **Well-documented**: Comprehensive godoc comments
- **Minimal dependencies**: Reduce transitive dependencies
- **Production-ready**: Thoroughly tested and battle-hardened

## Package Structure

```
pkg/
├── plugin/           # Plugin system (loading, registry, marketplace)
├── resolver/         # Dependency resolution and DAG management
├── shared/           # Shared runtime packages for generated projects
│   ├── database/    # Database connection management
│   ├── logger/      # Structured logging
│   └── provider/    # Application bootstrapping
├── utils/           # Utility functions
│   ├── files/       # File operations
│   └── strings/     # String manipulation
└── validator/       # Input validation
```

## Packages

### plugin

**Purpose**: Complete plugin system for GoMeta extensibility

**Key Features**:
- Plugin loading from local paths or remote repositories
- Plugin registry and lifecycle management
- Plugin marketplace for discovery and installation
- Manifest-based plugin metadata
- External plugin support (process isolation)

**Key Types**:
```go
type Plugin interface {
    Name() string
    Version() string
    Execute(ctx context.Context, input interface{}) (interface{}, error)
}

type Loader struct {
    // Plugin loading and validation
}

type Registry struct {
    // Plugin registration and lookup
}

type Marketplace struct {
    // Plugin discovery and installation
}
```

**Usage**:
```go
import "github.com/kousha/gometa/pkg/plugin"

// Load plugin
loader := plugin.NewLoader()
p, err := loader.Load("./plugins/custom")

// Register plugin
registry := plugin.NewRegistry()
registry.Register(p)

// Execute plugin
result, err := p.Execute(ctx, data)
```

**See**: [plugin/](./plugin/) for detailed documentation

---

### resolver

**Purpose**: Dependency resolution using Directed Acyclic Graph (DAG) algorithms

**Key Features**:
- Topological sorting for dependency order
- Circular dependency detection
- Version conflict resolution
- Dependency graph visualization

**Key Types**:
```go
type Resolver struct {
    // Resolves module dependencies
}

type Graph struct {
    nodes map[string]*Node
    edges map[string][]string
}
```

**Usage**:
```go
import "github.com/kousha/gometa/pkg/resolver"

// Create resolver
r := resolver.New()

// Add dependencies
r.AddDependency("generator", "parser")
r.AddDependency("scaffold", "generator")

// Resolve order
order, err := r.Resolve()
// Result: ["parser", "generator", "scaffold"]
```

**See**: [resolver/](./resolver/) for detailed documentation

---

### shared

**Purpose**: Runtime packages shared between GoMeta and generated projects

**Philosophy**: These packages are imported by generated projects to avoid code duplication. Generated projects reference these packages directly from the GoMeta module.

#### shared/database

Database connection management with support for multiple dialects.

**Features**:
- Connection pooling
- Multi-dialect support (SQLite, PostgreSQL, MySQL)
- Transaction management
- Migration support
- Health checks

**Usage in Generated Code**:
```go
import "github.com/kousha/gometa/pkg/shared/database"

db, err := database.Connect()
if err != nil {
    log.Fatal(err)
}
defer db.Close()
```

#### shared/logger

Structured logging with multiple output formats.

**Features**:
- JSON and text output
- Log levels (debug, info, warn, error)
- Contextual fields
- Multiple backends

**Usage in Generated Code**:
```go
import "github.com/kousha/gometa/pkg/shared/logger"

log := logger.New()
log.Info("Server started", "port", 8080)
log.Error("Database error", "error", err)
```

#### shared/provider

Application bootstrapping and dependency injection.

**Features**:
- Echo server setup
- Middleware configuration
- Dependency injection
- Graceful shutdown

**Usage in Generated Code**:
```go
import "github.com/kousha/gometa/pkg/shared/provider"

app := provider.NewApp()
app.AddHandler("/users", userHandler)
app.Start()
```

**See**: [shared/](./shared/) and [SHARED_PACKAGES.md](../SHARED_PACKAGES.md)

---

### utils

**Purpose**: Common utility functions

#### utils/files

File operations (reading, writing, path manipulation).

**See**: [utils/files/README.md](./utils/files/README.md)

#### utils/strings

String manipulation utilities (case conversion, pluralization).

**See**: [utils/strings/README.md](./utils/strings/README.md)

---

### validator

**Purpose**: Input validation for CLI and configuration

**Features**:
- Struct validation
- Custom validation rules
- Error aggregation

**Usage**:
```go
import "github.com/kousha/gometa/pkg/validator"

type Config struct {
    Name  string `validate:"required"`
    Port  int    `validate:"min=1,max=65535"`
}

v := validator.New()
if err := v.Validate(config); err != nil {
    // Handle validation errors
}
```

**See**: [validator/](./validator/)

## Design Principles

### 1. Public API Stability

Packages in `pkg/` maintain API stability:
- Breaking changes only in major versions
- Deprecated APIs maintained for one major version
- Clear migration guides for breaking changes

### 2. Minimal Dependencies

Each package minimizes external dependencies:
- Use standard library when possible
- Carefully evaluate third-party dependencies
- Document all external dependencies

### 3. Comprehensive Testing

All public packages have:
- Unit tests (>90% coverage)
- Integration tests
- Example tests (godoc examples)
- Benchmarks for performance-critical code

### 4. Clear Documentation

Every public package includes:
- Package-level godoc
- Function/method godoc comments
- README with usage examples
- Architecture documentation

## Usage in Generated Projects

Generated projects import `pkg/shared/*` packages directly:

```go
// Generated app/main.go
import (
    "github.com/kousha/gometa/pkg/shared/database"
    "github.com/kousha/gometa/pkg/shared/logger"
    "github.com/kousha/gometa/pkg/shared/provider"
)
```

**Benefits**:
- No code duplication
- Automatic updates when GoMeta is updated
- Smaller generated projects
- Consistent behavior across projects

**Vendoring**: Projects can vendor these packages for customization:
```bash
gometa vendor
```

See [SHARED_PACKAGES.md](../SHARED_PACKAGES.md) for details.

## Adding New Packages

When adding a new public package:

1. **Choose Location**:
   - `pkg/shared/`: Runtime packages for generated projects
   - `pkg/`: Core functionality for GoMeta and plugins

2. **Create Package**:
   ```bash
   mkdir pkg/mypackage
   cd pkg/mypackage
   ```

3. **Add Documentation**:
   - Create `README.md`
   - Add package-level godoc in `doc.go`
   - Document all exported types and functions

4. **Write Tests**:
   - Add `mypackage_test.go`
   - Aim for >90% coverage
   - Include example tests

5. **Update This README**:
   - Add package to structure diagram
   - Add to packages section
   - Update usage examples

## Testing

Test all public packages:

```bash
# Test all packages
go test ./pkg/...

# Test with coverage
go test -cover ./pkg/...

# Test specific package
go test ./pkg/plugin/...
```

## Dependencies

Public packages should minimize dependencies. Current dependencies:

- `github.com/hashicorp/go-plugin` (plugin system)
- `gorm.io/gorm` (database, shared package)
- `github.com/labstack/echo/v4` (provider, shared package)
- Standard library

## Versioning

Packages follow semantic versioning:
- **Major**: Breaking API changes
- **Minor**: New features, backward compatible
- **Patch**: Bug fixes, backward compatible

Current version: `v1.0.0`

## See Also

- [SHARED_PACKAGES.md](../SHARED_PACKAGES.md) - Shared packages architecture
- [internal/](../internal/) - Internal packages (not public API)
- [modules/](../modules/) - GoMeta modules
- [CLAUDE.md](../CLAUDE.md) - System architecture
- [PROJECT_STRUCTURE.md](../PROJECT_STRUCTURE.md) - Project organization
