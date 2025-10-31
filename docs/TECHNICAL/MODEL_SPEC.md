---
title: MODEL SPEC
type: technical-reference
description: Comprehensive documentation for model_spec
audience:
- developers
- architects
- ai-systems
tags:
- model_spec
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - "\U0001F9E0 Model Components"
  - "\U0001F9FE Supported Directives"
  - "\U0001F3F7\uFE0F Field Tags"
  - "\u2699\uFE0F Generated Outputs"
  - "\U0001F9E9 Extensions"
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for model_spec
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
  - "\U0001F9E0 Model Components"
  - "\U0001F9FE Supported Directives"
  - "\U0001F3F7\uFE0F Field Tags"
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---


# Model Specification

A model is a Go struct annotated with directives and tags.  
It defines **data**, **behavior**, and **metadata** for the system.

---

## 🧠 Model Components

1. **Directives** — metadata for the entire model
2. **Fields** — database and validation info
3. **Actions** — custom routes or CLI commands
4. **Extensions** — additional behaviors (plugins)

---

### Example

```go
// @model: User
// @table: users
// @policy: default=owner
// @http: base=/api/users
type User struct {
    ID    uint   `db:"id" gorm:"primaryKey" myfw:"label=ID"`
    Name  string `db:"name" validate:"required"`
    Email string `db:"email" validate:"required,email"`
}

// @action Promote
// @route POST /api/users/:id/promote
// @input role:string:required
````

---

## 🧾 Supported Directives

| Directive     | Purpose                  |
| ------------- | ------------------------ |
| `@model`      | Model name               |
| `@table`      | Database table name      |
| `@policy`     | Default access rule      |
| `@http`       | REST base path           |
| `@admin`      | Admin panel label/group  |
| `@extensions` | Plugin-specific metadata |

---

## 🏷️ Field Tags

| Tag        | Description                                               |
| ---------- | --------------------------------------------------------- |
| `db`       | DB column name                                            |
| `myfw`     | Framework-specific metadata (label, relation, type, etc.) |
| `validate` | Validation rules                                          |
| `gorm`     | ORM hints                                                 |

Example:

```go
Name string `db:"name" myfw:"label=Full Name;searchable" validate:"required"`
```text

---

## ⚙️ Generated Outputs

| Type      | Description                             |
| --------- | --------------------------------------- |
| Migration | SQL create table                        |
| HTTP      | Controller, routes, requests, responses |
| Admin     | UI metadata JSON                        |
| CLI       | Commands and handlers                   |

---

## 🧩 Extensions

Example extension block:

```go
// @extensions:
//   search:
//     provider: opensearch
//     fields: [Name, Email]
```text

This tells the plugin system to activate the `search` plugin for this model.
