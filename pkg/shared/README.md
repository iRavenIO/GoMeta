# pkg/shared - Shared Runtime Packages

## Overview

The `pkg/shared` directory contains runtime packages that are imported by generated GoMeta projects. These packages avoid code duplication by providing common functionality (database, logging, provider) that all generated applications need.

## Philosophy

**DRY (Don't Repeat Yourself)**: Instead of generating the same database connection, logging, and server setup code in every project, generated applications import these battle-tested packages directly from GoMeta.

## Packages

```
pkg/shared/
├── database/    # Database connection management
├── logger/      # Structured logging
└── provider/    # Application bootstrapping and Echo server setup
```

## database

**Purpose**: Database connection management with multi-dialect support

**Features**:
- Connection pooling with configurable limits
- Multi-dialect: SQLite, PostgreSQL, MySQL, SQL Server
- Automatic reconnection and health checks
- Transaction management
- Migration support integration

**Usage in Generated Projects**:
```go
import "github.com/kousha/gometa/pkg/shared/database"

db, err := database.Connect()  // Uses gometa.yaml config
if err != nil {
    log.Fatal(err)
}

// Use with GORM
users := []User{}
db.Find(&users)
```

## logger

**Purpose**: Structured logging with multiple output formats

**Features**:
- Multiple levels: Debug, Info, Warn, Error
- JSON and text output formats
- Contextual fields
- Multiple sinks (stdout, file, syslog)
- Production-ready defaults

**Usage in Generated Projects**:
```go
import "github.com/kousha/gometa/pkg/shared/logger"

log := logger.New()  // Uses gometa.yaml config

log.Info("Server starting", "port", 8080)
log.Error("Database error", "error", err, "query", sql)
```

## provider

**Purpose**: Application bootstrapping, Echo server setup, and dependency injection

**Features**:
- Echo web server initialization
- Middleware configuration (CORS, logging, recovery)
- Graceful shutdown handling
- Dependency injection container
- Health check endpoints

**Usage in Generated Projects**:
```go
import "github.com/kousha/gometa/pkg/shared/provider"

app := provider.NewApp(
    provider.WithPort(8080),
    provider.WithCORS(),
    provider.WithGracefulShutdown(),
)

// Register routes
app.AddHandler("/users", userHandler)

// Start server
app.Start()  // Blocks until shutdown signal
```

## Import Pattern

Generated projects import shared packages directly:

```go
// Generated: app/main.go
package main

import (
    "github.com/kousha/gometa/pkg/shared/database"
    "github.com/kousha/gometa/pkg/shared/logger"
    "github.com/kousha/gometa/pkg/shared/provider"

    "myapp/app/domain/user"
)

func main() {
    log := logger.New()
    db, err := database.Connect()
    if err != nil {
        log.Fatal("Database connection failed", "error", err)
    }

    app := provider.NewApp()
    // ... register handlers ...
    app.Start()
}
```

## Benefits

1. **No Code Duplication**: Common code lives in one place
2. **Smaller Generated Projects**: Only domain code is generated
3. **Easy Updates**: Update GoMeta, get improvements automatically
4. **Battle-Tested**: Shared packages are thoroughly tested
5. **Consistent Behavior**: All projects behave the same way

## Vendoring (Optional)

Projects can copy shared packages locally for customization:

```bash
gometa vendor
```

This copies `pkg/shared/*` to `app/pkg/*` and updates imports.

**When to Vendor**:
- Need project-specific customizations
- Production deployments requiring stability
- Custom database pooling or logging formats
- Air-gapped environments

See [../../SHARED_PACKAGES.md](../../SHARED_PACKAGES.md) for complete vendoring documentation.

## Configuration

Shared packages read configuration from `gometa.yaml`:

```yaml
database:
  dialect: "postgres"
  dsn: "postgres://localhost/myapp"
  max_open_conns: 25
  max_idle_conns: 5

logging:
  level: "info"         # debug, info, warn, error
  format: "json"        # json, text
  output: "stdout"      # stdout, file path

server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s
```

## Testing

Shared packages have comprehensive test coverage:

```bash
# Test all shared packages
go test ./pkg/shared/...

# Test with coverage
go test -cover ./pkg/shared/...
```

Coverage targets:
- `database/`: >90%
- `logger/`: >85%
- `provider/`: >90%

## Dependencies

- `gorm.io/gorm` - ORM for database package
- `gorm.io/driver/*` - Database drivers
- `github.com/labstack/echo/v4` - Web framework for provider
- `github.com/spf13/viper` - Configuration (indirect)

## Versioning

Shared packages follow GoMeta versioning. Breaking changes only in major versions.

**Current**: v1.0.0

## See Also

- [SHARED_PACKAGES.md](../../SHARED_PACKAGES.md) - Complete shared packages documentation
- [cmd/vendor.go](../../cmd/vendor.go) - Vendor command implementation
- [ARCHITECTURE.md](../../ARCHITECTURE.md) - Shared packages in architecture
