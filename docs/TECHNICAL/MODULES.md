---
title: MODULES
type: technical-reference
description: Comprehensive documentation for modules
audience:
- developers
- architects
- ai-systems
tags:
- modules
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - "\U0001F9E9 Core Modules"
  - "\U0001F9E0 Data Contracts"
  - "\U0001F50C Extending Modules"
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for modules
language: go
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - "\U0001F9E9 Core Modules"
  - "\U0001F9E0 Data Contracts"
  - "\U0001F50C Extending Modules"
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Module System

Each module in GoMeta is responsible for a specific stage of the build lifecycle.

---

## 🧩 Core Modules

### 1. `parser`

Reads Go model files and extracts:

- Struct definitions
- Field types and tags
- Directive comments (`@model`, `@table`, etc.)
- Custom actions and routes

Outputs:

- JSON metadata file in `/generated/meta/models.json`

---

### 2. `generator`

Transforms metadata into code using templates.

Responsibilities:

- CRUD route generation
- Validation structs
- Request/response files
- Migrations
- Admin meta definitions

---

### 3. `template`

Provides a dynamic engine for rendering and injecting templates.

Features:

- Conditional template injection (based on rules)
- Supports Go templates (`text/template`)
- Extendable via plugin YAML files

---

### 4. `policy`

Handles Role-Based Access Control (RBAC) policy management and export.

**Core Features**:

- Policy management and registration
- Authorization rule evaluation
- RBAC rule file export (YAML/JSON)
- Condition-based access control
- Thread-safe policy operations

**Components**:

- **PolicyStore**: Registry for policy definitions
- **PolicyEngine**: Authorization request evaluation
- **RBACExporter**: Export policies to YAML/JSON files (PO-054)

**Export Capabilities** (PO-054):

- Multi-format support: YAML and JSON
- Per-policy or consolidated export modes
- Metadata control (timestamps, versioning)
- Automatic directory creation
- Structured logging

**Example - RBAC Export**:

```go
// Create exporter
exporter := policy.NewRBACExporter(policyStore, logger)

// Export all policies to YAML files
options := &policy.ExportOptions{
    Format:          policy.FormatYAML,
    OutputDir:       "generated/rbac",
    PerPolicy:       true,  // One file per policy
    IncludeMetadata: true,
}
err := exporter.ExportAllPolicies(options)
```

**Integration**:

- Adds middleware for policy enforcement
- Generates authorization helpers (`CanCreate`, `CanEdit`, etc.)
- Exports policies for external authorization systems
- Integrates with `goauth` for token verification

---

### 5. `admin`

Generates admin UI metadata:

- Fields, labels, visibility
- Custom actions (based on `@action`)
- Relationship rendering (dropdowns, references)

---

### 6. `builder`

Compiles the generated code into a runnable binary.

Responsibilities:

- Dependency management
- Auto imports
- Final packaging

---

### 7. `cli`

Registers CLI commands:

- `generate`, `build`, `run`
- `create model`, `create action`, `create plugin`
- Extensible by plugins

---

## 🧠 Data Contracts

Each module reads/writes a shared `Context` map.

| Key | Description |
|-----|--------------|
| `models` | Parsed model definitions |
| `templates` | Available templates |
| `plugins` | Active plugin instances |
| `output` | Generated file data |

---

## 🔌 Extending Modules

Each module can expose hooks:

```go
type ModuleHook struct {
    Before func(ctx *Context) error
    After  func(ctx *Context) error
}
````

Plugins can register hooks to extend default module behavior.
