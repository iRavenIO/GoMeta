# Create Comprehensive Tests for GoMeta

Generate comprehensive tests for a GoMeta component following the framework's testing standards.

## Instructions

1. Identify the component to test:
   - Component path: {{COMPONENT_PATH}}
   - Component type: {{TYPE}} (module/service/handler/etc.)

2. Create table-driven tests with these categories:
   - Success cases (happy path)
   - Error cases (validation, missing data)
   - Edge cases (empty input, large data)
   - Concurrency cases (if applicable)

3. Use GoMeta testing patterns:
   ```go
   tests := []struct {
       name    string
       setup   func(*context.Context)
       input   interface{}
       want    interface{}
       wantErr bool
       errMsg  string
   }{
       // Test cases
   }
   ```

4. Mock dependencies properly:
   - Use MockModule for module dependencies
   - Create test contexts with required data
   - Mock external services

5. Verify coverage:
   - Run tests with -cover flag
   - Ensure >90% coverage
   - Cover all error paths

6. Add integration tests if needed:
   - Test module interactions
   - Verify event bus communication
   - Check context transactions

7. Include benchmarks for performance-critical code

Remember: Follow patterns from existing tests in the codebase and ensure tests are maintainable and clear.