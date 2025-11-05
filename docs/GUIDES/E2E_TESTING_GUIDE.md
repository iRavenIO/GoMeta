---
title: "End-to-End Testing Guide for GoMeta"
type: "guide"
description: "Comprehensive guide for writing, running, and debugging end-to-end tests in the GoMeta code generation framework"
audience:
  - "developers"
  - "qa-engineers"
  - "contributors"
tags:
  - "e2e-testing"
  - "testing"
  - "guide"
  - "how-to"
  - "quality-assurance"
status: "published"
created: "2025-11-04"
updated: "2025-11-04"
complexity: "beginner"
related_documents:
  - "docs/TECHNICAL/E2E_FRAMEWORK_DESIGN.md"
  - "architecture/task_PO-066.md"
  - "architecture/task_PO-066_phase3.md"
  - "GoMeta-HTTP/e2e/README.md"
---

# End-to-End Testing Guide for GoMeta

## Table of Contents

1. [Introduction](#introduction)
2. [Getting Started](#getting-started)
3. [Writing E2E Tests](#writing-e2e-tests)
4. [Test Scenarios](#test-scenarios)
5. [Advanced Topics](#advanced-topics)
6. [Debugging](#debugging)
7. [Best Practices](#best-practices)
8. [CI/CD Integration](#cicd-integration)
9. [Examples](#examples)
10. [FAQ](#faq)

---

## Introduction

### What is End-to-End Testing?

End-to-end (E2E) testing validates complete user workflows from start to finish. Unlike unit tests (which test individual functions) or integration tests (which test module interactions), E2E tests verify that the entire system works together correctly.

**In GoMeta, E2E tests validate:**
- Model file parsing
- Code generation pipeline
- Generated code compilation
- Output quality (linting, formatting)
- CLI command execution
- Plugin lifecycle management
- Error handling and recovery

### Why E2E Tests for GoMeta?

GoMeta is a code generation framework with multiple moving parts:
- **Parser module**: Reads Go struct definitions
- **Generator modules**: Create API handlers, CLI commands, repositories
- **Plugin system**: Extends functionality
- **CLI interface**: Provides user interaction

E2E tests ensure all these components work together seamlessly.

**Example workflow tested:**
```
User Model File → Parse → Generate API → Compile → Validate Quality
```

### When to Write E2E vs Unit Tests

**Use Unit Tests When:**
- Testing a single function or method
- Testing edge cases in isolation
- Need fast feedback (<1 second)
- Testing internal implementation details

**Use E2E Tests When:**
- Testing complete user workflows
- Validating generated code quality
- Testing CLI command execution
- Verifying plugin integration
- Testing error scenarios that span multiple modules

**Rule of Thumb:** If your test requires multiple modules to interact, it's probably an E2E test.

---

## Getting Started

### Prerequisites

**Required Tools:**
- Go 1.21 or later
- Git
- Text editor (VS Code, GoLand, etc.)

**Optional Tools:**
- `golangci-lint` (for generated code validation)
- `act` (for local CI testing)

### Quick Start in 5 Minutes

**Step 1: Clone the repository**

```bash
git clone https://github.com/kousha/gometa.git
cd gometa/GoMeta-HTTP
```

**Step 2: Run all E2E tests**

```bash
go test -tags=e2e -v ./e2e/...
```

**Expected output:**
```
=== RUN   TestPipelineTestSuite
=== RUN   TestPipelineTestSuite/TestBasicPipelineSetup
--- PASS: TestPipelineTestSuite (0.12s)
    --- PASS: TestPipelineTestSuite/TestBasicPipelineSetup (0.03s)
...
PASS
coverage: 60.6% of statements
ok      github.com/kousha/gometa/e2e    0.315s
```

**Step 3: Run a specific test**

```bash
go test -tags=e2e -v -run TestSimpleModelGeneration ./e2e/
```

**Step 4: Run with race detection**

```bash
go test -tags=e2e -race ./e2e/...
```

**Step 5: Generate coverage report**

```bash
go test -tags=e2e -coverprofile=coverage.out ./e2e/...
go tool cover -html=coverage.out -o coverage.html
open coverage.html  # macOS
xdg-open coverage.html  # Linux
```

### Understanding Test Output

**Successful test output:**
```
=== RUN   TestConfigFileLoading
    cli_args_test.go:25: Test project created at: /tmp/TestConfigFileLoading123456
    cli_args_test.go:35: Config loaded successfully
--- PASS: TestConfigFileLoading (0.05s)
```

**Failed test output:**
```
=== RUN   TestInvalidModelSyntax
    error_scenarios_test.go:30: expected error "syntax error" but got nil
--- FAIL: TestInvalidModelSyntax (0.02s)
```

**Key information:**
- Test name (e.g., `TestConfigFileLoading`)
- Temporary directory path (for debugging)
- Test duration
- Pass/Fail status

---

## Writing E2E Tests

### Test Structure and Patterns

All E2E tests follow this structure:

```go
//go:build e2e

package e2e

import (
    "testing"
    "github.com/stretchr/testify/suite"
)

// 1. Define test suite
type MyFeatureTestSuite struct {
    E2ETestSuite  // Inherit base suite
}

// 2. Register test suite
func TestMyFeatureTestSuite(t *testing.T) {
    suite.Run(t, new(MyFeatureTestSuite))
}

// 3. Write test methods
func (s *MyFeatureTestSuite) TestMyFeature() {
    // Setup
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "simple_user.go",
    })

    // Execute
    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
        Timeout: 1 * time.Minute,
    })

    // Validate
    s.Require().True(result.Success, "GoMeta should execute successfully")

    ValidateGeneratedCode(s.T(), result, ValidationOptions{
        CompilationRequired: true,
    })
}
```

**Critical Elements:**

1. **Build tag**: `//go:build e2e` (required)
2. **Suite inheritance**: Embed `E2ETestSuite`
3. **Test registration**: `suite.Run(t, new(...))`
4. **Setup/Execute/Validate** pattern

### Using the Framework API

#### SetupTestProject

Creates an isolated test project with temporary directories.

**Signature:**
```go
func SetupTestProject(t *testing.T, opts ProjectOptions) *TestProject
```

**Parameters:**
```go
type ProjectOptions struct {
    ModelFile        string            // Model file from testdata/models/
    ConfigContent    string            // Custom YAML config (optional)
    AdditionalFiles  map[string]string // Extra files to create (optional)
}
```

**Returns:**
```go
type TestProject struct {
    Root         string  // Project root directory
    ModelsDir    string  // Models directory path
    GeneratedDir string  // Generated code directory
    ConfigPath   string  // Config file path
}
```

**Example:**
```go
project := SetupTestProject(t, ProjectOptions{
    ModelFile: "simple_user.go",
    ConfigContent: `
project:
  name: "test-project"
  module: "github.com/test/project"
paths:
  models: "models"
  generated: "generated"
`,
    AdditionalFiles: map[string]string{
        "README.md": "# Test Project",
    },
})
```

**What it creates:**
```
/tmp/TestMyFeature123456/
├── gometa.yaml          # Configuration
├── models/
│   └── simple_user.go   # Your model file
├── generated/           # Output directory
└── README.md            # Additional files
```

#### ExecuteGoMeta

Runs GoMeta with the specified options.

**Signature:**
```go
func ExecuteGoMeta(t *testing.T, project *TestProject, opts ExecuteOptions) *ExecutionResult
```

**Parameters:**
```go
type ExecuteOptions struct {
    Timeout time.Duration     // Max execution time
    Args    []string          // CLI arguments (optional)
    Env     map[string]string // Environment variables (optional)
}
```

**Returns:**
```go
type ExecutionResult struct {
    Success      bool          // Execution succeeded
    Error        error         // Error if failed
    Output       string        // Combined stdout/stderr
    GeneratedFiles []string    // List of generated files
    Duration     time.Duration // Execution time
}
```

**Example:**
```go
result := ExecuteGoMeta(t, project, ExecuteOptions{
    Timeout: 2 * time.Minute,
    Args:    []string{"--verbose"},
    Env:     map[string]string{"DEBUG": "1"},
})

require.True(t, result.Success, "execution failed: %v", result.Error)
require.NotEmpty(t, result.GeneratedFiles, "no files generated")
```

#### ValidateGeneratedCode

Validates generated code quality.

**Signature:**
```go
func ValidateGeneratedCode(t *testing.T, result *ExecutionResult, opts ValidationOptions)
```

**Parameters:**
```go
type ValidationOptions struct {
    CompilationRequired bool     // Generated code must compile
    RunLinter          bool     // Run golangci-lint
    RunTests           bool     // Run generated tests
    ExpectedFiles      []string // Files that must exist
    ForbiddenFiles     []string // Files that must NOT exist
}
```

**Example:**
```go
ValidateGeneratedCode(t, result, ValidationOptions{
    CompilationRequired: true,
    RunLinter:          true,
    ExpectedFiles: []string{
        "generated/models/user.go",
        "generated/repository/user_repository.go",
    },
    ForbiddenFiles: []string{
        "generated/debug.go",  // Debug files shouldn't be generated
    },
})
```

#### CompareWithGolden

Compares generated output with golden file.

**Signature:**
```go
func CompareWithGolden(t *testing.T, actualPath, goldenPath string, update bool)
```

**Parameters:**
- `actualPath`: Path to generated file
- `goldenPath`: Path to expected output (relative to `testdata/golden/`)
- `update`: If true, update golden file instead of comparing

**Example:**
```go
CompareWithGolden(t,
    filepath.Join(project.GeneratedDir, "user_repository.go"),
    "testdata/golden/user_repository.go",
    *updateGolden,  // Command-line flag
)
```

### Creating Test Fixtures

#### Model Fixtures

Place test model files in `GoMeta-HTTP/e2e/testdata/models/`:

**Example: simple_user.go**
```go
package models

// User represents a user in the system
type User struct {
    ID        int64  `json:"id" db:"id"`
    Name      string `json:"name" db:"name"`
    Email     string `json:"email" db:"email"`
    CreatedAt string `json:"created_at" db:"created_at"`
}
```

**Usage in tests:**
```go
project := SetupTestProject(t, ProjectOptions{
    ModelFile: "simple_user.go",
})
```

#### Config Fixtures

Place test configurations in `GoMeta-HTTP/e2e/testdata/configs/`:

**Example: minimal.yaml**
```yaml
project:
  name: "test-project"
  module: "github.com/test/project"

paths:
  models: "models"
  generated: "generated"

logging:
  level: "info"
```

**Usage in tests:**
```go
configBytes, _ := os.ReadFile("testdata/configs/minimal.yaml")

project := SetupTestProject(t, ProjectOptions{
    ModelFile:     "simple_user.go",
    ConfigContent: string(configBytes),
})
```

#### Golden File Fixtures

Place expected outputs in `GoMeta-HTTP/e2e/testdata/golden/`:

**Directory structure:**
```
testdata/golden/
├── api/
│   └── user_handler.go
├── cli/
│   └── user_cmd.go
└── repository/
    └── user_repository.go
```

**Usage in tests:**
```go
CompareWithGolden(t,
    actualOutputPath,
    "testdata/golden/api/user_handler.go",
    false,  // Don't update, just compare
)
```

### Golden File Testing

Golden files are "known good" outputs used for regression testing.

**Workflow:**

1. **Initial Creation**:
   ```bash
   go test -tags=e2e -run TestMyFeature ./e2e/... -update
   ```
   This creates/updates golden files with current output.

2. **Verification**:
   ```bash
   go test -tags=e2e -run TestMyFeature ./e2e/...
   ```
   This compares generated output with golden files.

3. **Review Changes**:
   ```bash
   git diff testdata/golden/
   ```
   Always review golden file changes before committing!

**When to Update Golden Files:**
- Intentional changes to code generation
- Bug fixes that change output
- New features that affect generated code

**When NOT to Update:**
- Tests are failing unexpectedly
- You don't understand why output changed
- Output change seems wrong

---

## Test Scenarios

### Scenario 1: Pipeline Tests

Tests complete model → code generation pipeline.

**Example:**
```go
func (s *PipelineTestSuite) TestSimpleModelGeneration() {
    // Setup: Create project with user model
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "simple_user.go",
    })

    // Execute: Run GoMeta pipeline
    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
        Timeout: 1 * time.Minute,
    })

    // Validate: Check success and generated files
    s.Require().True(result.Success)
    s.Require().Contains(result.GeneratedFiles, "user.go")

    // Validate: Check code quality
    ValidateGeneratedCode(s.T(), result, ValidationOptions{
        CompilationRequired: true,
    })
}
```

### Scenario 2: CLI Argument Tests

Tests configuration loading and CLI argument parsing.

**Example:**
```go
func (s *CLIArgsTestSuite) TestConfigFileLoading() {
    // Setup: Create project with custom config
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "simple_user.go",
        ConfigContent: `
project:
  name: "my-project"
paths:
  models: "custom_models"
`,
    })

    // Execute: Run with config file
    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
        Args: []string{"--config", project.ConfigPath},
    })

    // Validate: Check config was loaded correctly
    s.Require().True(result.Success)
    s.Require().Contains(result.Output, "my-project")
}
```

### Scenario 3: Error Handling Tests

Tests error scenarios and validation.

**Example:**
```go
func (s *ErrorTestSuite) TestInvalidModelSyntax() {
    // Setup: Create project with invalid syntax
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "invalid/syntax_error.go",
    })

    // Execute: Expect failure
    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
        Timeout: 30 * time.Second,
    })

    // Validate: Check error handling
    s.Require().False(result.Success, "should fail on syntax error")
    s.Require().NotNil(result.Error)
    s.Require().Contains(result.Error.Error(), "syntax error")
}
```

### Scenario 4: API Generation Tests

Tests API handler generation.

**Example:**
```go
func (s *APIGenTestSuite) TestSimpleAPIGeneration() {
    // Setup: Create project with API-annotated model
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "api_product.go",
    })

    // Execute: Generate API
    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
        Args: []string{"--generator", "api"},
    })

    // Validate: Check API files generated
    s.Require().True(result.Success)

    ValidateGeneratedCode(s.T(), result, ValidationOptions{
        CompilationRequired: true,
        ExpectedFiles: []string{
            "handlers/product_handler.go",
            "routes/product_routes.go",
        },
    })

    // Validate: Compare with golden file
    CompareWithGolden(s.T(),
        filepath.Join(project.GeneratedDir, "handlers/product_handler.go"),
        "testdata/golden/api/product_handler.go",
        false,
    )
}
```

### Scenario 5: Plugin Integration Tests

Tests plugin loading and execution.

**Example:**
```go
func (s *PluginTestSuite) TestPluginLoading() {
    // Setup: Create project with plugin config
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "simple_user.go",
        ConfigContent: `
plugins:
  enabled: true
  path: "testdata/plugins"
`,
    })

    // Execute: Run with plugin enabled
    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
        Timeout: 1 * time.Minute,
    })

    // Validate: Check plugin was loaded
    s.Require().True(result.Success)
    s.Require().Contains(result.Output, "Plugin loaded: test_validator")
}
```

---

## Advanced Topics

### Table-Driven Tests

For testing multiple variations efficiently:

```go
func (s *MyTestSuite) TestModelVariations() {
    tests := []struct {
        name          string
        modelFile     string
        expectSuccess bool
        expectFiles   []string
    }{
        {
            name:          "simple user model",
            modelFile:     "simple_user.go",
            expectSuccess: true,
            expectFiles:   []string{"user.go", "user_repository.go"},
        },
        {
            name:          "complex product model",
            modelFile:     "api_product.go",
            expectSuccess: true,
            expectFiles:   []string{"product.go", "product_handler.go"},
        },
        {
            name:          "invalid syntax",
            modelFile:     "invalid/syntax_error.go",
            expectSuccess: false,
            expectFiles:   []string{},
        },
    }

    for _, tt := range tests {
        s.Run(tt.name, func() {
            project := SetupTestProject(s.T(), ProjectOptions{
                ModelFile: tt.modelFile,
            })

            result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
                Timeout: 30 * time.Second,
            })

            s.Equal(tt.expectSuccess, result.Success, "execution status")

            for _, file := range tt.expectFiles {
                s.Contains(result.GeneratedFiles, file, "expected file %s", file)
            }
        })
    }
}
```

### Parallel Test Execution

For independent tests, use `t.Parallel()`:

```go
func (s *MyTestSuite) TestFeatureA() {
    s.T().Parallel()  // Run in parallel with other tests

    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "simple_user.go",
    })
    // ... rest of test
}

func (s *MyTestSuite) TestFeatureB() {
    s.T().Parallel()  // Run in parallel with TestFeatureA

    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "api_product.go",
    })
    // ... rest of test
}
```

**When to use parallel tests:**
- Tests are completely independent
- No shared global state
- No file system conflicts
- Faster overall execution

**When NOT to use parallel tests:**
- Tests modify shared resources
- Order matters
- Testing concurrency behavior

### Timeout Handling

Different operations need different timeouts:

```go
// Quick syntax validation
result := ExecuteGoMeta(t, project, ExecuteOptions{
    Timeout: 10 * time.Second,
})

// Full code generation
result := ExecuteGoMeta(t, project, ExecuteOptions{
    Timeout: 1 * time.Minute,
})

// Complex multi-module generation
result := ExecuteGoMeta(t, project, ExecuteOptions{
    Timeout: 5 * time.Minute,
})
```

**Signs you need a longer timeout:**
- Test fails with "timeout waiting for command"
- Test succeeds locally but fails in CI
- Complex model with many generators

**Signs you need a shorter timeout:**
- Test hangs indefinitely
- Simple operation taking too long
- Want faster feedback on failures

### Custom Validation

Create custom validators for specific checks:

```go
func validateAPIHandlerStructure(t *testing.T, handlerPath string) {
    t.Helper()

    content, err := os.ReadFile(handlerPath)
    require.NoError(t, err, "failed to read handler")

    // Check for required patterns
    require.Contains(t, string(content), "type Handler struct")
    require.Contains(t, string(content), "func (h *Handler) HandleCreate")
    require.Contains(t, string(content), "func (h *Handler) HandleRead")

    // Check for anti-patterns
    require.NotContains(t, string(content), "fmt.Println")
    require.NotContains(t, string(content), "panic(")
}

// Usage in tests
func (s *APIGenTestSuite) TestAPIHandlerQuality() {
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "api_product.go",
    })

    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{})
    s.Require().True(result.Success)

    handlerPath := filepath.Join(project.GeneratedDir, "handlers/product_handler.go")
    validateAPIHandlerStructure(s.T(), handlerPath)
}
```

---

## Debugging

### Common Failures and Solutions

| Error | Cause | Solution |
|-------|-------|----------|
| `build constraints exclude all Go files` | Missing `-tags=e2e` flag | Add `-tags=e2e` to test command |
| `golden file does not exist` | Golden file not created yet | Run with `-update` flag |
| `timeout waiting for command` | Execution exceeded timeout | Increase `Timeout` in `ExecuteOptions` |
| `permission denied` | Test directory not writable | Check filesystem permissions |
| `model file not found` | Incorrect fixture path | Verify file exists in `testdata/models/` |

### Common Mistakes to Avoid

**Mistake 1: Forgetting build tag**

❌ **Wrong:**
```go
package e2e

import "testing"

func TestMyFeature(t *testing.T) {
    // Test will not run!
}
```

✅ **Correct:**
```go
//go:build e2e

package e2e

import "testing"

func TestMyFeature(t *testing.T) {
    // Test will run
}
```

**Mistake 2: Using relative paths**

❌ **Wrong:**
```go
modelPath := "models/user.go"  // Breaks when test runs from different directory
```

✅ **Correct:**
```go
modelPath := filepath.Join(project.ModelsDir, "user.go")
```

**Mistake 3: Not checking errors**

❌ **Wrong:**
```go
result := ExecuteGoMeta(t, project, ExecuteOptions{})
// Assume success, continue...
```

✅ **Correct:**
```go
result := ExecuteGoMeta(t, project, ExecuteOptions{})
require.True(t, result.Success, "execution failed: %v", result.Error)
```

**Mistake 4: Committing golden files without review**

❌ **Wrong:**
```bash
go test -tags=e2e -update ./e2e/...
git add .
git commit -m "update tests"  # What changed?
```

✅ **Correct:**
```bash
go test -tags=e2e -update ./e2e/...
git diff testdata/golden/  # Review changes
git add testdata/golden/specific_file.go
git commit -m "fix: update golden file for new validation logic"
```

### Inspecting Temp Directories

When a test fails, the temp directory path is printed:

```
--- FAIL: TestMyFeature (0.10s)
    framework.go:45: Test project created at: /tmp/TestMyFeature3856234
```

**Inspect the directory:**
```bash
cd /tmp/TestMyFeature3856234
ls -la
cat gometa.yaml
cat models/user.go
cat generated/output.go  # If generated
```

**Preserve temp directory for debugging:**
```go
project := SetupTestProject(t, ProjectOptions{
    ModelFile: "simple_user.go",
})

t.Logf("Debug: Test directory: %s", project.Root)
time.Sleep(5 * time.Minute)  // Keep directory for manual inspection
```

### Using Debug Logging

Enable debug logging in test config:

```go
project := SetupTestProject(t, ProjectOptions{
    ModelFile: "simple_user.go",
    ConfigContent: `
logging:
  level: "debug"
  format: "text"
`,
})
```

**Output will include:**
```
[DEBUG] parser: reading model file models/user.go
[DEBUG] parser: found struct User with 4 fields
[DEBUG] generator: generating repository for User
[DEBUG] generator: writing output to generated/user_repository.go
```

### Golden File Diff Analysis

When golden file comparison fails:

```
framework.go:120: Golden file mismatch: testdata/golden/user_repository.go
Line 42:
  Expected: func NewRepository() *Repository {
  Actual:   func NewRepo() *Repo {
```

**Debugging steps:**

1. **Check if change is intentional:**
   ```bash
   git diff testdata/golden/user_repository.go
   ```

2. **View full diff:**
   ```bash
   diff -u testdata/golden/user_repository.go /tmp/TestMyFeature123/generated/user_repository.go
   ```

3. **Update if correct:**
   ```bash
   go test -tags=e2e -run TestMyFeature -update ./e2e/...
   ```

4. **Investigate if incorrect:**
   - Check code generation logic
   - Review recent changes
   - Verify model annotations

---

## Best Practices

### Test Isolation

✅ **DO:**
- Use `t.TempDir()` for temporary directories (automatic cleanup)
- Each test gets its own project directory
- No shared state between tests
- Clean up resources in test teardown

❌ **DON'T:**
- Use hardcoded paths like `/tmp/test-project`
- Share fixtures between tests
- Modify global state
- Leave files after test completion

### Naming Conventions

✅ **DO:**
- Use descriptive test names: `TestUserModelGeneratesRepository`
- Use table-driven test names: `TestModelVariations/simple_user_model`
- Prefix test suites: `APIGenerationTestSuite`

❌ **DON'T:**
- Generic names: `TestBasic`, `TestStuff`
- Unclear intent: `TestFeature1`
- Missing context: `TestGeneration` (what kind?)

### Fixture Organization

✅ **DO:**
- Group related fixtures: `testdata/models/user/`, `testdata/models/product/`
- Use descriptive filenames: `simple_user.go`, `complex_user_with_relations.go`
- Document fixtures in README: `testdata/README.md`

❌ **DON'T:**
- Mix fixture types in one directory
- Use cryptic names: `test1.go`, `fixture_a.go`
- Duplicate fixtures (reuse existing ones)

### Performance Optimization

✅ **DO:**
- Use `t.Parallel()` for independent tests
- Skip expensive tests in `-short` mode
- Cache expensive operations
- Profile slow tests

❌ **DON'T:**
- Run all tests serially when they could be parallel
- Repeat expensive setup in every test
- Generate large fixtures unnecessarily

**Example: Skip expensive tests**
```go
func (s *BenchmarkTestSuite) TestLargeModelGeneration() {
    if testing.Short() {
        s.T().Skip("Skipping expensive test in short mode")
    }

    // Expensive test here
}
```

**Run fast tests only:**
```bash
go test -tags=e2e -short ./e2e/...
```

---

## CI/CD Integration

### How Tests Run in CI

E2E tests run automatically via GitHub Actions workflow:

**Workflow File:** `.github/workflows/e2e-tests.yml`

**Triggers:**
- Pull requests to `main`/`master`
- Pushes to `main`/`master` (when E2E code changes)
- Nightly at 2 AM UTC
- Manual workflow dispatch

**What Runs:**
```bash
go test -tags=e2e -race -v -coverprofile=coverage.out ./e2e/...
```

**Artifacts Generated:**
- Coverage report (HTML)
- Test results (JSON)
- Uploaded to GitHub Actions artifacts

### Interpreting CI Results

**Successful run:**
```
✅ E2E Testing Suite
   Run E2E tests with race detection ✅
   Coverage: 60.6% ✅
   All tests passed ✅
```

**Failed run:**
```
❌ E2E Testing Suite
   Run E2E tests with race detection ❌

   FAIL: TestInvalidModelSyntax
   Error: expected error but got nil
```

**Click on failed step to see:**
- Full test output
- Error messages
- Stack traces
- Temp directory paths (if logged)

### Updating Golden Files in CI

Golden files should be updated locally, not in CI:

**Local workflow:**
```bash
# 1. Make code changes
# 2. Update golden files
go test -tags=e2e -update ./e2e/...

# 3. Review changes
git diff testdata/golden/

# 4. Commit if correct
git add testdata/golden/
git commit -m "fix: update golden files for new generator logic"

# 5. Push to GitHub
git push origin my-feature-branch
```

**CI will:**
- Run tests without `-update` flag
- Fail if golden files don't match
- Pass if golden files are correct

---

## Examples

### Example 1: Complete Pipeline Test

```go
//go:build e2e

package e2e

import (
    "path/filepath"
    "testing"
    "time"

    "github.com/stretchr/testify/suite"
)

type CompletePipelineTestSuite struct {
    E2ETestSuite
}

func TestCompletePipelineTestSuite(t *testing.T) {
    suite.Run(t, new(CompletePipelineTestSuite))
}

func (s *CompletePipelineTestSuite) TestUserModelToAPIEndpoint() {
    // Setup: Create project with user model
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "simple_user.go",
        ConfigContent: `
project:
  name: "user-service"
  module: "github.com/example/user-service"

generators:
  - api
  - repository

paths:
  models: "models"
  generated: "generated"
`,
    })

    // Execute: Run complete pipeline
    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
        Timeout: 2 * time.Minute,
    })

    // Validate: Execution succeeded
    s.Require().True(result.Success, "pipeline failed: %v", result.Error)
    s.Require().NotEmpty(result.GeneratedFiles)

    // Validate: Expected files generated
    expectedFiles := []string{
        "generated/models/user.go",
        "generated/repository/user_repository.go",
        "generated/handlers/user_handler.go",
    }

    for _, file := range expectedFiles {
        fullPath := filepath.Join(project.Root, file)
        s.FileExists(fullPath, "expected file %s not found", file)
    }

    // Validate: Code compiles
    ValidateGeneratedCode(s.T(), result, ValidationOptions{
        CompilationRequired: true,
        RunLinter:          true,
    })

    // Validate: Golden file match
    CompareWithGolden(s.T(),
        filepath.Join(project.GeneratedDir, "handlers/user_handler.go"),
        "testdata/golden/api/user_handler.go",
        false,
    )

    s.T().Logf("Pipeline test completed in %v", result.Duration)
}
```

### Example 2: Error Scenario Test

```go
func (s *ErrorScenariosTestSuite) TestGracefulErrorHandling() {
    tests := []struct {
        name          string
        modelFile     string
        expectError   string
    }{
        {
            name:        "syntax error",
            modelFile:   "invalid/syntax_error.go",
            expectError: "syntax error",
        },
        {
            name:        "missing model file",
            modelFile:   "nonexistent.go",
            expectError: "file not found",
        },
        {
            name:        "invalid annotation",
            modelFile:   "invalid/bad_annotation.go",
            expectError: "invalid annotation",
        },
    }

    for _, tt := range tests {
        s.Run(tt.name, func() {
            project := SetupTestProject(s.T(), ProjectOptions{
                ModelFile: tt.modelFile,
            })

            result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
                Timeout: 30 * time.Second,
            })

            // Should fail gracefully
            s.Require().False(result.Success, "should have failed")
            s.Require().NotNil(result.Error)
            s.Require().Contains(result.Error.Error(), tt.expectError)

            // No panic, no crash
            s.NotContains(result.Output, "panic")
        })
    }
}
```

### Example 3: Custom Validation

```go
func (s *APIGenerationTestSuite) TestRESTfulEndpointStructure() {
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "api_product.go",
    })

    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{})
    s.Require().True(result.Success)

    handlerPath := filepath.Join(project.GeneratedDir, "handlers/product_handler.go")

    // Custom validation: Check RESTful patterns
    content, err := os.ReadFile(handlerPath)
    s.Require().NoError(err)

    handler := string(content)

    // Check CRUD methods
    s.Contains(handler, "func (h *Handler) Create", "missing Create method")
    s.Contains(handler, "func (h *Handler) Read", "missing Read method")
    s.Contains(handler, "func (h *Handler) Update", "missing Update method")
    s.Contains(handler, "func (h *Handler) Delete", "missing Delete method")
    s.Contains(handler, "func (h *Handler) List", "missing List method")

    // Check HTTP method usage
    s.Contains(handler, "http.MethodPost")
    s.Contains(handler, "http.MethodGet")
    s.Contains(handler, "http.MethodPut")
    s.Contains(handler, "http.MethodDelete")

    // Check error handling
    s.Contains(handler, "if err != nil")
    s.Contains(handler, "http.Error(")
}
```

---

## FAQ

### General Questions

**Q: When should I write E2E tests vs unit tests?**

A: Use E2E tests for complete workflows (model → code → compile). Use unit tests for individual functions and edge cases.

**Q: How long should E2E tests take to run?**

A: Current target is < 5 minutes for the full suite. Individual tests should be < 30 seconds.

**Q: Can I run E2E tests in parallel?**

A: Yes, use `t.Parallel()` for independent tests. The framework uses `t.TempDir()` for isolation.

### Build and Execution

**Q: Why do I get "build constraints exclude all Go files"?**

A: You forgot the `-tags=e2e` flag. E2E tests use build tags to separate them from unit tests.

**Q: How do I run a single test?**

A: `go test -tags=e2e -run TestMySpecificTest ./e2e/`

**Q: How do I update golden files?**

A: `go test -tags=e2e -update ./e2e/...` (then review changes carefully!)

### Debugging

**Q: Where can I find the test project directory?**

A: Check test output for "Test project created at: /tmp/..." or add `t.Logf("Project: %s", project.Root)`.

**Q: How do I enable debug logging?**

A: Add `logging: level: "debug"` to your test config.

**Q: Test passes locally but fails in CI. Why?**

A: Common causes:
- Timeout too short (CI is slower)
- Race condition (run with `-race` locally)
- File path assumptions (use absolute paths)
- Golden file not committed

### Coverage and Quality

**Q: Why is coverage only 60%?**

A: Phase 3 uses simulated execution. Phase 4 (actual runtime) will reach 90%+.

**Q: How do I measure coverage?**

A: `go test -tags=e2e -coverprofile=coverage.out ./e2e/... && go tool cover -html=coverage.out`

**Q: What's the minimum passing score?**

A: All tests must pass (100% pass rate). Coverage target is 60%+ for Phase 3.

### Best Practices

**Q: Should I commit golden files?**

A: Yes, but review them carefully first. They're the "known good" output.

**Q: How do I organize test fixtures?**

A: Use `testdata/models/` for model files, `testdata/configs/` for configs, `testdata/golden/` for expected outputs.

**Q: Can I share fixtures between tests?**

A: Yes! That's the whole point. Place shared fixtures in `testdata/` and reference them by name.

---

## Summary

This guide covers everything you need to write, run, and debug E2E tests for GoMeta:

✅ **Getting Started**: Run tests in 5 minutes
✅ **Writing Tests**: Framework API and patterns
✅ **Test Scenarios**: Examples for all use cases
✅ **Debugging**: Common issues and solutions
✅ **Best Practices**: Production-ready testing
✅ **CI/CD**: Automated validation
✅ **Examples**: Real-world test implementations

**Next Steps:**
1. Run the quick start (5 minutes)
2. Read through examples
3. Write your first E2E test
4. Review the [technical design](../TECHNICAL/E2E_FRAMEWORK_DESIGN.md) for deeper understanding

**Need Help?**
- Check the FAQ above
- Review test examples in `GoMeta-HTTP/e2e/`
- Read the [technical design document](../TECHNICAL/E2E_FRAMEWORK_DESIGN.md)
- Consult the [architecture document](../../architecture/task_PO-066.md)

---

**Last Updated:** 2025-11-04
**Status:** Published
**Version:** 1.0.0

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
