# Create GoMeta Template

Create a new code generation template for the GoMeta framework.

## Instructions

1. Define template requirements:
   - Template name: {{TEMPLATE_NAME}}
   - Target directory: templates/{{CATEGORY}}/
   - Purpose: {{PURPOSE}}

2. Create the template file using Go's text/template syntax:
   - Use GoMeta's custom template functions (toCamelCase, toSnakeCase, etc.)
   - Include proper package declarations
   - Add import statements
   - Handle model metadata properly

3. Available template variables:
   ```
   .Name         - Model name
   .Package      - Package name
   .Module       - Module path
   .Fields       - Model fields
   .Methods      - Custom methods
   .Annotations  - @gometa annotations
   .Imports      - Required imports
   ```

4. Use GoMeta template functions from modules/template/functions.go:
   - toCamelCase, toSnakeCase, toKebabCase
   - pluralize, singularize
   - toUpper, toLower, title
   - sqlType, goType, zeroValue

5. Update the generator module:
   - Add template to modules/generator/generator.go
   - Configure output path
   - Set generation conditions

6. Test template generation:
   - Create test model with annotations
   - Run gometa compile
   - Verify generated output

7. Add template documentation:
   - Document available variables
   - Provide usage examples
   - Note any special requirements

Remember: Follow existing template patterns and ensure generated code compiles without errors.