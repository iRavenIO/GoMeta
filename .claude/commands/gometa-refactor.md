# Refactor GoMeta Code

Analyze and refactor GoMeta code following framework patterns and best practices.

## Instructions

1. Analyze the target code:
   - Component: {{COMPONENT}}
   - Current issues: {{ISSUES}}
   - Refactoring goals: {{GOALS}}

2. Check against GoMeta patterns:
   - Module pattern compliance
   - Error handling standards
   - Context usage patterns
   - Event bus integration
   - DAG dependency correctness

3. Apply refactoring improvements:

   **Module Pattern:**
   - Convert to BaseModule if not using
   - Ensure proper lifecycle (Init, Process, Shutdown)
   - Validate dependencies and priority

   **Error Handling:**
   - Use structured errors (errors.NewModuleError)
   - Add error context information
   - Implement retry strategies where appropriate
   - Handle all error paths

   **Context Usage:**
   - Pass context as first parameter
   - Use transactions for atomicity
   - Store/retrieve data properly
   - Avoid global state

   **Code Quality:**
   - Reduce cyclomatic complexity
   - Extract complex logic to functions
   - Improve naming clarity
   - Add missing documentation

4. Ensure backward compatibility:
   - Maintain existing interfaces
   - Preserve public API contracts
   - Update tests for changes

5. Performance optimizations:
   - Reduce allocations
   - Use sync.Pool for temporary objects
   - Optimize hot paths
   - Add benchmarks

6. Update tests:
   - Modify existing tests for changes
   - Add new test cases
   - Maintain >90% coverage

7. Validation checklist:
   - [ ] Code follows GoMeta patterns
   - [ ] All tests pass
   - [ ] No new linter warnings
   - [ ] Documentation updated
   - [ ] Benchmarks show no regression

Remember: Refactoring should improve code quality while maintaining functionality. Always run tests before and after changes.