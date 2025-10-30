---
title: TECHNOLOGY STACK
type: technical-reference
description: Comprehensive documentation for technology_stack
audience:
- developers
- architects
- ai-systems
tags:
- technology_stack
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Core Libraries
  - Supporting Libraries
  - Development Tools
  - Dependency Management
  - Integration Matrix
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for technology_stack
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
  - Overview
  - Core Libraries
  - Supporting Libraries
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GoMeta Technology Stack

## Overview

This document describes the recommended technology stack for GoMeta based on comprehensive research of production-ready Go libraries.

## Core Libraries

### 1. AST Parsing & Code Analysis

**Primary: Go Standard Library**

- `go/ast` - Abstract Syntax Tree parsing
- `go/parser` - Go source code parser
- `go/types` - Type checking and inference
- `go/token` - Position tracking

**GitHub**: Built-in
**Stars**: N/A (Standard Library)
**License**: BSD 3-Clause

**Why**: Zero external dependencies, production-proven by Go tooling (gofmt, gopls), future-proof API maintained by Go core team.

**Usage Example**:

```go
import (
    "go/ast"
    "go/parser"
    "go/token"
)

fset := token.NewFileSet()
node, err := parser.ParseFile(fset, "model.go", nil, parser.ParseComments)
```text

### 2. Code Generation

**Primary: Text Templates (Standard Library)**

- `text/template` - General purpose templates
- `html/template` - HTML-safe templates

**GitHub**: Built-in
**Stars**: N/A
**License**: BSD 3-Clause

**Secondary: dave/jennifer**

- **GitHub**: github.com/dave/jennifer
- **Stars**: 3,600+
- **License**: MIT

**Why**: text/template for high-level structure and control flow, jennifer for complex type-safe Go code generation.

**Usage Example**:

```go
// Using text/template
tmpl := template.Must(template.New("controller").Parse(controllerTemplate))

// Using jennifer for complex code
f := jennifer.NewFile("user")
f.Func().Id("GetUser").Params(
    jennifer.Id("id").String(),
).String().Block(
    jennifer.Return(jennifer.Lit("user")),
)
```text

### 3. CLI Framework

**Primary: spf13/cobra**

- **GitHub**: github.com/spf13/cobra
- **Stars**: 42,300+
- **License**: Apache 2.0
- **Used by**: Kubernetes, Docker, Hugo, GitHub CLI

**Why**: Industry standard, excellent subcommand support, Viper integration, comprehensive documentation.

**Usage Example**:

```go
var rootCmd = &cobra.Command{
    Use:   "gometa",
    Short: "GoMeta code generation framework",
}

var generateCmd = &cobra.Command{
    Use:   "generate",
    Short: "Generate code from models",
    Run: func(cmd *cobra.Command, args []string) {
        // Generation logic
    },
}

rootCmd.AddCommand(generateCmd)
```text

### 4. Configuration Management

**Primary: spf13/viper**

- **GitHub**: github.com/spf13/viper
- **Stars**: 29,500+
- **License**: MIT

**Why**: Supports YAML/JSON/TOML, environment variables, seamless Cobra integration, configuration watching.

**Usage Example**:

```go
viper.SetConfigName("gometa")
viper.SetConfigType("yaml")
viper.AddConfigPath(".")
viper.ReadInConfig()

projectName := viper.GetString("project.name")
```text

### 5. Validation

**Primary: go-playground/validator**

- **GitHub**: github.com/go-playground/validator
- **Stars**: 19,200+
- **License**: MIT

**Why**: Tag-based validation, extensive built-in validators, cross-field validation support.

**Usage Example**:

```go
type Config struct {
    ProjectName string `validate:"required,min=3"`
    OutputDir   string `validate:"required,dirpath"`
}

validate := validator.New()
err := validate.Struct(config)
```text

### 6. Plugin System

**Primary: hashicorp/go-plugin**

- **GitHub**: github.com/hashicorp/go-plugin
- **Stars**: 5,700+
- **License**: MPL 2.0
- **Used by**: Terraform, Vault, Nomad, Packer

**Why**: Process isolation, security, version negotiation, production-proven.

**Usage Example**:

```go
// Host side
plugin.Serve(&plugin.ServeConfig{
    HandshakeConfig: handshakeConfig,
    Plugins: map[string]plugin.Plugin{
        "generator": &GeneratorPlugin{},
    },
})

// Client side
client := plugin.NewClient(&plugin.ClientConfig{
    HandshakeConfig: handshakeConfig,
    Plugins: pluginMap,
    Cmd:     exec.Command("./plugin-binary"),
})
```text

### 7. Database Migrations

**Primary: golang-migrate/migrate**

- **GitHub**: github.com/golang-migrate/migrate
- **Stars**: 17,600+
- **License**: MIT

**Why**: Most popular, supports 10+ databases, CLI and library interfaces, version-based migrations.

**Usage Example**:

```go
m, err := migrate.New(
    "file://migrations",
    "postgres://localhost:5432/database?sslmode=disable",
)
m.Up()
```text

### 8. Code Formatting

**Primary: goimports**

- **Package**: golang.org/x/tools/cmd/goimports
- **License**: BSD 3-Clause

**Why**: Standard Go formatter, automatic import management, IDE integration.

**Usage Example**:

```bash
goimports -w generated/
```text

## Supporting Libraries

### Logging

**Primary: slog (Standard Library)**

- `log/slog` - Structured logging (Go 1.21+)

**Usage Example**:

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Info("parsing model", "file", filename, "package", pkg)
```text

### Testing

**Primary: testify**

- **GitHub**: github.com/stretchr/testify
- **Stars**: 24,000+
- **License**: MIT

**Usage Example**:

```go
assert := assert.New(t)
assert.Equal(expected, actual)
assert.NoError(err)
```text

### File System Operations

**Primary: afero**

- **GitHub**: github.com/spf13/afero
- **Stars**: 6,000+
- **License**: Apache 2.0

**Why**: Mockable filesystem for testing, consistent interface.

### YAML/JSON Processing

**Primary: Standard Library + gopkg.in/yaml.v3**

- `encoding/json` (standard)
- `gopkg.in/yaml.v3` for YAML

## Development Tools

### Code Quality

1. **golangci-lint** - Comprehensive linter
   - **GitHub**: github.com/golangci/golangci-lint
   - **Stars**: 16,000+

2. **go vet** - Standard static analyzer
   - Built-in

3. **staticcheck** - Advanced static analysis
   - **GitHub**: honnef.co/go/tools

### Build Tools

1. **goreleaser** - Release automation
   - **GitHub**: github.com/goreleaser/goreleaser
   - **Stars**: 14,000+

2. **Task** - Task runner (Makefile alternative)
   - **GitHub**: github.com/go-task/task
   - **Stars**: 12,000+

## Dependency Management

### Go Modules

```bash
go mod init github.com/kousha/gometa
go mod tidy
go mod download
```text

### Required Go Version

**Minimum**: Go 1.22
**Recommended**: Go 1.23+

## Integration Matrix

| Component | Primary Library | Alternative | Integration Notes |
|-----------|----------------|-------------|-------------------|
| AST Parse | go/ast | - | Standard library |
| Templates | text/template | jennifer | Use both together |
| CLI | cobra | urfave/cli | Cobra for complexity |
| Config | viper | koanf | Viper integrates with Cobra |
| Validation | validator | ozzo-validation | Tag-based preferred |
| Plugins | go-plugin | stdlib plugin | RPC for isolation |
| Migrations | golang-migrate | goose | Most mature option |
| Formatting | goimports | gofmt | Includes gofmt |
| Logging | slog | logrus/zap | slog is standard |

## Installation

### Initial Setup

```bash
# Initialize module
go mod init github.com/kousha/gometa

# Install primary dependencies
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get github.com/dave/jennifer@latest
go get github.com/go-playground/validator/v10@latest
go get github.com/hashicorp/go-plugin@latest
go get github.com/golang-migrate/migrate/v4@latest

# Development dependencies
go get github.com/stretchr/testify@latest
go get gopkg.in/yaml.v3@latest

# Tools
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```text

### go.mod Example

```go
module github.com/kousha/gometa

go 1.22

require (
    github.com/dave/jennifer v1.7.0
    github.com/go-playground/validator/v10 v10.19.0
    github.com/golang-migrate/migrate/v4 v4.17.0
    github.com/hashicorp/go-plugin v1.6.0
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.18.2
)

require (
    github.com/stretchr/testify v1.9.0
    gopkg.in/yaml.v3 v3.0.1
)
```text

## Library Selection Criteria

Libraries were selected based on:

1. **Community Adoption** (GitHub stars, dependent packages)
2. **Maintenance Status** (recent commits, active issues)
3. **Production Usage** (major projects using it)
4. **Documentation Quality** (examples, API docs)
5. **API Stability** (semantic versioning, backward compatibility)
6. **Performance** (benchmarks where applicable)
7. **Integration** (works well with other chosen libraries)
8. **License** (permissive open source)

## Version Pinning Strategy

- **Core Libraries**: Pin to specific minor versions (e.g., `v1.8.0`)
- **Development Tools**: Use `@latest` for tools
- **Security Updates**: Monitor dependabot alerts
- **Testing**: Test against Go 1.22 and 1.23+

## Performance Characteristics

| Library | Performance Profile | Notes |
|---------|-------------------|-------|
| go/ast | Fast (ms range for typical files) | Parsing overhead acceptable |
| text/template | Medium (reflection overhead) | Fine for code gen, not high-throughput |
| jennifer | Fast (direct AST building) | Zero runtime overhead |
| cobra | Fast startup (<10ms) | CLI parsing negligible |
| viper | Medium (file I/O) | Config loaded once at startup |
| validator | Fast (optimized reflection) | Thousands of validations/sec |
| go-plugin | RPC overhead (1-5ms/call) | Acceptable for code gen tasks |

## Security Considerations

1. **Template Injection**: Use `html/template` for user-facing content
2. **Plugin Security**: Verify plugin checksums before loading
3. **Dependency Scanning**: Use `govulncheck` regularly
4. **Input Validation**: Validate all user input with `validator`
5. **File Permissions**: Set appropriate modes on generated files
6. **Environment Variables**: Don't commit credentials, use viper's env support

## Upgrade Path

### Phase 1 (Current - MVP)

- Standard library (go/ast, text/template)
- Cobra + Viper
- Basic validation

### Phase 2 (Enhancement)

- Add jennifer for complex code gen
- Integrate go-plugin for extensibility
- Add golang-migrate for migrations

### Phase 3 (Production)

- Performance optimization
- Advanced plugin ecosystem
- CI/CD integration

## References

- [Go Standard Library](https://pkg.go.dev/std)
- [Cobra Documentation](https://cobra.dev)
- [Viper Documentation](https://github.com/spf13/viper#readme)
- [Jennifer Examples](https://github.com/dave/jennifer/blob/master/jen/example_test.go)
- [go-plugin Guide](https://github.com/hashicorp/go-plugin#readme)
- [golang-migrate Documentation](https://github.com/golang-migrate/migrate#readme)
