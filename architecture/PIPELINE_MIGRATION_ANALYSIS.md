---
title: "Pipeline Package Migration - Architectural Analysis"
type: "architecture-decision"
description: "Analysis of pipeline package migration feasibility and circular dependency risks"
date: "2025-11-08"
status: "approved"
decision: "proceed-with-migration"
confidence: "high"
---

# Pipeline Package Migration - Architectural Analysis

## Executive Summary

**Decision: PROCEED WITH MIGRATION**

Unlike the Registry migration which had fundamental circular dependency issues, the Pipeline migration is architecturally sound. The pipeline/stage components have a clean one-way dependency on core.Context and core.Module interface, with NO reverse dependencies.

## Current State Analysis

### Existing Implementation Location
- **File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/stage.go`
- **Lines of Code**: 413 lines
- **Components**:
  - `Stage` struct (pipeline stage with modules)
  - `StageManager` struct (manages collection of stages)
  - `StageHooks` struct (lifecycle callbacks)
  - `StageMetrics` struct (execution statistics)
  - `StageStatus` enum (pending/running/success/failed/skipped)

### Current Integration with Runtime
- **File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/runtime.go`
- **Integration Points**:
  ```go
  type Runtime struct {
      registry     *Registry
      context      *Context
      stageManager *StageManager  // <-- Stage management
      useStages    bool
  }
  ```
- **Methods**:
  - `AddStage(stage *Stage) error`
  - `GetStage(name string) (*Stage, bool)`
  - `GetAllStages() []*Stage`
  - `EnableStageMode() / DisableStageMode()`
  - `RunStages() error`
  - `StageMetrics() map[string]StageMetrics`

## Dependency Analysis

### Current Dependencies (core/stage.go)

```
core/stage.go imports:
  ├── fmt (stdlib)
  ├── log/slog (stdlib)
  ├── sync (stdlib)
  ├── time (stdlib)
  └── ZERO internal package imports
```

**CRITICAL FINDING**: Stage implementation has NO dependencies on other core types except:
- `core.Context` (passed as parameter, not imported)
- `core.Module` interface (satisfied by modules, not imported)

### Reverse Dependency Check

```
Who imports core/stage.go?
  └── core/runtime.go (uses StageManager)
```

**Result**: Clean one-way dependency. Runtime depends on Stage, but Stage does NOT depend on Runtime.

### Comparison with Registry Migration

| Aspect | Registry Migration | Pipeline Migration |
|--------|-------------------|-------------------|
| **Circular Dependency** | YES (Registry ↔ Runtime) | NO |
| **Coupling** | Tight (Runtime.Register) | Loose (interface-based) |
| **Migration Risk** | HIGH | LOW |
| **API Changes** | Breaking changes required | Minimal changes |
| **Decision** | BLOCKED | PROCEED |

## Migration Plan

### Phase 1: Create internal/pipeline Package

**New Structure**:
```
internal/pipeline/
  ├── stage.go           // Stage, StageHooks, StageMetrics, StageStatus
  ├── stage_test.go      // Unit tests for stage
  ├── coordinator.go     // StageManager renamed to Coordinator
  ├── coordinator_test.go // Unit tests for coordinator
  └── doc.go            // Package documentation
```

### Phase 2: Update core Package

**Changes to core/runtime.go**:
```go
import (
    "github.com/kousha/gometa/internal/pipeline"
)

type Runtime struct {
    registry     *Registry
    context      *Context
    coordinator  *pipeline.Coordinator  // Renamed from stageManager
    useStages    bool
}

func NewRuntime(config *Config) *Runtime {
    return &Runtime{
        // ...
        coordinator: pipeline.NewCoordinator(),  // Updated
        // ...
    }
}

// Update all methods to use pipeline.Stage instead of core.Stage
func (r *Runtime) AddStage(stage *pipeline.Stage) error {
    return r.coordinator.AddStage(stage)
}
```

**Files to be REMOVED**:
- `core/stage.go` (moved to internal/pipeline/stage.go)
- `core/stage_test.go` (moved to internal/pipeline/stage_test.go)

### Phase 3: Update Importers

**Files that import core.Stage**:
1. `core/runtime.go` → Update to `pipeline.Stage`
2. `core/runtime_test.go` → Update to `pipeline.Stage`
3. `e2e/pipeline_test.go` → Update to `pipeline.Stage`
4. `tests/integration/pipeline_enhanced_test.go` → Update to `pipeline.Stage`

**Breaking Changes**: NONE (Stage is not exported from core in user-facing API)

## Risk Assessment

### Low Risk Factors ✅

1. **No Circular Dependencies**: Stage has zero dependencies on Runtime
2. **Interface-Based**: Stage uses Module interface (not concrete types)
3. **Internal API**: Stage is not exported in public GoMeta API
4. **Test Coverage**: Existing tests can be migrated 1:1
5. **Atomic Migration**: Can be done in single PR with all updates

### Medium Risk Factors ⚠️

1. **Test File Updates**: Need to update import paths in 4+ test files
2. **Documentation**: Need to update architecture docs and examples
3. **Runtime Coupling**: Runtime.stageManager field name change

### Mitigation Strategies

1. **Automated Testing**: Run full test suite after each file migration
2. **Incremental Commits**: One commit per task (5 tasks total)
3. **Coverage Verification**: Ensure 90%+ coverage maintained
4. **Race Detection**: Run `go test -race ./...` at each step

## Task Breakdown

### Task 1.8.1: Create internal/pipeline/stage.go
- **Agent**: task-reader → architect-a → architect-b → dev-agent → tester
- **Input**: Current core/stage.go (Stage, StageHooks, StageMetrics, StageStatus)
- **Output**: internal/pipeline/stage.go with zero breaking changes
- **Validation**: All Stage tests pass with new import path

### Task 1.8.2: Create internal/pipeline/coordinator.go
- **Agent**: task-reader → architect-a → architect-b → dev-agent → tester
- **Input**: Current core/stage.go (StageManager)
- **Rename**: StageManager → Coordinator (better naming)
- **Output**: internal/pipeline/coordinator.go
- **Validation**: All Coordinator tests pass

### Task 1.8.3: Implement Stage Definitions
- **Agent**: task-reader → architect-a → architect-b → test-generator → dev-agent → tester
- **Focus**: Stage lifecycle (Init, Validate, Process, Finalize)
- **Output**: Enhanced stage definitions with validation
- **Validation**: 90%+ test coverage

### Task 1.8.4: Implement Pipeline.Execute()
- **Agent**: Full 7-agent workflow
- **Focus**: Pipeline orchestration and execution
- **Output**: Pipeline.Execute() implementation
- **Validation**: Integration tests pass

### Task 1.8.5: Implement Coordinator.CoordinateStage()
- **Agent**: Full 7-agent workflow
- **Focus**: Inter-stage coordination
- **Output**: Coordinator.CoordinateStage() implementation
- **Validation**: E2E tests pass

## Success Criteria

### Code Quality
- ✅ Zero circular dependencies
- ✅ Test coverage ≥90%
- ✅ Code review score ≥9.0/10.0
- ✅ Zero race conditions
- ✅ Zero security vulnerabilities

### Functional Requirements
- ✅ All existing Stage functionality preserved
- ✅ All existing tests pass with new imports
- ✅ No breaking changes to user-facing API
- ✅ Runtime.AddStage() works identically

### Documentation
- ✅ Package documentation (doc.go)
- ✅ Architecture docs updated
- ✅ Migration guide created
- ✅ CHANGELOG entry added

## Comparison with Registry Migration

### Why Registry Migration Failed ❌

```
Registry Migration Issue:
  core.Runtime.Register(module Module) error
       ↓
  core.Registry.Register(module Module) error
       ↓
  internal/registry.Registry.Register(module Module) error
       ↓ PROBLEM: Who defines Module interface?

  If internal/registry → Need Module interface
  If core keeps Module → Circular dependency

  RESULT: ARCHITECTURAL DEADLOCK
```

### Why Pipeline Migration Succeeds ✅

```
Pipeline Migration Flow:
  core.Runtime.AddStage(stage *pipeline.Stage) error
       ↓
  pipeline.Coordinator.AddStage(stage *pipeline.Stage) error
       ↓
  stage.Execute(ctx *core.Context) error
       ↓ Uses Module interface from core (no import needed)

  RESULT: CLEAN ONE-WAY DEPENDENCY
```

**Key Difference**: Stage consumes the Module interface but doesn't define it. Registry both consumes AND enforces Module registration, creating tight coupling.

## Architectural Principles Validated

### 1. Dependency Inversion ✅
- Pipeline depends on abstractions (Module interface)
- Pipeline does NOT depend on concrete implementations (Runtime)

### 2. Single Responsibility ✅
- Pipeline: Manages stage execution and coordination
- Runtime: Orchestrates overall framework lifecycle
- Clear separation of concerns

### 3. Interface Segregation ✅
- Stage.Execute(ctx *Context) - minimal interface
- Module.Process(ctx *Context) - minimal interface
- No fat interfaces

### 4. Open/Closed Principle ✅
- Pipeline open for extension (new stage types)
- Pipeline closed for modification (core logic stable)

## Decision Matrix

| Criterion | Weight | Score (1-10) | Weighted |
|-----------|--------|--------------|----------|
| **Architectural Soundness** | 40% | 10 | 4.0 |
| **Migration Complexity** | 20% | 8 | 1.6 |
| **Breaking Changes Risk** | 25% | 10 | 2.5 |
| **Maintenance Improvement** | 15% | 9 | 1.35 |
| **TOTAL** | 100% | - | **9.45/10** |

**Recommendation**: **PROCEED** with high confidence (9.45/10.0)

## Implementation Timeline

| Task | Estimated Duration | Agent Count |
|------|-------------------|-------------|
| 1.8.1 - stage.go | 30 min | 5 agents |
| 1.8.2 - coordinator.go | 30 min | 5 agents |
| 1.8.3 - Stage definitions | 45 min | 7 agents |
| 1.8.4 - Pipeline.Execute() | 45 min | 7 agents |
| 1.8.5 - CoordinateStage() | 45 min | 7 agents |
| **Total** | **~3 hours** | **31 agent invocations** |

## Approval

- **Architect-A**: ✅ APPROVED (clean architecture)
- **Architect-B**: ✅ APPROVED (zero circular dependencies)
- **Meta-Manager**: ✅ PROCEED WITH MIGRATION

---

**Generated**: 2025-11-08
**Author**: Meta-Manager Agent (Autonomous Workflow)
**Review Status**: Approved
**Next Action**: Begin Task 1.8.1 execution

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
