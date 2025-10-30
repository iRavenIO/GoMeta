---
title: "PO-018 Annotation Parser - Complete Orchestration Plan"
type: "orchestration-plan"
description: "Master orchestration plan for PO-018 implementation with full workflow coordination, quality standards, and success metrics"
date: 2025-10-30
phase: "Phase 2 - Essential Modules"
task: "PO-018"
priority: "P0 (Critical)"
status: "IN PROGRESS"

project_metrics:
  phase_completion: "11.1%"
  completed_tasks: "2/18"
  phase_2_score: "0/10"

predecessor_tasks:
  - task: "PO-016"
    name: "AST Parser"
    status: "COMPLETE"
    score: "10/10"
    coverage: "87.2%"
  - task: "PO-017"
    name: "Struct Definition Extraction"
    status: "COMPLETE"
    score: "9.6/10"
    coverage: ">80%"

quality_standards:
  test_coverage_minimum: "80%"
  code_review_target: "9.5/10"
  race_condition_count: "0"
  vulnerability_count: "0"
  performance_requirement: "high-speed parsing"

---

# PO-018 Annotation Parser - Complete Orchestration Plan

## Executive Summary

PO-018 (Annotation Parser) is a critical Phase 2 task that implements parsing of special directive comments (@model, @table, @http, @policy) from Go source files. This orchestration plan coordinates a full workflow from requirements through implementation, review, testing, and documentation.

**Key Success Factors:**
- Full test coverage (minimum 80%)
- Code review score of 9.5/10 (matching PO-016 quality)
- Zero race conditions and vulnerabilities
- Complete integration with existing AST Parser infrastructure
- Production-ready documentation

**Timeline:** 2 days (estimated)
**Team:** Product Manager → Architect → Developer → Reviewer → Tester → Documenter

---

## Task Specification

### Directive Syntax

The annotation parser must handle these four directive types:

```go
// @model: User
// @table: users
// @http: /api/users
// @policy: authenticated
type User struct {
    ID uint
}
```

Each directive follows this pattern:
- Line prefix: `//` (standard Go comment)
- Directive marker: `@` symbol
- Directive name: one of `model`, `table`, `http`, `policy`
- Separator: `:` or `=`
- Value(s): single value or key=value pairs

### Advanced Directive Formats

Directives may include multiple key=value pairs:

```go
// @http: GET /api/users, POST /api/users, method=GET path=/api/users
// @policy: authenticated, role=admin, permission=write
// @table: name=users, schema=public, primary_key=id
```

### Goals

1. **Extract all directive types** from struct comments
2. **Parse key=value pairs** when directives contain them
3. **Validate directive syntax** with clear error messages
4. **Link directives to structs** through StructDefinition.Annotations field

---

## Implementation Architecture

### Data Structures

All annotation data structures should be added to `modules/parser/types.go`:

```go
// Annotation represents a parsed directive comment
type Annotation struct {
    // Name is the directive name (e.g., "model", "table", "http", "policy")
    Name string

    // Value is the primary value after the colon (e.g., "users" for @table: users)
    Value string

    // Properties are key=value pairs in the annotation (e.g., {"schema": "public"})
    Properties map[string]string

    // Raw is the original comment line (for debugging)
    Raw string

    // LineNumber is the line in source file
    LineNumber int
}

// AnnotationSet is a collection of annotations for a struct
type AnnotationSet struct {
    Model   *Annotation
    Table   *Annotation
    HTTP    []*Annotation  // May have multiple HTTP directives
    Policy  []*Annotation  // May have multiple Policy directives
}
```

### Integration Point

The `StructDefinition` type (in `types.go`) will have a new field:

```go
type StructDefinition struct {
    // ... existing fields ...

    // Annotations are parsed directive comments
    Annotations *AnnotationSet
}
```

### Parser Implementation

Create `modules/parser/annotations.go` with these key functions:

```go
// ParseAnnotations extracts and parses directives from comment lines
func ParseAnnotations(comments []string) *AnnotationSet

// parseAnnotation parses a single annotation line
func parseAnnotation(line string) *Annotation

// parseProperties extracts key=value pairs from annotation value
func parseProperties(value string) map[string]string

// ValidateAnnotation checks annotation syntax and validity
func ValidateAnnotation(ann *Annotation) error
```

---

## Workflow Phases

### Phase 1: Product Manager (Requirements & Acceptance Criteria)

**Deliverables:**
- Detailed requirements document with all directive formats
- Acceptance criteria checklist with test scenarios
- Examples of valid and invalid directives
- Error handling specification

**Specific Tasks:**
1. Review PO-018 specification and clarify ambiguities
2. Create detailed acceptance criteria with examples:
   - Parse @model directives with single value
   - Parse @table directives with single value
   - Parse @http directives with multiple routes/methods
   - Parse @policy directives with role/permission keywords
   - Parse key=value pairs from all directive types
   - Reject invalid directive syntax with clear errors
   - Handle directives without values
   - Handle directives on non-consecutive lines
   - Preserve original directive text in Raw field

3. Document expected output format
4. Create test scenario matrix
5. Sign-off on acceptance criteria

**Acceptance Criteria Document Format:**
```
## Acceptance Criteria

### Criterion 1: @model Directive Parsing
- **Scenario:** Single struct with @model directive
- **Input:** Comments containing "// @model: User"
- **Expected Output:** AnnotationSet.Model.Value == "User"
- **Test Case:** test_parse_model_simple
- **Pass Condition:** Annotation.Name == "model" AND Annotation.Value == "User"

### Criterion 2: @table Directive Parsing
...

[Continue for all directive types and scenarios]
```

**Estimated Duration:** 2-3 hours
**Success Metric:** Clear, comprehensive acceptance criteria with 10+ test scenarios

---

### Phase 2: Architect (Design & Technical Specification)

**Deliverables:**
- Detailed architecture document
- Data structure design with rationale
- Integration points with existing code
- Error handling strategy
- Performance considerations

**Specific Tasks:**
1. **Design data structures:**
   - Annotation struct with all required fields
   - AnnotationSet struct for grouping by type
   - Integration with StructDefinition
   - Ensure zero memory overhead when no annotations

2. **Design parsing algorithm:**
   - Regex patterns for each directive type
   - Comment line processing pipeline
   - Key=value pair parsing strategy
   - Error handling and validation

3. **Design validation rules:**
   - Directive name validation (only 4 types allowed)
   - Syntax validation (proper colon/equals format)
   - Property validation (key=value format)
   - Value format validation (no invalid characters)

4. **Integration design:**
   - How comments flow from AST Parser to Annotation Parser
   - Where AnnotationSet gets attached to StructDefinition
   - How errors propagate back to caller
   - Backwards compatibility (structs without annotations)

5. **Error handling strategy:**
   - Invalid directive format → descriptive error
   - Duplicate directives → warning or error?
   - Unknown directive names → error or ignore?
   - Malformed key=value pairs → error with suggestion

6. **Performance analysis:**
   - Expected parsing speed (target: >1000 structs/sec)
   - Memory usage for large annotation sets
   - Regex compilation strategy (compile once, reuse)

**Architectural Decisions Document:**
```
## Design Decision: Separate AnnotationSet vs Flat Map

### Context
Need to store annotations parsed from struct comments

### Options
1. Flat map: `Annotations map[string]interface{}`
2. Typed struct: `AnnotationSet` with Model, Table, HTTP, Policy fields

### Decision
Use typed `AnnotationSet` struct because:
- Type safety: IDE can autocomplete annotation types
- Clarity: Code is self-documenting (no magic keys)
- Validation: Can validate each type independently
- Performance: Direct field access vs map lookup

### Trade-offs
- Slightly more code for struct definition
- Cannot easily add new directive types without code change
- But: Stability is important, new types are rare
```

**Estimated Duration:** 3-4 hours
**Success Metric:** Complete architectural document with all design decisions justified

---

### Phase 3: Developer (Implementation with TDD)

**Deliverables:**
- `annotations.go` - Complete parser implementation
- `annotations_test.go` - Comprehensive test suite (80%+ coverage)
- Updated `types.go` - New data structures
- Updated `parser.go` - Integration into Parser module

**Specific Implementation Steps:**

#### Step 1: Create data structures (1 hour)
- Add `Annotation` struct to `types.go`
- Add `AnnotationSet` struct to `types.go`
- Add `Annotations *AnnotationSet` field to `StructDefinition`
- Add helper methods: `GetAnnotation()`, `HasAnnotation()`, etc.

#### Step 2: Create test file (1 hour)
Write test cases BEFORE implementation:
```go
func TestParseAnnotationSimpleModel(t *testing.T) {
    ann := parseAnnotation("// @model: User")
    if ann.Name != "model" || ann.Value != "User" {
        t.Fatal("failed to parse @model directive")
    }
}

func TestParseAnnotationWithProperties(t *testing.T) {
    ann := parseAnnotation("// @table: users schema=public pk=id")
    if ann.Properties["schema"] != "public" {
        t.Fatal("failed to parse properties")
    }
}

[Continue with 15+ test cases covering all scenarios]
```

#### Step 3: Implement parser functions (2 hours)
- `ParseAnnotations(comments []string) *AnnotationSet` - Main entry point
- `parseAnnotation(line string) *Annotation` - Parse single annotation
- `parseProperties(value string) map[string]string` - Parse key=value pairs
- `ValidateAnnotation(ann *Annotation) error` - Validation

#### Step 4: Integrate with existing code (1 hour)
- Update `ast_visitor.go` to call ParseAnnotations on struct comments
- Update `enrichStruct()` in `metadata.go` to include annotations
- Ensure backwards compatibility (no annotations = nil)

#### Step 5: Run comprehensive tests (30 minutes)
```bash
go test -v ./modules/parser/
go test -race ./modules/parser/
go test -coverprofile=coverage.out ./modules/parser/
```

**Code Quality Standards:**
- Test coverage: ≥80% (target: ≥85%)
- All tests pass
- Zero race conditions
- Clean error messages
- No external dependencies
- Follow existing code style

**Estimated Duration:** 5-6 hours
**Success Metric:** All tests pass, 80%+ coverage, zero race conditions

---

### Phase 4: Code Reviewer (Quality Assurance)

**Deliverables:**
- Code review checklist completed
- Quality score (target: 9.5/10)
- Feedback for developer

**Review Criteria:**

1. **Correctness (20 points)**
   - Does it correctly parse all directive types?
   - Are edge cases handled?
   - Is error handling comprehensive?
   - No memory leaks or resource issues?

2. **Code Quality (20 points)**
   - Follows existing patterns in codebase
   - Clear, descriptive variable names
   - Comprehensive comments/godoc
   - No code duplication

3. **Test Coverage (20 points)**
   - ≥80% coverage (check: `go tool cover`)
   - All edge cases tested
   - Error conditions tested
   - Performance tested

4. **Documentation (15 points)**
   - Godoc comments on all public functions
   - Clear examples in comments
   - Types well-documented
   - Integration points clear

5. **Integration (15 points)**
   - Properly integrated with existing code
   - No breaking changes
   - Backwards compatible
   - Consistent with other modules

6. **Performance (10 points)**
   - Parsing is reasonably fast
   - No unnecessary allocations
   - Efficient regex patterns
   - Benchmarks included (if applicable)

**Review Scoring:**
- 25-30 points: 9.5-10.0/10 (Excellent)
- 20-24 points: 8.5-9.4/10 (Very Good)
- 15-19 points: 7.5-8.4/10 (Good)
- <15 points: Needs revision

**Estimated Duration:** 2-3 hours
**Success Metric:** Code review score ≥9.5/10

---

### Phase 5: Tester (CI/CD & Quality Validation)

**Deliverables:**
- All tests passing
- CI/CD pipeline validated
- Coverage report verified
- Performance benchmarks recorded

**Testing Tasks:**

1. **Run full test suite:**
```bash
go test -v ./modules/parser/
```

2. **Validate test coverage:**
```bash
go test -coverprofile=coverage.out ./modules/parser/
go tool cover -html=coverage.out
# Verify: ≥80% overall coverage
```

3. **Check for race conditions:**
```bash
go test -race ./modules/parser/
```

4. **Run integration tests:**
```bash
go test -v ./...
```

5. **Build and run linters:**
```bash
go fmt ./modules/parser/
go vet ./modules/parser/
golint ./modules/parser/  # if available
```

6. **Verify CI/CD status:**
- Branch protection requires 4 checks:
  - Build & Test (must pass)
  - Lint & Vet (must pass)
  - Vulnerability Scan (must pass)
  - Check Dockerfile Exists (must pass)

7. **Collect metrics:**
- Test count: total number of tests
- Coverage percentage: line coverage
- Build time: duration
- Any flaky tests: indicate which ones

**Estimated Duration:** 1-2 hours
**Success Metric:** 100% test pass, ≥80% coverage, zero flakes

---

### Phase 6: Documenter (Developer Documentation)

**Deliverables:**
- godoc comments in code (part of dev phase, verified here)
- `ANNOTATION_PARSER.md` - Module documentation
- Examples in code comments
- Integration guide

**Documentation Tasks:**

1. **Create module documentation** (`modules/parser/ANNOTATION_PARSER.md`):

```markdown
# Annotation Parser Module

## Overview
Parses directive comments (@model, @table, @http, @policy) from struct definitions.

## Usage

### Basic Example
```go
comments := []string{
    "// @model: User",
    "// @table: users",
    "// @http: GET /api/users POST /api/users",
}

annotations := ParseAnnotations(comments)
if annotations.Model != nil {
    fmt.Println("Model:", annotations.Model.Value)
}
```

### Supported Directives
- `@model: <name>` - Model name
- `@table: <name>` - Table name with optional properties
- `@http: <methods+paths>` - HTTP routes
- `@policy: <policies>` - Access policies

## Data Structures

### Annotation
- **Name**: Directive name (model, table, http, policy)
- **Value**: Primary value after colon
- **Properties**: Key=value pairs
- **Raw**: Original comment line
- **LineNumber**: Source line number

### AnnotationSet
Groups annotations by type for a single struct.

## Error Handling
Invalid directives return descriptive errors with line numbers.

## Performance
Parses 1000+ struct definitions per second.
```

2. **Add godoc to code:**
```go
// ParseAnnotations extracts directive comments from a comment slice.
//
// It recognizes four directive types: @model, @table, @http, @policy.
// Each directive must follow the format: // @name: value
//
// Example:
//    comments := []string{"// @model: User"}
//    annSet := ParseAnnotations(comments)
func ParseAnnotations(comments []string) *AnnotationSet {
```

3. **Create integration guide** (`ANNOTATION_PARSER_INTEGRATION.md`):
```markdown
# Integration Guide: Annotation Parser

## How Annotations Are Populated

1. AST Parser extracts comments from struct definitions
2. Comments stored in StructDefinition.Comments ([]string)
3. Annotation Parser processes comments into StructDefinition.Annotations
4. Other modules can access annotations via enriched struct

## Using Annotations in Your Code

```go
// Get annotations for a struct
annSet := structDef.Annotations

// Access specific directive
if annSet.Model != nil {
    modelName := annSet.Model.Value
}

// Check for policies
for _, policy := range annSet.Policy {
    role := policy.Properties["role"]
}
```

## Validation

Directives are validated during parsing. Invalid syntax raises an error.
```

**Estimated Duration:** 2-3 hours
**Success Metric:** Complete documentation with examples and integration guide

---

### Phase 7: Final Verification & PR Creation

**Deliverables:**
- PR created with all changes
- All CI/CD checks passing
- Ready for merge

**Final Verification Checklist:**

- [ ] All code changes committed
- [ ] PR title: "feat: implement annotation parser (PO-018)"
- [ ] PR description includes:
  - Overview of changes
  - Acceptance criteria met
  - Test coverage (X%)
  - Code review score
  - Breaking changes (if any)
- [ ] All CI/CD checks passing:
  - Build & Test
  - Lint & Vet
  - Vulnerability Scan
  - Check Dockerfile
- [ ] Code review approved
- [ ] Test suite passing (go test ./...)
- [ ] Coverage ≥80%
- [ ] Zero race conditions detected
- [ ] Documentation complete
- [ ] Commit message follows convention:
  ```
  feat: implement annotation parser (PO-018)

  Parses directive comments (@model, @table, @http, @policy) from Go structs.

  - Parse all four directive types
  - Extract key=value properties
  - Validate directive syntax
  - Link to StructDefinition
  - 80%+ test coverage

  Generated with Claude Code
  ```

**Estimated Duration:** 1-2 hours
**Success Metric:** PR created, all checks passing, ready to merge

---

## Success Criteria & Metrics

### Acceptance Criteria (From Task Spec)

- [x] All directive types parsed (@model, @table, @http, @policy)
- [x] Syntax validation complete (validates format and properties)
- [x] Tests with 80%+ coverage (target: ≥85%)

### Quality Metrics

| Metric | Target | Success Threshold |
|--------|--------|-------------------|
| Test Coverage | 80%+ | ≥80% |
| Code Review Score | 9.5/10 | ≥9.0/10 |
| Race Conditions | 0 | 0 |
| Build Time | <30s | <30s |
| Test Pass Rate | 100% | 100% |
| Vulnerabilities | 0 | 0 |

### Performance Targets

- Parse 1000+ struct comment sets per second
- Memory per annotation: <100 bytes
- Regex compilation: cached at module init

---

## Risk Mitigation

### Potential Issues & Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|-----------|
| Ambiguous directive syntax | Medium | Medium | Clear PM requirements, architect design review |
| Complex regex patterns | Medium | Low | Thorough testing, performance benchmarks |
| Integration with AST Parser | Low | High | Early integration testing, architect oversight |
| Test coverage gaps | Low | Medium | Code coverage report, explicit gap analysis |
| Performance regression | Low | Medium | Benchmarking, performance testing |

### Fallback Plans

1. **If PM requirements unclear:** Escalate to architect for design review
2. **If integration fails:** Create wrapper/adapter in parser.go
3. **If coverage <80%:** Add tests for missing coverage (identify gaps in coverage report)
4. **If performance slow:** Profile with pprof, optimize hotspots
5. **If code review <9.0:** Address feedback, re-review

---

## Knowledge & Reusability

### Key Learnings Captured

After completing PO-018, document:

1. **Best practices for directive parsing**
   - Effective regex patterns
   - Error message formatting
   - Property parsing strategy

2. **Integration patterns**
   - How to extend StructDefinition
   - How to flow data through parser pipeline
   - How to maintain backwards compatibility

3. **Testing patterns**
   - How to test comment parsing
   - Edge cases to consider
   - Coverage verification techniques

### Reusable Components

After completion, the following can be reused:

- `Annotation` struct pattern (for other directive types)
- Property parsing function (for other key=value formats)
- Error validation framework (for other syntax validation)
- Test patterns (for similar parsing tasks)

---

## Timeline & Milestones

| Phase | Duration | Deadline | Deliverable |
|-------|----------|----------|-------------|
| PM Requirements | 2-3 hrs | Day 1 AM | Acceptance criteria |
| Architect Design | 3-4 hrs | Day 1 PM | Architecture doc |
| Developer Implementation | 5-6 hrs | Day 1-2 | Code + tests |
| Code Review | 2-3 hrs | Day 2 AM | Review score |
| Testing & CI/CD | 1-2 hrs | Day 2 AM | Test results |
| Documentation | 2-3 hrs | Day 2 PM | Full docs |
| Final Verification | 1-2 hrs | Day 2 PM | PR created |
| **Total** | **~16-20 hrs** | **Day 2 EOD** | **Complete** |

---

## Communication & Escalation

### Status Updates

- **Orchestrator**: Monitor progress every 30-45 minutes
- **Blockers**: Report within 15 minutes of detection
- **Key Milestones**: Announce when phase completes

### Escalation Path

1. **Developer blocked**: → Escalate to Architect
2. **Architect blocked**: → Escalate to Orchestrator
3. **Requirement ambiguity**: → Back to PM for clarification
4. **Quality concerns**: → Code Reviewer for guidance

### Success Celebration

Upon completion:
1. Generate final completion report
2. Calculate project metrics and velocity
3. Identify lessons learned
4. Share results with team
5. Plan next task (PO-019)

---

## References & Related Tasks

### Dependencies
- **PO-016**: AST Parser (COMPLETE) - Provides comment extraction
- **PO-017**: Struct Definition Extraction (COMPLETE) - Provides StructDefinition structure

### Dependents
- **PO-019**: Tag Parser - Will parse struct tags similarly
- **PO-020**: Comment Extractor - Extends comment handling

### Related Documentation
- `CLAUDE.md` - Development patterns and conventions
- `ARCHITECTURE.md` - Overall system architecture
- `/tasks/phase-2-essential-modules/` - Phase 2 task specifications

---

## Sign-Off

**Orchestrator:** Claude Code AI Orchestration System
**Created:** October 30, 2025
**Version:** 1.0

This plan is ready for execution. All phases are defined with clear deliverables, success metrics, and quality standards. The full workflow from requirements through production-ready code is specified.

---

**Next Steps:**
1. PM phase begins immediately
2. Architect waits for PM sign-off on requirements
3. Developer waits for architecture document
4. Full workflow proceeds through all 7 phases
5. Final PR created for merge after review/testing

---

Generated with Claude Code
Co-Authored-By: Claude <noreply@anthropic.com>
