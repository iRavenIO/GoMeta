# Create a New GoMeta Module

Create a new module for the GoMeta framework following all architectural patterns and best practices.

## Instructions

1. First, understand the module requirements:
   - Module name: {{MODULE_NAME}}
   - Dependencies: {{DEPENDENCIES}}
   - Priority level: {{PRIORITY}}
   - Purpose: {{PURPOSE}}

2. Create the module structure:
   ```
   modules/{{MODULE_NAME}}/
   ├── {{MODULE_NAME}}.go      # Main module implementation
   ├── {{MODULE_NAME}}_test.go # Unit tests
   ├── doc.go                   # Package documentation
   └── README.md                # Module documentation
   ```

3. Implement the module using the standard pattern:
   - Use BaseModule for boilerplate reduction
   - Implement core.Module interface
   - Set up proper dependencies
   - Configure priority level
   - Add error handling with structured errors
   - Include event bus integration
   - Support context transactions

4. Write comprehensive tests:
   - Table-driven test cases
   - Mock dependencies
   - Test error paths
   - Achieve >90% coverage

5. Register the module in the runtime:
   - Update cmd/compile.go or relevant command
   - Add configuration options if needed

6. Update documentation:
   - Add godoc comments
   - Update module list in documentation
   - Add usage examples

7. Run validation:
   - Execute unit tests
   - Run integration tests
   - Check for circular dependencies
   - Verify DAG resolution

Remember to follow GoMeta patterns from CLAUDE.md and ensure compatibility with the existing module ecosystem.