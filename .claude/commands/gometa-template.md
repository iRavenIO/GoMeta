# Create GoMeta Template (Updated with Agent Integration)

## Agents Involved
- Researcher Agent: Research template patterns
- Architecture Designer Agent: Design template
- GoMeta Developer Agent: Implement template
- Test Engineer Agent: Validate generation
- Doc Specialist Agent: Document template

## Workflow
```
Research → Design → Implementation → Testing → Documentation
```

## How Template Development Works with Agents

**Stage 1: Research**
- Agent: Researcher Agent
- Research template patterns
- Look at similar templates
- Recommend approach
- Duration: 15 minutes

**Stage 2: Design**
- Agent: Architecture Designer Agent
- Design template structure
- Plan variables needed
- Design logic flow
- Duration: 1 hour

**Stage 3: Implementation**
- Agent: GoMeta Developer Agent
- Create .tmpl file
- Use Go text/template syntax
- Add custom functions
- Duration: 2 hours

**Stage 4: Testing**
- Agent: Test Engineer Agent
- Create test model
- Run template generation
- Verify output correctness
- Test variable substitution
- Duration: 1 hour

**Stage 5: Documentation**
- Agent: Doc Specialist Agent
- Document available variables
- Document custom functions
- Provide usage examples
- Duration: 30 minutes

## Instructions

1. **Define template requirements** (Architecture Designer plans):
   - Template name: {{TEMPLATE_NAME}}
   - Target directory: templates/{{CATEGORY}}/
   - Purpose: {{PURPOSE}}

2. **GoMeta Developer creates the template file** using Go's text/template syntax:
   - Use GoMeta's custom template functions (toCamelCase, toSnakeCase, etc.)
   - Include proper package declarations
   - Add import statements
   - Handle model metadata properly

3. **Available template variables** (Architecture Designer defines):
   ```
   .Name         - Model name
   .Package      - Package name
   .Module       - Module path
   .Fields       - Model fields
   .Methods      - Custom methods
   .Annotations  - @gometa annotations
   .Imports      - Required imports
   ```

4. **GoMeta Developer uses GoMeta template functions** from modules/template/functions.go:
   - toCamelCase, toSnakeCase, toKebabCase
   - pluralize, singularize
   - toUpper, toLower, title
   - sqlType, goType, zeroValue

5. **GoMeta Developer updates the generator module**:
   - Add template to modules/generator/generator.go
   - Configure output path
   - Set generation conditions

6. **Test Engineer tests template generation**:
   - Create test model with annotations
   - Run gometa compile
   - Verify generated output

7. **Doc Specialist adds template documentation**:
   - Document available variables
   - Provide usage examples
   - Note any special requirements

## Available Template Functions

From modules/template/functions.go:
- `toCamelCase(string) string` - Convert to CamelCase
- `toSnakeCase(string) string` - Convert to snake_case
- `toKebabCase(string) string` - Convert to kebab-case
- `pluralize(string) string` - Make plural
- `singularize(string) string` - Make singular
- `toUpper(string) string` - Convert to uppercase
- `toLower(string) string` - Convert to lowercase
- `title(string) string` - Capitalize first letter
- `sqlType(goType) string` - Convert Go type to SQL
- `goType(sqlType) string` - Convert SQL type to Go
- `zeroValue(type) interface{}` - Get zero value for type

## Command Usage

### Basic Usage
```bash
/gometa-template create handler
```

### With Research
```bash
/gometa-template create handler --research
```

### With Category
```bash
/gometa-template create handler --category http
```

### Full Example
```bash
/gometa-template create graphql-resolver \
  --category graphql \
  --description "GraphQL resolver template" \
  --research
```

## Template Examples

### Handler Template
```go
package handlers

import (
    "net/http"
    "github.com/labstack/echo/v4"
    "{{.Module}}/{{.Package}}/models"
)

type {{.Name}}Handler struct {
    service *services.{{.Name}}Service
}

func New{{.Name}}Handler(service *services.{{.Name}}Service) *{{.Name}}Handler {
    return &{{.Name}}Handler{
        service: service,
    }
}

func (h *{{.Name}}Handler) Get{{.Name}}(c echo.Context) error {
    id := c.Param("id")

    result, err := h.service.GetByID(id)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{
            "error": err.Error(),
        })
    }

    return c.JSON(http.StatusOK, result)
}
```

### Service Template
```go
package services

import (
    "{{.Module}}/{{.Package}}/models"
    "{{.Module}}/{{.Package}}/repositories"
)

type {{.Name}}Service struct {
    repo *repositories.{{.Name}}Repository
}

func New{{.Name}}Service(repo *repositories.{{.Name}}Repository) *{{.Name}}Service {
    return &{{.Name}}Service{
        repo: repo,
    }
}

{{range .Methods}}
func (s *{{$.Name}}Service) {{.Name}}({{.Params}}) {{.Returns}} {
    {{.Body}}
}
{{end}}
```

## Template Testing Strategy

Test Engineer validates:
1. Variable substitution works
2. Functions execute correctly
3. Generated code compiles
4. No syntax errors
5. Imports are correct
6. Package structure valid

## Documentation Requirements

Doc Specialist creates:
1. Template usage guide
2. Variable reference
3. Function reference
4. Example outputs
5. Integration instructions

## Reporting

Template development results include:
- Template file created
- Test results
- Example outputs generated
- Documentation completeness
- Integration status

Reports saved to: `~/reports/gometa/templates/{{TEMPLATE_NAME}}-report.txt`

Remember: Follow existing template patterns and ensure generated code compiles without errors.