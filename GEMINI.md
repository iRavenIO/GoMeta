---
title: GEMINI
type: technical-reference
description: Comprehensive documentation for gemini
audience:
- developers
- architects
- ai-systems
tags:
- gemini
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Project Summary
  - Technology Stack
  - Current Status
  - Building and Running
  - Development Conventions
  - Key Files
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for gemini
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
  - Project Summary
  - Technology Stack
  - Current Status
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GoMeta Project Overview

## Project Summary

GoMeta is a modular, extensible code generation framework for Go, designed to streamline the development of
production-ready applications. It automates the generation of boilerplate code, including database migrations,
RESTful APIs, CLI commands, and admin dashboards, directly from annotated Go model definitions. The framework
emphasizes convention over configuration, allowing developers to focus on business logic while GoMeta handles
the underlying infrastructure code.

## Technology Stack

The GoMeta framework leverages a robust set of Go libraries and tools to achieve its code generation and application development goals:

* **Language:** Go (version 1.24.0 or higher) - The core language for the framework and generated code.
* **CLI Framework:** [spf13/cobra](https://github.com/spf13/cobra) - Used for building powerful and flexible
    command-line interfaces for both the GoMeta tool itself and the applications it generates.
* **Configuration:** [spf13/viper](https://github.com/spf13/viper) - Provides comprehensive configuration
    solutions, supporting various formats and sources, crucial for managing application settings.
* **Code Generation:** Standard library's `text/template` and `go/ast`, and [dave/jennifer](https://github.com/dave/jennifer)
  * A powerful combination for parsing Go source code, manipulating ASTs, and generating high-quality, idiomatic Go code.
* **Plugin System:** [hashicorp/go-plugin](https://github.com/hashicorp/go-plugin) - Enables dynamic loading
    and execution of external plugins, ensuring the framework's extensibility without modifying its core.
* **Validation:** [go-playground/validator](https://github.com/go-playground/validator) - A comprehensive
    package for struct field validation, ensuring data integrity in generated applications.
* **Migrations:** [golang-migrate/migrate](https://github.com/golang-migrate/migrate) - Used for managing
    database schema changes, providing a reliable and version-controlled approach to migrations.

## Current Status

The GoMeta project is currently in its early development stages. The primary focus is on building a solid core
runtime, establishing essential modules (such as parsing and generation), and defining a robust plugin system.
The project aims to achieve a runnable state with basic code generation capabilities in the near future.

## Building and Running

The project is not yet in a runnable state. However, the intended commands are:

* **Generate code:**

    ```bash
    go run main.go generate

```text

* **Build the project:**

    ```bash
    go build -o gometa main.go
```text

* **Run the built binary:**

    ```bash
    ./gometa
```text

## Development Conventions

* **Code Style:** Follows standard Go conventions. `goimports` is used for formatting.
* **Testing:** The project aims to use `testify` for assertions. Each module should be independently testable.
* **Modularity:** The framework is highly modular. Each piece of functionality is a separate module.
* **Extensibility:** A plugin system allows for adding new functionality without modifying the core.
* **Metadata:** All metadata is stored in JSON/YAML for easy parsing and modification by AI systems.

## Key Files

* `main.go`: The entry point of the application.
* `go.mod`: Defines the project's Go module and dependencies.
* `core/`: Contains the core runtime, context, and module registry.
* `modules/`: Contains the different modules of the framework (parser, generator, etc.).
* `templates/`: Contains the templates for code generation.
* `tasks/`: Contains various project tasks, organized by phases.
* `*.md` files: These files contain the documentation for the project.

## Gemini Operational Guidelines

* **File Access:** The Gemini agent has read access to all files within the project directory. Write access
    is restricted to `GEMINI.md` and files within the `.tmp` directory.
* **Verbal Output:** All responses from the Gemini agent will be read aloud using the `say` command, as the
    user cannot read text output.
