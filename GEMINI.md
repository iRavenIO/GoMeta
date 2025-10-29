# GoMeta Project Overview

## Project Summary

GoMeta is a modular, extensible code generation framework for Go. It's designed to build complete, production-ready applications from simple Go model definitions. The framework automatically generates database migrations, RESTful APIs, CLI commands, admin dashboards, and more, based on annotations in the model files.

The project is in its early stages, with a focus on building a solid core runtime and essential modules.

## Technology Stack

*   **Language:** Go (version 1.24.0 or higher)
*   **CLI Framework:** [spf13/cobra](https://github.com/spf13/cobra)
*   **Configuration:** [spf13/viper](https://github.com/spf13/viper)
*   **Code Generation:** Standard library's `text/template` and `go/ast`, and [dave/jennifer](https://github.com/dave/jennifer) for complex code.
*   **Plugin System:** [hashicorp/go-plugin](https://github.com/hashicorp/go-plugin)
*   **Validation:** [go-playground/validator](https://github.com/go-playground/validator)
*   **Migrations:** [golang-migrate/migrate](https://github.com/golang-migrate/migrate)

## Building and Running

The project is not yet in a runnable state. However, the intended commands are:

*   **Generate code:**
    ```bash
    go run main.go generate
    ```
*   **Build the project:**
    ```bash
    go build -o gometa main.go
    ```
*   **Run the built binary:**
    ```bash
    ./gometa
    ```

## Development Conventions

*   **Code Style:** Follows standard Go conventions. `goimports` is used for formatting.
*   **Testing:** The project aims to use `testify` for assertions. Each module should be independently testable.
*   **Modularity:** The framework is highly modular. Each piece of functionality is a separate module.
*   **Extensibility:** A plugin system allows for adding new functionality without modifying the core.
*   **Metadata:** All metadata is stored in JSON/YAML for easy parsing and modification by AI systems.

## Key Files

*   `GoMeta/main.go`: The entry point of the application.
*   `GoMeta/go.mod`: Defines the project's Go module and dependencies.
*   `GoMeta/core/`: Contains the core runtime, context, and module registry.
*   `GoMeta/modules/`: Contains the different modules of the framework (parser, generator, etc.).
*   `GoMeta/templates/`: Contains the templates for code generation.
*   `*.md` files: These files contain the documentation for the project.
