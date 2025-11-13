# template - Template Engine Module

## Overview

The `template` module provides a powerful template engine for code generation, including built-in template functions, template inheritance, and a template registry. It leverages Go's `text/template` package with extensive custom functions.

## Purpose

This module serves as the foundation for all code generation in GoMeta. It provides:
- Template loading and parsing
- Custom template functions (200+ functions)
- Template inheritance and composition
- Template registry for reusable templates
- Type-safe template execution

## Key Components

### Template Engine

**File**: `engine.go`

The core template engine that manages template loading, parsing, and execution.

```go
type Engine struct {
    templates *template.Template
    funcMap   template.FuncMap
    registry  *Registry
}
```

**Methods**:
- `LoadTemplate(path string)`: Load template from file
- `ParseTemplate(content string)`: Parse template from string
- `Execute(name string, data interface{})`: Execute template with data
- `RegisterFunction(name string, fn interface{})`: Add custom function

### Built-in Functions

**File**: `builtin.go` (30KB - extensive function library)

Provides 200+ template functions organized by category:

#### String Functions
- `lower`, `upper`, `title`, `camel`, `snake`, `kebab`
- `pluralize`, `singularize`
- `trim`, `trimPrefix`, `trimSuffix`
- `contains`, `hasPrefix`, `hasSuffix`
- `replace`, `split`, `join`

#### Type Functions
- `goType`, `sqlType`, `jsonType`
- `zeroValue`, `defaultValue`
- `isPointer`, `isPrimitive`, `isSlice`
- `typeToString`, `swaggerType`

#### Annotation Functions
- `hasAnnotation`, `getAnnotation`
- `getAnnotationValue`, `hasTag`
- `getTag`, `parseAnnotations`

#### Code Generation Functions
- `generateHandler`, `generateService`, `generateRepository`
- `generateTest`, `generateMigration`
- `generateRoute`, `generateValidator`

#### Utility Functions
- `dict`, `list`, `slice`
- `add`, `sub`, `mul`, `div`
- `eq`, `ne`, `lt`, `gt`
- `default`, `empty`, `coalesce`

### Function Definitions

**File**: `functions.go` (33KB)

Implements all template functions with proper error handling and type safety.

**Example Function**:
```go
// toCamel converts a string to camelCase
func toCamel(s string) string {
    words := strings.FieldsFunc(s, func(r rune) bool {
        return !unicode.IsLetter(r) && !unicode.IsNumber(r)
    })

    for i, word := range words {
        if i == 0 {
            words[i] = strings.ToLower(word)
        } else {
            words[i] = strings.Title(strings.ToLower(word))
        }
    }

    return strings.Join(words, "")
}
```

### Template Registry

**File**: `registry.go`

Manages a collection of reusable templates.

```go
type Registry struct {
    templates map[string]*Template
    mu        sync.RWMutex
}
```

**Methods**:
- `Register(name, path string)`: Register template
- `Get(name string)`: Retrieve template
- `List()`: List all registered templates
- `Unregister(name string)`: Remove template

### Template Inheritance

**File**: `inheritance.go`

Supports template composition and inheritance patterns.

**Features**:
- Base template definitions
- Block overrides
- Partial includes
- Template composition

**Example**:
```go
{{/* base.tmpl */}}
{{define "base"}}
package {{.Package}}

{{block "imports" .}}{{end}}

{{block "content" .}}{{end}}
{{end}}

{{/* handler.tmpl */}}
{{template "base" .}}

{{define "imports"}}
import (
    "github.com/labstack/echo/v4"
)
{{end}}

{{define "content"}}
type Handler struct {
    service *Service
}
{{end}}
```

## Template Function Categories

### 1. String Manipulation

```go
// Template usage
{{.Name | lower}}           // Convert to lowercase
{{.Name | upper}}           // Convert to uppercase
{{.Name | camel}}           // Convert to camelCase
{{.Name | snake}}           // Convert to snake_case
{{.Name | pluralize}}       // Pluralize word
```

### 2. Type Conversion

```go
// Template usage
{{goType .Field.Type}}      // Go type name
{{sqlType .Field.Type}}     // SQL type
{{zeroValue .Field.Type}}   // Zero value for type
```

### 3. Annotation Processing

```go
// Template usage
{{if hasAnnotation .Struct "http"}}
    {{$http := getAnnotation .Struct "http"}}
    Resource: {{$http.Resource}}
{{end}}
```

### 4. Code Generation

```go
// Template usage
{{generateHandler .Model}}
{{generateService .Model}}
{{generateTest .Model}}
```

### 5. Collections

```go
// Template usage
{{$data := dict "name" .Name "type" .Type}}
{{$list := list 1 2 3 4 5}}
{{range $item := $list}}
    Item: {{$item}}
{{end}}
```

## Usage Example

### Loading and Executing Templates

```go
package main

import (
    "github.com/kousha/gometa/modules/template"
)

func main() {
    // Create engine
    engine := template.NewEngine()

    // Load template
    tmpl, err := engine.LoadTemplate("templates/handler.tmpl")
    if err != nil {
        panic(err)
    }

    // Prepare data
    data := map[string]interface{}{
        "Package": "user",
        "Model": "User",
        "Fields": []Field{
            {Name: "ID", Type: "int"},
            {Name: "Name", Type: "string"},
        },
    }

    // Execute template
    output, err := engine.Execute(tmpl, data)
    if err != nil {
        panic(err)
    }

    fmt.Println(output)
}
```

### Custom Template Functions

```go
// Register custom function
engine.RegisterFunction("customFunc", func(s string) string {
    return "custom: " + s
})

// Use in template
// {{.Name | customFunc}}
```

## Template Examples

### Handler Template

```go
{{/* templates/handler.tmpl */}}
package {{.Package}}

import (
    "net/http"
    "github.com/labstack/echo/v4"
)

type {{.Model}}Handler struct {
    service *{{.Model}}Service
}

func New{{.Model}}Handler(service *{{.Model}}Service) *{{.Model}}Handler {
    return &{{.Model}}Handler{service: service}
}

{{range .Methods}}
func (h *{{$.Model}}Handler) {{.Name}}(c echo.Context) error {
    // Implementation
    return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
{{end}}
```

### Migration Template

```go
{{/* templates/migration.tmpl */}}
-- +migrate Up
CREATE TABLE {{.Table | snake}} (
{{range $i, $field := .Fields}}
    {{$field.Name | snake}} {{sqlType $field.Type}}{{if not (last $i $.Fields)}},{{end}}
{{end}}
);

-- +migrate Down
DROP TABLE {{.Table | snake}};
```

## Testing

Test the template module:

```bash
go test ./modules/template/...
```

Tests include:
- Function correctness tests (`builtin_test.go`)
- Template parsing tests
- Inheritance tests
- E2E template execution tests (`e2e_test.go`)

## Error Handling

Common template errors:
- **Parse errors**: Syntax issues in templates
- **Function errors**: Invalid function calls
- **Type errors**: Type mismatches in function arguments
- **Missing data**: Required fields not provided

All errors include context about template location and line numbers.

## Configuration

Template paths are configured in `gometa.yaml`:

```yaml
paths:
  templates: "./templates"

template:
  left_delim: "{{"
  right_delim: "}}"
  strict_mode: true  # Error on missing keys
```

## Performance

Template optimization techniques:
- **Template caching**: Parsed templates are cached
- **Function memoization**: Expensive functions cache results
- **Lazy loading**: Templates loaded on-demand
- **Parallel execution**: Independent templates execute concurrently

## Dependencies

- Go's `text/template` package
- `github.com/iancoleman/strcase` for case conversion
- `github.com/gertd/go-pluralize` for pluralization

## See Also

- [modules/generator/](../generator/) - Uses templates for code generation
- [modules/parser/](../parser/) - Provides data for templates
- [CLAUDE.md](../../CLAUDE.md) - Template usage in architecture
