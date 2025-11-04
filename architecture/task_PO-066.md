---
title: "Architecture: End-to-End Testing Framework for GoMeta"
type: "architecture-design"
description: "Detailed architecture for implementing comprehensive E2E testing infrastructure that validates complete GoMeta pipeline from model parsing to code generation"
task_id: "PO-066"
architect: "Architect A"
date: "2025-11-04"
status: "Draft"
audience:
  - "architects"
  - "developers"
  - "ai-systems"
tags:
  - "e2e-testing"
  - "architecture"
  - "testing-framework"
  - "qa"
complexity: "advanced"
---

# Architecture: End-to-End Testing Framework for GoMeta

**Task ID**: PO-066
**Architect**: Architect A
**Date**: 2025-11-04
**Status**: Draft

## Design Overview

### High-Level Solution

The E2E testing framework will create a comprehensive testing infrastructure that validates the entire GoMeta pipeline from model definition through code generation, compilation, and validation. Unlike unit tests (which test individual functions) and integration tests (which test module interactions), E2E tests will validate complete user workflows in isolated environments.

**Core Architecture Components:**

1. **Test Framework Layer** (`e2e/framework.go`)
   - Project scaffolding and temporary directory management
   - GoMeta execution harness (CLI and programmatic)
   - Generated code validation utilities
   - Cleanup and teardown automation

2. **Test Suite Layer** (`e2e/*_test.go`)
   - Pipeline tests (full model → code flow)
   - CLI workflow tests (command execution validation)
   - Generation quality tests (syntax, compilation, linting)
   - Plugin lifecycle tests (loading, execution, hot-reload)
   - Error scenario tests (invalid input handling)
   - Performance benchmarks (pipeline execution time)

3. **Test Fixtures Layer** (`e2e/fixtures/`)
   - Sample model definitions (simple, complex, edge cases)
   - Expected output templates (golden files)
   - Configuration variations (minimal, full-featured)
   - Plugin test implementations

4. **CI/CD Integration** (`.github/workflows/e2e-tests.yml`)
   - Dedicated E2E test workflow
   - Parallel test execution where safe
   - Performance regression detection
   - Test result reporting and metrics

### Key Architectural Decisions

**Decision 1: Build Tags for Test Separation**
- **Choice**: Use `//go:build e2e` build tags to separate E2E tests from unit tests
- **Rationale**:
  - E2E tests are slower and require more resources
  - Developers should run unit tests quickly during development
  - CI can run E2E tests separately with appropriate timeouts
  - Prevents accidental execution of expensive tests
- **Alternative Rejected**: Separate `e2e/` package outside `GoMeta-HTTP`
  - Would complicate imports and access to internal packages
  - Would not benefit from existing test utilities

**Decision 2: Test Environment Isolation Using t.TempDir()**
- **Choice**: Each test gets isolated temporary directory via `t.TempDir()`
- **Rationale**:
  - Automatic cleanup on test completion
  - No cross-test contamination
  - Works with parallel test execution
  - Standard Go testing practice
- **Alternative Rejected**: Shared test directory with manual cleanup
  - Risk of test interference
  - Complex cleanup logic
  - Race conditions in parallel execution

**Decision 3: Programmatic GoMeta Execution (Not Shell Commands)**
- **Choice**: Import and call GoMeta runtime directly rather than exec'ing CLI
- **Rationale**:
  - Better error reporting and debugging
  - No subprocess overhead
  - Direct access to internal state for validation
  - Easier to test error paths and edge cases
- **Alternative Rejected**: Shell out to `gometa` CLI binary
  - Harder to debug failures
  - Can't test internal state directly
  - Subprocess management complexity

**Decision 4: Golden File Pattern for Output Validation**
- **Choice**: Store expected outputs as golden files, with update flag for refreshing
- **Rationale**:
  - Clear expected vs. actual comparison
  - Human-readable expected outputs in repo
  - Easy to review changes when output format evolves
  - Standard practice for code generation testing
- **Implementation**: `-update` flag to refresh golden files when intentional changes occur

**Decision 5: testify/suite for Test Organization**
- **Choice**: Use testify/suite package for test lifecycle management
- **Rationale**:
  - Setup/TearDown hooks for suite-level resources
  - SetupTest/TearDownTest for per-test isolation
  - Assertion helpers (require.NoError, assert.Equal, etc.)
  - Industry standard for Go test organization
- **Alternative Rejected**: Plain Go testing with manual setup/teardown
  - More boilerplate code
  - Error-prone cleanup logic
  - Less readable test code

### How This Fits Into GoMeta Architecture

The E2E testing framework is **non-invasive** to the core GoMeta architecture:

- **No changes to Module interface**: Tests consume existing module system
- **No changes to Runtime**: Tests use Runtime as production code does
- **No changes to core packages**: Tests validate behavior, don't modify it
- **Additive only**: New `e2e/` directory with zero impact on existing code

The framework exercises the complete module pipeline:
```
Test Harness
    ↓
Runtime.Init()
    ↓
Registry.Register(modules...)
    ↓
Runtime.Execute()
    ↓
[Parser] → [Generator] → [Builder] → [CLI] → etc. (via DAG)
    ↓
Validate Generated Output
```

## Impacted Components

### New Files to Create

| File | Purpose | Risk Level |
|------|---------|------------|
| `e2e/framework.go` | Core E2E test framework utilities | Low |
| `e2e/framework_test.go` | Unit tests for framework functions | Low |
| `e2e/suite.go` | Base test suite with common setup | Low |
| `e2e/pipeline_test.go` | Complete pipeline workflow tests | Low |
| `e2e/cli_test.go` | CLI command execution tests | Low |
| `e2e/generation_test.go` | Code generation quality tests | Low |
| `e2e/plugin_lifecycle_test.go` | Plugin loading/reload tests | Low |
| `e2e/error_scenarios_test.go` | Error handling validation tests | Low |
| `e2e/performance_test.go` | Benchmark tests for pipeline | Low |
| `e2e/fixtures/` | Test data and golden files directory | Low |
| `e2e/README.md` | E2E testing documentation | Low |
| `.github/workflows/e2e-tests.yml` | CI workflow for E2E tests | Low |

### Modified Files

| File | Change | Reason | Risk Level |
|------|--------|--------|------------|
| `GoMeta-HTTP/README.md` | Add E2E testing section | Document new test capability | Very Low |
| `.github/workflows/go-ci.yml` | Add E2E test job reference | Integrate E2E tests in CI | Low |

### New Documentation Files

| File | Purpose | Risk Level |
|------|---------|------------|
| `docs/GUIDES/E2E_TESTING_GUIDE.md` | How to write and run E2E tests | Low |
| `docs/TECHNICAL/E2E_FRAMEWORK_DESIGN.md` | Framework architecture deep dive | Low |

### No Changes Required To

- ✅ Any module implementation files
- ✅ Core runtime, registry, context, or eventbus
- ✅ Existing unit or integration tests
- ✅ Build configuration (go.mod/go.sum)

## Dependency Flow Diagram

### E2E Test Execution Flow

```
┌─────────────────────────────────────────────────────────────┐
│                        E2E Test                              │
│  (e.g., TestCompletePipelineExecution)                      │
└────────────────┬────────────────────────────────────────────┘
                 │
                 v
┌─────────────────────────────────────────────────────────────┐
│                    Test Framework                            │
│  - SetupTestProject(t, modelFile) → projectDir              │
│  - ExecuteGoMeta(projectDir, config) → result               │
│  - ValidateGeneratedCode(result) → error                    │
│  - CompareWithGolden(result, goldenFile) → diff             │
└────────────────┬────────────────────────────────────────────┘
                 │
                 v
┌─────────────────────────────────────────────────────────────┐
│               GoMeta Runtime (Production Code)               │
│                                                              │
│  Runtime.Init(config)                                        │
│      ↓                                                       │
│  Registry.Register(modules...) → DAG validation             │
│      ↓                                                       │
│  Runtime.Execute(context)                                    │
│      ↓                                                       │
│  [Parser] → [Generator] → [Builder] → [CLI] → ...          │
│      ↓                                                       │
│  Generated Output Files                                      │
└────────────────┬────────────────────────────────────────────┘
                 │
                 v
┌─────────────────────────────────────────────────────────────┐
│                  Validation Layer                            │
│  - go build ./... (compilation check)                        │
│  - golangci-lint (static analysis)                          │
│  - go test ./... (generated test execution)                 │
│  - File existence and content validation                    │
└─────────────────────────────────────────────────────────────┘
```

### Data Flow Through Framework

```
Test Input (Model Definition)
    ↓
Framework.SetupTestProject()
    → Creates temp directory
    → Copies model file
    → Creates minimal gometa.yaml config
    ↓
Framework.ExecuteGoMeta()
    → Initializes Runtime with temp config
    → Registers all modules
    → Executes pipeline
    → Captures output and errors
    ↓
Framework.ValidateGeneratedCode()
    → Checks file generation
    → Validates Go syntax
    → Runs compilation test
    → Compares with golden file (if provided)
    ↓
Test Assertions
    → require.NoError(err)
    → assert.FileExists(expectedFile)
    → assert.Equal(expectedContent, actualContent)
```

### Module Dependencies for E2E Tests

The E2E framework has **no compile-time dependencies** on any specific GoMeta modules. It depends on:

- Standard library: `testing`, `os`, `path/filepath`, `io`, `bytes`
- Testing framework: `github.com/stretchr/testify/suite`, `testify/require`, `testify/assert`
- GoMeta packages: `core` (for Runtime, Context, Config)
- Go toolchain: `go build`, `go test`, `golangci-lint` (for validation)

At runtime, E2E tests exercise **all modules** that are registered in the production runtime:
- parser
- generator
- builder
- cli
- plugin
- migration
- policy
- template
- admin
- commandreg

## Detailed Framework API Design

### Core Framework Functions

```go
package e2e

import (
    "testing"
    "github.com/kousha/gometa/core"
)

// SetupTestProject creates an isolated test project directory with model and config
func SetupTestProject(t *testing.T, opts ProjectOptions) *TestProject {
    // Implementation:
    // 1. Create t.TempDir() for project root
    // 2. Copy model file from opts.ModelFile to projectDir/models/
    // 3. Generate gometa.yaml with opts.Config (or defaults)
    // 4. Create expected directory structure (generated/, etc.)
    // 5. Return *TestProject with cleanup registered
}

// ExecuteGoMeta runs the GoMeta pipeline programmatically
func ExecuteGoMeta(t *testing.T, project *TestProject, opts ExecuteOptions) *ExecutionResult {
    // Implementation:
    // 1. Load configuration from project.ConfigPath
    // 2. Create core.Context with config
    // 3. Initialize core.Runtime
    // 4. Register all production modules
    // 5. Call runtime.Execute()
    // 6. Capture stdout/stderr
    // 7. Return result with error, output, generated files list
}

// ValidateGeneratedCode runs validation checks on generated output
func ValidateGeneratedCode(t *testing.T, result *ExecutionResult, opts ValidationOptions) {
    // Implementation:
    // 1. Check expected files exist
    // 2. Run `go build ./...` in generated code directory
    // 3. Run `golangci-lint` if opts.RunLinter == true
    // 4. Run `go test ./...` if opts.RunTests == true
    // 5. Assert no errors occurred
}

// CompareWithGolden compares generated output with golden file
func CompareWithGolden(t *testing.T, actualFile, goldenFile string, update bool) {
    // Implementation:
    // 1. Read actual file content
    // 2. Read golden file content (or create if update==true)
    // 3. Normalize whitespace/paths if needed
    // 4. Assert equality with detailed diff on mismatch
}
```

### Test Suite Base Class

```go
// E2ETestSuite provides common setup/teardown for E2E tests
type E2ETestSuite struct {
    suite.Suite
    TempRoot   string  // Root directory for all test projects in this suite
    Projects   []*TestProject  // Track projects for bulk operations
}

// SetupSuite runs once before all tests in the suite
func (s *E2ETestSuite) SetupSuite() {
    // Verify Go toolchain available
    // Verify golangci-lint installed (if needed)
    // Pre-compile gometa if needed for CLI tests
}

// TearDownSuite runs once after all tests complete
func (s *E2ETestSuite) TearDownSuite() {
    // Cleanup any suite-level resources
}

// SetupTest runs before each individual test
func (s *E2ETestSuite) SetupTest() {
    // Reset context, clear state
}

// TearDownTest runs after each individual test
func (s *E2ETestSuite) TearDownTest() {
    // Verify no goroutine leaks
    // Ensure all temp directories cleaned up
}
```

## Rollback and Recovery Plan

### Failure Scenarios and Handling

**Scenario 1: E2E Test Framework Has Bugs**
- **Detection**: Framework unit tests fail, or E2E tests panic
- **Impact**: E2E tests cannot run, but production code unaffected
- **Recovery**:
  - Fix framework bugs in `e2e/framework.go`
  - Re-run framework unit tests to verify fix
  - E2E tests disabled via build tags until fix confirmed
- **Rollback**: Remove `e2e/` directory, revert CI workflow changes

**Scenario 2: E2E Tests Are Flaky (Non-Deterministic Failures)**
- **Detection**: Tests pass/fail inconsistently in CI
- **Root Causes**:
  - Timing issues (goroutine races)
  - Filesystem races (parallel writes to same directory)
  - Network dependencies (if any external calls)
- **Recovery**:
  - Add `-race` flag to detect race conditions
  - Use `t.Parallel()` carefully (only when tests are truly independent)
  - Ensure proper cleanup with defer functions
  - Add retry logic for genuinely flaky operations (with clear logging)
- **Mitigation**: Run E2E tests 10 times consecutively to verify stability

**Scenario 3: E2E Tests Take Too Long (> 5 minutes)**
- **Detection**: CI timeout or developer complaints
- **Recovery**:
  - Profile test execution: `go test -bench=. -cpuprofile=cpu.out`
  - Identify slow tests and optimize or mark as long-running
  - Use test sharding in CI (split tests across multiple jobs)
  - Skip expensive validation in short mode: `if testing.Short() { t.Skip() }`
- **Target**: < 5 minutes for complete E2E suite

**Scenario 4: Generated Code Validation Fails**
- **Detection**: `go build` or `golangci-lint` fails on generated code
- **Meaning**: Bug in production code generator, **not** E2E framework
- **Action**:
  - E2E test has correctly identified a bug
  - Fix the generator module (e.g., `modules/generator/`)
  - Re-run E2E tests to verify fix
  - This is expected behavior (tests catching bugs)

### Data Consistency Considerations

E2E tests are **read-only** with respect to production code:
- They do not modify any source files in `core/` or `modules/`
- They create temporary test projects in isolated directories
- All changes are ephemeral and cleaned up automatically

**Transaction Safety**: Not applicable - E2E tests don't modify shared state

**Migration Path**: Not applicable - E2E framework is additive only

## Suggested Test Areas

### 1. Unit Tests for Framework Itself (90%+ coverage target)

**File**: `e2e/framework_test.go`

Test cases:
- `TestSetupTestProject_CreatesExpectedStructure`
- `TestSetupTestProject_CopiesModelFile`
- `TestSetupTestProject_GeneratesValidConfig`
- `TestExecuteGoMeta_Success`
- `TestExecuteGoMeta_InvalidModel_ReturnsError`
- `TestValidateGeneratedCode_CompilationSuccess`
- `TestValidateGeneratedCode_SyntaxError_FailsValidation`
- `TestCompareWithGolden_Match`
- `TestCompareWithGolden_Mismatch_ShowsDiff`
- `TestCompareWithGolden_UpdateMode_WritesGoldenFile`

### 2. Complete Pipeline E2E Tests

**File**: `e2e/pipeline_test.go`

Test cases:
- `TestSimpleModelGeneration` - Single struct with basic fields
- `TestComplexModelGeneration` - Multiple structs with relationships
- `TestCustomAnnotationProcessing` - gometa: tags handled correctly
- `TestMultiPackageGeneration` - Multiple model packages
- `TestDependencyResolution` - Models with cross-package dependencies

### 3. CLI Workflow E2E Tests

**File**: `e2e/cli_test.go`

Test cases:
- `TestCLIInit_CreatesNewProject` - `gometa init` command
- `TestCLIGenerate_ProducesCode` - `gometa generate` command
- `TestCLIValidate_ChecksModels` - `gometa validate` command
- `TestCLIHelp_ShowsUsage` - `gometa help` command
- `TestCLIVersion_ShowsVersion` - `gometa version` command

### 4. Generation Quality E2E Tests

**File**: `e2e/generation_test.go`

Test cases:
- `TestGeneratedCodeCompiles` - All generated `.go` files compile
- `TestGeneratedCodePassesLint` - golangci-lint reports no issues
- `TestGeneratedTestsPass` - Generated test files execute successfully
- `TestGeneratedAPIConformsToSpec` - REST API matches OpenAPI spec
- `TestGeneratedMigrationsAreReversible` - Up/down migrations work

### 5. Plugin Lifecycle E2E Tests

**File**: `e2e/plugin_lifecycle_test.go`

Test cases:
- `TestPluginLoading_SuccessfulInit` - Plugin loads and initializes
- `TestPluginExecution_ProcessesData` - Plugin processes model correctly
- `TestPluginHotReload_ReloadsOnChange` - Plugin reloads when changed
- `TestPluginFailure_GracefulDegradation` - Failed plugin doesn't crash pipeline
- `TestMultiplePlugins_ExecuteInOrder` - Multiple plugins respect dependencies

### 6. Error Scenario E2E Tests

**File**: `e2e/error_scenarios_test.go`

Test cases:
- `TestInvalidModelSyntax_ReportsError` - Bad Go syntax in model
- `TestCircularDependency_DetectedAndReported` - Circular module deps
- `TestMissingDependency_ReportsError` - Required module not registered
- `TestInvalidConfiguration_ValidationFails` - Bad gometa.yaml
- `TestGeneratorFailure_RollbackCleanly` - Failed generation doesn't leave partial output

### 7. Performance Benchmark Tests

**File**: `e2e/performance_test.go`

Benchmark cases:
- `BenchmarkCompletePipeline` - Time full model → code generation
- `BenchmarkLargeModelParsing` - Time parsing large model file (1000+ structs)
- `BenchmarkParallelGeneration` - Time generating multiple packages in parallel
- `BenchmarkPluginOverhead` - Measure plugin loading/execution cost

**Performance Targets**:
- Simple model (5 structs) → code: < 500ms
- Complex model (50 structs) → code: < 2s
- Large model (500 structs) → code: < 10s

### Edge Cases to Test

1. **Empty model file** - Should generate minimal scaffolding
2. **Very long struct names** (> 100 chars) - Should handle or error gracefully
3. **Unicode in field names** - Should preserve or reject with clear error
4. **Deeply nested struct references** (A → B → C → D) - Should resolve correctly
5. **Concurrent test execution** - Tests run in parallel don't interfere
6. **Filesystem permission errors** - Graceful error handling
7. **Out of disk space** - Detect and report clearly
8. **Signal interruption** (Ctrl+C during generation) - Cleanup partial output

### Coverage Target Verification

Run coverage analysis:
```bash
go test -tags=e2e -coverprofile=e2e-coverage.out ./e2e/...
go tool cover -func=e2e-coverage.out | grep total
# Target: total: (statements) 90.0%+
```

### Race Condition Detection

All E2E tests must pass race detection:
```bash
go test -tags=e2e -race ./e2e/...
# Target: no race conditions detected
```

## Test Execution Workflow

### Local Development

```bash
# Run E2E tests locally
go test -tags=e2e -v ./e2e/...

# Run specific E2E test
go test -tags=e2e -v -run TestSimpleModelGeneration ./e2e/

# Run E2E tests with race detection
go test -tags=e2e -race ./e2e/...

# Run E2E benchmarks
go test -tags=e2e -bench=. ./e2e/performance_test.go

# Update golden files after intentional output changes
go test -tags=e2e -v ./e2e/... -update
```

### CI/CD Workflow

```yaml
# .github/workflows/e2e-tests.yml
name: E2E Tests

on:
  pull_request:
    branches: [main]
  push:
    branches: [main]

jobs:
  e2e-tests:
    name: End-to-End Tests
    runs-on: ubuntu-latest
    timeout-minutes: 10

    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.22'

      - name: Install golangci-lint
        run: |
          curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | \
            sh -s -- -b $(go env GOPATH)/bin latest

      - name: Run E2E tests
        run: go test -tags=e2e -v -race ./e2e/...

      - name: Run E2E benchmarks
        run: go test -tags=e2e -bench=. -benchmem ./e2e/performance_test.go

      - name: Upload E2E test results
        if: always()
        uses: actions/upload-artifact@v3
        with:
          name: e2e-test-results
          path: e2e/*.log
```

## Performance Considerations

### Test Execution Optimization

1. **Parallel Test Execution**
   - Mark independent tests with `t.Parallel()`
   - Ensure tests don't share global state
   - Use separate temp directories per test

2. **Resource Cleanup**
   - Always use `defer` for cleanup functions
   - Leverage `t.TempDir()` for automatic cleanup
   - Close file handles explicitly

3. **Compilation Caching**
   - Pre-compile gometa binary once per suite
   - Cache Go module dependencies in CI
   - Use build cache for generated code validation

4. **Selective Validation**
   - Skip expensive validation in `-short` mode
   - Only run linter on changed files if possible
   - Use golden files for fast comparison

### Memory Management

- **Avoid memory leaks**: Ensure goroutines terminate
- **Limit concurrent tests**: Use `-p` flag to control parallelism
- **Profile memory usage**: `go test -memprofile=mem.out` if needed

## Documentation Plan

### 1. E2E Testing Guide (`docs/GUIDES/E2E_TESTING_GUIDE.md`)

**Target Audience**: Developers adding new E2E tests

**Contents**:
- What are E2E tests and when to write them
- How to run E2E tests locally
- How to add a new E2E test (step-by-step)
- How to use the test framework functions
- How to create and update golden files
- How to debug failing E2E tests
- Best practices and common pitfalls

### 2. E2E Framework Design Document (`docs/TECHNICAL/E2E_FRAMEWORK_DESIGN.md`)

**Target Audience**: Developers modifying the framework itself

**Contents**:
- Architecture overview and design decisions
- Framework API reference
- Implementation details
- Extension points for custom validation
- Performance optimization strategies
- CI/CD integration details

### 3. E2E Test README (`e2e/README.md`)

**Target Audience**: Quick reference for developers

**Contents**:
- Quick start: How to run all E2E tests
- Directory structure explanation
- Test coverage summary
- Links to detailed guides
- Troubleshooting common issues

## Architecture Review Notes

**For Architect B to Review:**

1. **Build Tag Strategy**: Is `//go:build e2e` the right approach, or should we use a separate module?
2. **Test Isolation**: Is `t.TempDir()` sufficient, or do we need more sophisticated isolation (containers)?
3. **Validation Depth**: Should we validate generated code by compiling it, or is syntax checking enough?
4. **Performance Targets**: Are the proposed targets (< 5min total, < 500ms simple model) realistic?
5. **Golden File Management**: Should golden files be in `e2e/fixtures/golden/` or alongside tests?
6. **CI Integration**: Should E2E tests block PR merge, or run as informational only initially?
7. **Plugin Testing Complexity**: Plugin hot-reload tests may be complex - should they be Phase 6 instead?

## Open Questions

1. **Dependency on PO-065 (Integration Tests)**: Should E2E tests reuse any infrastructure from integration tests, or be completely independent?
   - **Recommendation**: Review PO-065 implementation first, reuse if applicable

2. **Test Fixtures Size**: How many test fixtures are sufficient?
   - **Proposal**: Start with 5 core fixtures (simple, complex, edge-case, plugin-enabled, error-case)
   - **Expand**: Add more fixtures as bugs are discovered

3. **Generated Code Execution**: Should E2E tests actually run the generated applications, or just validate they compile?
   - **Recommendation**: Phase 1 (PO-066): Compile and lint only
   - **Future**: Phase 2 could add runtime execution tests

4. **Test Data Persistence**: Should test fixtures be committed to git, or generated programmatically?
   - **Recommendation**: Commit fixtures - makes tests reproducible and reviewable

5. **Error Message Validation**: Should E2E tests assert specific error messages, or just that errors occur?
   - **Recommendation**: Assert error types/codes, not exact messages (messages may change)

6. **Docker for Isolation**: Should E2E tests run in Docker containers for absolute isolation?
   - **Recommendation**: Start without Docker (simpler, faster), add if isolation issues arise

---

## Implementation Checklist

- [ ] Create `e2e/` directory structure
- [ ] Implement `framework.go` with core utilities
- [ ] Write `framework_test.go` unit tests (90%+ coverage)
- [ ] Implement `suite.go` base test suite
- [ ] Create test fixtures in `e2e/fixtures/`
- [ ] Implement `pipeline_test.go` (complete pipeline tests)
- [ ] Implement `cli_test.go` (CLI workflow tests)
- [ ] Implement `generation_test.go` (code quality tests)
- [ ] Implement `plugin_lifecycle_test.go` (plugin tests)
- [ ] Implement `error_scenarios_test.go` (error handling tests)
- [ ] Implement `performance_test.go` (benchmarks)
- [ ] Create `.github/workflows/e2e-tests.yml`
- [ ] Write `e2e/README.md`
- [ ] Write `docs/GUIDES/E2E_TESTING_GUIDE.md`
- [ ] Write `docs/TECHNICAL/E2E_FRAMEWORK_DESIGN.md`
- [ ] Update `GoMeta-HTTP/README.md` with E2E testing section
- [ ] Run all E2E tests locally and verify 100% pass rate
- [ ] Verify no race conditions: `go test -tags=e2e -race ./e2e/...`
- [ ] Verify execution time < 5 minutes
- [ ] Verify framework coverage > 90%
- [ ] CI integration working and tests passing
- [ ] Code review by Architect B

---

**Document Status**: Ready for Architect B Review
**Next Steps**: Submit to Architect B for peer review and feedback iteration
**Expected Outcome**: Approved architecture ready for implementation by dev-agent
