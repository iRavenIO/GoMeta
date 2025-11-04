# GoMeta User Guide

**Version**: 1.0.0
**Last Updated**: 2025-11-04
**Audience**: Developers using GoMeta for code generation

---

## Table of Contents

1. [Introduction](#introduction)
2. [Getting Started](#getting-started)
3. [Core Concepts](#core-concepts)
4. [Your First Model](#your-first-model)
5. [Generating Code](#generating-code)
6. [Working with Modules](#working-with-modules)
7. [Advanced Features](#advanced-features)
8. [Best Practices](#best-practices)
9. [Troubleshooting](#troubleshooting)
10. [Recipes](#recipes)

---

## Introduction

### What is GoMeta?

GoMeta is a modular, extensible code generation framework for Go that transforms annotated struct definitions into complete, production-ready applications. It generates:

- **Database models** with GORM integration
- **HTTP handlers** (CRUD operations)
- **Service layers** (business logic)
- **Database migrations** (up/down SQL)
- **Repositories** (data access patterns)
- **Validators** (input validation)
- **DTOs** (data transfer objects)
- **Tests** (unit and integration)

### Why GoMeta?

**Reduce Boilerplate**: Write struct definitions once, generate thousands of lines of code automatically.

**Maintain Consistency**: All generated code follows the same patterns and best practices.

**Stay in Control**: Full customization through templates and modules.

**Production Ready**: 91.4% test coverage, zero vulnerabilities, comprehensive error handling.

### Key Features

- ✅ **Modular Architecture**: Pipeline-based execution with DAG dependency resolution
- ✅ **Annotation-Driven**: Simple `@model`, `@table`, `@http` directives
- ✅ **Template-Based**: Fully customizable code generation
- ✅ **Type-Safe**: Leverages Go's type system
- ✅ **Plugin System**: Extend with custom modules
- ✅ **RBAC Built-in**: Role-based access control generation
- ✅ **Migration Management**: Version tracking and rollback support

---

## Getting Started

### Prerequisites

- **Go 1.24.0+** installed
- Basic understanding of Go structs and tags
- Familiarity with HTTP APIs (optional)

### Installation

#### Option 1: Download Binary

```bash
# Download latest release
curl -L https://github.com/yourusername/gometa/releases/latest/download/gometa-$(uname -s)-$(uname -m) -o gometa

# Make executable
chmod +x gometa

# Move to PATH
sudo mv gometa /usr/local/bin/
```

#### Option 2: Build from Source

```bash
# Clone repository
git clone https://github.com/yourusername/gometa.git
cd gometa

# Build
go build -o bin/gometa .

# Run
./bin/gometa --version
```

### Project Setup

Create a new GoMeta project:

```bash
# Create project directory
mkdir my-app && cd my-app

# Initialize Go module
go mod init github.com/yourusername/my-app

# Create required directories
mkdir -p app generated templates plugins

# Create configuration file
cat > gometa.yaml <<EOF
project:
  name: "my-app"
  module: "github.com/yourusername/my-app"
  root: "."

paths:
  models: "./app"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"

logging:
  level: "info"
  format: "text"
  output: "stdout"

plugins:
  enabled: false
  autoload: false
EOF
```

### Directory Structure

```
my-app/
├── gometa.yaml          # Configuration file
├── app/                 # Your model definitions
│   └── models.go
├── generated/           # Generated code (auto-created)
│   ├── models/
│   ├── handlers/
│   ├── services/
│   ├── repositories/
│   └── migrations/
├── templates/           # Custom templates (optional)
└── plugins/             # Custom plugins (optional)
```

---

## Core Concepts

### Models

**Models** are Go structs with special annotations that tell GoMeta what to generate.

```go
// @model table=users generate=crud,api
type User struct {
    ID    int    `json:"id" db:"id"`
    Name  string `json:"name" db:"name"`
    Email string `json:"email" db:"email"`
}
```

### Annotations

**Annotations** are comments that configure code generation:

- `@model` - Declares a struct as a GoMeta model
- `@table` - Database configuration
- `@http` - HTTP API configuration
- `@policy` - RBAC policy configuration

### Modules

**Modules** are pipeline stages that process your models:

1. **Parser**: Extracts struct definitions and annotations
2. **Generator**: Creates code from templates
3. **Builder**: Compiles generated code
4. **Migration**: Manages database schema
5. **Policy**: Generates RBAC rules

### Pipeline

GoMeta executes modules in **dependency order**:

```
Parser → Generator → Builder → Migration → Policy
```

Each module receives data from previous modules via a shared **Context**.

---

## Your First Model

Let's create a simple blog post model:

### Step 1: Define the Model

Create `app/models.go`:

```go
package app

// @model table=posts generate=crud,api,migration
// @http path=/api/posts methods=GET,POST,PUT,DELETE auth=required
// @policy resource=post actions=read,write,delete roles=admin,author
type Post struct {
    ID        int    `json:"id" db:"id" gorm:"primaryKey"`
    Title     string `json:"title" db:"title" gorm:"not null"`
    Content   string `json:"content" db:"content" gorm:"type:text"`
    AuthorID  int    `json:"author_id" db:"author_id"`
    Published bool   `json:"published" db:"published" gorm:"default:false"`
}
```

### Step 2: Run GoMeta

```bash
./bin/gometa
```

### Step 3: Check Generated Files

GoMeta creates:

```
generated/
├── models/
│   └── post.go              # GORM model
├── handlers/
│   └── post_handler.go      # HTTP CRUD handlers
├── services/
│   └── post_service.go      # Business logic
├── repositories/
│   └── post_repository.go   # Data access
├── migrations/
│   ├── 20250104_000001_create_posts.up.sql
│   └── 20250104_000001_create_posts.down.sql
└── validators/
    └── post_validator.go    # Input validation
```

### Step 4: Use Generated Code

```go
package main

import (
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    "github.com/yourusername/my-app/generated/handlers"
    "github.com/yourusername/my-app/generated/repositories"
    "github.com/yourusername/my-app/generated/services"
)

func main() {
    // Setup database
    db, err := gorm.Open(/* ... */)
    if err != nil {
        panic(err)
    }

    // Initialize layers
    repo := repositories.NewPostRepository(db)
    svc := services.NewPostService(repo)
    handler := handlers.NewPostHandler(svc)

    // Setup router
    router := gin.Default()

    posts := router.Group("/api/posts")
    {
        posts.GET("", handler.List)
        posts.GET("/:id", handler.GetByID)
        posts.POST("", handler.Create)
        posts.PUT("/:id", handler.Update)
        posts.DELETE("/:id", handler.Delete)
    }

    router.Run(":8080")
}
```

---

## Generating Code

### Generation Targets

GoMeta supports 8 generation targets:

| Target | Description | Files Generated |
|--------|-------------|-----------------|
| `model` | Database model with GORM tags | `generated/models/*.go` |
| `handler` | HTTP CRUD handlers | `generated/handlers/*_handler.go` |
| `service` | Business logic layer | `generated/services/*_service.go` |
| `repository` | Data access layer | `generated/repositories/*_repository.go` |
| `migration` | SQL up/down migrations | `generated/migrations/*.sql` |
| `validator` | Input validation | `generated/validators/*_validator.go` |
| `dto` | Data transfer objects | `generated/dtos/*_dto.go` |
| `test` | Unit tests | `generated/tests/*_test.go` |

### Specifying Targets

Use the `generate` parameter in `@model`:

```go
// Generate only models and migrations
// @model table=users generate=model,migration
type User struct { /* ... */ }

// Generate everything
// @model table=posts generate=crud,api,migration,test
type Post struct { /* ... */ }
```

**Aliases**:
- `crud` = `model`, `repository`, `service`
- `api` = `handler`, `dto`, `validator`

### Configuration Options

#### Database Configuration

```go
// @table name=users schema=public index=email,username
type User struct {
    Email    string `json:"email" db:"email"`
    Username string `json:"username" db:"username"`
}
```

#### HTTP Configuration

```go
// @http path=/api/users methods=GET,POST,PUT,DELETE auth=required
type User struct { /* ... */ }
```

#### Policy Configuration

```go
// @policy resource=user actions=read,write,delete roles=admin,user
type User struct { /* ... */ }
```

---

## Working with Modules

### Understanding the Pipeline

GoMeta's modular architecture consists of:

```
┌─────────┐    ┌───────────┐    ┌─────────┐    ┌───────────┐
│ Parser  │───▶│ Generator │───▶│ Builder │───▶│ Migration │
└─────────┘    └───────────┘    └─────────┘    └───────────┘
     │                │                               │
     │                │                               │
     ▼                ▼                               ▼
  Models          Code Files                    Migrations
```

### Module Lifecycle

Each module has a lifecycle:

1. **Init**: Initialize module (load config, setup)
2. **Process**: Perform main work (parse, generate, etc.)
3. **Shutdown**: Cleanup resources

### Context

Modules communicate via a shared **Context**:

```go
// Parser stores models
ctx.Set("parser.models", models)

// Generator retrieves models
models, ok := ctx.Get("parser.models")
```

### EventBus

Modules emit events:

```go
// Subscribe to parser completion
ctx.EventBus.Subscribe("parser.complete", func(e Event) {
    fmt.Println("Parsing complete")
})
```

---

## Advanced Features

### Custom Templates

Override default templates with your own:

1. Create template file in `templates/` directory:

```go
// templates/model.tmpl
package models

// {{ .Model.Name }} represents {{ .Model.Table }} table
type {{ .Model.Name }} struct {
    {{- range .Model.Fields }}
    {{ .Name }} {{ .Type }} `{{ .Tags }}`
    {{- end }}
}
```

2. Run GoMeta - it automatically uses custom templates

### Plugins

Extend GoMeta with custom modules:

```go
// plugins/mymodule/mymodule.go
package mymodule

type MyModule struct{}

func (m *MyModule) Name() string {
    return "mymodule"
}

func (m *MyModule) DependsOn() []string {
    return []string{"parser"}
}

func (m *MyModule) Process(ctx *core.Context) error {
    // Your custom logic
    return nil
}
```

Enable in configuration:

```yaml
plugins:
  enabled: true
  autoload: true
```

### Migration Management

#### Apply Migrations

```bash
gometa migrate up
```

#### Rollback Last Migration

```bash
gometa migrate down
```

#### Rollback to Specific Version

```bash
gometa migrate down --target=20250104_000001
```

#### Check Migration Status

```bash
gometa migrate status
```

### RBAC Policies

Generate RBAC policies:

```go
// @policy resource=post actions=read,write,delete roles=admin,author
// @policy resource=post actions=read roles=user
type Post struct { /* ... */ }
```

Export policies:

```bash
gometa policy export --format=yaml --output=policies.yaml
```

---

## Best Practices

### Model Design

**✅ DO**:
- Use clear, descriptive struct names
- Include GORM tags for database mapping
- Add JSON tags for API serialization
- Document complex fields

**❌ DON'T**:
- Mix concerns (keep models focused)
- Use ambiguous field names
- Omit validation tags

### Annotation Guidelines

```go
// ✅ GOOD: Clear, specific annotations
// @model table=users generate=crud,api,migration
// @http path=/api/users methods=GET,POST auth=required
// @policy resource=user actions=read,write roles=admin
type User struct { /* ... */ }

// ❌ BAD: Missing configuration
// @model
type User struct { /* ... */ }
```

### Code Organization

Organize your project:

```
my-app/
├── app/
│   ├── models.go        # All models in one file
│   └── types.go         # Custom types
├── generated/           # Never edit manually
├── internal/            # Custom business logic
└── cmd/
    └── main.go          # Application entry point
```

### Testing Strategy

1. **Unit Tests**: Test generated code automatically
2. **Integration Tests**: Test module interactions
3. **End-to-End Tests**: Test complete workflows

### Version Control

Add to `.gitignore`:

```
generated/
*.log
tmp/
```

Commit configuration:

```
gometa.yaml
app/
templates/
```

### Performance Tips

1. **Use Connection Pooling**: Configure GORM connection pool
2. **Enable Caching**: Cache frequently accessed data
3. **Optimize Queries**: Use eager loading for relationships
4. **Index Properly**: Add database indexes for search fields

---

## Troubleshooting

### Common Issues

#### GoMeta doesn't generate anything

**Problem**: No output files created

**Solution**:
1. Check `gometa.yaml` paths are correct
2. Verify models have `@model` annotation
3. Run with debug logging: `gometa --log-level=debug`

#### Generated code doesn't compile

**Problem**: Compilation errors in generated code

**Solution**:
1. Run `go mod tidy` to sync dependencies
2. Check import paths match your module name
3. Verify struct field types are supported

#### Migrations fail to apply

**Problem**: Database migration errors

**Solution**:
1. Check database connection string
2. Verify database user has CREATE permissions
3. Review migration SQL for syntax errors
4. Check migration history table exists

#### Circular dependency detected

**Problem**: Module dependency cycle

**Solution**:
- GoMeta auto-detects and reports circular dependencies
- Review `DependsOn()` in custom modules
- Remove unnecessary dependencies

### Debug Mode

Enable detailed logging:

```yaml
logging:
  level: "debug"
  format: "json"
```

### Getting Help

1. **Documentation**: Check API docs and examples
2. **GitHub Issues**: Search existing issues
3. **Community**: Join discussions
4. **Support**: Contact maintainers

---

## Recipes

### Recipe 1: Blog Application

Complete blog with posts, comments, and authors:

```go
// @model table=authors generate=crud,api
type Author struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

// @model table=posts generate=crud,api,migration
// @http path=/api/posts methods=GET,POST,PUT,DELETE
type Post struct {
    ID       int    `json:"id"`
    Title    string `json:"title"`
    Content  string `json:"content"`
    AuthorID int    `json:"author_id"`
}

// @model table=comments generate=crud,api
type Comment struct {
    ID      int    `json:"id"`
    PostID  int    `json:"post_id"`
    Author  string `json:"author"`
    Content string `json:"content"`
}
```

### Recipe 2: E-commerce

Products with categories and inventory:

```go
// @model table=categories generate=crud,api
type Category struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

// @model table=products generate=crud,api,migration
// @http path=/api/products methods=GET,POST,PUT,DELETE
// @policy resource=product actions=read roles=user
// @policy resource=product actions=write,delete roles=admin
type Product struct {
    ID          int     `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    CategoryID  int     `json:"category_id"`
    Stock       int     `json:"stock"`
}
```

### Recipe 3: Multi-tenant SaaS

Organizations with users and subscriptions:

```go
// @model table=organizations generate=crud,api
// @policy resource=organization actions=read,write,delete roles=owner
type Organization struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
    Plan string `json:"plan"`
}

// @model table=users generate=crud,api,migration
// @http path=/api/users methods=GET,POST,PUT,DELETE auth=required
// @policy resource=user actions=read,write roles=admin,owner
type User struct {
    ID             int    `json:"id"`
    Email          string `json:"email"`
    OrganizationID int    `json:"organization_id"`
    Role           string `json:"role"`
}
```

---

## Next Steps

### Learn More

- **[API Reference](./API_REFERENCE.md)** - Complete API documentation
- **[Core API](./CORE_API.md)** - Core component details
- **[Module API](./MODULE_API.md)** - Module specifications
- **[Architecture](../ARCHITECTURE.md)** - System design
- **[Examples](../examples/)** - Sample projects

### Contribute

GoMeta is open source! Contributions welcome:

1. Fork repository
2. Create feature branch
3. Make changes with tests
4. Submit pull request

### Stay Updated

- **GitHub**: Watch for releases
- **Changelog**: Review version updates
- **Roadmap**: See upcoming features

---

**Questions or feedback?** Open an issue on GitHub!

---

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
