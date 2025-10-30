---
title: ARCH 2025 10 29 002 RUNTIME TEST DECISIONS
type: technical-reference
description: Comprehensive documentation for arch
audience:
- developers
- architects
- ai-systems
tags:
- arch
- '2025'
- '10'
- '29'
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Executive Summary
  - 1. Architecture Decisions
  - 2. Detailed Architecture Questions and Answers
  - 3. Mock Module Implementation Pattern
  - 4. Test Helper Function Specifications
  - 5. Test File Organization Structure
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for arch
language: go
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - Executive Summary
  - 1. Architecture Decisions
  - 2. Detailed Architecture Questions and Answers
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Architecture Decisions: Runtime Module Test Suite

**Architecture Review ID:** ARCH-2025-10-29-002
**Original Task ID:** PM-2025-10-29-002
**Date:** October 29, 2025
**Status:** APPROVED
**Reviewer:** Software Architect

---

## Executive Summary

### Technical Feasibility: APPROVED

The Runtime module test suite is technically feasible and ready for implementation. All dependencies are satisfied, and we have excellent patterns from the Registry test suite to follow. The Runtime module's clean separation of concerns and delegation to Registry makes it highly testable.

### Key Architecture Decisions

1. **Mock Module Hierarchy**: Reuse Registry's mock pattern with specialized variants
2. **Single Test File**: Match Registry pattern with comprehensive `runtime_test.go`
3. **Logger Testing**: Use `bytes.Buffer` approach for realistic output verification
4. **Order Verification**: Global sequence counter with call trace recording
5. **Concurrency Focus**: Test Context thread-safety, document lifecycle non-concurrency

---

## 1. Architecture Decisions

### Decision 1: Mock Module Design Pattern

**Decision:** Use base mockModule with specialized variants
**Rationale:** The Registry test suite already provides excellent mock patterns that work well
**Alternatives Considered:** Factory pattern, interface-based mocks
**Trade-offs:** Simplicity over flexibility - specialized mocks are easy to understand

### Decision 2: Test File Organization

**Decision:** Single `runtime_test.go` file following Registry pattern
**Rationale:** Consistency with existing 912-line registry_test.go, easier navigation
**Alternatives Considered:** Split files by lifecycle phase
**Trade-offs:** Large file size vs. file proliferation

### Decision 3: Logger Testing Strategy

**Decision:** Use `bytes.Buffer` with `log.New()` for output capture
**Rationale:** Realistic testing of actual logger behavior, not mocked
**Alternatives Considered:** Mock logger interface
**Trade-offs:** Slightly more setup code but more accurate tests

### Decision 4: Lifecycle Order Verification

**Decision:** Global atomic sequence counter with call trace recording
**Rationale:** Precise order verification with concurrent-safe implementation
**Alternatives Considered:** Timestamp-based ordering
**Trade-offs:** Additional complexity but guarantees correct ordering

---

## 2. Detailed Architecture Questions and Answers

### 2.1 Test Structure and Organization

#### Q1: Mock Module Design

**Answer:** APPROVED with modifications

Create this hierarchy of mock modules:

- `mockModule` - Base implementation with call tracking
- `mockModuleWithOrder` - Adds global sequence tracking
- `mockModuleWithErrors` - Configurable error injection
- `mockModuleWithContext` - Tests Context data flow
- Specialized mocks: `mockParser`, `mockGenerator`, `mockBuilder`

**Implementation Pattern:**

```go
// Global sequence counter for order verification
var globalSequence int32

// Call trace for order verification
type CallTrace struct {
    Module   string
    Method   string
    Sequence int32
    Time     time.Time
}

var (
    callTraces []CallTrace
    traceMutex sync.Mutex
)

type mockModuleWithOrder struct {
    *mockModule
    initSeq     int32
    processSeq  int32
    shutdownSeq int32
}

func (m *mockModuleWithOrder) Init(ctx *Context) error {
    m.initSeq = atomic.AddInt32(&globalSequence, 1)
    recordTrace(m.name, "Init", m.initSeq)
    return m.mockModule.Init(ctx)
}
```text

#### Q2: Test Helper Functions

**Answer:** APPROVED - Create these helpers

Essential helper functions:

```go
// Core helpers
func createRuntimeWithModules(count int) (*Runtime, []*mockModule)
func verifyInitOrder(t *testing.T, traces []CallTrace, expectedOrder []string)
func verifyShutdownOrder(t *testing.T, traces []CallTrace, expectedOrder []string)
func captureLogOutput(fn func()) string
func resetGlobalState() // Reset sequence counters and traces

// Logger helpers
func createTestLogger() (*log.Logger, *bytes.Buffer)
func verifyLogContains(t *testing.T, output string, expected []string)

// Context helpers
func createTestContext() *Context
func verifyContextData(t *testing.T, ctx *Context, key string, expected interface{})
```text

#### Q3: Logger Testing Strategy

**Answer:** APPROVED - Use bytes.Buffer approach

```go
func createTestLogger() (*log.Logger, *bytes.Buffer) {
    buf := &bytes.Buffer{}
    logger := log.New(buf, "[TestGoMeta] ", 0)
    return logger, buf
}

// Usage in tests
func TestRuntimeInitLogging(t *testing.T) {
    logger, buf := createTestLogger()
    config := DefaultConfig()
    // Create runtime with custom logger
    runtime := &Runtime{
        registry: NewRegistry(),
        context:  NewContext(config, logger),
    }

    runtime.Init()
    output := buf.String()

    // Verify log messages
    if !strings.Contains(output, "Initializing modules...") {
        t.Error("Missing initialization log message")
    }
}
```text

#### Q4: Test File Organization

**Answer:** APPROVED - Single file with clear sections

Structure for `runtime_test.go`:

```go
package core

import (...)

// ============================================================================
// Mock Implementations (lines 15-200)
// ============================================================================

// Base mocks...
// Specialized mocks...

// ============================================================================
// Helper Functions (lines 201-350)
// ============================================================================

// Test helpers...
// Logger helpers...
// Order verification helpers...

// ============================================================================
// Constructor Tests (lines 351-450)
// ============================================================================

func TestNewRuntimeWithNilConfig(t *testing.T) {...}
func TestNewRuntimeWithDefaultConfig(t *testing.T) {...}
func TestNewRuntimeWithCustomConfig(t *testing.T) {...}

// ============================================================================
// Registration Tests (lines 451-550)
// ============================================================================

// ... continue pattern for all sections
```text

### 2.2 Module Lifecycle Simulation

#### Q5: Call Order Tracking

**Answer:** APPROVED with atomic counters

Use atomic counters with a shared trace slice:

```go
func TestRuntimeLifecycleOrder(t *testing.T) {
    resetGlobalState() // Clear traces
    runtime := NewRuntime(DefaultConfig())

    modules := []string{"parser", "generator", "builder"}
    for _, name := range modules {
        runtime.Register(newMockModuleWithOrder(name))
    }

    runtime.Init()
    runtime.Run()
    runtime.Shutdown()

    // Verify Init order: parser -> generator -> builder
    verifyInitOrder(t, callTraces, modules)

    // Verify Shutdown order: builder -> generator -> parser
    reversed := []string{"builder", "generator", "parser"}
    verifyShutdownOrder(t, callTraces, reversed)
}
```text

#### Q6: Context State Between Lifecycle Phases

**Answer:** APPROVED - Test realistic data flow

Include at least 3 tests:

1. Data persistence across lifecycle
2. Parser writes, Generator reads pattern
3. Concurrent Context access during Process

```go
func TestRuntimeContextCommunication(t *testing.T) {
    runtime := NewRuntime(DefaultConfig())

    parser := &mockModuleWithContext{
        mockModule: newMockModule("parser"),
        writeKey:   "parsed_models",
        writeValue: []string{"User", "Post", "Comment"},
    }

    generator := &mockModuleWithContext{
        mockModule: newMockModule("generator"),
        readKey:    "parsed_models",
        expectValue: []string{"User", "Post", "Comment"},
    }

    runtime.Register(parser)
    runtime.Register(generator)

    if err := runtime.Init(); err != nil {
        t.Fatal(err)
    }

    if err := runtime.Run(); err != nil {
        t.Fatal(err)
    }

    // Generator should have successfully read parser's data
    if !generator.readSuccess {
        t.Error("Generator failed to read parser's data from context")
    }
}
```text

#### Q7: Error Injection Points

**Answer:** APPROVED - Comprehensive error testing

Test errors at every lifecycle phase with partial cleanup:

```go
func TestRuntimeInitErrorStopsSequence(t *testing.T) {
    runtime := NewRuntime(DefaultConfig())

    module1 := newMockModule("module1")
    module2 := newMockModuleWithErrors("module2",
        fmt.Errorf("init failed"), nil, nil)
    module3 := newMockModule("module3")

    runtime.Register(module1)
    runtime.Register(module2)
    runtime.Register(module3)

    err := runtime.Init()

    // Should get wrapped error
    if err == nil {
        t.Fatal("Expected error from Init")
    }

    // Verify error message format
    expected := "failed to initialize module module2: init failed"
    if err.Error() != expected {
        t.Errorf("Wrong error message: got %v", err)
    }

    // Module1 should be initialized
    if module1.GetInitCount() != 1 {
        t.Error("Module1 should have been initialized")
    }

    // Module3 should NOT be initialized
    if module3.GetInitCount() != 0 {
        t.Error("Module3 should not have been initialized")
    }
}
```text

### 2.3 Concurrency Testing

#### Q8: Concurrency Test Scope

**Answer:** APPROVED with focus on Context thread-safety

Focus on Context access during module execution. Document that Init/Run/Shutdown are not concurrent-safe:

```go
// TestRuntimeContextConcurrency verifies Context is thread-safe during module execution
func TestRuntimeContextConcurrency(t *testing.T) {
    runtime := NewRuntime(DefaultConfig())

    // Module that performs concurrent Context operations
    module := &concurrentContextModule{
        name:       "concurrent-test",
        goroutines: 100,
        iterations: 1000,
    }

    runtime.Register(module)
    runtime.Init()

    err := runtime.Run() // This triggers concurrent Context access
    if err != nil {
        t.Fatal(err)
    }

    // Verify no data corruption
    ctx := runtime.Context()
    for i := 0; i < module.goroutines; i++ {
        key := fmt.Sprintf("goroutine_%d", i)
        val, _ := ctx.Get(key)
        if val != module.iterations {
            t.Errorf("Data corruption detected for %s", key)
        }
    }
}

// Add documentation comment
// NOTE: Runtime lifecycle methods (Init, Run, Shutdown) are NOT designed
// for concurrent execution. They should be called sequentially by a single
// goroutine. The Context, however, IS thread-safe for concurrent access.
```text

#### Q9: Race Detection Strategy

**Answer:** APPROVED - Run all tests with -race in CI

Strategy:

1. All tests must pass with `go test -race`
2. Create specific race condition test
3. Follow Registry pattern with GOMAXPROCS variations

```go
func TestRuntimeRaceConditions(t *testing.T) {
    // Save and restore GOMAXPROCS
    oldProcs := runtime.GOMAXPROCS(4)
    defer runtime.GOMAXPROCS(oldProcs)

    r := NewRuntime(DefaultConfig())

    // Concurrent registration (should be safe due to Registry's mutex)
    var wg sync.WaitGroup
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            name := fmt.Sprintf("module_%d", id)
            r.Register(newMockModule(name))
        }(i)
    }
    wg.Wait()

    // Verify all registered
    if len(r.registry.All()) != 10 {
        t.Error("Not all modules registered")
    }
}
```text

#### Q10: GOMAXPROCS Testing

**Answer:** APPROVED - Follow Registry pattern

Test with GOMAXPROCS 1, 2, 4, 8:

```go
func TestRuntimeWithDifferentGOMAXPROCS(t *testing.T) {
    procValues := []int{1, 2, 4, 8}

    for _, procs := range procValues {
        t.Run(fmt.Sprintf("GOMAXPROCS_%d", procs), func(t *testing.T) {
            oldProcs := runtime.GOMAXPROCS(procs)
            defer runtime.GOMAXPROCS(oldProcs)

            // Run concurrent test scenario
            testRuntimeConcurrentScenario(t)
        })
    }
}
```text

### 2.4 Error Handling Patterns

#### Q11: Error Wrapping Verification

**Answer:** APPROVED - Verify with errors.Unwrap()

Test error wrapping in at least 3 tests:

```go
func TestRuntimeErrorWrapping(t *testing.T) {
    runtime := NewRuntime(DefaultConfig())

    originalErr := fmt.Errorf("database connection failed")
    module := newMockModuleWithErrors("db-module", originalErr, nil, nil)
    runtime.Register(module)

    err := runtime.Init()

    // Check wrapped error format
    expected := "failed to initialize module db-module: database connection failed"
    if err.Error() != expected {
        t.Errorf("Wrong error message: %v", err)
    }

    // Verify error chain
    unwrapped := errors.Unwrap(err)
    if unwrapped != originalErr {
        t.Error("Error chain broken")
    }

    // Can use errors.Is
    if !errors.Is(err, originalErr) {
        t.Error("errors.Is should work with wrapped error")
    }
}
```text

#### Q12: Partial Failure Handling

**Answer:** DECIDED - No automatic cleanup

If Init fails on module 2 of 3, Shutdown is NOT automatically called. This is the caller's responsibility:

```go
func TestRuntimePartialInitFailure(t *testing.T) {
    runtime := NewRuntime(DefaultConfig())

    module1 := newMockModule("module1")
    module2 := newMockModuleWithErrors("module2",
        fmt.Errorf("init failed"), nil, nil)

    runtime.Register(module1)
    runtime.Register(module2)

    err := runtime.Init()
    if err == nil {
        t.Fatal("Expected error")
    }

    // Module1 was initialized but NOT automatically shut down
    if module1.GetInitCount() != 1 {
        t.Error("Module1 should be initialized")
    }
    if module1.GetShutdownCount() != 0 {
        t.Error("Module1 should NOT be automatically shut down")
    }

    // Caller must handle cleanup
    runtime.Shutdown() // This will shutdown module1

    if module1.GetShutdownCount() != 1 {
        t.Error("Module1 should be shut down after explicit Shutdown()")
    }
}
```text

### 2.5 Performance Benchmarking

#### Q13: Benchmark Functions Required

**Answer:** APPROVED - Create all 5 benchmarks

```go
func BenchmarkRuntimeRegister(b *testing.B) {
    runtime := NewRuntime(DefaultConfig())
    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        name := fmt.Sprintf("module_%d", i)
        runtime.Register(newMockModule(name))
    }
}

func BenchmarkRuntimeInit(b *testing.B) {
    for i := 0; i < b.N; i++ {
        b.StopTimer()
        runtime, _ := createRuntimeWithModules(100)
        b.StartTimer()

        runtime.Init()
    }
}

func BenchmarkRuntimeRun(b *testing.B) {
    for i := 0; i < b.N; i++ {
        b.StopTimer()
        runtime, _ := createRuntimeWithModules(100)
        runtime.Init()
        b.StartTimer()

        runtime.Run()
    }
}

func BenchmarkRuntimeShutdown(b *testing.B) {
    for i := 0; i < b.N; i++ {
        b.StopTimer()
        runtime, _ := createRuntimeWithModules(100)
        runtime.Init()
        runtime.Run()
        b.StartTimer()

        runtime.Shutdown()
    }
}

func BenchmarkRuntimeFullLifecycle(b *testing.B) {
    for i := 0; i < b.N; i++ {
        runtime, _ := createRuntimeWithModules(100)
        runtime.Init()
        runtime.Run()
        runtime.Shutdown()
    }
}
```text

#### Q14: Performance Baselines

**Answer:** APPROVED - Set performance targets

Performance SLOs:

- Register: < 500ns per module (matching Registry)
- Init (100 modules): < 5ms total
- Run (100 modules): < 5ms total
- Shutdown (100 modules): < 5ms total
- Full Lifecycle (100 modules): < 20ms total

These are reasonable given Runtime is a thin orchestration layer.

### 2.6 Integration with Registry

#### Q15: Registry Interaction Testing

**Answer:** APPROVED - Use real Registry

Test with real Registry instance to verify delegation:

```go
func TestRuntimeRegistryDelegation(t *testing.T) {
    runtime := NewRuntime(DefaultConfig())
    module := newMockModule("test")

    // Register through Runtime
    err := runtime.Register(module)
    if err != nil {
        t.Fatal(err)
    }

    // Verify it's in the underlying Registry
    retrieved, ok := runtime.registry.Get("test")
    if !ok {
        t.Error("Module not found in underlying registry")
    }
    if retrieved != module {
        t.Error("Wrong module in registry")
    }

    // Verify order preservation
    all := runtime.registry.All()
    if len(all) != 1 || all[0] != module {
        t.Error("Registry delegation not working correctly")
    }
}
```text

#### Q16: Registry Error Propagation

**Answer:** APPROVED - Verify error propagation

```go
func TestRuntimeRegisterErrorPropagation(t *testing.T) {
    runtime := NewRuntime(DefaultConfig())

    module1 := newMockModule("duplicate")
    module2 := newMockModule("duplicate")

    err := runtime.Register(module1)
    if err != nil {
        t.Fatal("First registration failed")
    }

    err = runtime.Register(module2)
    if err == nil {
        t.Error("Expected error for duplicate registration")
    }

    // Verify error message matches Registry format
    expected := "module already registered: duplicate"
    if err.Error() != expected {
        t.Errorf("Wrong error message: %v", err)
    }
}
```text

### 2.7 Documentation and Examples

#### Q17: Test Documentation

**Answer:** APPROVED - Match Registry style

Use this documentation pattern:

```go
// DEV-2025-10-29-002: Runtime Test Suite Implementation

// ============================================================================
// Section: Constructor Tests
// Purpose: Verify Runtime creation with various configurations
// ============================================================================

// TestNewRuntimeWithNilConfig verifies that Runtime handles nil config gracefully
// by passing it to NewContext, which should handle it appropriately.
// Acceptance Criteria: AC-01
func TestNewRuntimeWithNilConfig(t *testing.T) {
    // Test implementation
}
```text

#### Q18: Example Tests

**Answer:** APPROVED - Create comprehensive example

```go
// ExampleRuntime demonstrates the complete Runtime lifecycle for documentation.
// This example shows how to register modules, initialize them, run processing,
// and perform cleanup in the correct order.
func ExampleRuntime() {
    // Create runtime with configuration
    config := DefaultConfig()
    runtime := NewRuntime(config)

    // Register modules in dependency order
    runtime.Register(newMockParser())
    runtime.Register(newMockGenerator())
    runtime.Register(newMockBuilder())

    // Initialize all modules
    if err := runtime.Init(); err != nil {
        log.Fatal(err)
    }

    // Run module processing
    if err := runtime.Run(); err != nil {
        log.Fatal(err)
    }

    // Cleanup in reverse order
    if err := runtime.Shutdown(); err != nil {
        log.Fatal(err)
    }

    // Output:
    // Modules initialized and processed successfully
}
```text

### 2.8 Edge Cases and Boundaries

#### Q19: Nil and Empty Handling

**Answer:** DECIDED - Test defensive scenarios

Test these edge cases:

```go
func TestRuntimeNilConfig(t *testing.T) {
    // Runtime should handle nil config
    runtime := NewRuntime(nil)

    // Context should be created (NewContext handles nil)
    if runtime.context == nil {
        t.Error("Context should be created even with nil config")
    }

    // Logger should be initialized
    if runtime.context.Logger == nil {
        t.Error("Logger should be initialized")
    }
}

func TestRuntimeNilErrors(t *testing.T) {
    // Test typed nil vs actual nil
    var typedNil error
    module := newMockModuleWithErrors("test", typedNil, nil, nil)

    runtime := NewRuntime(DefaultConfig())
    runtime.Register(module)

    err := runtime.Init()
    if err != nil {
        t.Error("Typed nil should be treated as no error")
    }
}
```text

#### Q20: Module Panics

**Answer:** DECIDED - No panic recovery

Runtime does NOT recover from module panics. Modules must be well-behaved:

```go
// TestRuntimeModulePanicBehavior documents that Runtime does NOT recover from panics.
// Modules are expected to handle their own errors gracefully.
func TestRuntimeModulePanicBehavior(t *testing.T) {
    // This test documents the behavior but doesn't test panic
    // because it would crash the test suite.

    // Document the contract in a comment
    t.Log("Runtime does not recover from module panics.")
    t.Log("Modules must handle errors gracefully and return them.")
    t.Log("Panics will propagate and crash the application.")

    // We could test with a subprocess if needed:
    // cmd := exec.Command(os.Args[0], "-test.run=TestPanicModule")
    // ... but this is overkill for now
}
```text

---

## 3. Mock Module Implementation Pattern

### Base Mock Module

```go
// mockModule implements the Module interface for testing
type mockModule struct {
    mu          sync.Mutex
    name        string
    initCount   int
    procCount   int
    shutCount   int
    initErr     error
    procErr     error
    shutErr     error
}

func newMockModule(name string) *mockModule {
    return &mockModule{name: name}
}

func (m *mockModule) Name() string { return m.name }

func (m *mockModule) Init(ctx *Context) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.initCount++
    return m.initErr
}

func (m *mockModule) Process(ctx *Context) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.procCount++
    return m.procErr
}

func (m *mockModule) Shutdown(ctx *Context) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.shutCount++
    return m.shutErr
}
```text

### Order-Tracking Mock

```go
var globalSequence int32
var (
    callTraces []CallTrace
    traceMutex sync.Mutex
)

type CallTrace struct {
    Module   string
    Method   string
    Sequence int32
    Time     time.Time
}

type mockModuleWithOrder struct {
    *mockModule
    initSeq     int32
    processSeq  int32
    shutdownSeq int32
}

func newMockModuleWithOrder(name string) *mockModuleWithOrder {
    return &mockModuleWithOrder{
        mockModule: newMockModule(name),
    }
}

func (m *mockModuleWithOrder) Init(ctx *Context) error {
    m.initSeq = atomic.AddInt32(&globalSequence, 1)
    recordTrace(m.name, "Init", m.initSeq)
    return m.mockModule.Init(ctx)
}

func recordTrace(module, method string, seq int32) {
    traceMutex.Lock()
    defer traceMutex.Unlock()
    callTraces = append(callTraces, CallTrace{
        Module:   module,
        Method:   method,
        Sequence: seq,
        Time:     time.Now(),
    })
}
```text

### Context-Testing Mock

```go
type mockModuleWithContext struct {
    *mockModule
    writeKey    string
    writeValue  interface{}
    readKey     string
    expectValue interface{}
    readSuccess bool
}

func (m *mockModuleWithContext) Process(ctx *Context) error {
    // Write data if configured
    if m.writeKey != "" {
        ctx.Set(m.writeKey, m.writeValue)
    }

    // Read and verify data if configured
    if m.readKey != "" {
        val, ok := ctx.Get(m.readKey)
        if ok && reflect.DeepEqual(val, m.expectValue) {
            m.readSuccess = true
        }
    }

    return m.mockModule.Process(ctx)
}
```text

---

## 4. Test Helper Function Specifications

### Core Helpers

```go
// createRuntimeWithModules creates a runtime with N mock modules for testing
func createRuntimeWithModules(count int) (*Runtime, []*mockModule) {
    runtime := NewRuntime(DefaultConfig())
    modules := make([]*mockModule, count)

    for i := 0; i < count; i++ {
        name := fmt.Sprintf("module%d", i)
        module := newMockModule(name)
        modules[i] = module
        runtime.Register(module)
    }

    return runtime, modules
}

// resetGlobalState clears all global test state
func resetGlobalState() {
    atomic.StoreInt32(&globalSequence, 0)
    traceMutex.Lock()
    callTraces = nil
    traceMutex.Unlock()
}
```text

### Order Verification Helpers

```go
// verifyInitOrder checks that modules were initialized in the expected order
func verifyInitOrder(t *testing.T, traces []CallTrace, expectedOrder []string) {
    initTraces := filterTracesByMethod(traces, "Init")

    if len(initTraces) != len(expectedOrder) {
        t.Errorf("Expected %d Init calls, got %d",
            len(expectedOrder), len(initTraces))
        return
    }

    for i, expected := range expectedOrder {
        if initTraces[i].Module != expected {
            t.Errorf("Init order position %d: expected %s, got %s",
                i, expected, initTraces[i].Module)
        }
    }
}

// verifyShutdownOrder checks reverse shutdown order
func verifyShutdownOrder(t *testing.T, traces []CallTrace, expectedOrder []string) {
    shutdownTraces := filterTracesByMethod(traces, "Shutdown")

    if len(shutdownTraces) != len(expectedOrder) {
        t.Errorf("Expected %d Shutdown calls, got %d",
            len(expectedOrder), len(shutdownTraces))
        return
    }

    for i, expected := range expectedOrder {
        if shutdownTraces[i].Module != expected {
            t.Errorf("Shutdown order position %d: expected %s, got %s",
                i, expected, shutdownTraces[i].Module)
        }
    }
}

func filterTracesByMethod(traces []CallTrace, method string) []CallTrace {
    var filtered []CallTrace
    for _, trace := range traces {
        if trace.Method == method {
            filtered = append(filtered, trace)
        }
    }
    return filtered
}
```text

### Logger Helpers

```go
// createTestLogger creates a logger that captures output for testing
func createTestLogger() (*log.Logger, *bytes.Buffer) {
    buf := &bytes.Buffer{}
    logger := log.New(buf, "[TestGoMeta] ", 0)
    return logger, buf
}

// captureLogOutput runs a function and captures its log output
func captureLogOutput(fn func(*Runtime)) string {
    logger, buf := createTestLogger()
    config := DefaultConfig()
    runtime := &Runtime{
        registry: NewRegistry(),
        context:  NewContext(config, logger),
    }

    fn(runtime)
    return buf.String()
}

// verifyLogContains checks that output contains all expected strings
func verifyLogContains(t *testing.T, output string, expected []string) {
    for _, exp := range expected {
        if !strings.Contains(output, exp) {
            t.Errorf("Log output missing expected string: %q", exp)
        }
    }
}
```text

---

## 5. Test File Organization Structure

```go
package core

import (
    "bytes"
    "errors"
    "fmt"
    "log"
    "os"
    "reflect"
    "runtime"
    "strings"
    "sync"
    "sync/atomic"
    "testing"
    "time"
)

// ============================================================================
// DEV-2025-10-29-002: Runtime Module Comprehensive Test Suite
//
// This test suite provides comprehensive coverage for the Runtime module,
// which orchestrates the lifecycle of all GoMeta framework modules.
// Target coverage: ≥85% (aiming for 100% to match Registry standard)
// ============================================================================

// ============================================================================
// Global Test State
// ============================================================================

var globalSequence int32
var (
    callTraces []CallTrace
    traceMutex sync.Mutex
)

// ============================================================================
// Mock Module Implementations
// ============================================================================

// [Mock implementations here - 200 lines]

// ============================================================================
// Helper Functions
// ============================================================================

// [Helper functions here - 150 lines]

// ============================================================================
// Constructor Tests (AC-01 to AC-03)
// ============================================================================

// [Constructor tests here - 100 lines]

// ============================================================================
// Registration Tests (AC-04 to AC-06)
// ============================================================================

// [Registration tests here - 100 lines]

// ============================================================================
// Initialization Tests (AC-07 to AC-11)
// ============================================================================

// [Init tests here - 150 lines]

// ============================================================================
// Execution Tests (AC-12 to AC-16)
// ============================================================================

// [Run tests here - 150 lines]

// ============================================================================
// Shutdown Tests (AC-17 to AC-21)
// ============================================================================

// [Shutdown tests here - 150 lines]

// ============================================================================
// Context Access Tests (AC-22)
// ============================================================================

// [Context tests here - 50 lines]

// ============================================================================
// Lifecycle Integration Tests (AC-23 to AC-26)
// ============================================================================

// [Integration tests here - 100 lines]

// ============================================================================
// Concurrency Tests (AC-27 to AC-28)
// ============================================================================

// [Concurrency tests here - 100 lines]

// ============================================================================
// Edge Case Tests (AC-29 to AC-30)
// ============================================================================

// [Edge case tests here - 100 lines]

// ============================================================================
// Benchmark Tests
// ============================================================================

// [Benchmarks here - 100 lines]

// ============================================================================
// Example Tests for Documentation
// ============================================================================

// [Example tests here - 50 lines]

// Total estimated: 1100-1200 lines (matching Registry scale)
```text

---

## 6. Implementation Readiness Checklist

### Prerequisites ✅

- [x] Runtime implementation exists (79 lines)
- [x] Registry tests provide patterns (912 lines)
- [x] Dependencies understood (Context, Module, Config)
- [x] All 20 architecture questions answered
- [x] Mock patterns defined
- [x] Helper functions specified

### Implementation Guidelines

1. **Start with test infrastructure** - Mocks and helpers first
2. **Follow Registry patterns** - Proven quality approach
3. **Test incrementally** - Run tests after each section
4. **Monitor coverage** - Use `go test -cover` frequently
5. **Run race detector** - `go test -race` on every test
6. **Document thoroughly** - Clear comments and examples

### Quality Targets

- Line Coverage: ≥85% (aim for 100%)
- Test Functions: 28+ implemented
- Benchmarks: 5-7 functions
- Race Conditions: 0 detected
- Execution Time: < 2 seconds
- Code Review Score: ≥9.0/10.0

### Risk Mitigations

1. **Logger Testing**: bytes.Buffer approach proven to work
2. **Order Verification**: Atomic counters ensure correctness
3. **Error Wrapping**: Use errors.Is() for verification
4. **Concurrency**: Focus on Context, not lifecycle methods
5. **Performance**: Lightweight mocks ensure fast tests

---

## 7. Technical Approach Summary

The Runtime test suite will follow the successful Registry test patterns while adapting to Runtime's specific requirements:

1. **Mock Architecture**: Hierarchical mock system with base + specialized variants
2. **Order Tracking**: Global atomic sequence counter with call traces
3. **Logger Testing**: Real logger with buffer capture, not mocked
4. **Error Handling**: Comprehensive error wrapping verification
5. **Concurrency**: Focus on Context thread-safety during execution
6. **Performance**: Benchmarks with 100-module scenarios

The implementation is straightforward given the clean Runtime design and excellent Registry precedent. The main complexity is in order verification (especially reverse shutdown order) and Context communication testing.

---

## 8. Subtasks for Implementation

### Subtask 1: Test Infrastructure Setup

**ID:** DEV-2025-10-29-002-A
**Title:** Create test infrastructure and mock modules
**Assigned to:** GO_BACKEND
**Estimated Effort:** 3 hours
**Files to Create:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/runtime_test.go`
**Technical Requirements:**

- Implement base mockModule and variants
- Create helper functions (10-12 helpers)
- Setup global state management
- Create logger capture utilities

### Subtask 2: Core Lifecycle Tests

**ID:** DEV-2025-10-29-002-B
**Title:** Implement constructor, registration, and lifecycle tests
**Assigned to:** GO_BACKEND
**Dependencies:** [DEV-2025-10-29-002-A]
**Estimated Effort:** 6 hours
**Technical Requirements:**

- 3 constructor tests (nil, default, custom config)
- 3 registration tests (success, duplicate, order)
- 5 init tests (success, error, empty, order, context)
- 5 run tests (success, error, empty, order, communication)
- 4 shutdown tests (success, reverse order, error, empty)

### Subtask 3: Advanced Tests

**ID:** DEV-2025-10-29-002-C
**Title:** Implement concurrency, integration, and edge case tests
**Assigned to:** GO_BACKEND
**Dependencies:** [DEV-2025-10-29-002-B]
**Estimated Effort:** 4 hours
**Technical Requirements:**

- 1 context consistency test
- 3 lifecycle integration tests
- 2 concurrency tests with race detection
- 2 edge case tests (single module, 100+ modules)
- Error wrapping verification

### Subtask 4: Benchmarks and Documentation

**ID:** DEV-2025-10-29-002-D
**Title:** Create benchmarks and example tests
**Assigned to:** GO_BACKEND
**Dependencies:** [DEV-2025-10-29-002-C]
**Estimated Effort:** 2 hours
**Technical Requirements:**

- 5 benchmark functions
- 1 comprehensive example test
- Section headers and documentation
- Performance baseline establishment

### Subtask 5: Quality Assurance

**ID:** DEV-2025-10-29-002-E
**Title:** Verify coverage, race conditions, and performance
**Assigned to:** GO_BACKEND
**Dependencies:** [DEV-2025-10-29-002-D]
**Estimated Effort:** 1 hour
**Technical Requirements:**

- Achieve ≥85% code coverage
- Zero race conditions with -race flag
- Test execution < 2 seconds
- Self-review against quality rubric

---

## 9. Risks and Mitigations

### Risk 1: Logger Output Format Changes

**Impact:** MEDIUM
**Mitigation:** Use Contains() checks rather than exact string matching

### Risk 2: Test Execution Speed

**Impact:** LOW
**Mitigation:** Lightweight mocks, no sleeps, parallel test execution where safe

### Risk 3: Concurrency Test Flakiness

**Impact:** MEDIUM
**Mitigation:** Use proper synchronization, avoid time-based assertions

---

## 10. Estimated Total Effort

**Total Development Time:** 16 hours (2 days)

- Infrastructure: 3 hours
- Core Tests: 6 hours
- Advanced Tests: 4 hours
- Benchmarks/Docs: 2 hours
- QA: 1 hour

**Code Review:** 2 hours
**Total Project Time:** 18 hours (2-3 days)

This matches the PM estimate and follows the Registry success pattern.

---

## Approval and Sign-off

**Technical Feasibility:** APPROVED
**Architecture Approach:** APPROVED
**Implementation Ready:** YES
**Blockers:** NONE

The Runtime test suite is ready for implementation. All architecture questions have been answered, patterns established, and the developer has clear guidance to achieve ≥85% coverage with high-quality tests matching the Registry standard.

**Next Step:** Hand off to GO_BACKEND developer for implementation.

---

**Document Status:** COMPLETE
**Review Date:** October 29, 2025
**Reviewer:** Software Architect
**Approval:** APPROVED FOR IMPLEMENTATION
