---
title: "Claude Development Guide for GoMeta"
description: "Comprehensive guidance for Claude AI systems working with GoMeta codebase and development workflows"
type: "development-guide"
audience: ["claude-ai", "developers", "ai-systems"]
tags: ["development", "patterns", "workflows", "go", "architecture"]
version: "2.0"
last_updated: "2025-10-30"
---

# CLAUDE.md - Claude Development Guide for GoMeta

This document provides comprehensive guidance for Claude (and other AI systems) working with the GoMeta project. It covers development patterns, architectural decisions, common workflows, and communication preferences.

## Frontmatter Schema

This file uses YAML frontmatter to provide machine-readable metadata:

```yaml
title: Document title
description: What this document is about
type: Document type (e.g., development-guide, architecture, feature-spec)
audience: Who should read this (roles/personas)
tags: Topic tags for categorization
version: Document version
last_updated: ISO 8601 date
```

**Why frontmatter matters for AI:** It helps context-aware retrieval systems understand document purpose, scope, and target audience before reading content.

---

## Part 1: Project Context for Claude

### What GoMeta Is

GoMeta is a **modular, extensible code generation framework for Go**. It:

1. **Parses Go structs** with custom annotations
2. **Generates complete applications** (APIs, CLIs, dashboards, migrations)
3. **Uses pipeline architecture** (modules execute in dependency order)
4. **Emphasizes modularity** (new features = new modules)
5. **Targets production use** (91.4% test coverage, zero vulnerabilities)

### Repository Structure You'll Work With

**Two repositories, one combined workflow:**

1. **GoMeta** (Documentation & Tasks)
   - Location: `/Users/kousha/Sites/Local/GoMeta`
   - Branch: `master` (protected)
   - Content: docs, tasks, reports
   - Access: All documentation files here

2. **GoMeta-HTTP** (Implementation)
   - Location: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP`
   - Branch: `main` (protected, requires CI pass + approval)
   - Content: Go code, tests, CI/CD workflows
   - Access: All code and test files here

**Key difference for AI coordination:** When you see absolute paths like `/Users/kousha/Sites/Local/GoMeta/something.md`, that's documentation. When you see `GoMeta-HTTP/something.go`, that's code.

### Current Project Status

| Aspect | Status | Details |
|--------|--------|---------|
| Phase 1 Completion | 70% | 105/150 points completed |
| Test Coverage | 91.4% | Exceeds 80% target |
| Code Review | 10.0/10.0 | Perfect scores |
| Security | 0 vulnerabilities | Zero race conditions |
| Branch Protection | Active | 4 CI checks required |
| Last Session | Oct 29-30, 2025 | 4 features delivered |

---

## Part 2: Development Patterns

### Module Implementation Pattern

All modules follow this exact pattern:

```go
package mymodule

import (
    "fmt"
    "github.com/kousha/gometa/core"
)

// Module struct (no fields needed if stateless)
type MyModule struct{}

// Constructor
func New() *MyModule {
    return &MyModule{}
}

// Required: Name() returns unique module identifier
func (m *MyModule) Name() string {
    return "mymodule"
}

// Required: DependsOn() declares dependencies (auto-ordered)
func (m *MyModule) DependsOn() []string {
    return []string{"parser"}  // Runs after parser completes
}

// Required: Priority() returns execution priority (P0-P3)
func (m *MyModule) Priority() core.ModulePriority {
    return core.PriorityNormal  // PriorityP0 through PriorityP3
}

// Required: Init() for initialization (optional setup)
func (m *MyModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("Initializing mymodule")
    return nil
}

// Required: Process() main work happens here
func (m *MyModule) Process(ctx *core.Context) error {
    // Get data from context
    data, ok := ctx.Get("parser.output")
    if !ok {
        return fmt.Errorf("parser output not found in context")
    }

    // Process the data
    result := m.process(data)

    // Store result
    ctx.Set("mymodule.output", result)

    // Emit event for other modules
    ctx.EventBus.Publish("mymodule.complete", result)

    ctx.Logger.Info("mymodule processing complete", "output_size", len(result))
    return nil
}

// Required: Shutdown() for cleanup
func (m *MyModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("Shutting down mymodule")
    return nil
}

// Private helper (not part of interface)
func (m *MyModule) process(data interface{}) interface{} {
    // Implementation here
    return data
}
```

**Key points for Claude:**
1. Always implement all interface methods
2. Always use `ctx.Logger.Info()` not `fmt.Println()`
3. Always emit events for module completion
4. Dependencies are auto-ordered (don't worry about sequence)
5. Always check if context data exists before using it
6. Return descriptive errors: `fmt.Errorf("failed to X: %w", err)`

### Context Usage Pattern

```go
// Store data (thread-safe)
ctx.Set("key", value)

// Retrieve data
value, ok := ctx.Get("key")
if !ok {
    return fmt.Errorf("key not found")
}

// Subscribe to events
ctx.EventBus.Subscribe("event.name", func(data EventType) {
    ctx.Logger.Info("Event received", "data", data)
})

// Publish events
ctx.EventBus.Publish("module.complete", resultData)

// Use transactions for atomic updates
tx := ctx.BeginTransaction()
tx.Set("key1", val1)
tx.Set("key2", val2)
if err := validate(tx.Data); err != nil {
    tx.Rollback()
    return err
}
tx.Commit()  // Apply atomically
```

### Error Handling Pattern

```go
// For validation/configuration errors, return with context
if err != nil {
    return fmt.Errorf("failed to validate config: %w", err)
}

// For missing dependencies
data, ok := ctx.Get("expected_key")
if !ok {
    return fmt.Errorf("required data 'expected_key' not found in context")
}

// For module dependencies (declare in DependsOn() instead)
// Don't do: if parser not run { error }
// Do: DependsOn() { return []string{"parser"} }

// For circular dependencies, they're detected automatically
// by Registry - no need to handle manually
```

### Testing Pattern

```go
func TestMyModuleProcess(t *testing.T) {
    // Setup
    cfg := core.DefaultConfig()
    logger := core.NewLogger(cfg.Logging)
    ctx := core.NewContext(cfg, logger)

    // Create module
    module := New()

    // Test initialization
    if err := module.Init(ctx); err != nil {
        t.Fatalf("Init failed: %v", err)
    }

    // Setup test data
    ctx.Set("parser.output", testData)

    // Test processing
    if err := module.Process(ctx); err != nil {
        t.Fatalf("Process failed: %v", err)
    }

    // Verify output
    result, ok := ctx.Get("mymodule.output")
    if !ok {
        t.Fatal("expected output not stored in context")
    }

    // Validate result
    if !isValid(result) {
        t.Fatal("output validation failed")
    }

    // Test shutdown
    if err := module.Shutdown(ctx); err != nil {
        t.Fatalf("Shutdown failed: %v", err)
    }
}

// Table-driven test pattern
func TestMyModuleProcessVariants(t *testing.T) {
    tests := []struct {
        name      string
        input     interface{}
        expectErr bool
        validate  func(interface{}) bool
    }{
        {
            name:      "valid input",
            input:     validInput(),
            expectErr: false,
            validate:  isValid,
        },
        {
            name:      "invalid input",
            input:     invalidInput(),
            expectErr: true,
            validate:  isValid,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            cfg := core.DefaultConfig()
            logger := core.NewLogger(cfg.Logging)
            ctx := core.NewContext(cfg, logger)
            module := New()

            ctx.Set("input", tt.input)
            err := module.Process(ctx)

            if (err != nil) != tt.expectErr {
                t.Fatalf("got error %v, want %v", err, tt.expectErr)
            }

            if !tt.expectErr {
                result, _ := ctx.Get("mymodule.output")
                if !tt.validate(result) {
                    t.Fatal("validation failed")
                }
            }
        })
    }
}
```

**Coverage targets:** Aim for 90%+ line coverage. Current benchmark: 91.4% across core packages.

---

## Part 3: Architectural Decisions & Rationale

### Why Modules Declare Dependencies (Not Manual Ordering)

**Decision:** Modules use `DependsOn()` method to declare dependencies. Registry automatically orders them.

**Rationale:**
- Eliminates manual ordering errors
- DAG automatically detects circular dependencies
- Modules are decoupled from execution sequence
- New modules integrate automatically without registry changes

**Implementation:** `core/registry.go` uses Kahn's algorithm for topological sort

### Why Event Bus (Not Direct Imports)

**Decision:** Modules communicate via EventBus, not by importing each other

**Rationale:**
- Modules don't need to know about each other
- Decouples module implementations
- Allows same event to be consumed by multiple modules
- Easier to add new listeners without changing publishers

**Example:** Parser publishes `parser.complete` event. Any module can subscribe without importing parser.

### Why Transaction System (Not Direct Context Updates)

**Decision:** Multi-step updates use transactions with atomic commit/rollback

**Rationale:**
- Ensures consistency if validation fails
- Prevents partial updates
- Simplifies error recovery
- Clear semantics (commit or rollback, not both)

**Usage:** When updating multiple context keys that must succeed together

### Why DAG for Dependency Resolution (Not Simple Ordering)

**Decision:** Use directed acyclic graph instead of simple linear order

**Rationale:**
- Detects circular dependencies automatically
- Identifies parallel execution groups
- Validates self-references
- Produces deterministic, optimal ordering

**Alternative rejected:** Linear list of module names (too rigid, manual, error-prone)

### Why Priority Levels (Not Just Dependencies)

**Decision:** Four priority levels (P0-P3) break dependency ties

**Rationale:**
- Some modules are "critical" (P0) - must run ASAP
- Others are "low priority" (P3) - can run last
- When A and B have no dependencies, P0 runs before P3
- Matches real-world needs (some modules more important)

**Levels:**
- P0: Critical (core functionality)
- P1: High (important features)
- P2: Normal (regular modules)
- P3: Low (nice-to-have)

### Why Pipeline Stages (Not Just Sequential)

**Decision:** Organize modules into named stages with lifecycle hooks

**Rationale:**
- Better error isolation (failure in stage X doesn't affect stage Y)
- Per-stage metrics and monitoring
- Recovery strategies (retry this stage only)
- Clear separation of concerns

**Lifecycle:** `BeforeStage` → Modules Execute → `AfterStage` → `OnError`

---

## Part 4: Common Development Workflows

### Adding a New Module

**1. Create directory:**
```bash
mkdir -p GoMeta-HTTP/modules/yourmodule
```

**2. Implement Module interface:**
```go
// GoMeta-HTTP/modules/yourmodule/yourmodule.go
package yourmodule

import "github.com/kousha/gometa/core"

type YourModule struct{}

func New() *YourModule {
    return &YourModule{}
}

func (m *YourModule) Name() string { return "yourmodule" }
func (m *YourModule) DependsOn() []string { return []string{"parser"} }
func (m *YourModule) Priority() core.ModulePriority { return core.PriorityNormal }
func (m *YourModule) Init(ctx *core.Context) error { return nil }
func (m *YourModule) Process(ctx *core.Context) error { /* your code */ }
func (m *YourModule) Shutdown(ctx *core.Context) error { return nil }
```

**3. Write comprehensive tests:**
```go
// GoMeta-HTTP/modules/yourmodule/yourmodule_test.go
// Follow testing pattern from Part 2
```

**4. Register in main.go:**
```go
// GoMeta-HTTP/main.go
import "github.com/kousha/gometa/modules/yourmodule"

// In main():
runtime.Register(yourmodule.New())  // Auto-ordered after parser
```

**5. Document in MODULES.md:**
```markdown
## YourModule

Describes what your module does, dependencies, and usage.
```

**6. Create commit:**
```bash
git add modules/yourmodule
git commit -m "feat: add yourmodule with P2 priority"
```

### Debugging a Failing Module

**1. Enable debug logging:**
```bash
# Edit gometa.dev.yaml
logging:
  level: "debug"
```

**2. Run with verbose output:**
```bash
go test -v -run TestYourModule ./modules/yourmodule/
```

**3. Check context data:**
```go
// Add temporary logging
data, ok := ctx.Get("expected_key")
ctx.Logger.Debug("checking context", "found", ok, "data_type", fmt.Sprintf("%T", data))
```

**4. Verify dependencies:**
```go
// Confirm DependsOn() returns correct modules
module := New()
ctx.Logger.Info("module dependencies", "depends_on", module.DependsOn())
```

**5. Look for circular references:**
```bash
# Registry detects these automatically
# Check error message for cycle path
```

### Fixing Circular Dependencies

**Problem:** Module A → B → C → A

**Solution options:**

1. **Remove dependency edge:**
   ```go
   // Before: A.DependsOn() = []string{"B", "C"}
   // After:  A.DependsOn() = []string{"B"}  // Remove C if not needed
   ```

2. **Extract shared code:**
   ```go
   // Create new module D for shared functionality
   // A → D ← B ← C (now acyclic)
   ```

3. **Use event bus instead:**
   ```go
   // Instead of: A imports B, B imports A
   // Use: A publishes event, B subscribes
   ```

### Writing Configuration Validation

**Validation happens in two phases:**

1. **Struct validation (automatic):**
```go
// core/config.go - custom validators
type Config struct {
    Project ProjectConfig `validate:"required"`
    Paths   PathsConfig   `validate:"required"`
    Logging LoggingConfig `validate:"required"`
}

// go-playground/validator tags handle most validation
```

2. **Business rules (custom):**
```go
// core/validators.go
func ValidateConfig(cfg *Config) error {
    // Cross-field validation
    if cfg.Paths.Generated == cfg.Paths.Models {
        return fmt.Errorf("generated and models directories cannot be the same")
    }
    return nil
}
```

**For new validation rules:**
1. Add validator function to `core/validators.go`
2. Call from `LoadConfigWithDefaults()`
3. Return error with suggested fix
4. Document in `GoMeta-HTTP/VALIDATION.md`

### Running the Full Development Workflow

**1. Use agent methodology (see WORKFLOW_ORCHESTRATION.md):**
   - Product Manager: Create task with acceptance criteria
   - Architect: Design solution
   - Developer: Implement with TDD
   - Reviewer: Code review (10.0/10.0 target)
   - Tester: CI/CD validation
   - Documenter: Create docs

**2. Commit guidelines:**
```bash
# Feature commits
git commit -m "feat: add new module with full tests"

# Bug fixes
git commit -m "fix: resolve circular dependency in parser"

# Documentation
git commit -m "docs: add configuration validation guide"

# Tests
git commit -m "test: add coverage for edge cases"
```

**3. PR workflow:**
```bash
git push origin feature/your-feature
gh pr create --title "feat: your feature" --body "Description"
# Wait for: build-test, lint-vet, vulnerability-scan to pass
# Request review from @koushamad
# After approval: squash or rebase and merge
```

---

## Part 5: Go-Specific Patterns & Conventions

### Import Organization

```go
import (
    // Standard library (group 1)
    "fmt"
    "log"

    // External packages (group 2)
    "github.com/spf13/viper"

    // Internal packages (group 3)
    "github.com/kousha/gometa/core"
)
```

**Tool:** `goimports` will sort automatically. Use `go fmt ./...` before committing.

### Error Wrapping Convention

```go
// DO: Wrap errors with context
if err != nil {
    return fmt.Errorf("failed to parse model '%s': %w", filename, err)
}

// DON'T: Lose error information
if err != nil {
    return err  // Lost context about what failed
}

// DON'T: Return error string
if err != nil {
    return fmt.Errorf("parse failed")  // Lost original error
}
```

### Nil Checking Convention

```go
// For optional values retrieved from context
value, ok := ctx.Get("key")
if !ok {
    return fmt.Errorf("expected key not found")
}

// DON'T: Assume it exists
value, _ := ctx.Get("key")  // Ignores not-found error
```

### Variable Naming Convention

```go
// For modules
module := New()
parser := parser.New()

// For contexts
ctx := core.NewContext(cfg, logger)

// For errors
if err != nil {
    return err
}

// For results
result, ok := ctx.Get("key")

// For iterations
for _, module := range modules {
}
```

### Test Function Naming

```go
// Test a specific behavior
func TestModuleProcessWithValidInput(t *testing.T) {}

// Test error condition
func TestModuleProcessReturnsErrorWhenDependencyMissing(t *testing.T) {}

// Table-driven test
func TestModuleProcessVariants(t *testing.T) {}

// Benchmark
func BenchmarkModuleProcess(b *testing.B) {}
```

---

## Part 6: Common Pitfalls & How to Avoid Them

### Pitfall 1: Circular Dependency

**Problem:** Module A depends on B, B depends on A

**Sign:** Error during Registry.Validate(): "cycle detected"

**Fix:**
1. Review DependsOn() in both modules
2. Extract shared code to new module
3. Use event bus instead of direct dependency

**Prevention:** Think through dependency chain before coding

### Pitfall 2: Unused Context Data

**Problem:** You store data with `ctx.Set("key", data)` but never use it

**Sign:** No other module retrieves it, tests don't verify it

**Fix:**
1. Verify another module needs this data
2. Add test assertion: `result, ok := ctx.Get("key")`
3. Or use event bus instead

**Prevention:** For each `ctx.Set()`, plan which module will `ctx.Get()` it

### Pitfall 3: Lost Error Context

**Problem:** Return `err` directly instead of wrapping

**Sign:** Stack trace shows error but you don't know what operation failed

**Fix:**
```go
// Before (BAD)
if err != nil {
    return err
}

// After (GOOD)
if err != nil {
    return fmt.Errorf("failed to parse %s: %w", filename, err)
}
```

**Prevention:** Every error should answer: What failed? Why?

### Pitfall 4: Assuming Dependencies Are Initialized

**Problem:** Try to use data from dependency without checking DependsOn()

**Sign:** Runtime error: "key not found in context"

**Fix:**
1. Add dependency to DependsOn()
2. Add safety check: `if !ok` when getting data
3. Add test that verifies data exists after dependency runs

**Prevention:** DependsOn() is your contract with the runtime

### Pitfall 5: Non-Deterministic Tests

**Problem:** Test passes sometimes, fails sometimes (flaky test)

**Sign:** Random failures in CI but passes locally

**Cause:** Usually concurrent access without synchronization

**Fix:**
1. Run: `go test -race ./...` to detect race conditions
2. Use mutex to protect shared state
3. Avoid goroutines in tests unless testing concurrency

**Prevention:** Always run with `-race` flag locally

### Pitfall 6: Logging Instead of Returning Errors

**Problem:** You log an error but don't return it

**Sign:** Error silently ignored, operation appears successful

**Fix:**
```go
// Before (BAD)
if err != nil {
    ctx.Logger.Error("failed to parse", err)
    return nil  // Hides the error!
}

// After (GOOD)
if err != nil {
    ctx.Logger.Error("failed to parse", err)
    return fmt.Errorf("parse failed: %w", err)
}
```

**Prevention:** Errors should either be returned or panic, not just logged

### Pitfall 7: Mutating Shared Data

**Problem:** Two goroutines access same map/slice without synchronization

**Sign:** Race condition detected by `go test -race`

**Fix:**
1. Wrap in mutex: `sync.RWMutex`
2. Or use channels for communication
3. See `core/context.go` for example

**Prevention:** Think about concurrency from the start

---

## Part 7: Communication Preferences

### How to Ask Claude for Help

**Good format:**
```
I'm implementing [module name] and need help with [specific task].

I've tried [what you tried] but got [error/issue].

Here's what I understand so far: [your understanding]

What should I do next?
```

**With code references:**
```
Looking at core/registry.go line 45-50, I don't understand why
we use Kahn's algorithm instead of topological_sort().

The context is: [describe what this code does]

Should I [option A] or [option B]?
```

### How Claude Will Respond

**Format for explanations:**
1. **Context:** Why this matters
2. **Current state:** What's happening now
3. **Problem:** What's wrong
4. **Solution:** Step-by-step fix
5. **Prevention:** How to avoid this in future

**Format for code changes:**
1. **Change summary:** What's being changed and why
2. **Before/after:** Show the code comparison
3. **Test verification:** How to verify the fix works
4. **References:** Links to relevant documentation

**Format for architecture questions:**
1. **Principle:** Why this design was chosen
2. **Alternatives:** Other approaches considered
3. **Trade-offs:** Benefits and drawbacks
4. **Implementation:** How it works in practice

### Information Claude Needs

**For debugging help, provide:**
- Error message (full stack trace)
- Code snippet (relevant ~20 lines)
- What you expected to happen
- What actually happened
- Steps to reproduce

**For design help, provide:**
- What you're trying to build
- Constraints (dependencies, performance, etc.)
- Current architecture sketch
- Specific design question

**For implementation help, provide:**
- Module name and purpose
- DependsOn() modules (or empty if none)
- Expected input/output format
- Test cases you need to pass

---

## Part 8: Quick Reference

### All Required Module Methods

```go
Name() string                    // Unique identifier
DependsOn() []string             // Dependencies
Priority() ModulePriority        // P0-P3
Init(ctx *Context) error         // Initialize
Process(ctx *Context) error      // Main work
Shutdown(ctx *Context) error     // Cleanup
```

### Key Files & Their Purpose

| File | Purpose |
|------|---------|
| `core/module.go` | Module interface definition |
| `core/runtime.go` | Pipeline orchestration |
| `core/registry.go` | Dependency ordering (DAG) |
| `core/context.go` | Shared thread-safe state |
| `core/eventbus.go` | Pub/sub event system |
| `core/dag.go` | Circular dependency detection |
| `core/config.go` | Configuration loading |
| `core/logger.go` | Structured logging |
| `modules/parser/` | Example module implementation |

### Build & Test Commands

```bash
# All tests (required before commit)
go test ./...

# Tests with race detection
go test -race ./...

# Specific test
go test -run TestName ./package/

# With coverage
go test -coverprofile=coverage.out ./...

# Build binary
go build -o bin/gometa .

# Format code
go fmt ./...
```

### Commit Message Format

```
type: short description (lowercase, imperative)

Optional longer description explaining the why
and any important implementation details.

type: feat, fix, docs, test, refactor, chore
```

### Priority Levels

```go
core.PriorityP0      // Critical (runs first)
core.PriorityP1      // High
core.PriorityP2      // Normal (default)
core.PriorityP3      // Low (runs last)
```

---

## Part 9: Links to Related Documentation

### Architecture & Design
- `ARCHITECTURE.md` - Detailed system design
- `docs/PIPELINE_STAGES.md` - Stage lifecycle details
- `docs/MODULE_PRIORITY_SYSTEM.md` - Priority system explanation
- `docs/CIRCULAR_DEPENDENCY_DETECTION.md` - Cycle detection details

### Implementation
- `GoMeta-HTTP/LOGGING.md` - Logging system
- `GoMeta-HTTP/VALIDATION.md` - Configuration validation
- `MODEL_SPEC.md` - Model definition syntax
- `MODULES.md` - All modules specifications

### Workflows & Process
- `WORKFLOW_ORCHESTRATION.md` - Agent-based development
- `DUAL_REPO_GIT_WORKFLOW.md` - Git workflow details
- `USER_GUIDE_AGENT_WORKFLOW.md` - How to use agents

### Examples & Samples
- `examples/` - Working code examples
- `GoMeta-HTTP/modules/parser/` - Reference module
- `tasks/phase-1-core-foundation/` - Feature specifications

---

## Summary

This document is your guide for working with GoMeta as Claude (or any AI system). It covers:

1. **Project context** - What GoMeta is and how it's organized
2. **Development patterns** - How to write modules, tests, and configurations
3. **Architectural reasoning** - Why design decisions were made
4. **Common workflows** - How to add features, debug, validate
5. **Go conventions** - Language-specific patterns used here
6. **Pitfalls** - Common mistakes and how to avoid them
7. **Communication** - How to ask for help effectively

**Before starting any task, reference the relevant section above. Before making changes, verify they follow the patterns shown. Before committing, run `go test ./...` and check code review standards.**

---

**Document Version:** 2.0
**Last Updated:** October 30, 2025
**Target Audience:** Claude AI, developers, AI systems
**Generated by:** Claude Code AI Coordination System

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
