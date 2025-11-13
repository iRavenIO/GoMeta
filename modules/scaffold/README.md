# scaffold - Project Scaffolding Module

## Overview

The `scaffold` module generates the foundational project structure and boilerplate code for GoMeta applications, including Echo server setup, route registration, and main.go file generation.

## Purpose

This module creates the initial project scaffolding and ongoing maintenance of server configuration files. It bridges generated domain code (handlers, services) with the web framework (Echo) by automatically wiring up routes and dependencies.

## Key Components

### RouteGenerator

The core component that generates route registration code for the Echo web framework.

**File**: `route_generator.go`

**Responsibilities**:
- Parse parsed model metadata
- Generate Echo route registration code
- Create main.go with server configuration
- Wire up handlers with HTTP routes
- Apply middleware and CORS settings

### Module Interface

Implements `core.Module`:

```go
type RouteGenerator struct{}

func (g *RouteGenerator) Name() string {
    return "route-generator"
}

func (g *RouteGenerator) DependsOn() []string {
    return []string{"parser", "generator"}
}

func (g *RouteGenerator) Priority() int {
    return core.PriorityNormal + 1  // Run after generator
}
```

## Generated Files

### Main Server File

**Path**: `app/main.go`

**Contents**:
- Echo server initialization
- Route registration for all models
- Middleware configuration
- CORS setup
- Graceful shutdown handling
- Database connection management

**Example**:
```go
package main

import (
    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
    "github.com/kousha/gometa/pkg/shared/database"
    "github.com/kousha/gometa/pkg/shared/logger"
)

func main() {
    e := echo.New()

    // Middleware
    e.Use(middleware.Logger())
    e.Use(middleware.Recover())
    e.Use(middleware.CORS())

    // Initialize database
    db, err := database.Connect()
    if err != nil {
        log.Fatal(err)
    }

    // Register routes
    RegisterUserRoutes(e, db)
    RegisterProductRoutes(e, db)

    // Start server
    e.Logger.Fatal(e.Start(":8080"))
}
```

### Route Registration Functions

For each model with `@http` annotations, the scaffold module generates route registration:

```go
// RegisterUserRoutes registers all user-related routes
func RegisterUserRoutes(e *echo.Echo, db *gorm.DB) {
    repo := user.NewRepository(db)
    service := user.NewService(repo)
    handler := user.NewHandler(service)

    // REST endpoints
    e.GET("/users", handler.List)
    e.GET("/users/:id", handler.Get)
    e.POST("/users", handler.Create)
    e.PUT("/users/:id", handler.Update)
    e.DELETE("/users/:id", handler.Delete)
}
```

## Processing Pipeline

1. **Read Parsed Models**
   ```go
   models := ctx.Get("parsed_models").([]*parser.ModelMetadata)
   ```

2. **Extract HTTP Metadata**
   - Identify models with `@http` annotations
   - Determine HTTP methods (GET, POST, PUT, DELETE)
   - Extract route paths
   - Identify custom handlers

3. **Generate Route Registration**
   - Create route registration functions
   - Wire up handler → service → repository
   - Apply middleware if specified

4. **Generate Main File**
   - Combine all route registrations
   - Add server configuration
   - Include database initialization

5. **Write Files**
   - Write `app/main.go`
   - Format with `gofmt`

## Configuration

Scaffold generation is configured via `gometa.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080

paths:
  generated: "./app/domain"

scaffold:
  include_cors: true
  include_logger: true
  graceful_shutdown: true
```

## Usage Example

### Input: Model with @http Annotation

```go
// app/pkg/model/user.go

// @gometa:model
// @http:resource=/users
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

### Output: Generated main.go

```go
package main

import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "time"

    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
    "myapp/app/domain/user"
    "github.com/kousha/gometa/pkg/shared/database"
    "github.com/kousha/gometa/pkg/shared/logger"
)

func main() {
    log := logger.New()

    // Database
    db, err := database.Connect()
    if err != nil {
        log.Fatal("Database connection failed", "error", err)
    }

    // Echo instance
    e := echo.New()
    e.Use(middleware.Logger())
    e.Use(middleware.Recover())
    e.Use(middleware.CORS())

    // Register routes
    RegisterUserRoutes(e, db, log)

    // Graceful shutdown
    go func() {
        if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
            log.Fatal("Server failed", "error", err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, os.Interrupt)
    <-quit

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := e.Shutdown(ctx); err != nil {
        log.Fatal("Server shutdown failed", "error", err)
    }
}

func RegisterUserRoutes(e *echo.Echo, db *gorm.DB, log logger.Logger) {
    repo := user.NewRepository(db)
    service := user.NewService(repo)
    handler := user.NewHandler(service, log)

    e.GET("/users", handler.List)
    e.GET("/users/:id", handler.Get)
    e.POST("/users", handler.Create)
    e.PUT("/users/:id", handler.Update)
    e.DELETE("/users/:id", handler.Delete)
}
```

## Templates

Templates are located in `scaffold/templates/`:

| Template | Purpose |
|----------|---------|
| `main.go.tmpl` | Main server file template |
| `routes.go.tmpl` | Route registration template |
| `middleware.go.tmpl` | Custom middleware template |

## Dependencies

- **parser**: Provides parsed model metadata
- **generator**: Generates handler/service/repository code
- **Echo**: Web framework for routes
- **shared/database**: Database connection
- **shared/logger**: Logging utilities

## Module Execution

**Priority**: `PriorityNormal + 1` (runs after generator)

**Lifecycle**:
1. `Init()`: Initialize module, validate configuration
2. `Process()`: Generate scaffolding files
3. `Shutdown()`: Cleanup (no-op)

## Testing

Test the scaffold module:

```bash
go test ./modules/scaffold/...
```

Tests verify:
- Route generation for different HTTP methods
- Proper dependency wiring
- Middleware application
- Configuration options

## Error Handling

Common errors:
- **Missing dependencies**: Ensure parser/generator run first
- **Invalid annotations**: Check `@http` syntax in models
- **Template errors**: Verify template files exist
- **File write errors**: Check permissions on output directory

## See Also

- [modules/parser/](../parser/) - Model parsing
- [modules/generator/](../generator/) - Code generation
- [pkg/shared/](../../pkg/shared/) - Shared runtime packages
- [CLAUDE.md](../../CLAUDE.md) - Architecture overview
