---
title: AGENTS
type: technical-reference
description: Comprehensive documentation for agents
audience:
- developers
- architects
- ai-systems
tags:
- agents
status: published
structure:
  has_toc: true
  sections:
  - Commands
  - Code Style
  has_code_examples: false
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for agents
language: none
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - Commands
  - Code Style
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GoMeta Agent Guidelines

## Commands

- Build: `go build -o bin/gometa`
- Test all: `go test ./...`
- Test single: `go test ./core -run TestContext_Set`
- Lint: `golangci-lint run`
- Format: `goimports -w .`

## Code Style

- **Naming**: PascalCase types/functions, UPPER_SNAKE_CASE constants, camelCase private
- **Imports**: stdlib → third-party → local (blank lines between groups)
- **Errors**: Wrap with context, return early, use structured types
- **Docs**: Godoc all exported symbols explaining what, not how
- **Testing**: Table-driven tests, testify assertions, cover happy/error/edge cases
- **Types**: Meaningful names, json tags, pointer receivers for mutations, single responsibility
