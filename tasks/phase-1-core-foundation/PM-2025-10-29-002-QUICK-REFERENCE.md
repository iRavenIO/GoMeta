---
title: PM 2025 10 29 002 QUICK REFERENCE
type: technical-reference
description: Comprehensive documentation for pm
audience:
- developers
- architects
- ai-systems
tags:
- pm
- '2025'
- '10'
- '29'
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - What We're Building
  - Key Numbers
  - Critical Test Requirements
  - Test Categories (28 Tests)
  - Benchmark Functions (5-7)
  - Mock Module Pattern
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for pm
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
  - What We're Building
  - Key Numbers
  - Critical Test Requirements
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Runtime Test Suite - Quick Reference Card

**Task**: PM-2025-10-29-002
**Priority**: P0 - CRITICAL
**Estimated**: 2-3 days
**Status**: Ready for Architecture Review

---

## What We're Building

Comprehensive test suite for `core/runtime.go` (79 lines, currently 0% coverage)

**Goal**: Achieve ≥85% coverage, zero race conditions, perfect 10.0/10.0 score

---

## Key Numbers

| Metric | Target | Current | Gap |
|--------|--------|---------|-----|
| Test Functions | 28+ | 0 | +28 |
| Benchmarks | 5-7 | 0 | +5 |
| Coverage | ≥85% | 0% | +85% |
| Race Conditions | 0 | Unknown | TBD |
| Code Review Score | 10.0/10.0 | N/A | N/A |
| Execution Time | < 2s | 0s | N/A |

---

## Critical Test Requirements

### 1. Module Lifecycle Order

- ✅ Init: Forward order (parser → generator → builder)
- ✅ Run: Forward order (parser → generator → builder)
- ✅ Shutdown: REVERSE order (builder → generator → parser)

### 2. Error Handling

- ✅ First error stops execution
- ✅ Error format: "failed to <action> module <name>: <error>"
- ✅ Error wrapping with %w (errors.Unwrap works)

### 3. Context Sharing

- ✅ Same Context instance throughout lifecycle
- ✅ Thread-safe Data access during module execution
- ✅ Config and Logger propagated correctly

### 4. Edge Cases

- ✅ Empty registry (no modules)
- ✅ Single module
- ✅ 100+ modules
- ✅ Repeated lifecycle execution
- ✅ Error recovery and retry

---

## Test Categories (28 Tests)

```text
Constructor Tests (3)
├── TestNewRuntimeWithNilConfig
├── TestNewRuntimeWithDefaultConfig
└── TestNewRuntimeWithCustomConfig

Registration Tests (3)
├── TestRuntimeRegister
├── TestRuntimeRegisterDuplicate
└── TestRuntimeRegisterPreservesOrder

Initialization Tests (5)
├── TestRuntimeInitSuccess
├── TestRuntimeInitErrorHandling
├── TestRuntimeInitEmpty
├── TestRuntimeInitOrderVerification
└── TestRuntimeInitContextSharing

Execution Tests (5)
├── TestRuntimeRunSuccess
├── TestRuntimeRunErrorHandling
├── TestRuntimeRunEmpty
├── TestRuntimeRunOrderVerification
└── TestRuntimeRunContextCommunication

Shutdown Tests (4)
├── TestRuntimeShutdownSuccess
├── TestRuntimeShutdownReverseOrder
├── TestRuntimeShutdownErrorHandling
└── TestRuntimeShutdownEmpty

Context Access Tests (1)
└── TestRuntimeContextConsistency

Lifecycle Integration Tests (3)
├── TestRuntimeFullLifecycle
├── TestRuntimeLifecycleRepeatable
└── TestRuntimeLifecycleErrorRecovery

Concurrency Tests (2)
├── TestRuntimeConcurrentAccess
└── TestRuntimeThreadSafety

Edge Case Tests (2)
├── TestRuntimeSingleModule
└── TestRuntimeLargeScale
```text

---

## Benchmark Functions (5-7)

1. `BenchmarkRuntimeRegister` - Module registration speed
2. `BenchmarkRuntimeInit` - Initialization of N modules
3. `BenchmarkRuntimeRun` - Execution of N modules
4. `BenchmarkRuntimeShutdown` - Shutdown of N modules
5. `BenchmarkRuntimeFullLifecycle` - Complete Init/Run/Shutdown cycle

**Performance Targets**:

- Register: < 500ns/op
- Init(100): < 5ms
- Run(100): < 5ms
- Shutdown(100): < 5ms
- Full lifecycle: < 15ms

---

## Mock Module Pattern

```go
type mockModule struct {
    mu        sync.Mutex
    name      string
    initCount int
    procCount int
    shutCount int
    initErr   error
    procErr   error
    shutErr   error
}

func newMockModule(name string) *mockModule
func newMockModuleWithErrors(name, initErr, procErr, shutErr) *mockModule

// Specialized mocks
type mockParser struct { *mockModule }
type mockGenerator struct { *mockModule }
type mockBuilder struct { *mockModule }
```text

---

## Helper Functions

```go
// Create runtime with N modules for testing
func createRuntimeWithModules(count int) (*Runtime, []*mockModule)

// Verify init was called in forward order
func verifyInitOrder(t, modules, callOrder)

// Verify shutdown in reverse order
func verifyShutdownOrder(t, modules, callOrder)

// Capture and verify log messages
func captureLogOutput(fn) string
```text

---

## Example Test Structure

```go
func TestRuntimeFullLifecycle(t *testing.T) {
    // Arrange
    runtime := NewRuntime(DefaultConfig())
    parser := newMockParser()
    generator := newMockGenerator()
    builder := newMockBuilder()

    runtime.Register(parser)
    runtime.Register(generator)
    runtime.Register(builder)

    // Act
    err := runtime.Init()
    if err != nil { t.Fatalf("Init failed: %v", err) }

    err = runtime.Run()
    if err != nil { t.Fatalf("Run failed: %v", err) }

    err = runtime.Shutdown()
    if err != nil { t.Fatalf("Shutdown failed: %v", err) }

    // Assert
    if parser.GetInitCount() != 1 {
        t.Errorf("Parser Init: got %d, want 1", parser.GetInitCount())
    }
    // ... more assertions
}
```text

---

## Critical Architecture Questions (Top 5)

1. **Q5**: How should we track module execution order?
   - Recommendation: Shared slice with timestamps/sequence numbers

2. **Q6**: Should we test Context.Data persistence across lifecycle phases?
   - Recommendation: Yes, at least 2 realistic data flow tests

3. **Q8**: What concurrency tests are needed?
   - Recommendation: Focus on Context thread-safety during Run

4. **Q11**: Should we verify error wrapping with errors.Unwrap()?
   - Recommendation: Yes, verify in at least 2 tests

5. **Q13**: Which operations need benchmarks?
   - Recommendation: All 5 lifecycle operations (Register, Init, Run, Shutdown, Full)

---

## Commands Reference

```bash
# Navigate to correct directory
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# Run all tests
go test ./core -v

# Run with coverage
go test ./core -cover -coverprofile=coverage.out
go tool cover -html=coverage.out

# Run with race detector (REQUIRED)
go test ./core -race

# Run benchmarks
go test ./core -bench=. -benchmem

# Run specific test
go test ./core -run TestRuntimeInit

# Full validation suite
go test ./core -v -race -cover -bench=.
```text

---

## Success Criteria Checklist

- [ ] 28+ test functions implemented
- [ ] All tests pass (`go test ./core`)
- [ ] ≥85% coverage (`go test -cover ./core`)
- [ ] Zero race conditions (`go test -race ./core`)
- [ ] 5-7 benchmarks with baselines
- [ ] Doc comments on all tests
- [ ] Section headers organize tests
- [ ] Code review score ≥9.0/10.0
- [ ] Test execution < 2 seconds
- [ ] Follows Registry test pattern

---

## Quality Rubric (10.0/10.0)

| Category | Weight | Points |
|----------|--------|--------|
| Test Coverage | 25% | 2.5 |
| Code Quality | 25% | 2.5 |
| Documentation | 20% | 2.0 |
| Error Handling | 20% | 2.0 |
| Performance | 10% | 1.0 |
| **TOTAL** | 100% | **10.0** |

**Pass**: ≥9.0/10.0
**Excellence**: 10.0/10.0 (like Registry tests)

---

## Timeline

**Day 1** (8h): Architecture review + Infrastructure + First 12 tests
**Day 2** (8h): Remaining 16 tests + Benchmarks + Docs + QA
**Day 3** (2h): Code review + Fixes + Merge

**Total**: 2-3 days to match Registry quality

---

## Impact

**Before**:

- P0 risk: HIGH
- Core coverage: 75.7%
- Phase 2: BLOCKED

**After**:

- P0 risk: ELIMINATED ✅
- Core coverage: ~80-85% ✅
- Phase 2: READY ✅

---

## Files

**Spec**: `/Users/kousha/Sites/Local/GoMeta/tasks/phase-1-core-foundation/PM-2025-10-29-002-RUNTIME-TEST-SUITE.md`

**Implementation**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/runtime_test.go`

**Pattern Reference**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/registry_test.go` (912 lines, 10.0/10.0)

**Code Under Test**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/runtime.go` (79 lines)

---

**Next Agent**: SOFTWARE ARCHITECT
**Next Step**: Answer 20 architecture questions, approve approach
**Estimated**: 2 hours
