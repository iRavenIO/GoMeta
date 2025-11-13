# Refactor GoMeta Code (Updated with Agent Integration)

## Agents Involved
- Researcher Agent: Analyze patterns and issues
- Architecture Designer Agent: Plan refactoring
- GoMeta Developer Agent: Implement changes
- Test Engineer Agent: Validate with tests
- Doc Specialist Agent: Update documentation
- Task Manager Agent: Orchestrate
- Reporter Agent: Track progress

## Workflow
```
Analysis → Planning → Implementation → Testing → Documentation
```

## Refactoring Process with Agents

**Stage 1: Analysis**
- Agent: Researcher Agent
- Analyzes current patterns
- Identifies deviations from GoMeta standards
- Researches best practices
- Duration: 30 minutes

**Stage 2: Planning**
- Agent: Architecture Designer Agent
- Plans refactoring approach
- Identifies breaking changes
- Plans backward compatibility
- Duration: 1 hour

**Stage 3: Implementation**
- Agent: GoMeta Developer Agent
- Implements changes per plan
- Maintains GoMeta patterns
- Duration: 2-4 hours

**Stage 4: Validation**
- Agent: Test Engineer Agent
- Runs all existing tests
- Adds new tests
- Verifies no regressions
- Duration: 1-2 hours

**Stage 5: Documentation**
- Agent: Doc Specialist Agent
- Updates documentation
- Documents changes
- Duration: 30 minutes

## What Agents Check During Refactoring

**GoMeta Patterns**:
- BaseModule usage
- Functional options pattern
- Error handling approach
- Context usage
- Interface design
- Dependency direction
- No circular imports
- Thread safety

**Code Quality**:
- Function size (<50 lines preferred)
- Cyclomatic complexity (<10 preferred)
- Naming clarity
- Documentation completeness

**Testing**:
- Coverage >90%
- Error path coverage
- Mock quality

## Instructions

1. **Analyze the target code** (Researcher Agent):
   - Component: {{COMPONENT}}
   - Current issues: {{ISSUES}}
   - Refactoring goals: {{GOALS}}

2. **Architecture Designer checks against GoMeta patterns**:
   - Module pattern compliance
   - Error handling standards
   - Context usage patterns
   - Event bus integration
   - DAG dependency correctness

3. **GoMeta Developer applies refactoring improvements**:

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

4. **GoMeta Developer ensures backward compatibility**:
   - Maintain existing interfaces
   - Preserve public API contracts
   - Update tests for changes

5. **GoMeta Developer applies performance optimizations**:
   - Reduce allocations
   - Use sync.Pool for temporary objects
   - Optimize hot paths
   - Add benchmarks

6. **Test Engineer updates tests**:
   - Modify existing tests for changes
   - Add new test cases
   - Maintain >95% coverage

7. **Validation checklist**:
   - [ ] Code follows GoMeta patterns
   - [ ] All tests pass
   - [ ] No new linter warnings
   - [ ] Documentation updated
   - [ ] Benchmarks show no regression

## Command Usage

### Basic Usage
```bash
/gometa-refactor --component modules/auth
```

### With Specific Goals
```bash
/gometa-refactor --component modules/auth \
  --goals "reduce complexity,improve error handling"
```

### With Performance Focus
```bash
/gometa-refactor --component modules/auth \
  --goals "optimize performance" \
  --benchmarks
```

### Full Refactoring
```bash
/gometa-refactor --component modules/auth \
  --goals "full compliance" \
  --research \
  --update-docs
```

## Refactoring Patterns

### Module Refactoring
```go
// Before
type MyModule struct {
    // Direct implementation
}

// After (refactored by GoMeta Developer)
type MyModule struct {
    *core.BaseModule
    // Additional fields
}

func New() *MyModule {
    return &MyModule{
        BaseModule: core.NewBaseModule("mymodule").
            WithDependencies("dep1").
            WithPriority(core.PriorityHigh),
    }
}
```

### Error Handling Refactoring
```go
// Before
return errors.New("something failed")

// After (refactored by GoMeta Developer)
return errors.NewModuleError("module", "method", "operation failed", err).
    WithContext("key", value)
```

### Context Usage Refactoring
```go
// Before
func Process(data interface{}, ctx *Context) error

// After (refactored by GoMeta Developer)
func Process(ctx *Context, data interface{}) error
```

## Reporting

Refactoring results reported by Reporter Agent:
- Lines changed
- Complexity reduction
- Test results
- Performance impact
- Breaking changes (if any)

Reports saved to: `~/reports/gometa/refactoring/{{COMPONENT_NAME}}-refactor-report.txt`

Remember: Refactoring should improve code quality while maintaining functionality. Always run tests before and after changes.