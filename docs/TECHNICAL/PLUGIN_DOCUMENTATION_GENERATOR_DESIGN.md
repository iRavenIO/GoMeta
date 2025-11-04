---
title: "Plugin Documentation Generator - Technical Design"
type: "Reference"
description: "The Plugin Documentation Generator automatically generates comprehensive documentation for GoMeta plugins by:"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "plugin-system"
  - "technical-reference"
audience:
  - "developers"
  - "architects"
complexity: "intermediate"
---

# Plugin Documentation Generator - Technical Design

## Overview

The Plugin Documentation Generator automatically generates comprehensive documentation for GoMeta plugins by:
- Parsing plugin source code using Go's AST
- Extracting metadata, interfaces, and configuration schemas
- Generating documentation in multiple formats (Markdown, HTML)
- Creating usage examples and configuration references

## Architecture

### Components

```
┌─────────────────────────────────────────────────────────┐
│                   CLI Interface                          │
│                 (docgen command)                         │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│              Documentation Engine                        │
│                                                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │  AST Parser  │  │   Metadata   │  │   Template   │  │
│  │              │  │   Extractor  │  │    Engine    │  │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  │
│         │                  │                  │          │
│  ┌──────▼──────────────────▼──────────────────▼──────┐  │
│  │           Documentation Model                      │  │
│  │  (Plugin Info, Methods, Config, Examples)         │  │
│  └────────────────────┬───────────────────────────────┘  │
│                       │                                  │
│  ┌────────────────────▼───────────────────────────────┐  │
│  │             Output Generators                      │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────────┐ │  │
│  │  │ Markdown │  │   HTML   │  │  Configuration   │ │  │
│  │  │ Generator│  │ Generator│  │  Schema (JSON)   │ │  │
│  │  └──────────┘  └──────────┘  └──────────────────┘ │  │
│  └─────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────┘
```

### Core Components

#### 1. AST Parser (`sdk/docgen/parser.go`)
- Parses Go source files using `go/ast` package
- Identifies plugin structs implementing `ExtendedPlugin` interface
- Extracts method signatures, comments, and annotations
- Handles embedded structs (e.g., `plugin.Base`)

#### 2. Metadata Extractor (`sdk/docgen/extractor.go`)
- Extracts plugin metadata from AST
- Identifies:
  - Plugin name, version, description
  - Interface methods and their documentation
  - Configuration struct fields with validation tags
  - Dependencies and capabilities
  - Custom annotations in comments

#### 3. Documentation Model (`sdk/docgen/model.go`)
- Unified data structure representing plugin documentation
- Contains:
  - Plugin metadata
  - Method signatures and descriptions
  - Configuration schema
  - Usage examples
  - API reference

#### 4. Template Engine (`sdk/docgen/templates.go`)
- Uses Go's `text/template` and `html/template`
- Customizable templates for different output formats
- Support for custom templates via configuration
- Built-in templates for:
  - API documentation
  - Configuration reference
  - Usage guide
  - Quick start

#### 5. Output Generators

##### Markdown Generator (`sdk/docgen/markdown.go`)
- Generates GitHub-flavored Markdown
- Creates structured documentation with:
  - Table of contents
  - API reference with code blocks
  - Configuration tables
  - Usage examples
  - Installation instructions

##### HTML Generator (`sdk/docgen/html.go`)
- Generates standalone HTML documentation
- Features:
  - Syntax highlighting for code examples
  - Interactive navigation
  - Search functionality (optional)
  - Responsive design

##### Configuration Schema Generator (`sdk/docgen/schema.go`)
- Generates JSON Schema for plugin configuration
- Extracts validation rules from struct tags
- Includes field descriptions from comments
- Compatible with IDE autocomplete

#### 6. CLI Tool (`sdk/docgen/cmd/docgen/main.go`)
- Command-line interface for documentation generation
- Features:
  - Multiple input sources (file, directory, package)
  - Output format selection
  - Template customization
  - Watch mode for auto-regeneration
  - Batch processing for multiple plugins

### Data Flow

1. **Input**: Plugin source code (`.go` files)
2. **Parse**: AST parser reads and analyzes code
3. **Extract**: Metadata extractor builds documentation model
4. **Template**: Template engine processes model with templates
5. **Generate**: Output generators create final documentation
6. **Output**: Documentation files (`.md`, `.html`, `.json`)

## Implementation Details

### AST Parsing Strategy

```go
type Parser struct {
    packages map[string]*ast.Package
    fileSet  *token.FileSet
}

func (p *Parser) ParsePlugin(path string) (*PluginAST, error) {
    // 1. Parse Go source files
    // 2. Find structs implementing ExtendedPlugin
    // 3. Extract method implementations
    // 4. Parse comments for documentation
    // 5. Identify configuration structs
}
```

### Metadata Extraction

```go
type Extractor struct {
    parser *Parser
}

func (e *Extractor) Extract(ast *PluginAST) (*PluginMetadata, error) {
    // 1. Extract basic info (name, version, description)
    // 2. Parse method signatures and docs
    // 3. Extract configuration schema
    // 4. Parse custom annotations
    // 5. Collect usage examples from comments
}
```

### Documentation Model

```go
type PluginDocumentation struct {
    // Basic Information
    Name        string
    Version     string
    Description string
    Author      string
    License     string

    // API Documentation
    Methods []MethodDoc

    // Configuration
    ConfigSchema ConfigurationSchema

    // Dependencies
    Dependencies []Dependency
    Capabilities []string

    // Examples
    Examples []Example

    // Additional sections
    Installation string
    Usage        string
    FAQ          []FAQItem
}

type MethodDoc struct {
    Name        string
    Signature   string
    Description string
    Parameters  []Parameter
    Returns     []Return
    Examples    []string
}

type ConfigurationSchema struct {
    Fields      []ConfigField
    Required    []string
    Defaults    map[string]interface{}
    Validators  []Validator
}
```

### Template System

```go
type TemplateEngine struct {
    templates map[string]*template.Template
}

func (te *TemplateEngine) Render(doc *PluginDocumentation, format string) (string, error) {
    // 1. Select appropriate template
    // 2. Apply template to documentation model
    // 3. Return formatted output
}
```

### Annotation System

Support for custom annotations in comments:

```go
// @plugin-name MyPlugin
// @version 1.0.0
// @capability data-processing
// @dependency parser
//
// @config-example
// {
//   "enabled": true,
//   "timeout": 30
// }
//
// @usage
// This plugin processes data according to...
type MyPlugin struct {
    plugin.Base
}
```

## Usage Examples

### CLI Usage

```bash
# Generate documentation for a single plugin
docgen -input plugins/myplugin/plugin.go -format markdown

# Generate documentation for all plugins in a directory
docgen -input plugins/ -format html -output docs/

# Use custom template
docgen -input plugin.go -template custom.tmpl -output README.md

# Watch mode for development
docgen -input plugin.go -watch -format markdown

# Generate configuration schema
docgen -input plugin.go -format json-schema -output config-schema.json

# Batch processing with config file
docgen -config docgen.yaml
```

### Programmatic Usage

```go
package main

import (
    "github.com/kousha/gometa/sdk/docgen"
)

func main() {
    // Create documentation generator
    gen := docgen.New()

    // Parse plugin source
    doc, err := gen.ParsePlugin("plugins/myplugin/plugin.go")
    if err != nil {
        log.Fatal(err)
    }

    // Generate markdown documentation
    markdown, err := gen.GenerateMarkdown(doc)
    if err != nil {
        log.Fatal(err)
    }

    // Save to file
    if err := os.WriteFile("README.md", []byte(markdown), 0644); err != nil {
        log.Fatal(err)
    }
}
```

## Configuration

### Generator Configuration (`docgen.yaml`)

```yaml
# Documentation generator configuration
generator:
  # Input configuration
  input:
    paths:
      - "plugins/"
    exclude:
      - "*_test.go"
    recursive: true

  # Output configuration
  output:
    directory: "docs/"
    formats:
      - markdown
      - html
      - json-schema

  # Template configuration
  templates:
    markdown: "templates/plugin.md.tmpl"
    html: "templates/plugin.html.tmpl"
    custom:
      api: "templates/api.tmpl"
      config: "templates/config.tmpl"

  # Processing options
  options:
    includePrivate: false
    includeTests: false
    generateTOC: true
    syntaxHighlight: true

  # Watch mode
  watch:
    enabled: false
    interval: 2s
```

## Testing Strategy

### Unit Tests
- AST parser tests with various plugin structures
- Metadata extraction tests
- Template rendering tests
- Output generation tests

### Integration Tests
- End-to-end documentation generation
- Multiple plugin processing
- Custom template support
- Error handling

### Test Coverage Targets
- AST Parser: 90%+
- Metadata Extractor: 85%+
- Template Engine: 80%+
- Output Generators: 85%+
- Overall: 85%+

## Performance Considerations

- Use concurrent parsing for multiple plugins
- Cache parsed AST for watch mode
- Optimize template compilation
- Stream large HTML output
- Implement incremental generation

## Error Handling

- Clear error messages for parsing failures
- Validation of plugin structure
- Template syntax validation
- Output directory permissions
- Graceful degradation for missing documentation

## Security Considerations

- Sanitize HTML output to prevent XSS
- Validate template paths
- Restrict file system access
- Safe handling of user-provided templates
- Input validation for CLI arguments

## Future Enhancements

1. **IDE Integration**
   - VSCode extension for live preview
   - IntelliJ plugin support

2. **Advanced Features**
   - Diagram generation (architecture, flow)
   - API testing from documentation
   - Version comparison
   - Multi-language support

3. **Documentation Hub**
   - Web-based documentation server
   - Search across all plugins
   - Version management
   - Analytics

## Success Metrics

- Documentation generation < 1 second per plugin
- 100% of public APIs documented
- Zero manual documentation required
- Support for all standard Go doc comments
- Compatibility with existing tools (godoc, etc.)
