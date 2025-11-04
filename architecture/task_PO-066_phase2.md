---
title: "Architecture: Phase 2 - E2E Testing with GoMeta Integration"
type: "architecture-design"
description: "Detailed design for comprehensive E2E test scenarios with actual GoMeta runtime integration"
task_id: "PO-066-Phase2"
architect: "Meta Manager (Architect-A Role)"
date: "2025-11-04"
status: "Draft"
audience:
  - "architects"
  - "developers"
  - "ai-systems"
tags:
  - "e2e-testing"
  - "phase-2"
  - "gometa-integration"
  - "test-scenarios"
complexity: "advanced"
---

# Architecture: Phase 2 - E2E Testing with GoMeta Integration

**Task ID**: PO-066-Phase2
**Architect**: Meta Manager (Architect-A Role)
**Date**: 2025-11-04
**Status**: Draft

## Phase 2 Objectives

Transform the E2E framework from Phase 1 (currently using placeholder `ExecuteGoMeta`) into a fully integrated testing system that validates actual GoMeta runtime execution with comprehensive test coverage.

## Current State Analysis

### Phase 1 Accomplishments
- ✅ Core framework infrastructure complete (`framework.go`)
- ✅ Test suite structure established (`suite.go`)
- ✅ Basic pipeline test exists (`pipeline_test.go`)
- ✅ One golden file fixture (`simple_user.go`)
- ✅ Framework unit tests passing (17/17)
- ✅ 89.2% active code coverage

### Phase 1 Limitations
- ❌ `ExecuteGoMeta` is a placeholder (uses `go run .` not actual runtime)
- ❌ Only 1 test scenario (basic pipeline)
- ❌ No CLI argument testing
- ❌ No plugin integration testing
- ❌ No error scenario validation
- ❌ Limited golden file coverage

## Phase 2 Design

### 1. GoMeta Runtime Integration Strategy

**Decision: Direct Runtime Integration (Not Subprocess)**

Replace the current subprocess-based `ExecuteGoMeta` with direct GoMeta runtime calls:

```go
// Current (Phase 1) - Subprocess approach
func ExecuteGoMeta(t *testing.T, project *TestProject, opts ExecuteOptions) *ExecutionResult {
    cmd := exec.CommandContext(ctx, "go", append([]string{"run", "."}, args...)...)
    // ...
}

// Phase 2 - Direct runtime integration
func ExecuteGoMeta(t *testing.T, project *TestProject, opts ExecuteOptions) *ExecutionResult {
    // 1. Load configuration from project.ConfigPath
    cfg, err := core.LoadConfig(project.ConfigPath)
    if err != nil {
        return &ExecutionResult{Success: false, Error: err}
    }

    // 2. Create logger and context
    logger := core.NewLogger(cfg.Logging)
    ctx := core.NewContext(cfg, logger)

    // 3. Initialize runtime
    runtime := core.NewRuntime(cfg, logger)

    // 4. Register all production modules
    registerProductionModules(runtime)

    // 5. Execute pipeline
    err = runtime.Execute(ctx)

    // 6. Capture result
    return &ExecutionResult{
        Success: err == nil,
        Error: err,
        GeneratedFiles: listGeneratedFiles(project.GeneratedDir),
        Project: project,
    }
}

// Helper to register all modules as production does
func registerProductionModules(runtime *core.Runtime) {
    runtime.Register(parser.New())
    runtime.Register(generator.New())
    runtime.Register(builder.New())
    runtime.Register(cli.New())
    runtime.Register(plugin.New())
    // ... all production modules
}
```

**Rationale:**
- **Better error visibility**: Direct access to GoMeta internal errors
- **Faster execution**: No subprocess overhead
- **State inspection**: Can validate context data between modules
- **Easier debugging**: Stack traces point to actual code, not subprocess
- **Coverage tracking**: Go coverage tools work across E2E tests

**Alternative Rejected:** Keep subprocess approach
- Harder to debug
- No coverage tracking
- Can't inspect internal state
- Subprocess management complexity

### 2. Comprehensive E2E Test Scenarios

#### Test Scenario 1: CLI Argument Parsing and Configuration
**File**: `e2e/cli_args_test.go` (NEW)

```go
//go:build e2e

package e2e

import (
    "testing"
    "github.com/stretchr/testify/suite"
)

type CLIArgsTestSuite struct {
    E2ETestSuite
}

func (s *CLIArgsTestSuite) TestConfigFileLoading() {
    // Test loading gometa.yaml with various configurations
}

func (s *CLIArgsTestSuite) TestEnvironmentVariableOverrides() {
    // Test GOMETA_* environment variables override config
}

func (s *CLIArgsTestSuite) TestInvalidConfigValidation() {
    // Test that invalid config files are rejected with clear errors
}

func (s *CLIArgsTestSuite) TestMinimalConfigDefaults() {
    // Test that minimal config uses sensible defaults
}
```

**Test Cases:**
1. Valid config file loads successfully
2. Environment variables override config values
3. Invalid config returns validation error
4. Missing config falls back to defaults
5. Config with missing required fields fails gracefully

#### Test Scenario 2: API Module Code Generation
**File**: `e2e/api_generation_test.go` (NEW)

```go
type APIGenerationTestSuite struct {
    E2ETestSuite
}

func (s *APIGenerationTestSuite) TestSimpleAPIGeneration() {
    // Input: User model with @api annotation
    // Output: REST handlers, routes, OpenAPI spec
    // Validation: Files exist, compile, match golden files
}

func (s *APIGenerationTestSuite) TestCRUDEndpointsGeneration() {
    // Input: Model with CRUD operations
    // Output: Full CRUD handler suite
}

func (s *APIGenerationTestSuite) TestCustomEndpointGeneration() {
    // Input: Model with custom method annotations
    // Output: Custom route handlers
}
```

**Golden Files:**
- `e2e/testdata/golden/simple_api_handler.go`
- `e2e/testdata/golden/simple_api_routes.go`
- `e2e/testdata/golden/simple_api_openapi.yaml`

#### Test Scenario 3: CLI Module Code Generation
**File**: `e2e/cli_generation_test.go` (NEW)

```go
type CLIGenerationTestSuite struct {
    E2ETestSuite
}

func (s *CLIGenerationTestSuite) TestSimpleCLIGeneration() {
    // Input: Model with @cli annotation
    // Output: CLI commands, flags, subcommands
}

func (s *CLIGenerationTestSuite) TestNestedSubcommands() {
    // Input: Complex command hierarchy
    // Output: Nested command structure
}

func (s *CLIGenerationTestSuite) TestFlagGeneration() {
    // Input: Model fields with flag annotations
    // Output: Properly typed CLI flags
}
```

**Golden Files:**
- `e2e/testdata/golden/simple_cli_cmd.go`
- `e2e/testdata/golden/simple_cli_flags.go`

#### Test Scenario 4: Plugin System Integration
**File**: `e2e/plugin_integration_test.go` (NEW)

```go
type PluginIntegrationTestSuite struct {
    E2ETestSuite
}

func (s *PluginIntegrationTestSuite) TestPluginLoading() {
    // Test plugin discovery and initialization
}

func (s *PluginIntegrationTestSuite) TestPluginExecutionOrder() {
    // Test that plugins execute in correct dependency order
}

func (s *PluginIntegrationTestSuite) TestPluginEventHooks() {
    // Test that plugin hooks are called at right times
}

func (s *PluginIntegrationTestSuite) TestPluginFailureIsolation() {
    // Test that failed plugin doesn't crash pipeline
}
```

**Test Plugin Fixtures:**
- `e2e/testdata/plugins/test_validator_plugin.go` - Simple validation plugin
- `e2e/testdata/plugins/test_transformer_plugin.go` - Data transformation plugin

#### Test Scenario 5: Error Handling and Recovery
**File**: `e2e/error_scenarios_test.go` (NEW)

```go
type ErrorScenariosTestSuite struct {
    E2ETestSuite
}

func (s *ErrorScenariosTestSuite) TestInvalidModelSyntax() {
    // Input: Go file with syntax errors
    // Expected: Clear error message, no panic
}

func (s *ErrorScenariosTestSuite) TestCircularModuleDependency() {
    // Input: Config with circular module deps
    // Expected: Cycle detection error
}

func (s *ErrorScenariosTestSuite) TestMissingRequiredModule() {
    // Input: Config requiring non-existent module
    // Expected: Missing dependency error
}

func (s *ErrorScenariosTestSuite) TestInvalidAnnotationSyntax() {
    // Input: Model with malformed @gometa: tags
    // Expected: Annotation parsing error
}

func (s *ErrorScenariosTestSuite) TestPermissionDeniedError() {
    // Input: Read-only generated directory
    // Expected: Graceful error, no partial writes
}
```

### 3. Golden File Strategy

#### Directory Structure
```
e2e/testdata/
├── models/              # Input model files
│   ├── simple_user.go   # Existing
│   ├── api_product.go   # NEW - API generation test
│   ├── cli_task.go      # NEW - CLI generation test
│   ├── plugin_data.go   # NEW - Plugin integration test
│   └── invalid/         # NEW - Error scenario inputs
│       ├── syntax_error.go
│       ├── circular_dep.go
│       └── bad_annotation.go
├── configs/             # NEW - Test configurations
│   ├── minimal.yaml
│   ├── full_featured.yaml
│   ├── invalid.yaml
│   └── plugin_enabled.yaml
├── golden/              # Expected outputs
│   ├── api/             # NEW - API golden files
│   │   ├── simple_api_handler.go
│   │   ├── simple_api_routes.go
│   │   └── simple_api_openapi.yaml
│   ├── cli/             # NEW - CLI golden files
│   │   ├── simple_cli_cmd.go
│   │   └── simple_cli_flags.go
│   └── parser/          # Existing parser golden files
│       └── simple_user_parsed.json
└── plugins/             # NEW - Test plugin implementations
    ├── test_validator_plugin.go
    └── test_transformer_plugin.go
```

#### Golden File Naming Convention
`<test_scenario>_<module>_<artifact>.go`

Examples:
- `simple_api_handler.go` - API handler for simple test
- `complex_cli_cmd.go` - CLI command for complex test
- `nested_api_routes.go` - API routes for nested test

#### Update Strategy
Run tests with `-update` flag to regenerate golden files:
```bash
go test -tags=e2e -v ./e2e/... -update
```

**When to update:**
- Intentional output format changes
- New features added to generators
- Bug fixes that change output

**Validation before update:**
- Manual review of diff
- Ensure changes are intentional
- Verify all tests still pass after update

### 4. Test Data Organization

**Model Fixtures** (`e2e/testdata/models/`):
- `simple_user.go` - Basic struct (existing)
- `api_product.go` - REST API annotations
- `cli_task.go` - CLI command annotations
- `plugin_data.go` - Plugin processing annotations
- `complex_relationships.go` - Multi-struct dependencies

**Config Fixtures** (`e2e/testdata/configs/`):
- `minimal.yaml` - Bare minimum configuration
- `full_featured.yaml` - All modules enabled
- `invalid.yaml` - Invalid config for error testing
- `plugin_enabled.yaml` - With plugin configuration

**Plugin Fixtures** (`e2e/testdata/plugins/`):
- `test_validator_plugin.go` - Validates model data
- `test_transformer_plugin.go` - Transforms model fields

## Implementation Plan

### Modified Files

| File | Changes | Rationale |
|------|---------|-----------|
| `e2e/framework.go` | Replace `ExecuteGoMeta` with direct runtime integration | Enable actual GoMeta execution |
| `e2e/suite.go` | Add module registration helper | Simplify test setup |

### New Test Files

| File | Purpose | Test Count |
|------|---------|------------|
| `e2e/cli_args_test.go` | CLI argument and config testing | 5 tests |
| `e2e/api_generation_test.go` | API module code generation | 4 tests |
| `e2e/cli_generation_test.go` | CLI module code generation | 4 tests |
| `e2e/plugin_integration_test.go` | Plugin system integration | 5 tests |
| `e2e/error_scenarios_test.go` | Error handling validation | 6 tests |

**Total New Tests**: 24 tests (Phase 1: 1 test → Phase 2: 25 tests)

### New Fixture Files

| File | Purpose |
|------|---------|
| `testdata/models/api_product.go` | API generation input |
| `testdata/models/cli_task.go` | CLI generation input |
| `testdata/models/plugin_data.go` | Plugin integration input |
| `testdata/models/invalid/*.go` | Error scenario inputs (3 files) |
| `testdata/configs/*.yaml` | Test configurations (4 files) |
| `testdata/golden/api/*.go` | API golden files (3 files) |
| `testdata/golden/cli/*.go` | CLI golden files (2 files) |
| `testdata/plugins/*.go` | Test plugin implementations (2 files) |

**Total New Fixtures**: 17 files

## Coverage and Quality Targets

### Test Coverage
- **Framework coverage**: Maintain 90%+ (currently 89.2%)
- **E2E scenario coverage**: All major modules (parser, generator, cli, api, plugin)
- **Error path coverage**: All error scenarios have explicit tests

### Test Quality Metrics
- **All tests pass**: 100% pass rate required
- **No race conditions**: `go test -race` must pass
- **No goroutine leaks**: Validate cleanup in suite teardown
- **Execution time**: < 5 minutes for full suite

### Code Review Score
- **Target**: 9.0/10.0 minimum
- **Current Phase 1**: 9.5/10.0

## Integration Points

### With Core Runtime
```go
import (
    "github.com/kousha/gometa/core"
)

// Direct access to:
// - core.Runtime
// - core.Context
// - core.Registry
// - core.EventBus
// - core.Config
// - core.Logger
```

### With Modules
```go
import (
    "github.com/kousha/gometa/modules/parser"
    "github.com/kousha/gometa/modules/generator"
    "github.com/kousha/gometa/modules/builder"
    "github.com/kousha/gometa/modules/cli"
    "github.com/kousha/gometa/modules/plugin"
)

// Register modules in tests as production does
```

### With Test Framework
- Use `testify/suite` for test organization
- Use `testify/require` for fatal assertions
- Use `testify/assert` for non-fatal assertions
- Use `t.TempDir()` for isolation

## Rollback and Recovery

### If Phase 2 Implementation Fails
1. Phase 1 framework remains functional
2. Revert Phase 2 changes (new test files only)
3. Phase 1 tests continue to pass
4. No impact on production code

### If Tests Are Flaky
1. Run with `-race` flag to detect races
2. Increase timeout values if needed
3. Add retry logic for transient failures
4. Disable flaky tests until fixed

### If Coverage Drops
1. Identify uncovered code paths
2. Add specific tests for gaps
3. Use coverage tools to visualize gaps
4. Iterate until 90%+ achieved

## Open Questions for Architect-B Review

1. **Runtime Integration Approach**: Is direct runtime integration the right choice, or should we support both programmatic and subprocess modes?

2. **Test Parallelization**: Should E2E tests use `t.Parallel()`, or run sequentially to avoid resource contention?

3. **Golden File Location**: Should golden files be in `testdata/golden/` or co-located with test files?

4. **Plugin Testing Complexity**: Are test plugins in scope for Phase 2, or should they be deferred to Phase 3?

5. **Error Scenario Coverage**: Are 6 error scenario tests sufficient, or should we add more edge cases?

6. **Performance Benchmarks**: Should Phase 2 include performance benchmarks, or save them for a later phase?

## Success Criteria

Phase 2 is complete when:
- ✅ `ExecuteGoMeta` uses actual GoMeta runtime
- ✅ 24+ new E2E tests implemented
- ✅ All 25 tests passing (Phase 1 + Phase 2)
- ✅ 90%+ framework coverage maintained
- ✅ No race conditions detected
- ✅ 17+ fixture files created
- ✅ All tests complete in < 5 minutes
- ✅ Code review score ≥ 9.0/10.0
- ✅ Architect-B approval received

---

**Document Status**: Ready for Architect-B Review
**Next Agent**: architect-b for peer review
**Expected Timeline**: Phase 2 implementation 3-4 hours after approval
