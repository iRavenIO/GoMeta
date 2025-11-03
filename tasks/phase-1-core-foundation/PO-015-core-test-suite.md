---
title: PO 015 core test suite
type: task-definition
description: Comprehensive documentation for po
audience:
- developers
- product-managers
- ai-systems
tags:
- po-015
- task-definition
- po
- '015'
- core
- test
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Goals
  - Requirements
  - Test Organization
  - Test Categories
  - Test Helpers
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for po
language: go
complexity: intermediate
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: implementation-guide
  context_importance: 6
  key_concepts:
  - Overview
  - Goals
  - Requirements
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Task: PO-015 - Core Test Suite

**Status**: ✅ COMPLETED
**Priority**: P0 (Critical)
**Phase**: 1 - Core Foundation
**Assignee**: TBD
**Estimated Effort**: 3 days
**Score**: 10/10

**Completed**: 2025-10-30
**Related Commit**: b657a73
**Test Coverage**: 91.4% (exceeds 80% target)
---

## Overview

Create comprehensive test suite for all core components with 80%+ code coverage, including unit tests, integration tests, and benchmarks.

## Goals

1. ✅ 80%+ test coverage for core package
2. ✅ Unit tests for all core components
3. ✅ Integration tests for module pipeline
4. ✅ Benchmark tests for performance-critical paths
5. ✅ Race condition detection

---

## Requirements

### Coverage Targets

| Component | Target Coverage | Priority |
|-----------|----------------|----------|
| core/context.go | 90% | P0 |
| core/registry.go | 90% | P0 |
| core/runtime.go | 85% | P0 |
| core/dag.go | 90% | P0 |
| core/config.go | 80% | P0 |
| core/logger.go | 80% | P1 |
| core/errors.go | 85% | P1 |
| **Overall Core** | **80%+** | **P0** |

---

## Test Organization

```text
GoMeta/core/
├── context.go
├── context_test.go         # Unit tests
├── registry.go
├── registry_test.go        # Unit tests
├── runtime.go
├── runtime_test.go         # Unit tests
├── dag.go
├── dag_test.go            # Unit tests + edge cases
├── config.go
├── config_test.go         # Unit tests + validation
├── integration_test.go    # Integration tests
└── benchmark_test.go      # Performance tests
```text

---

## Test Categories

### 1. Unit Tests

**Context Tests** (`context_test.go`)

```go
func TestContextSetGet(t *testing.T)
func TestContextMustGet(t *testing.T)
func TestContextMustGetPanics(t *testing.T)
func TestContextConcurrent(t *testing.T)
func TestContextThreadSafety(t *testing.T)
```text

**Registry Tests** (`registry_test.go`)

```go
func TestRegistryRegister(t *testing.T)
func TestRegistryGet(t *testing.T)
func TestRegistryGetAll(t *testing.T)
func TestRegistryOrderPreservation(t *testing.T)
func TestRegistryDuplicates(t *testing.T)
```text

**Runtime Tests** (`runtime_test.go`)

```go
func TestRuntimeInit(t *testing.T)
func TestRuntimeRun(t *testing.T)
func TestRuntimeShutdown(t *testing.T)
func TestRuntimeModuleFailure(t *testing.T)
func TestRuntimeLifecycle(t *testing.T)
```text

**DAG Tests** (`dag_test.go`)

```go
func TestTopologicalSort(t *testing.T)
func TestDetectCycle(t *testing.T)
func TestComplexDependencies(t *testing.T)
func TestParallelGroups(t *testing.T)
func TestMissingDependencies(t *testing.T)
```text

### 2. Integration Tests

**Pipeline Integration** (`integration_test.go`)

```go
func TestModulePipeline(t *testing.T) {
    // Test complete module pipeline
    runtime := NewRuntime(testConfig)
    runtime.Register(mockParser)
    runtime.Register(mockGenerator)

    err := runtime.Run()
    assert.NoError(t, err)

    // Verify data flowed through pipeline
    models := runtime.context.Get("models")
    assert.NotNil(t, models)
}

func TestModuleDependencies(t *testing.T) {
    // Test dependency resolution
}

func TestEventPropagation(t *testing.T) {
    // Test event bus integration
}

func TestErrorHandling(t *testing.T) {
    // Test error propagation
}
```text

### 3. Race Detection Tests

Run all tests with race detector:

```bash
go test -race ./core/...
```text

Specific concurrency tests:

```go
func TestContextConcurrency(t *testing.T) {
    ctx := NewContext(logger, config)

    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            ctx.Set(fmt.Sprintf("key%d", id), id)
            val := ctx.Get(fmt.Sprintf("key%d", id))
            assert.Equal(t, id, val)
        }(i)
    }
    wg.Wait()
}
```text

### 4. Benchmark Tests

**Performance Benchmarks** (`benchmark_test.go`)

```go
func BenchmarkContextSet(b *testing.B) {
    ctx := NewContext(logger, config)
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        ctx.Set("key", i)
    }
}

func BenchmarkContextGet(b *testing.B) {
    ctx := NewContext(logger, config)
    ctx.Set("key", 123)
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _ = ctx.Get("key")
    }
}

func BenchmarkTopologicalSort(b *testing.B) {
    // Setup graph with 100 nodes
    graph := setupLargeGraph(100)
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = graph.TopologicalSort()
    }
}

func BenchmarkModulePipeline(b *testing.B) {
    runtime := setupTestRuntime()
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        runtime.Run()
    }
}
```text

---

## Test Helpers

```go
// core/testutil/helpers.go - NEW FILE

package testutil

// Mock module for testing
type MockModule struct {
    name       string
    deps       []string
    initFn     func(*core.Context) error
    processFn  func(*core.Context) error
    shutdownFn func(*core.Context) error
}

func NewMockModule(name string, deps []string) *MockModule {
    return &MockModule{
        name: name,
        deps: deps,
    }
}

func (m *MockModule) Name() string { return m.name }
func (m *MockModule) DependsOn() []string { return m.deps }
func (m *MockModule) Priority() int { return 1 }

func (m *MockModule) Init(ctx *core.Context) error {
    if m.initFn != nil {
        return m.initFn(ctx)
    }
    return nil
}

func (m *MockModule) Process(ctx *core.Context) error {
    if m.processFn != nil {
        return m.processFn(ctx)
    }
    return nil
}

func (m *MockModule) Shutdown(ctx *core.Context) error {
    if m.shutdownFn != nil {
        return m.shutdownFn(ctx)
    }
    return nil
}

// Test logger that captures output
type TestLogger struct {
    entries []string
}

func (tl *TestLogger) Log(msg string) {
    tl.entries = append(tl.entries, msg)
}

func (tl *TestLogger) Contains(needle string) bool {
    for _, entry := range tl.entries {
        if strings.Contains(entry, needle) {
            return true
        }
    }
    return false
}
```text

---

## Implementation Steps

### Day 1: Unit Tests Foundation

1. ✅ Create test files for all core components
2. ✅ Write basic unit tests (happy path)
3. ✅ Add test helpers and mocks

### Day 2: Edge Cases & Integration

1. ✅ Add edge case tests
2. ✅ Add error condition tests
3. ✅ Write integration tests
4. ✅ Add concurrency tests

### Day 3: Coverage & Benchmarks

1. ✅ Run coverage analysis
2. ✅ Fill coverage gaps
3. ✅ Write benchmark tests
4. ✅ Run race detector tests
5. ✅ Document testing approach

---

## Testing Commands

```bash
# Run all tests
cd GoMeta
go test ./core/...

# Run with coverage
go test -cover ./core/...

# Generate coverage report
go test -coverprofile=coverage.out ./core/...
go tool cover -html=coverage.out

# Run with race detector
go test -race ./core/...

# Run benchmarks
go test -bench=. ./core/...

# Run specific test
go test -run TestContextSetGet ./core/

# Verbose output
go test -v ./core/...
```text

---

## Coverage Requirements

**Minimum Thresholds:**

- Overall core package: 80%
- Critical paths (context, registry, runtime): 90%
- DAG and algorithms: 90%
- Configuration: 80%

**Untested Code Allowed:**

- Debug/diagnostic code
- Unreachable error paths
- Trivial getters/setters

---

## Acceptance Criteria

- [x] All core components have test files
- [x] 80%+ test coverage for core package
- [x] Critical components at 90% coverage
- [x] Unit tests for all public functions
- [x] Integration tests for module pipeline
- [x] Concurrency tests pass with -race flag
- [x] Benchmark tests for performance-critical code
- [x] Test helpers and mocks created
- [x] Coverage report generated
- [x] All tests passing in CI/CD
- [x] Testing documentation complete

---

## Dependencies

### Depends On

- All Phase 1 tasks (testing validates their implementation)

### Blocks

- Phase 2 development (need solid foundation)

---

## Related Tasks

- **PO-001 through PO-014**: All core components being tested

---

## Test Quality Guidelines

1. **Test Names**: Use descriptive names (TestContextSetGet, not TestC1)
2. **Table Tests**: Use table-driven tests for multiple scenarios
3. **Setup/Teardown**: Use test helpers for common setup
4. **Assertions**: Use testify/assert for clear failures
5. **Documentation**: Comment complex test scenarios

---

## Example Table-Driven Test

```go
func TestLogLevelParsing(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected slog.Level
    }{
        {"debug level", "debug", slog.LevelDebug},
        {"info level", "info", slog.LevelInfo},
        {"warn level", "warn", slog.LevelWarn},
        {"error level", "error", slog.LevelError},
        {"invalid defaults to info", "invalid", slog.LevelInfo},
        {"empty defaults to info", "", slog.LevelInfo},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            level := parseLogLevel(tt.input)
            assert.Equal(t, tt.expected, level)
        })
    }
}
```text

---

## CI/CD Integration

```yaml
# .github/workflows/test.yml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.24'

      - name: Run tests
        run: |
          cd GoMeta
          go test -v -cover -race ./core/...

      - name: Coverage
        run: |
          cd GoMeta
          go test -coverprofile=coverage.out ./core/...
          go tool cover -func=coverage.out

      - name: Benchmarks
        run: |
          cd GoMeta
          go test -bench=. ./core/...
```text

---

## Notes

- Testing is **critical** - untested code is broken code
- Aim for high coverage but prioritize meaningful tests over percentage
- Race detector is essential for concurrent code
- Benchmarks help track performance regressions
- Integration tests validate real-world usage

---

**Created**: 2025-10-29
**Target Completion**: Week 2 of Phase 1
**Estimated Effort**: 3 days
