# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

GoMeta is a modular, extensible code generation framework for Go that automatically generates complete applications from simple model definitions. It parses Go structs with annotations and generates database migrations, RESTful APIs, CLI commands, admin dashboards, and authorization layers.

## Project Structure

```
/Users/kousha/Sites/Local/GoMeta/
├── GoMeta/                    # Project source code
│   ├── core/                  # Core runtime, registry, context, and module interface
│   ├── modules/               # Pipeline modules (parser, generator, builder, etc.)
│   ├── plugins/               # Dynamic plugin extensions
│   ├── templates/             # Code generation templates
│   ├── database/migrations/   # Database migration files
│   ├── generated/             # Auto-generated code output
│   ├── bin/                   # Compiled binaries
│   ├── go.mod                 # Module definition
│   └── main.go                # Entry point
└── *.md files                 # Documentation in root directory
```

**Important**: All Go code lives in `GoMeta/` subdirectory. Documentation files (*.md) are in the root directory.

## Build Commands

### Build the binary
```bash
cd GoMeta
go build -o bin/gometa .
```

### Run the application
```bash
cd GoMeta
./bin/gometa
# or
go run main.go
```

### Run tests
```bash
cd GoMeta
go test ./...
```

### Format code
```bash
cd GoMeta
goimports -w .
go fmt ./...
```

### Add dependencies
```bash
cd GoMeta
go get <package>
go mod tidy
```

## Architecture

### Core Pipeline

GoMeta uses a **pipeline-based modular architecture** where code generation flows through sequential stages:

1. **Parser** → Reads Go model files, extracts struct definitions, annotations, and tags
2. **Template Engine** → Loads and prepares templates
3. **Generator** → Applies templates to metadata to generate code
4. **Builder** → Compiles generated code into binary artifacts

Each stage is a **Module** that implements this interface:

```go
type Module interface {
    Name() string
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

### Shared Context

All modules communicate through a shared `Context` (`core/context.go`):
- Thread-safe data storage via `Set()` and `Get()` methods
- Propagates configuration, logger, and metadata between modules
- Each module reads/writes data like `models`, `templates`, `plugins`, `output`

### Module Lifecycle

The `Runtime` (`core/runtime.go`) manages module execution:
1. Register modules via `runtime.Register(module)`
2. Initialize all modules in sequence (`Init()`)
3. Process each module (`Process()`)
4. Shutdown in reverse order (`Shutdown()`)

### Current Modules

| Module | Location | Status | Purpose |
|--------|----------|--------|---------|
| parser | `modules/parser/` | ✓ Implemented | Parse model files and extract metadata |
| generator | `modules/generator/` | Planned | Generate code from templates |
| builder | `modules/builder/` | Planned | Compile generated code |
| template | `modules/template/` | Planned | Template engine and injection |
| policy | `modules/policy/` | Planned | Authorization rule generation |
| admin | `modules/admin/` | Planned | Admin UI metadata generation |
| cli | `modules/cli/` | Planned | CLI command registration |

## Model Definition System

Models are Go structs with special annotations:

```go
// @model: User
// @table: users
// @policy: default=owner
// @http: base=/api/users
type User struct {
    ID    uint   `db:"id" gorm:"primaryKey" myfw:"label=ID"`
    Name  string `db:"name" validate:"required" myfw:"label=Full Name"`
    Email string `db:"email" validate:"required,email" myfw:"unique"`
}
```

**Directive Comments**: Special `@model`, `@table`, `@http`, `@policy` comments define metadata
**Field Tags**: `db`, `gorm`, `validate`, `myfw` tags control database mapping, validation, and UI

## Technology Stack

### Core Libraries (Planned)
- **AST Parsing**: `go/ast`, `go/parser`, `go/types` (standard library)
- **Code Generation**: `text/template` (standard library) + `dave/jennifer` for complex Go code
- **CLI Framework**: `spf13/cobra`
- **Configuration**: `spf13/viper`
- **Validation**: `go-playground/validator`
- **Plugins**: `hashicorp/go-plugin` (RPC-based process isolation)
- **Migrations**: `golang-migrate/migrate`
- **Logging**: `log/slog` (standard library)

### Current Dependencies
Check `GoMeta/go.mod` for current dependencies. As of now, only Go 1.24.0 is required.

## Plugin System

GoMeta supports dynamic plugins using `hashicorp/go-plugin`:
- **Process isolation**: Plugins run in separate processes (can't crash main application)
- **Extension points**: `before.parse`, `after.parse`, `before.generate`, `after.generate`
- **Plugin interface**: Extends base `Module` interface with lifecycle hooks

## Code Generation Flow

1. **Parse**: Read `.go` files → AST → Extract structs, comments, tags → Output JSON metadata
2. **Validate**: Metadata → Validation rules → Validated metadata
3. **Transform**: Metadata + Templates → Code structures
4. **Generate**: Code structures → Formatted `.go` files
5. **Build**: Generated files → Compiler → Binary

## Working Directory

Always ensure you're in the correct directory:
- **For go commands**: Work from `/Users/kousha/Sites/Local/GoMeta/GoMeta/`
- **For documentation**: Work from `/Users/kousha/Sites/Local/GoMeta/`

Example:
```bash
# Build
cd /Users/kousha/Sites/Local/GoMeta/GoMeta
go build -o bin/gometa .

# Edit docs
cd /Users/kousha/Sites/Local/GoMeta
# edit *.md files here
```

## Development Guidelines

### Adding a New Module

1. Create directory: `modules/<module-name>/`
2. Implement `core.Module` interface
3. Register in `main.go`: `runtime.Register(yourmodule.New())`
4. Module should read/write to context: `ctx.Set("key", value)` / `ctx.Get("key")`

### Module Development Pattern

```go
package yourmodule

import "github.com/kousha/gometa/core"

type YourModule struct{}

func New() *YourModule {
    return &YourModule{}
}

func (m *YourModule) Name() string {
    return "yourmodule"
}

func (m *YourModule) Init(ctx *core.Context) error {
    ctx.Logger.Println("Initializing yourmodule")
    return nil
}

func (m *YourModule) Process(ctx *core.Context) error {
    // Read from context
    data := ctx.Get("some_key")

    // Do work
    result := doWork(data)

    // Write to context
    ctx.Set("output_key", result)
    return nil
}

func (m *YourModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Println("Shutting down yourmodule")
    return nil
}
```

### Error Handling

- Return errors from module methods; Runtime will handle logging
- Use `fmt.Errorf()` with context: `fmt.Errorf("failed to parse %s: %w", filename, err)`
- Log informational messages via `ctx.Logger`

### Testing Modules

- Create `*_test.go` files alongside module code
- Use `core.NewContext()` with test config and logger
- Test each lifecycle method independently
- Use table-driven tests for multiple scenarios

## Generated Code Organization

```
GoMeta/generated/
├── meta/              # JSON metadata from parser
│   └── models.json
├── http/              # HTTP controllers and routes
│   ├── controller_user.go
│   └── routes.go
└── admin/             # Admin UI metadata
    └── user_admin.json
```

## Import Path Pattern

All imports use: `github.com/kousha/gometa/<package>`

Examples:
```go
import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/modules/parser"
)
```

## Configuration

Default configuration (see `core/config.go`):
- **ProjectRoot**: `.` (current directory)
- **ModelDir**: `./app` (where model definitions live)
- **GeneratedDir**: `./generated` (output directory)
- **TemplatesDir**: `./templates` (template files)

## Key Design Principles

1. **Deterministic**: Same input always produces same output
2. **Modular**: Each module operates independently through shared context
3. **Extensible**: Plugins add functionality without core changes
4. **AI-Friendly**: All metadata stored as structured JSON/YAML
5. **Type-Safe**: Leverage Go's type system throughout

## Documentation Files

Reference these documents for detailed information:
- `README.md` - Project overview and quick start
- `ARCHITECTURE.md` - Detailed architecture specification
- `MODULES.md` - Module system documentation
- `MODEL_SPEC.md` - Model annotation specification
- `PLUGIN_SYSTEM.md` - Plugin development guide
- `TECHNOLOGY_STACK.md` - Library selection and rationale
- `DEVELOPMENT_PHASES.md` - Development roadmap
