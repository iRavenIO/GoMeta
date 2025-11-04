---
title: "E2E Testing Framework - Technical Design"
type: "technical-reference"
description: "Deep dive into the E2E testing framework architecture, design decisions, implementation details, and extension points"
audience:
  - "architects"
  - "senior-developers"
  - "ai-systems"
  - "framework-maintainers"
tags:
  - "e2e-testing"
  - "architecture"
  - "technical"
  - "design"
  - "framework"
status: "published"
created: "2025-11-04"
updated: "2025-11-04"
complexity: "advanced"
related_documents:
  - "docs/GUIDES/E2E_TESTING_GUIDE.md"
  - "architecture/task_PO-066.md"
  - "architecture/task_PO-066_phase3.md"
  - "architecture/task_PO-066_phase3_review.md"
---

# E2E Testing Framework - Technical Design

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Core Components](#core-components)
3. [Design Decisions](#design-decisions)
4. [Implementation Details](#implementation-details)
5. [Test Isolation](#test-isolation)
6. [Fixture Management](#fixture-management)
7. [Golden File Comparison](#golden-file-comparison)
8. [Extension Points](#extension-points)
9. [Performance Considerations](#performance-considerations)
10. [Future Enhancements](#future-enhancements)

---

## Architecture Overview

### System Architecture

The E2E testing framework consists of four primary layers:

```
┌─────────────────────────────────────────────────────────┐
│              Test Suite Layer (e2e/*_test.go)           │
│  - Pipeline tests      - CLI tests     - Error tests    │
│  - API generation      - Plugin tests  - Benchmarks     │
└─────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────┐
│           Framework API Layer (e2e/framework.go)        │
│  - SetupTestProject()   - ExecuteGoMeta()               │
│  - ValidateGeneratedCode() - CompareWithGolden()        │
└─────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────┐
│        Base Suite Layer (e2e/suite.go)                  │
│  - Lifecycle hooks      - Goroutine leak detection      │
│  - Resource cleanup     - Common assertions             │
└─────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────┐
│         Test Data Layer (e2e/testdata/)                 │
│  - Model fixtures       - Config fixtures               │
│  - Golden files         - Plugin fixtures               │
└─────────────────────────────────────────────────────────┘
```

### Component Relationships

```
TestSuite
  └── inherits from E2ETestSuite (suite.go)
      └── uses framework.go functions
          ├── SetupTestProject() → creates TestProject
          ├── ExecuteGoMeta() → returns ExecutionResult
          ├── ValidateGeneratedCode() → validates quality
          └── CompareWithGolden() → regression testing
```

### Data Flow

```
1. Test Initialization
   └── SetupTestProject()
       ├── Create temp directory (t.TempDir())
       ├── Copy model fixtures
       ├── Write configuration
       └── Return TestProject struct

2. Test Execution
   └── ExecuteGoMeta()
       ├── Load configuration
       ├── Validate model files
       ├── [Phase 3] Simulate runtime execution
       ├── [Phase 4] Actual GoMeta runtime
       └── Return ExecutionResult

3. Test Validation
   ├── ValidateGeneratedCode()
   │   ├── Check file existence
   │   ├── Compile generated code
   │   └── Run linter/tests
   └── CompareWithGolden()
       ├── Read actual output
       ├── Read expected golden file
       └── Perform line-by-line comparison

4. Test Cleanup
   └── t.TempDir() automatic cleanup
       └── Remove temp directories
```

---

## Core Components

### Component 1: Framework Layer (framework.go)

**Purpose:** Core utilities for test project scaffolding, execution, and validation.

#### SetupTestProject

**Signature:**
```go
func SetupTestProject(t *testing.T, opts ProjectOptions) *TestProject
```

**Implementation Details:**

```go
type TestProject struct {
    Root         string  // /tmp/TestName1234567/
    ModelsDir    string  // /tmp/TestName1234567/models/
    GeneratedDir string  // /tmp/TestName1234567/generated/
    ConfigPath   string  // /tmp/TestName1234567/gometa.yaml
}

type ProjectOptions struct {
    ModelFile       string            // e.g., "simple_user.go"
    ConfigContent   string            // YAML config content
    AdditionalFiles map[string]string // Extra files to create
}
```

**Algorithm:**

1. Create temporary directory using `t.TempDir()`:
   - Ensures automatic cleanup
   - Unique path per test
   - Survives until test completion

2. Create standard directory structure:
   ```
   $TEMP/
   ├── models/
   ├── generated/
   └── gometa.yaml
   ```

3. Copy model fixture from `testdata/models/` to `models/`:
   - Reads source file from `GoMeta-HTTP/e2e/testdata/models/`
   - Writes to `$TEMP/models/`
   - Preserves file mode and content

4. Write configuration file:
   - Use provided `ConfigContent` or default minimal config
   - Write to `gometa.yaml`
   - Ensure valid YAML syntax

5. Create additional files (if specified):
   - Iterate through `AdditionalFiles` map
   - Create directories as needed
   - Write file contents

6. Return `TestProject` with all paths populated

**Error Handling:**
- Model file not found → `t.Fatalf("model fixture not found")`
- Directory creation fails → `t.Fatalf("failed to create directory")`
- File write fails → `t.Fatalf("failed to write file")`

#### ExecuteGoMeta

**Signature:**
```go
func ExecuteGoMeta(t *testing.T, project *TestProject, opts ExecuteOptions) *ExecutionResult
```

**Implementation Details:**

```go
type ExecuteOptions struct {
    Timeout time.Duration     // Max execution time
    Args    []string          // CLI arguments
    Env     map[string]string // Environment variables
}

type ExecutionResult struct {
    Success        bool
    Error          error
    Output         string        // Combined stdout/stderr
    GeneratedFiles []string      // List of generated files
    Duration       time.Duration
}
```

**Algorithm (Phase 3 - Simulation Mode):**

1. Load configuration:
   - Parse `gometa.yaml` from project directory
   - Use `core.LoadConfig()` (actual GoMeta config loader)
   - Validate configuration structure

2. Create execution context:
   - Set timeout using `context.WithTimeout()`
   - Apply environment variables
   - Initialize logger

3. Validate model files:
   - Check model file exists
   - Parse Go syntax using `go/parser`
   - Detect syntax errors

4. **Phase 3 Simulation:**
   ```go
   // TODO Phase 4: Replace with actual runtime
   /*
   runtime := core.NewRuntime(cfg)
   runtime.Register(parser.NewParser())
   runtime.Register(generator.NewAPIGenerator())
   // ... register all modules
   err := runtime.Execute(ctx)
   */

   // Phase 3: Simulate success after validation
   if syntaxValid && configValid {
       return &ExecutionResult{
           Success: true,
           Output:  "Simulation: GoMeta execution succeeded",
           GeneratedFiles: []string{},
           Duration: time.Since(start),
       }
   }
   ```

5. Handle timeout:
   - Monitor context deadline
   - Return timeout error if exceeded

6. Collect results:
   - Success/failure status
   - Error messages (if any)
   - Execution duration
   - List of generated files (Phase 4)

**Error Handling:**
- Config load fails → Return `ExecutionResult{Success: false, Error: err}`
- Model syntax error → Return `ExecutionResult{Success: false, Error: syntaxErr}`
- Timeout exceeded → Return `ExecutionResult{Success: false, Error: context.DeadlineExceeded}`

#### ValidateGeneratedCode

**Signature:**
```go
func ValidateGeneratedCode(t *testing.T, result *ExecutionResult, opts ValidationOptions)
```

**Implementation Details:**

```go
type ValidationOptions struct {
    CompilationRequired bool
    RunLinter          bool
    RunTests           bool
    ExpectedFiles      []string
    ForbiddenFiles     []string
}
```

**Algorithm:**

1. Check expected files exist:
   - Iterate through `ExpectedFiles`
   - Use `os.Stat()` to check existence
   - `t.Errorf()` if file missing

2. Check forbidden files don't exist:
   - Iterate through `ForbiddenFiles`
   - `t.Errorf()` if file exists (should not be generated)

3. Compile generated code (if `CompilationRequired`):
   ```go
   cmd := exec.Command("go", "build", "./...")
   cmd.Dir = project.GeneratedDir
   output, err := cmd.CombinedOutput()
   if err != nil {
       t.Errorf("Compilation failed: %s", output)
   }
   ```

4. Run linter (if `RunLinter`):
   ```go
   cmd := exec.Command("golangci-lint", "run", "./...")
   cmd.Dir = project.GeneratedDir
   output, err := cmd.CombinedOutput()
   if err != nil {
       t.Errorf("Lint failed: %s", output)
   }
   ```

5. Run tests (if `RunTests`):
   ```go
   cmd := exec.Command("go", "test", "./...")
   cmd.Dir = project.GeneratedDir
   output, err := cmd.CombinedOutput()
   if err != nil {
       t.Errorf("Tests failed: %s", output)
   }
   ```

#### CompareWithGolden

**Signature:**
```go
func CompareWithGolden(t *testing.T, actualPath, goldenPath string, update bool)
```

**Algorithm:** See [Golden File Comparison](#golden-file-comparison) section below.

### Component 2: Base Suite Layer (suite.go)

**Purpose:** Provides common test suite functionality and lifecycle hooks.

```go
type E2ETestSuite struct {
    suite.Suite
    startTime      time.Time
    goroutineCount int
}
```

**Lifecycle Hooks:**

1. **SetupSuite()** - Before all tests:
   ```go
   func (s *E2ETestSuite) SetupSuite() {
       s.goroutineCount = runtime.NumGoroutine()
       s.startTime = time.Now()
   }
   ```

2. **TearDownSuite()** - After all tests:
   ```go
   func (s *E2ETestSuite) TearDownSuite() {
       finalCount := runtime.NumGoroutine()
       if finalCount > s.goroutineCount {
           s.T().Errorf("Goroutine leak detected: %d → %d",
               s.goroutineCount, finalCount)
       }
       duration := time.Since(s.startTime)
       s.T().Logf("Suite completed in %v", duration)
   }
   ```

3. **SetupTest()** - Before each test:
   ```go
   func (s *E2ETestSuite) SetupTest() {
       // Optional per-test setup
   }
   ```

4. **TearDownTest()** - After each test:
   ```go
   func (s *E2ETestSuite) TearDownTest() {
       // Optional per-test cleanup
   }
   ```

**Goroutine Leak Detection:**

```go
// Record baseline goroutine count
baseline := runtime.NumGoroutine()

// Run test...

// Check for leaks
final := runtime.NumGoroutine()
if final > baseline + tolerance {
    t.Errorf("Goroutine leak: started with %d, ended with %d",
        baseline, final)
}
```

### Component 3: Test Data Layer (testdata/)

**Directory Structure:**

```
e2e/testdata/
├── models/              # Input model files
│   ├── simple_user.go
│   ├── api_product.go
│   ├── cli_task.go
│   ├── plugin_data.go
│   └── invalid/
│       ├── syntax_error.go
│       └── bad_annotation.go
├── configs/             # Test configurations
│   ├── minimal.yaml
│   ├── full_featured.yaml
│   ├── invalid.yaml
│   └── plugin_enabled.yaml
├── golden/              # Expected outputs
│   ├── api/
│   │   └── simple_api_handler.go
│   └── cli/
│       └── simple_cli_cmd.go
└── plugins/             # Test plugins
    ├── test_validator_plugin.go
    └── test_transformer_plugin.go
```

**Fixture Naming Conventions:**
- `simple_*.go` - Basic models with minimal fields
- `api_*.go` - Models with API generation annotations
- `cli_*.go` - Models with CLI generation annotations
- `plugin_*.go` - Models for plugin testing
- `invalid/*` - Intentionally broken files for error testing

---

## Design Decisions

### Decision 1: Build Tags for Test Separation

**Choice:** Use `//go:build e2e` build tags

**Rationale:**
- E2E tests are slower than unit tests (simulation: ~300ms, full runtime: ~30s)
- Developers want fast feedback during development (unit tests < 1s)
- CI can run E2E tests separately with appropriate timeouts
- Prevents accidental execution of expensive tests

**Alternative Considered:** Separate `e2e/` package outside GoMeta-HTTP

**Why Rejected:**
- Would complicate imports (can't access internal packages easily)
- Would duplicate test utilities
- Would not benefit from existing Go test infrastructure
- Build tags provide same isolation without these downsides

**Implementation:**
```go
//go:build e2e

package e2e
```

**Usage:**
```bash
# Run E2E tests
go test -tags=e2e ./e2e/...

# Run unit tests (E2E excluded)
go test ./...
```

### Decision 2: t.TempDir() for Test Isolation

**Choice:** Use `t.TempDir()` for temporary directories

**Rationale:**
- Automatic cleanup on test completion
- Unique directory per test (no collisions)
- Safe for parallel test execution
- Standard Go testing practice
- Debugging-friendly (preserved on test failure)

**Alternative Considered:** Shared test directory with manual cleanup

**Why Rejected:**
- Risk of cross-test contamination
- Complex cleanup logic required
- Race conditions in parallel execution
- Manual cleanup can fail (leaving files behind)

**Implementation:**
```go
root := t.TempDir()  // /tmp/TestName1234567/
// Automatic cleanup when test finishes
```

**Behavior:**
- Test passes → Directory deleted
- Test fails → Directory preserved for inspection (until `go clean -testcache`)

### Decision 3: Programmatic Execution (Not Shell Commands)

**Choice:** Import and call GoMeta runtime directly

**Rationale:**
- Better error reporting (full stack traces)
- Direct access to internal state for validation
- No subprocess overhead
- Easier to test error paths and edge cases
- Can mock components if needed

**Alternative Considered:** Shell out to `gometa` CLI binary

**Why Rejected:**
- Harder to debug (subprocess crash → no stack trace)
- Can't inspect internal state
- Subprocess management complexity (stdin/stdout/stderr handling)
- Slower (process spawn overhead)

**Implementation (Phase 4):**
```go
runtime := core.NewRuntime(cfg)
runtime.Register(parser.NewParser())
runtime.Register(generator.NewAPIGenerator())
err := runtime.Execute(ctx)
```

**Current (Phase 3 - Simulation):**
```go
// Validate inputs
// Simulate success
return &ExecutionResult{Success: true}
```

### Decision 4: Golden File Pattern

**Choice:** Store expected outputs as golden files with `-update` flag

**Rationale:**
- Industry-standard pattern (used by Go stdlib, kubernetes, etc.)
- Easy to review changes (`git diff testdata/golden/`)
- Version controlled with code
- Catches unintended output changes

**Alternative Considered:** Inline expected strings in test code

**Why Rejected:**
- Large outputs make tests unreadable
- Hard to review changes
- Can't easily share expected outputs across tests

**Implementation:**
```bash
# Create/update golden files
go test -tags=e2e -update ./e2e/...

# Verify against golden files
go test -tags=e2e ./e2e/...
```

**Workflow:**
1. Make code changes
2. Update golden files: `go test -update`
3. Review changes: `git diff testdata/golden/`
4. Commit if correct, investigate if not

### Decision 5: Testify/Suite Framework

**Choice:** Use `github.com/stretchr/testify/suite`

**Rationale:**
- Provides lifecycle hooks (SetupSuite, TearDownSuite, etc.)
- Rich assertion library (Require, Assert, Contains, etc.)
- Supports test grouping and organization
- Widely used in Go community

**Alternative Considered:** Plain Go testing functions

**Why Rejected:**
- No lifecycle hooks (must implement manually)
- Basic assertion capabilities (need helper functions)
- Less structured (harder to organize related tests)

**Implementation:**
```go
type MyTestSuite struct {
    E2ETestSuite
}

func TestMyTestSuite(t *testing.T) {
    suite.Run(t, new(MyTestSuite))
}

func (s *MyTestSuite) TestFeature() {
    s.Require().True(condition)  // Fail fast
    s.Assert().Equal(expected, actual)  // Continue on failure
}
```

---

## Implementation Details

### Test Project Scaffolding

**Algorithm:** Create isolated test environment

```go
func SetupTestProject(t *testing.T, opts ProjectOptions) *TestProject {
    // 1. Create root directory
    root := t.TempDir()

    // 2. Create subdirectories
    modelsDir := filepath.Join(root, "models")
    generatedDir := filepath.Join(root, "generated")
    os.MkdirAll(modelsDir, 0755)
    os.MkdirAll(generatedDir, 0755)

    // 3. Copy model fixture
    if opts.ModelFile != "" {
        srcPath := filepath.Join("testdata", "models", opts.ModelFile)
        dstPath := filepath.Join(modelsDir, filepath.Base(opts.ModelFile))
        copyFile(srcPath, dstPath)
    }

    // 4. Write configuration
    configPath := filepath.Join(root, "gometa.yaml")
    config := opts.ConfigContent
    if config == "" {
        config = defaultConfig(modelsDir, generatedDir)
    }
    os.WriteFile(configPath, []byte(config), 0644)

    // 5. Create additional files
    for path, content := range opts.AdditionalFiles {
        fullPath := filepath.Join(root, path)
        os.MkdirAll(filepath.Dir(fullPath), 0755)
        os.WriteFile(fullPath, []byte(content), 0644)
    }

    return &TestProject{
        Root:         root,
        ModelsDir:    modelsDir,
        GeneratedDir: generatedDir,
        ConfigPath:   configPath,
    }
}
```

**Key Implementation Details:**

1. **`t.TempDir()` Behavior:**
   - Creates directory in `$TMPDIR` (OS-specific)
   - Path format: `$TMPDIR/TestName<random>/`
   - Cleanup: Deferred until test completion
   - Thread-safe: Each test gets unique directory

2. **File Copying:**
   ```go
   func copyFile(src, dst string) error {
       data, err := os.ReadFile(src)
       if err != nil {
           return err
       }
       return os.WriteFile(dst, data, 0644)
   }
   ```

3. **Default Configuration:**
   ```go
   func defaultConfig(modelsDir, generatedDir string) string {
       return fmt.Sprintf(`
   project:
     name: "test-project"
     module: "github.com/test/project"
   paths:
     models: "%s"
     generated: "%s"
   logging:
     level: "info"
   `, modelsDir, generatedDir)
   }
   ```

### GoMeta Execution Harness

**Phase 3 Implementation (Simulation):**

```go
func ExecuteGoMeta(t *testing.T, project *TestProject, opts ExecuteOptions) *ExecutionResult {
    start := time.Now()

    // 1. Load configuration
    cfg, err := core.LoadConfig(project.ConfigPath)
    if err != nil {
        return &ExecutionResult{
            Success:  false,
            Error:    fmt.Errorf("config load failed: %w", err),
            Duration: time.Since(start),
        }
    }

    // 2. Validate model file exists
    modelPath := filepath.Join(project.ModelsDir, "*.go")
    matches, _ := filepath.Glob(modelPath)
    if len(matches) == 0 {
        return &ExecutionResult{
            Success:  false,
            Error:    fmt.Errorf("no model files found"),
            Duration: time.Since(start),
        }
    }

    // 3. Basic syntax validation
    for _, file := range matches {
        fset := token.NewFileSet()
        _, err := parser.ParseFile(fset, file, nil, parser.AllErrors)
        if err != nil {
            return &ExecutionResult{
                Success:  false,
                Error:    fmt.Errorf("syntax error in %s: %w", file, err),
                Duration: time.Since(start),
            }
        }
    }

    // 4. TODO Phase 4: Replace simulation with actual runtime
    /*
    runtime := core.NewRuntime(cfg)
    runtime.Register(parser.NewParser())
    runtime.Register(generator.NewAPIGenerator())
    runtime.Register(generator.NewCLIGenerator())
    runtime.Register(generator.NewRepositoryGenerator())

    ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
    defer cancel()

    err = runtime.Execute(ctx)
    if err != nil {
        return &ExecutionResult{
            Success:  false,
            Error:    err,
            Duration: time.Since(start),
        }
    }

    // Collect generated files
    generatedFiles, _ := collectGeneratedFiles(project.GeneratedDir)
    */

    // Phase 3: Simulate success
    return &ExecutionResult{
        Success:        true,
        Output:         "Simulation: GoMeta execution succeeded",
        GeneratedFiles: []string{},
        Duration:       time.Since(start),
    }
}
```

**Phase 4 Implementation (Actual Runtime):**

Will replace simulation block with actual runtime execution. Coverage will increase from 60% to 90%+ as actual code paths are tested.

### Validation Engine

**Code Compilation:**

```go
func validateCompilation(t *testing.T, dir string) {
    t.Helper()

    cmd := exec.Command("go", "build", "./...")
    cmd.Dir = dir
    output, err := cmd.CombinedOutput()

    if err != nil {
        t.Errorf("Compilation failed:\n%s", output)
    }
}
```

**Lint Validation:**

```go
func validateLint(t *testing.T, dir string) {
    t.Helper()

    // Check if golangci-lint is available
    if _, err := exec.LookPath("golangci-lint"); err != nil {
        t.Skip("golangci-lint not installed")
    }

    cmd := exec.Command("golangci-lint", "run", "--timeout=5m", "./...")
    cmd.Dir = dir
    output, err := cmd.CombinedOutput()

    if err != nil {
        t.Errorf("Linting failed:\n%s", output)
    }
}
```

**Test Execution:**

```go
func validateTests(t *testing.T, dir string) {
    t.Helper()

    cmd := exec.Command("go", "test", "-v", "./...")
    cmd.Dir = dir
    output, err := cmd.CombinedOutput()

    if err != nil {
        t.Errorf("Generated tests failed:\n%s", output)
    }
}
```

---

## Test Isolation

### Isolation Mechanisms

**1. Filesystem Isolation:**

Each test gets:
- Unique temporary directory (`t.TempDir()`)
- Separate model files (copied from fixtures)
- Independent configuration
- Isolated generated output

**Benefits:**
- No cross-test contamination
- Safe parallel execution
- Easy debugging (inspect temp directory)
- Automatic cleanup

**2. Process Isolation:**

Each test execution:
- Independent GoMeta runtime instance (Phase 4)
- Separate context with timeout
- Fresh configuration load
- No shared global state

**3. Goroutine Isolation:**

Suite-level goroutine leak detection:
```go
func (s *E2ETestSuite) TearDownSuite() {
    baseline := s.goroutineCount
    final := runtime.NumGoroutine()

    if final > baseline {
        s.T().Errorf("Goroutine leak: %d → %d", baseline, final)

        // Print goroutine stack traces for debugging
        buf := make([]byte, 1<<20)
        stackSize := runtime.Stack(buf, true)
        s.T().Logf("Goroutine stacks:\n%s", buf[:stackSize])
    }
}
```

### Context Cleanup

**Automatic Cleanup:**

```go
func SetupTestProject(t *testing.T, opts ProjectOptions) *TestProject {
    root := t.TempDir()  // Automatic cleanup registered here

    // No manual cleanup needed!
    // Go's testing framework handles it
}
```

**Cleanup Order:**

1. Test function completes (pass or fail)
2. Deferred functions run (LIFO order)
3. `t.Cleanup()` functions run (FIFO order)
4. `t.TempDir()` cleanup runs
5. Test resources fully released

**Manual Cleanup (if needed):**

```go
func (s *MyTestSuite) TestWithResource() {
    resource := acquireResource()
    s.T().Cleanup(func() {
        releaseResource(resource)
    })

    // Use resource...
    // Cleanup happens automatically even if test fails
}
```

### Goroutine Leak Prevention

**Patterns to Avoid Leaks:**

1. **Always cancel contexts:**
   ```go
   ctx, cancel := context.WithTimeout(context.Background(), timeout)
   defer cancel()  // CRITICAL: Must cancel
   ```

2. **Wait for goroutines:**
   ```go
   var wg sync.WaitGroup
   wg.Add(1)
   go func() {
       defer wg.Done()
       // Work here
   }()
   wg.Wait()  // Ensure goroutine completes
   ```

3. **Close channels:**
   ```go
   ch := make(chan int)
   go func() {
       for v := range ch {  // Blocks until ch closed
           process(v)
       }
   }()
   // ... send values
   close(ch)  // CRITICAL: Must close
   ```

**Leak Detection:**

```go
func detectLeaks(t *testing.T, baseline int) {
    time.Sleep(100 * time.Millisecond)  // Allow goroutines to finish

    final := runtime.NumGoroutine()
    if final > baseline+2 {  // Allow 2 for test infrastructure
        t.Errorf("Goroutine leak detected: %d → %d", baseline, final)

        // Print stack traces
        buf := make([]byte, 1<<20)
        stackSize := runtime.Stack(buf, true)
        t.Logf("Goroutine stacks:\n%s", buf[:stackSize])
    }
}
```

---

## Fixture Management

### Model Fixtures

**Location:** `e2e/testdata/models/`

**Naming Convention:**
- Purpose prefix: `simple_`, `api_`, `cli_`, `plugin_`
- Entity name: `user`, `product`, `task`, `data`
- Extension: `.go`

**Example Fixtures:**

```go
// testdata/models/simple_user.go
package models

type User struct {
    ID   int64  `json:"id"`
    Name string `json:"name"`
}
```

```go
// testdata/models/api_product.go
package models

// Product with API generation annotations
// @api:resource
// @api:endpoints create,read,update,delete,list
type Product struct {
    ID          int64   `json:"id"`
    Name        string  `json:"name"`
    Price       float64 `json:"price"`
    Description string  `json:"description"`
}
```

**Usage:**

```go
project := SetupTestProject(t, ProjectOptions{
    ModelFile: "simple_user.go",
})
```

### Config Fixtures

**Location:** `e2e/testdata/configs/`

**Types:**

1. **Minimal Config** (`minimal.yaml`):
   ```yaml
   project:
     name: "test-project"
   paths:
     models: "models"
     generated: "generated"
   ```

2. **Full Featured** (`full_featured.yaml`):
   ```yaml
   project:
     name: "full-project"
     module: "github.com/example/project"
   paths:
     models: "models"
     generated: "generated"
   generators:
     - api
     - cli
     - repository
   plugins:
     enabled: true
   logging:
     level: "debug"
   ```

3. **Invalid** (`invalid.yaml`):
   ```yaml
   project:
     name: 123  # Invalid: should be string
   ```

**Usage:**

```go
configBytes, _ := os.ReadFile("testdata/configs/full_featured.yaml")

project := SetupTestProject(t, ProjectOptions{
    ModelFile:     "api_product.go",
    ConfigContent: string(configBytes),
})
```

### Golden File Updates

**Update Workflow:**

```bash
# 1. Make code changes to generator

# 2. Update golden files
go test -tags=e2e -update ./e2e/...

# 3. Review what changed
git diff testdata/golden/

# 4. If correct, commit
git add testdata/golden/
git commit -m "fix: update golden files for improved validation"

# 5. If incorrect, investigate
# - Why did output change?
# - Is the change intentional?
# - Does it match expected behavior?
```

**Update Flag Implementation:**

```go
var updateGolden = flag.Bool("update", false, "update golden files")

func TestWithGolden(t *testing.T) {
    // Generate output
    actualPath := generateOutput()

    // Compare or update
    CompareWithGolden(t, actualPath, "testdata/golden/expected.go", *updateGolden)
}
```

### Plugin Fixtures

**Location:** `e2e/testdata/plugins/`

**Example Plugin:**

```go
// testdata/plugins/test_validator_plugin.go
package main

import "github.com/kousha/gometa/core"

type ValidatorPlugin struct{}

func (p *ValidatorPlugin) Name() string {
    return "test_validator"
}

func (p *ValidatorPlugin) Execute(ctx *core.Context) error {
    // Validation logic
    return nil
}

func main() {
    // Plugin interface
}
```

**Usage:**

```go
project := SetupTestProject(t, ProjectOptions{
    ModelFile: "plugin_data.go",
    ConfigContent: `
plugins:
  enabled: true
  path: "testdata/plugins"
`,
})
```

---

## Golden File Comparison

### Algorithm

**Detailed Implementation:**

```go
func CompareWithGolden(t *testing.T, actualPath, goldenPath string, update bool) {
    t.Helper()

    // 1. Read actual output
    actual, err := os.ReadFile(actualPath)
    if err != nil {
        t.Fatalf("Failed to read actual file: %v", err)
    }

    // 2. Handle update mode
    if update {
        // Write actual output as new golden file
        os.MkdirAll(filepath.Dir(goldenPath), 0755)
        if err := os.WriteFile(goldenPath, actual, 0644); err != nil {
            t.Fatalf("Failed to update golden file: %v", err)
        }
        t.Logf("Updated golden file: %s", goldenPath)
        return
    }

    // 3. Read golden file
    golden, err := os.ReadFile(goldenPath)
    if err != nil {
        t.Fatalf("Golden file not found: %s (run with -update to create)", goldenPath)
    }

    // 4. Line-by-line comparison
    actualLines := strings.Split(string(actual), "\n")
    goldenLines := strings.Split(string(golden), "\n")

    if len(actualLines) != len(goldenLines) {
        t.Errorf("Line count mismatch:\n  Expected: %d lines\n  Actual: %d lines",
            len(goldenLines), len(actualLines))
    }

    // 5. Find first difference
    maxLines := max(len(actualLines), len(goldenLines))
    for i := 0; i < maxLines; i++ {
        actualLine := getLine(actualLines, i)
        goldenLine := getLine(goldenLines, i)

        if actualLine != goldenLine {
            t.Errorf("Line %d mismatch:\n  Expected: %s\n  Actual: %s",
                i+1, goldenLine, actualLine)

            // Show context (±3 lines)
            showContext(t, goldenLines, actualLines, i, 3)
            break  // Stop at first difference
        }
    }
}

func showContext(t *testing.T, golden, actual []string, errorLine, context int) {
    start := max(0, errorLine-context)
    end := min(len(golden), errorLine+context+1)

    t.Logf("Context around line %d:", errorLine+1)
    for i := start; i < end; i++ {
        marker := " "
        if i == errorLine {
            marker = ">"
        }

        goldenLine := getLine(golden, i)
        actualLine := getLine(actual, i)

        t.Logf("%s %4d: Expected: %s", marker, i+1, goldenLine)
        t.Logf("%s      Actual:   %s", marker, actualLine)
    }
}

func getLine(lines []string, index int) string {
    if index >= 0 && index < len(lines) {
        return lines[index]
    }
    return "<EOF>"
}
```

### Diff Generation

**Enhanced Diff Output:**

```go
func generateDiff(golden, actual []byte) string {
    cmd := exec.Command("diff", "-u", "-", "-")
    cmd.Stdin = bytes.NewReader(golden)
    // Alternative: Use github.com/sergi/go-diff for pure Go diff

    var out bytes.Buffer
    cmd.Stdout = &out

    cmd.Run()  // Ignore error (diff returns non-zero on differences)

    return out.String()
}
```

**Usage:**

```go
if !bytes.Equal(actual, golden) {
    diff := generateDiff(golden, actual)
    t.Errorf("Golden file mismatch:\n%s", diff)
}
```

### Update Mechanism

**Flag Handling:**

```go
var updateGolden = flag.Bool("update", false, "update golden files")

func TestMain(m *testing.M) {
    flag.Parse()
    os.Exit(m.Run())
}
```

**Usage:**

```bash
# Normal mode (compare)
go test -tags=e2e ./e2e/...

# Update mode (write new golden files)
go test -tags=e2e -update ./e2e/...
```

**Safety Checks:**

```go
if update {
    // Require explicit confirmation for bulk updates
    if !*updateGolden {
        t.Skip("Skipping golden file update (use -update flag)")
    }

    // Log what's being updated
    t.Logf("Updating golden file: %s", goldenPath)

    // Preserve original (optional)
    if fileExists(goldenPath) {
        backup := goldenPath + ".bak"
        copyFile(goldenPath, backup)
        t.Logf("Backup saved: %s", backup)
    }
}
```

### Edge Cases

**Handling Common Issues:**

1. **Whitespace Differences:**
   ```go
   // Normalize whitespace before comparison
   actual = normalizeWhitespace(actual)
   golden = normalizeWhitespace(golden)
   ```

2. **Line Ending Differences (CRLF vs LF):**
   ```go
   actual = bytes.ReplaceAll(actual, []byte("\r\n"), []byte("\n"))
   golden = bytes.ReplaceAll(golden, []byte("\r\n"), []byte("\n"))
   ```

3. **Timestamps in Output:**
   ```go
   // Replace timestamps with placeholder
   actual = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`).ReplaceAll(actual, []byte("{{DATE}}"))
   ```

4. **Generated IDs:**
   ```go
   // Replace UUIDs with placeholder
   actual = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`).
       ReplaceAll(actual, []byte("{{UUID}}"))
   ```

---

## Extension Points

### Custom Validators

**Interface:**

```go
type Validator interface {
    Validate(t *testing.T, project *TestProject, result *ExecutionResult) error
}
```

**Example: API Structure Validator**

```go
type APIStructureValidator struct{}

func (v *APIStructureValidator) Validate(t *testing.T, project *TestProject, result *ExecutionResult) error {
    handlerPath := filepath.Join(project.GeneratedDir, "handlers")

    files, err := os.ReadDir(handlerPath)
    if err != nil {
        return fmt.Errorf("handlers directory not found")
    }

    for _, file := range files {
        content, _ := os.ReadFile(filepath.Join(handlerPath, file.Name()))

        // Check for required patterns
        if !bytes.Contains(content, []byte("type Handler struct")) {
            return fmt.Errorf("missing Handler struct in %s", file.Name())
        }

        // Check for CRUD methods
        required := []string{"Create", "Read", "Update", "Delete", "List"}
        for _, method := range required {
            pattern := fmt.Sprintf("func (h *Handler) %s", method)
            if !bytes.Contains(content, []byte(pattern)) {
                return fmt.Errorf("missing %s method in %s", method, file.Name())
            }
        }
    }

    return nil
}
```

**Usage:**

```go
func (s *APIGenTestSuite) TestAPIStructure() {
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "api_product.go",
    })

    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{})

    validator := &APIStructureValidator{}
    err := validator.Validate(s.T(), project, result)
    s.Require().NoError(err)
}
```

### Custom Execution Options

**Example: Debug Mode**

```go
type ExecuteOptions struct {
    Timeout     time.Duration
    Args        []string
    Env         map[string]string
    DebugMode   bool          // Custom option
    ProfileMode bool          // Custom option
}

func ExecuteGoMeta(t *testing.T, project *TestProject, opts ExecuteOptions) *ExecutionResult {
    if opts.DebugMode {
        // Enable debug logging
        opts.Env["GOMETA_DEBUG"] = "1"
        t.Logf("Debug mode enabled")
    }

    if opts.ProfileMode {
        // Enable CPU profiling
        profilePath := filepath.Join(project.Root, "cpu.prof")
        opts.Args = append(opts.Args, "--profile", profilePath)
        t.Logf("Profiling to: %s", profilePath)
    }

    // ... rest of execution
}
```

### Custom Fixture Types

**Example: Database Fixture**

```go
type DatabaseFixture struct {
    Schema string
    Data   []string  // SQL INSERT statements
}

func SetupDatabaseFixture(t *testing.T, fixture DatabaseFixture) string {
    dbPath := filepath.Join(t.TempDir(), "test.db")

    db, err := sql.Open("sqlite3", dbPath)
    require.NoError(t, err)
    defer db.Close()

    // Create schema
    _, err = db.Exec(fixture.Schema)
    require.NoError(t, err)

    // Insert data
    for _, stmt := range fixture.Data {
        _, err = db.Exec(stmt)
        require.NoError(t, err)
    }

    return dbPath
}
```

**Usage:**

```go
func (s *MyTestSuite) TestWithDatabase() {
    dbPath := SetupDatabaseFixture(s.T(), DatabaseFixture{
        Schema: "CREATE TABLE users (id INTEGER, name TEXT)",
        Data: []string{
            "INSERT INTO users VALUES (1, 'Alice')",
            "INSERT INTO users VALUES (2, 'Bob')",
        },
    })

    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "simple_user.go",
        AdditionalFiles: map[string]string{
            ".env": fmt.Sprintf("DATABASE_URL=%s", dbPath),
        },
    })

    // Test with database...
}
```

### New Test Suites

**Pattern:**

```go
//go:build e2e

package e2e

import (
    "testing"
    "github.com/stretchr/testify/suite"
)

type MyNewFeatureTestSuite struct {
    E2ETestSuite  // Inherit base suite
}

func TestMyNewFeatureTestSuite(t *testing.T) {
    suite.Run(t, new(MyNewFeatureTestSuite))
}

func (s *MyNewFeatureTestSuite) TestFeature1() {
    // Test implementation
}

func (s *MyNewFeatureTestSuite) TestFeature2() {
    // Test implementation
}
```

**Conventions:**
- Always embed `E2ETestSuite`
- Use descriptive suite names (e.g., `PluginLifecycleTestSuite`)
- Group related tests in same suite
- Use `SetupTest()`/`TearDownTest()` for per-test setup

---

## Performance Considerations

### Execution Time Targets

**Current Performance (Phase 3 - Simulation):**

| Test Type | Count | Time | Target |
|-----------|-------|------|--------|
| Framework tests | 17 | 0.12s | < 10s |
| Pipeline tests | 4 | 0.03s | < 30s |
| CLI args tests | 6 | 0.05s | < 30s |
| Error scenarios | 6 | 0.04s | < 30s |
| Full suite | 48 | 0.32s | < 5 min |

**Expected Performance (Phase 4 - Actual Runtime):**

| Test Type | Expected Time | Target |
|-----------|---------------|--------|
| Framework tests | 0.5s | < 10s |
| Pipeline tests | 30s | < 2 min |
| CLI args tests | 10s | < 1 min |
| Error scenarios | 15s | < 1 min |
| Full suite | 3-4 min | < 5 min |

### Parallel Execution Safety

**Safe for Parallel:**

```go
func (s *MyTestSuite) TestIndependent() {
    s.T().Parallel()  // Safe - uses own temp directory

    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "simple_user.go",
    })
    // No shared state
}
```

**NOT Safe for Parallel:**

```go
var globalCounter int  // Shared state!

func (s *MyTestSuite) TestNotThreadSafe() {
    // DON'T use t.Parallel() here
    globalCounter++  // Race condition!
}
```

**Parallel Execution Guidelines:**

✅ **DO parallelize:**
- Tests using different fixtures
- Tests with independent validations
- Tests writing to different temp directories

❌ **DON'T parallelize:**
- Tests sharing global state
- Tests modifying same files
- Tests with order dependencies

### Resource Usage

**Memory:**
- Each test project: ~10MB (model files + config)
- Total suite: ~500MB (48 tests × 10MB)
- Peak: ~1GB (with parallel execution)

**Disk:**
- Temp directories: Cleaned up automatically
- Golden files: ~2MB total
- Test fixtures: ~1MB total

**CPU:**
- Simulation mode: Minimal (< 10% single core)
- Actual runtime: Medium (< 50% single core)
- Parallel tests: Scales with core count

**Optimization Opportunities:**

1. **Cache Parsed Fixtures:**
   ```go
   var fixtureCache = make(map[string]string)

   func loadFixture(name string) string {
       if cached, ok := fixtureCache[name]; ok {
           return cached
       }
       content, _ := os.ReadFile(filepath.Join("testdata", name))
       fixtureCache[name] = string(content)
       return string(content)
   }
   ```

2. **Skip Expensive Tests in Short Mode:**
   ```go
   func (s *MyTestSuite) TestExpensive() {
       if testing.Short() {
           s.T().Skip("Skipping expensive test in short mode")
       }
       // Expensive test here
   }
   ```

3. **Reuse Compiled Binaries:**
   ```go
   // Compile once, test multiple times
   func (s *MyTestSuite) SetupSuite() {
       buildGoMeta()  // Build once for all tests
   }
   ```

### Caching Strategies

**Fixture Caching:**

```go
type FixtureCache struct {
    mu    sync.RWMutex
    cache map[string][]byte
}

func (c *FixtureCache) Load(path string) ([]byte, error) {
    c.mu.RLock()
    if cached, ok := c.cache[path]; ok {
        c.mu.RUnlock()
        return cached, nil
    }
    c.mu.RUnlock()

    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }

    c.mu.Lock()
    c.cache[path] = data
    c.mu.Unlock()

    return data, nil
}
```

**Configuration Caching:**

```go
var configCache = make(map[string]*core.Config)

func loadCachedConfig(path string) (*core.Config, error) {
    if cfg, ok := configCache[path]; ok {
        return cfg, nil
    }

    cfg, err := core.LoadConfig(path)
    if err != nil {
        return nil, err
    }

    configCache[path] = cfg
    return cfg, nil
}
```

---

## Future Enhancements

### Phase 4: Actual Runtime Integration

**Objective:** Replace simulation with real GoMeta runtime execution

**Changes Required:**

1. **Remove Simulation:**
   ```go
   // DELETE Phase 3 simulation block
   // ADD Phase 4 actual runtime:

   runtime := core.NewRuntime(cfg)
   runtime.Register(parser.NewParser())
   runtime.Register(generator.NewAPIGenerator())
   runtime.Register(generator.NewCLIGenerator())
   runtime.Register(generator.NewRepositoryGenerator())

   ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
   defer cancel()

   err := runtime.Execute(ctx)
   if err != nil {
       return &ExecutionResult{Success: false, Error: err}
   }

   generatedFiles := collectGeneratedFiles(project.GeneratedDir)
   return &ExecutionResult{
       Success:        true,
       GeneratedFiles: generatedFiles,
   }
   ```

2. **Implement File Collection:**
   ```go
   func collectGeneratedFiles(dir string) []string {
       var files []string

       filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
           if err != nil {
               return err
           }
           if !info.IsDir() && strings.HasSuffix(path, ".go") {
               relPath, _ := filepath.Rel(dir, path)
               files = append(files, relPath)
           }
           return nil
       })

       return files
   }
   ```

3. **Update Coverage Target:**
   - Phase 3: 60% (simulation)
   - Phase 4: 90%+ (actual runtime)

**Expected Impact:**
- Coverage increase: 60% → 90%+
- Execution time increase: 300ms → 3-4 minutes
- Actual code generation validated
- Real compilation and linting

### Phase 5: Advanced Features

**1. Performance Benchmarking:**

```go
func BenchmarkCodeGeneration(b *testing.B) {
    project := SetupTestProject(b, ProjectOptions{
        ModelFile: "simple_user.go",
    })

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        ExecuteGoMeta(b, project, ExecuteOptions{})
    }
}
```

**2. Cross-Platform Testing:**

```yaml
strategy:
  matrix:
    os: [ubuntu-latest, macos-latest, windows-latest]
    go-version: ['1.21', '1.22']
```

**3. Fuzz Testing:**

```go
func FuzzModelParsing(f *testing.F) {
    f.Add("type User struct { ID int }")

    f.Fuzz(func(t *testing.T, modelCode string) {
        project := SetupTestProject(t, ProjectOptions{
            AdditionalFiles: map[string]string{
                "models/fuzzy.go": "package models\n" + modelCode,
            },
        })

        result := ExecuteGoMeta(t, project, ExecuteOptions{})
        // Should not panic, even on invalid input
    })
}
```

**4. Integration with External Tools:**

```go
func (s *MyTestSuite) TestWithDocker() {
    // Start database container
    container := startDockerContainer("postgres:15")
    defer container.Stop()

    dbURL := container.GetConnectionString()

    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "user_with_db.go",
        AdditionalFiles: map[string]string{
            ".env": fmt.Sprintf("DATABASE_URL=%s", dbURL),
        },
    })

    // Test with real database
}
```

---

## Conclusion

The E2E testing framework provides a solid foundation for comprehensive testing of GoMeta's code generation pipeline. Phase 3 implementation (simulation mode) achieves 60.6% coverage with all 48 tests passing. Phase 4 (actual runtime integration) will increase coverage to 90%+ while maintaining the same test structure and API.

**Key Strengths:**
- Isolated test environments (`t.TempDir()`)
- Comprehensive fixture management
- Golden file regression testing
- Goroutine leak detection
- Extensible architecture

**Next Steps:**
- Phase 4: Actual runtime integration
- Phase 5: Advanced features (benchmarking, fuzzing, cross-platform)

---

**Last Updated:** 2025-11-04
**Status:** Published
**Version:** 1.0.0
**Coverage:** Phase 3 (60.6%), Phase 4 target (90%+)

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
