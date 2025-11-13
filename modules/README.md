# modules - GoMeta Core Modules

## Overview

The `modules` directory contains all core modules that implement GoMeta's code generation pipeline. Each module implements the `core.Module` interface and performs a specific stage of the code generation process.

## Module Structure

```
modules/
├── parser/          # Go AST parsing and annotation extraction
├── generator/       # Code generation from templates
├── scaffold/        # Project scaffolding and main.go generation
├── template/        # Template engine with 200+ functions
├── builder/         # Binary compilation
├── migration/       # Database migration generation
├── commandreg/      # CLI command registration
├── compiler/        # Compilation orchestration
├── admin/           # Admin panel generation
├── policy/          # Access policy generation
├── cli/             # CLI utilities
└── plugin/          # Plugin system module
```

## Execution Order

Modules execute in dependency order determined by the runtime:

```
config → parser → [template, migration] → generator → scaffold → builder
```

## Module Interface

All modules implement:

```go
type Module interface {
    Name() string           // Unique identifier
    DependsOn() []string    // Module dependencies
    Priority() int          // Execution priority
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

## See Individual Module READMEs

- [parser/](./parser/) - AST parsing and metadata extraction
- [generator/](./generator/) - Code generation
- [scaffold/README.md](./scaffold/README.md) - Project scaffolding
- [template/README.md](./template/README.md) - Template engine
- [builder/](./builder/) - Binary compilation
- [migration/](./migration/) - Database migrations
- [commandreg/README.md](./commandreg/README.md) - Command registration
- [plugin/](./plugin/) - Plugin system

## See Also

- [CLAUDE.md](../CLAUDE.md) - Module architecture and patterns
- [PROJECT_STRUCTURE.md](../PROJECT_STRUCTURE.md) - Project organization
