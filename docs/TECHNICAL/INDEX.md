---
title: INDEX
type: technical-reference
description: Comprehensive documentation for index
audience:
- developers
- architects
- ai-systems
tags:
- index
- bash
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - "\U0001F4CB Overview"
  - "\U0001F680 Quick Start"
  - "\U0001F4DA Core Documentation"
  - "\U0001F3AF Documentation by Use Case"
  - "\U0001F4D6 Reading Order"
  - "\U0001F4C2 File Organization"
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for index
language: bash
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - "\U0001F4CB Overview"
  - "\U0001F680 Quick Start"
  - "\U0001F4DA Core Documentation"
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GoMeta - Complete Documentation Index

## 📋 Overview

This index provides a complete guide to all GoMeta documentation. Start here to navigate the project.

---

## 🚀 Quick Start

**New to GoMeta?** Start here:

1. **[README.md](./README.md)** - Project introduction and overview
2. **[PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md)** - Executive summary with accomplishments
3. **[GETTING_STARTED.md](./GETTING_STARTED.md)** - Developer quick start guide

---

## 📚 Core Documentation

### Architecture & Design

#### [ARCHITECTURE.md](./ARCHITECTURE.md)

**What it covers**: Complete architecture specification

- System architecture diagram
- Core components (Runtime, Context, Registry, Module)
- Module pipeline flow
- Plugin system architecture
- Metadata schema
- Template system design
- Error handling strategy
- Data flow patterns

**When to read**: Understanding how GoMeta works internally

#### [TECHNOLOGY_STACK.md](./TECHNOLOGY_STACK.md)

**What it covers**: Technology choices and justification

- AST parsing libraries (go/ast, go/parser)
- Code generation tools (text/template, dave/jennifer)
- CLI framework (cobra)
- Configuration management (viper)
- Validation (go-playground/validator)
- Plugin system (hashicorp/go-plugin)
- Database migrations (golang-migrate)
- All supporting libraries with rationale

**When to read**: Understanding library selection decisions

#### [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md)

**What it covers**: 10-week implementation roadmap

- Phase 1: Core Foundation (Weeks 1-2)
- Phase 2: Essential Modules (Weeks 3-4)
- Phase 3: Plugin System (Weeks 5-6)
- Phase 4: Extension Modules (Weeks 7-8)
- Phase 5: Polish & Testing (Weeks 9-10)
- Detailed tasks, deliverables, and success metrics for each phase
- Testing strategy
- Risk mitigation

**When to read**: Planning development work or understanding project timeline

---

### Feature Specifications

#### [MODEL_SPEC.md](./MODEL_SPEC.md)

**What it covers**: Model annotation reference

- Supported annotations (@model, @table, @http, @policy, etc.)
- Tag syntax and usage
- Field-level directives
- Model-level configuration

**When to read**: Writing model definitions

#### [MODULES.md](./MODULES.md)

**What it covers**: Module system specification

- Module interface definition
- Built-in modules (Parser, Generator, Builder, etc.)
- Module lifecycle
- Module communication patterns

**When to read**: Creating new modules or understanding module system

#### [PLUGIN_SYSTEM.md](./PLUGIN_SYSTEM.md)

**What it covers**: Plugin development guide

- Plugin architecture
- Plugin interface
- RPC communication
- Plugin lifecycle
- Extension points
- Hot reload mechanism

**When to read**: Developing plugins or extending GoMeta

---

### API Documentation

#### [API_REFERENCE.md](../API_REFERENCE.md)

**What it covers**: Master API index and navigation guide

- Quick start with API usage
- Common patterns and examples
- Links to detailed API documentation
- Package overview
- Example functions reference

**When to read**: Starting to use the GoMeta API programmatically

#### [CORE_API.md](../CORE_API.md)

**What it covers**: Detailed core component API reference

- Module interface specification
- Context API (Set, Get, transactions)
- EventBus pub/sub system
- Registry and dependency resolution
- Runtime pipeline execution
- DAG-based module ordering
- Configuration system
- Logger structured logging
- Error handling patterns

**When to read**: Implementing modules or working with core components

#### [MODULE_API.md](../MODULE_API.md)

**What it covers**: Complete module API specifications

- **Parser Module**: Go source parsing and metadata extraction
- **Generator Module**: Template-based code generation
- **Migration Module**: Database migrations with versioning (PO-051) and rollback (PO-052)
- **Policy Module**: RBAC system with export (PO-053, PO-054) and middleware generation (PO-055)
- Context data contracts
- Event specifications
- Usage examples

**When to read**: Using specific modules or understanding module capabilities

#### Package Documentation (godoc)

**GoMeta-HTTP implementation includes comprehensive godoc documentation**:

- [core/doc.go](../../GoMeta-HTTP/core/doc.go) - Core package overview
- [errors/doc.go](../../GoMeta-HTTP/errors/doc.go) - Error handling system
- [modules/parser/doc.go](../../GoMeta-HTTP/modules/parser/doc.go) - Parser module
- [modules/generator/doc.go](../../GoMeta-HTTP/modules/generator/doc.go) - Generator module
- [modules/migration/doc.go](../../GoMeta-HTTP/modules/migration/doc.go) - Migration module
- [modules/policy/doc.go](../../GoMeta-HTTP/modules/policy/doc.go) - Policy module

**Browse locally**:
```bash
# Start godoc server
godoc -http=:6060

# Open browser to:
# http://localhost:6060/pkg/github.com/kousha/gometa/
```

**Example Functions**: The codebase includes executable Example functions demonstrating API usage:
```bash
# Run all examples
go test -v -run Example ./core/...
```

---

### Planning & Vision

#### [ROADMAP.md](./ROADMAP.md)

**What it covers**: Long-term project vision

- Current features
- Planned features
- Future enhancements
- Ecosystem development

**When to read**: Understanding project direction

---

## 🎯 Documentation by Use Case

### I want to

#### **Understand the Project**

1. [README.md](./README.md) - Start here
2. [PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md) - Current status
3. [ARCHITECTURE.md](./ARCHITECTURE.md) - How it works

#### **Start Contributing**

1. [GETTING_STARTED.md](./GETTING_STARTED.md) - Developer setup
2. [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md) - Current phase tasks
3. [ARCHITECTURE.md](./ARCHITECTURE.md) - Design decisions

#### **Write Models**

1. [MODEL_SPEC.md](./MODEL_SPEC.md) - Annotation reference
2. [README.md](./README.md) - Quick examples
3. Example projects (when available)

#### **Create a Module**

1. [MODULES.md](./MODULES.md) - Module specification
2. [CORE_API.md](../CORE_API.md) - Module interface and core APIs
3. [ARCHITECTURE.md](./ARCHITECTURE.md) - Module communication
4. [GETTING_STARTED.md](./GETTING_STARTED.md) - Module template

#### **Build a Plugin**

1. [PLUGIN_SYSTEM.md](./PLUGIN_SYSTEM.md) - Plugin guide
2. [ARCHITECTURE.md](./ARCHITECTURE.md) - Extension points
3. Example plugins (when available)

#### **Use the GoMeta API**

1. [API_REFERENCE.md](../API_REFERENCE.md) - Master API index
2. [CORE_API.md](../CORE_API.md) - Core components reference
3. [MODULE_API.md](../MODULE_API.md) - Module APIs
4. Package godoc files (core/doc.go, modules/*/doc.go)
5. Example functions (`go test -v -run Example ./core/...`)

#### **Understand Technology Choices**

1. [TECHNOLOGY_STACK.md](./TECHNOLOGY_STACK.md) - Library selection
2. [ARCHITECTURE.md](./ARCHITECTURE.md) - Architecture decisions
3. Research reports (in docs/)

#### **Plan Development Work**

1. [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md) - Roadmap
2. [PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md) - Current status
3. [ROADMAP.md](./ROADMAP.md) - Long-term vision

---

## 📖 Reading Order

### For New Contributors

**Week 1: Understanding**

1. [README.md](./README.md) - 5 minutes
2. [PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md) - 10 minutes
3. [ARCHITECTURE.md](./ARCHITECTURE.md) - 30 minutes
4. [GETTING_STARTED.md](./GETTING_STARTED.md) - 15 minutes

**Week 2: Deep Dive**
5. [TECHNOLOGY_STACK.md](./TECHNOLOGY_STACK.md) - 20 minutes
6. [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md) - Current phase only - 15 minutes
7. [MODULES.md](./MODULES.md) - 10 minutes
8. [API_REFERENCE.md](../API_REFERENCE.md) - API overview - 10 minutes

**Week 3: Specialization**
9. [CORE_API.md](../CORE_API.md) - If working on core - 25 minutes
10. [MODULE_API.md](../MODULE_API.md) - If working on modules - 20 minutes
11. [PLUGIN_SYSTEM.md](./PLUGIN_SYSTEM.md) - If working on plugins - 15 minutes
12. [MODEL_SPEC.md](./MODEL_SPEC.md) - If working on parser - 10 minutes

### For Users

1. [README.md](./README.md)
2. [MODEL_SPEC.md](./MODEL_SPEC.md)
3. Example projects
4. [PLUGIN_SYSTEM.md](./PLUGIN_SYSTEM.md) - If extending

### For Architects/Decision Makers

1. [PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md)
2. [ARCHITECTURE.md](./ARCHITECTURE.md)
3. [TECHNOLOGY_STACK.md](./TECHNOLOGY_STACK.md)
4. [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md)
5. [ROADMAP.md](./ROADMAP.md)

---

## 📂 File Organization

```text
GoMeta/
├── INDEX.md                      # This file - documentation index
├── README.md                     # Project introduction
├── PROJECT_SUMMARY.md            # Executive summary
├── GETTING_STARTED.md            # Developer quick start
│
├── ARCHITECTURE.md               # System architecture
├── TECHNOLOGY_STACK.md           # Library choices
├── DEVELOPMENT_PHASES.md         # Implementation roadmap
├── ROADMAP.md                    # Long-term vision
│
├── MODEL_SPEC.md                 # Model annotation reference
├── MODULES.md                    # Module system spec
├── PLUGIN_SYSTEM.md              # Plugin development guide
│
├── core/                         # Core runtime
│   ├── context.go
│   ├── runtime.go
│   ├── registry.go
│   ├── config.go
│   └── module.go
│
├── modules/                      # Built-in modules
│   ├── parser/
│   ├── generator/
│   ├── template/
│   ├── builder/
│   ├── migration/
│   ├── policy/
│   ├── admin/
│   └── cli/
│
├── plugins/                      # Plugin system
│   ├── manager.go
│   ├── loader.go
│   └── sdk/
│
├── templates/                    # Built-in templates
│   ├── http/
│   ├── cli/
│   └── admin/
│
├── examples/                     # Example projects
│   ├── blog/
│   └── api/
│
├── docs/                         # Additional documentation
│   └── research/                 # Research reports
│
└── test/                         # Test infrastructure
    ├── integration/
    ├── golden/
    └── fixtures/
```text

---

## 🔍 Quick Reference

### Current Project Status

- **Version**: v0.1.0-alpha
- **Phase**: Phase 1 - Core Foundation (Week 1)
- **Go Version**: 1.23+
- **Status**: 🚧 Active Development

### Technology Stack

| Component | Library | Stars |
|-----------|---------|-------|
| AST Parsing | go/ast + go/parser | Standard Library |
| Code Gen | text/template + dave/jennifer | Built-in + 3.6k ⭐ |
| CLI | spf13/cobra | 42.3k ⭐ |
| Config | spf13/viper | 29.5k ⭐ |
| Validation | go-playground/validator | 19.2k ⭐ |
| Plugins | hashicorp/go-plugin | 5.7k ⭐ |
| Migrations | golang-migrate/migrate | 17.6k ⭐ |

### Key Concepts

- **Models**: Go structs with annotations that define behavior
- **Modules**: Independent components implementing the Module interface
- **Context**: Thread-safe shared state between modules
- **Pipeline**: Sequential execution flow (Parse → Generate → Build)
- **Plugins**: RPC-based extensions with process isolation
- **Templates**: Code generation templates with composition support
- **Metadata**: JSON/YAML representation of parsed models

### Important Commands

```bash
# Development
go test ./...                    # Run all tests
go test -race ./...              # Check for race conditions
golangci-lint run                # Run linter
go build -o bin/gometa           # Build binary

# Running GoMeta
./bin/gometa                     # Run framework
./bin/gometa generate            # Generate code (future)
./bin/gometa --help              # Show help (future)
```text

---

## 📝 Documentation Standards

All documentation follows these conventions:

- **Markdown format** with GitHub-flavored extensions
- **Code examples** in Go unless otherwise specified
- **Links** use relative paths for project files
- **Headers** use sentence case
- **Code blocks** specify language for syntax highlighting

---

## 🔄 Keeping Documentation Updated

When making changes:

1. **Code changes** → Update API documentation (doc.go files, CORE_API.md, MODULE_API.md)
2. **New features** → Update relevant specification docs
3. **Architecture changes** → Update ARCHITECTURE.md
4. **New libraries** → Update TECHNOLOGY_STACK.md
5. **Phase completion** → Update PROJECT_SUMMARY.md
6. **New packages** → Create doc.go files with godoc documentation
7. **New modules** → Update MODULE_API.md with API specifications

---

## 📞 Getting Help

- **Quick questions**: Check [GETTING_STARTED.md](./GETTING_STARTED.md)
- **Architecture questions**: See [ARCHITECTURE.md](./ARCHITECTURE.md)
- **Library questions**: See [TECHNOLOGY_STACK.md](./TECHNOLOGY_STACK.md)
- **Development questions**: See [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md)
- **Still stuck?**: Create a GitHub issue

---

## 📚 External Resources

### Go Programming

- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Go Standard Library](https://pkg.go.dev/std)

### AST & Code Generation

- [Go AST Primer](https://eli.thegreenplace.net/2021/rewriting-go-source-code-with-ast-tooling/)
- [AST Package Documentation](https://pkg.go.dev/go/ast)
- [Dave Cheney - Package Design](https://dave.cheney.net/2019/01/08/avoid-package-names-like-base-util-or-common)

### Libraries Used

- [Cobra Documentation](https://cobra.dev)
- [Viper Documentation](https://github.com/spf13/viper)
- [Jennifer Examples](https://github.com/dave/jennifer)
- [go-plugin Guide](https://github.com/hashicorp/go-plugin)
- [golang-migrate Docs](https://github.com/golang-migrate/migrate)

---

## ✅ Documentation Checklist

Before starting development, ensure you've read:

- [ ] [README.md](./README.md) - Project overview
- [ ] [PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md) - Current status
- [ ] [GETTING_STARTED.md](./GETTING_STARTED.md) - Setup guide
- [ ] [ARCHITECTURE.md](./ARCHITECTURE.md) - Architecture design
- [ ] [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md) - Current phase tasks

---

## 📊 Documentation Stats

- **Total Files**: 10 markdown files
- **Total Words**: ~25,000 words
- **Estimated Reading Time**: 2-3 hours (complete)
- **Last Updated**: 2025-10-29

---

## 🎯 Next Steps

1. **Read [GETTING_STARTED.md](./GETTING_STARTED.md)** to set up your environment
2. **Check [DEVELOPMENT_PHASES.md](./DEVELOPMENT_PHASES.md)** for current tasks
3. **Start contributing** to Phase 1 core enhancements
4. **Join discussions** and ask questions

---

**Happy coding! 🚀**
