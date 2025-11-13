# Shared Packages Architecture

## Overview

GoMeta uses a **shared packages architecture** to reduce code duplication across generated projects. Instead of copying runtime packages to every project, projects import them directly from the GoMeta module.

## Benefits

✅ **No Duplication** - Shared code lives in one place
✅ **Smaller Projects** - Generated projects are leaner
✅ **Easier Maintenance** - Update once, affects all projects
✅ **Optional Vendoring** - Copy locally when customization needed
✅ **Better Testing** - Test shared code once

## Shared Packages

GoMeta provides these shared runtime packages in `pkg/shared/`:

### 1. `database` Package
**Path**: `github.com/kousha/gometa/pkg/shared/database`

Provides database connection management:
- `Init()` - Initialize database connection from environment
- `Close()` - Close database connection
- `DB` - Global database instance

**Supports**: SQLite3, PostgreSQL, MySQL

### 2. `logger` Package
**Path**: `github.com/kousha/gometa/pkg/shared/logger`

Provides structured logging:
- `New()` - Create logger instance
- `Info()`, `Infof()` - Info level logging
- `Error()`, `Errorf()` - Error level logging
- `Warn()`, `Warnf()` - Warning level logging
- `Fatal()`, `Fatalf()` - Fatal level logging (exits)

### 3. `provider` Package
**Path**: `github.com/kousha/gometa/pkg/shared/provider`

Provides application bootstrapping:
- `Provider` - Main provider managing Echo, DB, middleware
- `NewProvider()` - Create provider instance
- `Setup()` - Complete provider setup
- `RegisterGlobalMiddleware()` - Register global middleware
- `RegisterDomains()` - Register all enabled domains
- `Boot()` - Boot all service providers
- `Start()` - Start HTTP server

**Components**:
- `Config` - Application configuration
- `ServiceProvider` - Domain service provider interface
- `DomainLoader` - Domain loading function type
- `MiddlewareRegistry` - Middleware management
- `Bootstrap` - Application bootstrapping

## How Projects Use Shared Packages

### Default Behavior (Recommended)

Generated projects import from GoMeta by default:

```go
import (
    "github.com/kousha/gometa/pkg/shared/database"
    "github.com/kousha/gometa/pkg/shared/logger"
    "github.com/kousha/gometa/pkg/shared/provider"
)
```

**Advantages**:
- No code duplication
- Automatic updates when GoMeta is updated
- Smaller project size
- Consistent behavior across projects

### Vendored Packages (Optional)

If you need to customize shared packages for your project:

```bash
# Copy shared packages to your project
GoMeta vendor

# Now packages are in app/pkg/
app/pkg/
├── database/
├── logger/
└── provider/
```

**When to vendor**:
- Need project-specific customizations
- Want to modify database connection logic
- Need custom logging format
- Want to add middleware registration logic
- Deploying without internet access

After vendoring, imports automatically use local packages:

```go
import (
    "github.com/youruser/yourproject/app/pkg/database"
    "github.com/youruser/yourproject/app/pkg/logger"
    "github.com/youruser/yourproject/app/pkg/provider"
)
```

## Template Import Resolution

GoMeta templates use smart import resolution:

1. **Check for local packages** in `app/pkg/`
2. **Fallback to shared packages** from `github.com/kousha/gometa/pkg/shared/`

This means:
- By default, use shared packages (cleaner)
- If vendored, automatically use local packages (customized)
- No manual import changes needed

## CLI Commands

### `gometa vendor`

Copy shared packages to your project:

```bash
# Basic usage
GoMeta vendor

# Force overwrite existing packages
GoMeta vendor --force

# Verbose output
GoMeta vendor --verbose
```

**Output**:
```
📦 Vendoring Shared Packages

Copying packages from GoMeta installation...
Source: /path/to/gometa/pkg/shared
Destination: ./app/pkg

✓ Copied database
✓ Copied logger
✓ Copied provider

📊 Summary
Packages copied: 3

✅ Vendoring complete!

💡 Next steps:
  • Your project now uses local copies of shared packages
  • Edit files in app/pkg/ to customize them
  • Run 'GoMeta compile' to regenerate with your changes
```

## Migration Guide

### For Existing Projects

If you have an existing project with generated packages in `app/pkg/`:

#### Option 1: Keep Local Packages (No Changes)
Your project continues to work as-is with local packages.

#### Option 2: Switch to Shared Packages
1. Remove local packages:
   ```bash
   rm -rf app/pkg/database app/pkg/logger app/pkg/provider
   ```

2. Update imports in your custom code to use shared packages:
   ```go
   // Old
   import "github.com/youruser/yourproject/app/pkg/database"

   // New
   import "github.com/kousha/gometa/pkg/shared/database"
   ```

3. Update `go.mod`:
   ```bash
   go get github.com/kousha/gometa@latest
   go mod tidy
   ```

4. Recompile:
   ```bash
   GoMeta compile
   ```

### For New Projects

New projects created with `gometa init` will:
- Use shared packages by default
- Have smaller project size
- Import from `github.com/kousha/gometa/pkg/shared/`

## go.mod Configuration

Generated projects include GoMeta as a dependency:

```go
module github.com/youruser/yourproject

go 1.24.0

require (
    github.com/kousha/gometa v1.0.0
    github.com/labstack/echo/v4 v4.13.4
    github.com/mattn/go-sqlite3 v1.14.32
    // ...
)
```

This allows importing shared packages without copying code.

## Best Practices

### When to Use Shared Packages (Default)
✅ Standard CRUD applications
✅ Prototypes and MVPs
✅ Multiple microservices with consistent behavior
✅ When you want automatic updates from GoMeta

### When to Vendor Packages
✅ Production applications needing stability
✅ Custom database connection pooling
✅ Project-specific logging formats
✅ Advanced middleware requirements
✅ Air-gapped deployments

## Examples

### Example 1: Using Shared Database Package

```go
// cmd/main/main.go
package main

import (
    "log"

    "github.com/kousha/gometa/pkg/shared/database"
    "github.com/kousha/gometa/pkg/shared/provider"
)

func main() {
    // Initialize database (uses shared package)
    if err := database.Init(); err != nil {
        log.Fatalf("Database initialization failed: %v", err)
    }
    defer database.Close()

    // Create provider with shared database
    p, err := provider.NewProvider("config/app.yaml", database.DB, domainLoader)
    if err != nil {
        log.Fatalf("Provider creation failed: %v", err)
    }

    // Setup and start
    if err := p.Setup(); err != nil {
        log.Fatalf("Provider setup failed: %v", err)
    }

    if err := p.Start(); err != nil {
        log.Fatalf("Server failed: %v", err)
    }
}
```

### Example 2: Vendoring and Customizing

```bash
# 1. Vendor packages
GoMeta vendor

# 2. Customize app/pkg/database/database.go
# Add connection pooling, retry logic, etc.

# 3. Recompile (automatically uses local version)
GoMeta compile

# 4. Your custom database logic is now used
./bin/yourapp serve
```

### Example 3: Custom Logger

```bash
# Vendor logger package
GoMeta vendor

# Edit app/pkg/logger/logger.go
# Add structured logging, external service integration, etc.

# Recompile
GoMeta compile
```

## Architecture Diagram

```
┌─────────────────────────────────────────┐
│          GoMeta Repository              │
│  github.com/kousha/gometa               │
│                                         │
│  pkg/shared/                            │
│  ├── database/    ←──────┐              │
│  ├── logger/      ←──────┤              │
│  └── provider/    ←──────┤              │
│                          │              │
└──────────────────────────┼──────────────┘
                           │
                           │ Import (Default)
                           │
         ┌─────────────────┴────────────────┐
         │                                  │
    ┌────┴────────┐                   ┌────┴────────┐
    │  Project A  │                   │  Project B  │
    │             │                   │             │
    │  Uses       │                   │  Vendored   │
    │  shared     │                   │  local pkg/ │
    │  packages   │                   │  (custom)   │
    └─────────────┘                   └─────────────┘
```

## Implementation Details

### Scaffold Module Changes

The scaffold module now:
- Does NOT generate `app/pkg/` by default
- Updates templates to import from `github.com/kousha/gometa/pkg/shared/`
- Adds GoMeta as a dependency in `go.mod`

### Template Import Logic

Templates use conditional imports:

```go
{{- if .HasLocalPackages }}
import "{{ .ModuleName }}/app/pkg/database"
{{- else }}
import "github.com/kousha/gometa/pkg/shared/database"
{{- end }}
```

### Vendor Command Implementation

The `gometa vendor` command:
1. Locates GoMeta installation (`$GOPATH/pkg/mod/github.com/kousha/gometa@version/`)
2. Copies `pkg/shared/*` to `app/pkg/`
3. Preserves file permissions and directory structure
4. Supports `--force` to overwrite existing files
5. Provides detailed output with `--verbose`

## Future Enhancements

Planned improvements:

1. **Selective Vendoring**
   ```bash
   GoMeta vendor --only database,logger
   ```

2. **Vendor Status**
   ```bash
   GoMeta vendor status
   # Shows: database (vendored), logger (shared), provider (shared)
   ```

3. **Vendor Update**
   ```bash
   GoMeta vendor update
   # Updates vendored packages from latest GoMeta
   ```

4. **Vendor Diff**
   ```bash
   GoMeta vendor diff database
   # Shows differences between local and shared versions
   ```

## Troubleshooting

### Issue: Cannot find shared packages

**Symptoms**: Import errors like `cannot find package "github.com/kousha/gometa/pkg/shared/database"`

**Solution**:
```bash
go get github.com/kousha/gometa@latest
go mod tidy
```

### Issue: Vendor command fails

**Symptoms**: `shared packages not found`

**Solution**: Ensure GoMeta is properly installed:
```bash
go install github.com/kousha/gometa@latest
```

### Issue: Want to use both shared and vendored

**Solution**: You can't mix. Either:
- Use all shared packages (default)
- Vendor all packages (`gometa vendor`)

## Related Documentation

- [CLAUDE.md](CLAUDE.md) - Development guidance
- [README.md](README.md) - Project overview
- [ARCHITECTURE.md](ARCHITECTURE.md) - System architecture
- [pkg/shared/database/](pkg/shared/database/) - Database package docs
- [pkg/shared/logger/](pkg/shared/logger/) - Logger package docs
- [pkg/shared/provider/](pkg/shared/provider/) - Provider package docs

---

**Last Updated**: 2025-11-12
**Version**: 1.1.0
