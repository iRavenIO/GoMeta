# Create Comprehensive Tests for GoMeta (Updated with Agent Integration)

## Agents Involved
- GoMeta Developer Agent: Provides code context
- Test Engineer Agent (Primary): Creates comprehensive tests
- Task Manager Agent: Orchestrates workflow
- Reporter Agent: Tracks progress

## Workflow
```
Code Analysis → Test Generation → Validation → Coverage Report
```

## Test Strategy Based on Component Type

### For Modules
- Unit tests for each method
- Lifecycle tests (Init, Process, Shutdown)
- Dependency validation tests
- Error handling tests
- Integration with event bus tests
- Context usage tests

### For Plugins
- Plugin installation tests
- Command registration tests
- Route registration tests
- Configuration loading tests
- Integration tests with GoMeta

### For Error Handlers
- Error creation tests
- Error wrapping tests
- Error context tests
- Recovery strategy tests

### For Utilities
- Edge case tests
- Concurrency tests
- Performance tests
- Error condition tests

## How Testing Works with Agents

**Stage 1: Code Analysis**
- Agent: GoMeta Developer Agent
- Analyzes component
- Identifies test needs
- Duration: 15 minutes

**Stage 2: Test Generation**
- Agent: Test Engineer Agent
- Generates test cases:
  * Success cases (happy path)
  * Error cases (validation, missing data)
  * Edge cases (empty input, large data)
  * Concurrency cases (if applicable)
- Creates proper mocking
- Duration: 2-3 hours

**Stage 3: Coverage Validation**
- Agent: Test Engineer Agent
- Runs tests with -cover flag
- Ensures >95% coverage
- Covers all error paths
- Duration: 30 minutes

**Stage 4: Reporting**
- Agent: Reporter Agent
- Generates coverage report
- Shows metrics:
  * Total test count
  * Coverage percentage
  * Failed tests (if any)
  * Performance impact

## Instructions

1. **Identify the component to test** (GoMeta Developer Agent analyzes):
   - Component path: {{COMPONENT_PATH}}
   - Component type: {{TYPE}} (module/service/handler/etc.)

2. **Test Engineer Agent creates table-driven tests** with these categories:
   - Success cases (happy path)
   - Error cases (validation, missing data)
   - Edge cases (empty input, large data)
   - Concurrency cases (if applicable)

3. **Test Engineer Agent uses GoMeta testing patterns**:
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

4. **Test Engineer Agent mocks dependencies properly**:
   - Use MockModule for module dependencies
   - Create test contexts with required data
   - Mock external services

5. **Test Engineer Agent verifies coverage**:
   - Run tests with -cover flag
   - Ensure >95% coverage
   - Cover all error paths

6. **Test Engineer Agent adds integration tests if needed**:
   - Test module interactions
   - Verify event bus communication
   - Check context transactions

7. **Test Engineer Agent includes benchmarks** for performance-critical code

## Command Usage

### Basic Usage
```bash
/gometa-test create --path modules/auth
```

### With Specific Coverage Target
```bash
/gometa-test create --path modules/auth --coverage 98
```

### With Integration Tests
```bash
/gometa-test create --path modules/auth --integration
```

### With Benchmarks
```bash
/gometa-test create --path modules/auth --benchmarks
```

## Test Categories Created

### Unit Tests
```go
func TestFunction_Name(t *testing.T) {
    // Arrange
    input := prepareInput()
    expected := expectedOutput()

    // Act
    result := functionUnderTest(input)

    // Assert
    assert.Equal(t, expected, result)
}
```

### Integration Tests
```go
func TestModuleIntegration(t *testing.T) {
    // Setup runtime
    rt := runtime.New()
    rt.RegisterModule(moduleA.New())
    rt.RegisterModule(moduleB.New())

    // Execute
    err := rt.Execute(context.Background())

    // Verify
    assert.NoError(t, err)
}
```

### Benchmark Tests
```go
func BenchmarkFunction(b *testing.B) {
    setup()
    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        functionUnderTest()
    }
}
```

## Coverage Requirements

- Modules: >95%
- Plugins: >90%
- Core packages: >95%
- Utilities: >85%

## Reporting

Test results reported by Reporter Agent include:
- Test count by category
- Coverage percentage
- Failed tests details
- Performance benchmarks
- Recommendations for improvement

Reports saved to: `~/reports/gometa/tests/{{COMPONENT_NAME}}-test-report.txt`

Remember: Follow patterns from existing tests in the codebase and ensure tests are maintainable and clear.