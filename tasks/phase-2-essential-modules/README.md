---
title: README
type: project-overview
description: Comprehensive documentation for readme
audience:
- developers
- ai-systems
- stakeholders
tags:
- readme
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Goal
  - Current Status
  - Tasks (18 total)
  - Completion Criteria
  - Deliverables
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for readme
language: go
complexity: intermediate
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: implementation-guide
  context_importance: 6
  key_concepts:
  - Overview
  - Goal
  - Current Status
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Phase 2: Essential Modules

## Overview

**Status**: Not Started
**Score**: 0% (0/180 points)
**Priority**: P0 (Critical)
**Duration**: 2 weeks
**Target Start**: 2025-11-12
**Target Completion**: 2025-11-26

## Goal

Implement the core code generation pipeline: Complete Parser module with AST parsing, Template Engine for code generation templates, and Generator module for producing formatted Go code. By the end of this phase, GoMeta should be able to parse Go model files and generate working code.

## Current Status

### Completed (0 tasks)

None - Phase not started

### In Progress (0 tasks)

None

### Blocked (18 tasks)

All tasks blocked pending Phase 1 completion (need core >= 80%)

## Tasks (18 total)

### Parser Module (10 tasks - P0)

- [ ] PO-016: AST Parser Implementation (0/10)
- [ ] PO-017: Struct Definition Extraction (0/10)
- [ ] PO-018: Annotation Parser (0/10)
- [ ] PO-019: Tag Parser (0/10)
- [ ] PO-020: Type Resolution (0/10)
- [ ] PO-021: Metadata Schema Design (0/10)
- [ ] PO-022: Metadata Validation (0/10)
- [ ] PO-023: Metadata Serialization (0/10)
- [ ] PO-024: Package Discovery (0/10)
- [ ] PO-025: Recursive Scanning (0/10)

### Template Engine (5 tasks - P0/P1)

- [ ] PO-026: Template Engine Core (0/10)
- [ ] PO-027: Template Registry (0/10)
- [ ] PO-028: Template Inheritance (0/10)
- [ ] PO-029: Custom Template Functions (0/10)
- [ ] PO-030: Built-in Templates (0/10)

### Generator Module (3 tasks - P0/P1)

- [ ] PO-031: Generator Module Core (0/10)
- [ ] PO-032: Code Formatting Integration (0/10)
- [ ] PO-033: File Organization (0/10)

## Completion Criteria

This phase is complete when:

- [ ] Phase score >= 80% (144/180 points)
- [ ] All P0 tasks score >= 8/10
- [ ] Parser can extract model metadata from real Go files
- [ ] Template engine renders templates with inheritance
- [ ] Generator produces valid, formatted Go code
- [ ] End-to-end demo works (parse → generate)
- [ ] Test coverage >70%

**Current Progress**: 0/144 = 0% toward 80% threshold

## Deliverables

- [ ] Working parser that extracts model metadata from Go files
- [ ] Flexible template engine with inheritance
- [ ] Code generator producing formatted Go code
- [ ] Sample templates for HTTP controllers and models
- [ ] End-to-end parsing → generation pipeline functional
- [ ] JSON metadata output
- [ ] Template documentation

## Key Technologies

### Parser Module

- `go/ast` - Abstract Syntax Tree parsing
- `go/parser` - Go source file parsing
- `go/types` - Type information
- `encoding/json` - Metadata serialization

### Template Engine

- `text/template` - Built-in Go templates
- Custom functions for code generation

### Generator Module

- `github.com/dave/jennifer` - Go code generation
- `golang.org/x/tools/imports` - goimports integration
- `go/format` - Code formatting

## Next Steps (When Phase 1 Complete)

1. **Week 1: Parser Module**
   - Implement AST parser (PO-016)
   - Extract struct definitions (PO-017)
   - Parse annotations and tags (PO-018, PO-019)
   - Design metadata schema (PO-021)
   - Implement package discovery (PO-024)

2. **Week 2: Template & Generator**
   - Build template engine (PO-026)
   - Create template registry (PO-027)
   - Implement generator core (PO-031)
   - Add code formatting (PO-032)
   - Create sample templates (PO-030)

## Dependencies

**Depends On**:

- Phase 1 >= 80% complete (blocked until then)
- Configuration system working (PO-009)
- Error handling in place (PO-012)
- Context with transactions (PO-004)

**Blocks**:

- Phase 3 (Plugin System)
- Phase 4 (Extension Modules)
- Project completion (P0 phase)

## External Dependencies to Add

```bash
cd GoMeta
go get github.com/dave/jennifer
go get golang.org/x/tools/cmd/goimports
```text

## Risk & Issues

### Risks

- **AST Complexity**: Go AST parsing can be complex
- **Parser Performance**: May be slow on large codebases
- **Template Complexity**: Template inheritance is non-trivial

### Mitigation

- Start with simple cases, add complexity incrementally
- Implement caching for parsed files
- Study existing template engines (Hugo, etc.)
- Write extensive tests for edge cases

## Success Metrics

- [ ] Parse 100+ Go files per second
- [ ] Extract 100% of struct definitions correctly
- [ ] Parse all annotation types (@model, @table, @http, @policy)
- [ ] Templates render without errors
- [ ] Generated code passes go build
- [ ] Generated code passes golangci-lint
- [ ] Test coverage >75%

## Files to Create

### Parser Module

- `GoMeta/modules/parser/ast_parser.go`
- `GoMeta/modules/parser/annotation_parser.go`
- `GoMeta/modules/parser/tag_parser.go`
- `GoMeta/modules/parser/metadata.go`
- `GoMeta/modules/parser/schema.go`
- `GoMeta/modules/parser/discovery.go`
- `GoMeta/modules/parser/*_test.go`

### Template Engine

- `GoMeta/modules/template/engine.go`
- `GoMeta/modules/template/registry.go`
- `GoMeta/modules/template/functions.go`
- `GoMeta/modules/template/*_test.go`

### Generator Module

- `GoMeta/modules/generator/generator.go`
- `GoMeta/modules/generator/writer.go`
- `GoMeta/modules/generator/formatter.go`
- `GoMeta/modules/generator/*_test.go`

### Templates

- `GoMeta/templates/base.tmpl`
- `GoMeta/templates/http/controller.tmpl`
- `GoMeta/templates/http/routes.tmpl`
- `GoMeta/templates/model/struct.tmpl`

## Example Output

### Input Model

```go
// @model: User
// @table: users
// @http: base=/api/users
type User struct {
    ID    uint   `db:"id" gorm:"primaryKey"`
    Name  string `db:"name" validate:"required"`
    Email string `db:"email" validate:"required,email"`
}
```text

### Expected Metadata Output

```json
{
  "models": [
    {
      "name": "User",
      "table": "users",
      "annotations": {
        "http": {"base": "/api/users"}
      },
      "fields": [
        {"name": "ID", "type": "uint", "tags": {"db": "id", "gorm": "primaryKey"}},
        {"name": "Name", "type": "string", "tags": {"db": "name", "validate": "required"}},
        {"name": "Email", "type": "string", "tags": {"db": "email", "validate": "required,email"}}
      ]
    }
  ]
}
```text

### Expected Generated Code

```go
// Generated by GoMeta
package http

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

type UserController struct{}

func (c *UserController) List(ctx *gin.Context) {
    // Generated CRUD logic
}

func RegisterUserRoutes(r *gin.Engine) {
    controller := &UserController{}
    r.GET("/api/users", controller.List)
    // ... more routes
}
```text

## Task Files

All task details are in individual markdown files:

- [PO-016: AST Parser Implementation](./PO-016-ast-parser.md)
- [PO-017: Struct Definition Extraction](./PO-017-struct-extraction.md)
- [PO-018: Annotation Parser](./PO-018-annotation-parser.md)
- [PO-019: Tag Parser](./PO-019-tag-parser.md)
- [PO-020: Type Resolution](./PO-020-type-resolution.md)
- [PO-021: Metadata Schema Design](./PO-021-metadata-schema.md)
- [PO-022: Metadata Validation](./PO-022-metadata-validation.md)
- [PO-023: Metadata Serialization](./PO-023-metadata-serialization.md)
- [PO-024: Package Discovery](./PO-024-package-discovery.md)
- [PO-025: Recursive Scanning](./PO-025-recursive-scanning.md)
- [PO-026: Template Engine Core](./PO-026-template-engine.md)
- [PO-027: Template Registry](./PO-027-template-registry.md)
- [PO-028: Template Inheritance](./PO-028-template-inheritance.md)
- [PO-029: Custom Template Functions](./PO-029-custom-functions.md)
- [PO-030: Built-in Templates](./PO-030-builtin-templates.md)
- [PO-031: Generator Module Core](./PO-031-generator-core.md)
- [PO-032: Code Formatting Integration](./PO-032-code-formatting.md)
- [PO-033: File Organization](./PO-033-file-organization.md)
