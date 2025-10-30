---
title: "PO-018 Annotation Parser - Developer Quick Start Guide"
type: "quick-reference"
description: "Quick reference for developers implementing PO-018 annotation parser"
date: 2025-10-30
---

# PO-018 Annotation Parser - Developer Quick Start Guide

**Task**: Parse @model, @table, @http, @policy directives from struct comments
**Effort**: 5-6 hours
**Status**: READY FOR IMPLEMENTATION

---

## What You're Building

Parse special directive comments from Go structs:

```go
// @model: User
// @table: users schema=public
// @http: GET /api/users POST /api/users/:id
// @policy: authenticated role=admin
type User struct {
    ID uint
}
```

**Extract to**: `StructDefinition.Annotations` field

---

## Quick Data Structure Overview

```go
// Single annotation
type Annotation struct {
    Name       string            // "model", "table", "http", "policy"
    Value      string            // Primary value
    Properties map[string]string // Key=value pairs
    Raw        string            // Original line
    LineNumber int               // Line number
}

// Collection grouped by type
type AnnotationSet struct {
    Model  *Annotation   // At most one
    Table  *Annotation   // At most one
    HTTP   []*Annotation // Multiple allowed
    Policy []*Annotation // Multiple allowed
}
```

---

## Implementation Checklist

### Step 1: Add Data Structures (1 hour)
- [ ] Add `Annotation` struct to `modules/parser/types.go`
- [ ] Add `AnnotationSet` struct to `modules/parser/types.go`
- [ ] Add `Annotations *AnnotationSet` field to `StructDefinition`
- [ ] Add helper methods: `Get()`, `Has()`, `Count()`

### Step 2: Create Test File (1 hour)
- [ ] Create `modules/parser/annotations_test.go`
- [ ] Write test cases (from PM criteria document)
- [ ] Create test for each directive type
- [ ] Create tests for properties, edge cases, validation

### Step 3: Implement Parser (2 hours)
- [ ] Create `modules/parser/annotations.go`
- [ ] Implement `ParseAnnotations()` - main entry point
- [ ] Implement `parseAnnotation()` - single line parser
- [ ] Implement `parseProperties()` - key=value extraction
- [ ] Implement `ValidateAnnotation()` - validation
- [ ] Implement helper validation functions

### Step 4: Integrate with Existing Code (1 hour)
- [ ] Update `ast_parser.go` to parse annotations after extracting comments
- [ ] Ensure StructDefinition.Annotations is populated
- [ ] Test integration with existing structs

### Step 5: Run Tests & Verify (30 min)
- [ ] Run full test suite: `go test -v ./modules/parser/`
- [ ] Check race conditions: `go test -race ./modules/parser/`
- [ ] Verify coverage: `go test -coverprofile=coverage.out ./modules/parser/`
- [ ] Check code quality: `go fmt`, `go vet`

---

## Function Signatures

```go
// Main entry point - parse all directives from comment slice
func ParseAnnotations(comments []string) (*AnnotationSet, error)

// Parse single line
func parseAnnotation(line string, lineNum int) (*Annotation, error)

// Extract key=value properties from directive value
func parseProperties(value string) map[string]string

// Validate annotation syntax and content
func ValidateAnnotation(ann *Annotation) error

// Check if name is valid directive (helper)
func isValidDirectiveName(name string) bool

// Check if key is valid property key (helper)
func isValidPropertyKey(key string) bool
```

---

## Test Cases to Write (30+ total)

### @model Tests (5)
- [ ] Parse simple @model directive
- [ ] Parse with leading/trailing spaces
- [ ] Reject when value missing
- [ ] Error on malformed syntax
- [ ] Case insensitive directive name

### @table Tests (7)
- [ ] Parse simple table directive
- [ ] Parse with single property
- [ ] Parse with multiple properties
- [ ] Reject missing value
- [ ] Reject incomplete property (schema= with no value)
- [ ] Properties in any order
- [ ] Handle spaces around properties

### @http Tests (6)
- [ ] Parse simple GET route
- [ ] Parse simple POST route
- [ ] Parse multiple methods
- [ ] Parse with path parameters (:id)
- [ ] Parse with properties (method=GET path=/api)
- [ ] Multiple @http lines

### @policy Tests (5)
- [ ] Parse simple policy name
- [ ] Parse with role property
- [ ] Parse with permission property
- [ ] Multiple properties
- [ ] Multiple @policy lines

### Integration Tests (5)
- [ ] Parse all 4 directives in one struct
- [ ] Parse subset of directives
- [ ] Directives in any order
- [ ] Struct with no directives
- [ ] Mix of directive and non-directive comments

### Validation Tests (8)
- [ ] Reject unknown directives (@unknown)
- [ ] Reject wrong separator (@model = User)
- [ ] Reject incomplete properties
- [ ] Reject empty directive name
- [ ] Reject duplicate @model
- [ ] Reject duplicate @table
- [ ] Graceful handling of edge cases
- [ ] Clear error messages with line numbers

---

## Key Implementation Rules

1. **Comments flow**: AST Parser extracts → Annotation Parser processes
2. **Storage**: Add to StructDefinition.Annotations (not separate structure)
3. **Nil when absent**: Struct without annotations → Annotations == nil
4. **Validation**: Fail fast on any error (all-or-nothing)
5. **Performance**: Parse 1000+ annotations/second
6. **Backwards compatible**: No breaking changes to existing code

---

## Common Pitfalls to Avoid

❌ **DON'T**:
- Parse regex patterns multiple times (compile once)
- Return partial results on error (all-or-nothing)
- Modify existing StructDefinition fields
- Ignore error handling (every function can fail)
- Add dependencies (stdlib only)

✓ **DO**:
- Follow CLAUDE.md development patterns
- Use descriptive error messages with line numbers
- Test edge cases (special characters, long values, etc.)
- Run `go test -race` (catch concurrency issues)
- Match code style of existing files

---

## Example: Parse @table Directive

```go
// Input: "// @table: users schema=public pk=id"
// Expected output:
// - Name: "table"
// - Value: "users schema=public pk=id"
// - Properties: {"schema": "public", "pk": "id"}

func Example_parseTableDirective() {
    line := "// @table: users schema=public pk=id"
    ann, err := parseAnnotation(line, 0)

    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }

    fmt.Printf("Name: %s\n", ann.Name)          // "table"
    fmt.Printf("Value: %s\n", ann.Value)        // "users schema=public pk=id"
    fmt.Printf("Schema: %s\n", ann.Properties["schema"]) // "public"
    fmt.Printf("PK: %s\n", ann.Properties["pk"])         // "id"
}
```

---

## Quality Targets

| Metric | Target | How to Verify |
|--------|--------|---------------|
| Test Coverage | ≥80% | `go tool cover -html=coverage.out` |
| Code Review | 9.5/10 | Self-review against guidelines |
| Race Conditions | 0 | `go test -race ./modules/parser/` |
| Performance | 1000+/sec | Benchmark if concerned |
| Vulnerabilities | 0 | No external dependencies |

---

## Before Committing

```bash
# 1. Run all tests
go test -v ./modules/parser/

# 2. Check for race conditions
go test -race ./modules/parser/

# 3. Verify coverage
go test -coverprofile=coverage.out ./modules/parser/
go tool cover -html=coverage.out
# Target: ≥80% (acceptable: ≥85%)

# 4. Format code
go fmt ./modules/parser/

# 5. Check code quality
go vet ./modules/parser/

# 6. Run full project tests
go test ./...

# 7. Final check
go build -o bin/gometa .
```

---

## Document References

📋 **Acceptance Criteria**: `reports/PO-018-PM-ACCEPTANCE-CRITERIA.md`
- 10 detailed criteria
- 30+ test cases
- Test scenario matrix

📐 **Architecture Design**: `reports/PO-018-ARCHITECTURE-DESIGN.md`
- Data structure specifications
- Algorithm details
- Integration points
- Error handling strategy

📅 **Full Orchestration Plan**: `reports/PO-018-ORCHESTRATION-PLAN.md`
- Complete 7-phase workflow
- Risk mitigation
- Timeline and milestones

---

## Success Criteria

When you're done, verify:

- [ ] All test cases pass: `go test -v ./modules/parser/`
- [ ] Coverage ≥80%: `go tool cover -html=coverage.out`
- [ ] Zero race conditions: `go test -race ./modules/parser/`
- [ ] Code formatted: `go fmt ./modules/parser/`
- [ ] No vet issues: `go vet ./modules/parser/`
- [ ] Full project builds: `go build -o bin/gometa .`
- [ ] Full project tests pass: `go test ./...`

---

## Getting Help

**Questions on requirements?**
→ Check PM Acceptance Criteria document

**Questions on design?**
→ Check Architecture Design document

**Questions on patterns?**
→ Check CLAUDE.md (Development Patterns section)

**Stuck on testing?**
→ Reference ast_parser_test.go for pattern

**Questions on types?**
→ Reference types.go for existing patterns

---

**Status**: Ready to start development
**Duration**: 5-6 hours
**Quality**: 80%+ coverage, 9.5/10 code review target

Generated with Claude Code
Co-Authored-By: Claude <noreply@anthropic.com>
