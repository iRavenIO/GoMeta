---
title: "PO-018 Annotation Parser - Architecture Design Document"
type: "architecture"
description: "Technical architecture and design decisions for annotation parser implementation"
date: 2025-10-30
phase: "Phase 2 - Essential Modules"
task: "PO-018"
priority: "P0 (Critical)"
status: "COMPLETE"
role: "Architect"
---

# PO-018 Annotation Parser - Architecture Design Document

**Phase**: Architecture & Technical Design
**Status**: COMPLETE - Ready for Developer Implementation
**Quality Target**: 80%+ coverage, 9.5/10 code review

---

## 1. Executive Summary

The Annotation Parser module extends the existing AST Parser by extracting and parsing special directive comments (@model, @table, @http, @policy) from Go struct definitions. The module integrates seamlessly with existing code, adds zero memory overhead for structs without annotations, and maintains backwards compatibility.

**Key Design Decisions**:
- Typed `AnnotationSet` struct (not flat map) for type safety
- Comments flow from AST Parser → Annotation Parser pipeline
- Single regex per directive type (compiled once, reused)
- Comprehensive validation at parse time
- Annotations optional (nil when not present)

---

## 2. Data Structure Design

### 2.1 Annotation Struct

Location: `modules/parser/types.go`

```go
// Annotation represents a parsed directive comment (@model, @table, @http, @policy)
type Annotation struct {
    // Name is the directive name: "model", "table", "http", or "policy"
    Name string

    // Value is the primary value after the colon/equals separator
    // Examples:
    //   "@model: User" → Value = "User"
    //   "@table: users schema=public" → Value = "users"
    //   "@http: GET /api/users" → Value = "GET /api/users"
    Value string

    // Properties are key=value pairs extracted from the directive value
    // Empty map if no properties present
    // Examples:
    //   "@table: users schema=public pk=id" → {"schema": "public", "pk": "id"}
    //   "@policy: authenticated role=admin" → {"role": "admin"}
    Properties map[string]string

    // Raw is the original comment line (for debugging and error reporting)
    // Includes the leading "//"
    Raw string

    // LineNumber is the line number in the source file (0-indexed)
    // Useful for error messages and debugging
    LineNumber int
}
```

### 2.2 AnnotationSet Struct

Location: `modules/parser/types.go`

```go
// AnnotationSet groups annotations by directive type for a single struct
// All fields are optional (nil when not present)
type AnnotationSet struct {
    // Model annotation (@model directive)
    // At most one @model per struct
    Model *Annotation

    // Table annotation (@table directive)
    // At most one @table per struct
    Table *Annotation

    // HTTP annotations (@http directives)
    // Multiple @http lines create multiple Annotation entries
    HTTP []*Annotation

    // Policy annotations (@policy directives)
    // Multiple @policy lines create multiple Annotation entries
    Policy []*Annotation
}

// Helper function: Get any annotation by name
func (as *AnnotationSet) Get(name string) []*Annotation {
    switch name {
    case "model":
        if as.Model != nil {
            return []*Annotation{as.Model}
        }
        return nil
    case "table":
        if as.Table != nil {
            return []*Annotation{as.Table}
        }
        return nil
    case "http":
        return as.HTTP
    case "policy":
        return as.Policy
    default:
        return nil
    }
}

// Helper function: Has checks if annotation type exists
func (as *AnnotationSet) Has(name string) bool {
    switch name {
    case "model":
        return as.Model != nil
    case "table":
        return as.Table != nil
    case "http":
        return len(as.HTTP) > 0
    case "policy":
        return len(as.Policy) > 0
    default:
        return false
    }
}

// Helper function: Count returns total annotations
func (as *AnnotationSet) Count() int {
    count := 0
    if as.Model != nil {
        count++
    }
    if as.Table != nil {
        count++
    }
    count += len(as.HTTP)
    count += len(as.Policy)
    return count
}
```

### 2.3 StructDefinition Extension

Location: `modules/parser/types.go` (modify existing struct)

```go
// StructDefinition represents a parsed Go struct definition
type StructDefinition struct {
    // ... existing fields ...
    Name       string
    Package    string
    File       string
    Comments   []string
    Fields     []*FieldDefinition
    IsExported bool
    Line       int
    Column     int

    // NEW FIELD: Annotations contains parsed directive comments
    // Nil if struct has no directives
    // Populated by Annotation Parser after AST parsing
    Annotations *AnnotationSet
}
```

---

## 3. Parser Implementation Design

### 3.1 Core Functions

Location: `modules/parser/annotations.go`

#### Function 1: ParseAnnotations (Main Entry Point)

```go
// ParseAnnotations extracts and parses all directive comments from a comment slice
//
// It processes each comment line looking for directives matching @name: value format
// Groups results by directive type into AnnotationSet
// Returns nil if no directives found (backwards compatible)
//
// Args:
//   comments: []string of comment lines from StructDefinition.Comments
//
// Returns:
//   *AnnotationSet: Grouped annotations by type, or nil if none found
//   error: If validation fails (never returns partial results)
//
// Example:
//   comments := []string{"// @model: User", "// @table: users"}
//   annSet, err := ParseAnnotations(comments)
//   if err != nil {
//       return fmt.Errorf("invalid annotations: %w", err)
//   }
func ParseAnnotations(comments []string) (*AnnotationSet, error) {
    if len(comments) == 0 {
        return nil, nil
    }

    annotations := &AnnotationSet{
        HTTP:   []*Annotation{},
        Policy: []*Annotation{},
    }

    for lineNum, line := range comments {
        ann, err := parseAnnotation(line, lineNum)
        if err != nil {
            return nil, err
        }

        if ann == nil {
            continue // Not a directive
        }

        // Validate and append
        if err := ValidateAnnotation(ann); err != nil {
            return nil, err
        }

        // Group by type
        switch ann.Name {
        case "model":
            if annotations.Model != nil {
                return nil, fmt.Errorf("line %d: duplicate @model directive", lineNum)
            }
            annotations.Model = ann
        case "table":
            if annotations.Table != nil {
                return nil, fmt.Errorf("line %d: duplicate @table directive", lineNum)
            }
            annotations.Table = ann
        case "http":
            annotations.HTTP = append(annotations.HTTP, ann)
        case "policy":
            annotations.Policy = append(annotations.Policy, ann)
        }
    }

    // Return nil if empty (backwards compatible)
    if annotations.Count() == 0 {
        return nil, nil
    }

    return annotations, nil
}
```

#### Function 2: parseAnnotation (Single Line Parser)

```go
// parseAnnotation parses a single comment line for a directive
//
// Returns nil (no error) if line is not a directive
// Returns error if line looks like a directive but is malformed
//
// Format: // @name: value [key=value ...]
//
// Example:
//   "// @model: User" → Annotation{Name: "model", Value: "User"}
//   "// @table: users schema=public" → Annotation{Name: "table", Value: "users", Properties: {...}}
//   "// not a directive" → nil (no error)
//   "// @bad syntax" → error
func parseAnnotation(line string, lineNum int) (*Annotation, error) {
    // Trim whitespace
    line = strings.TrimSpace(line)

    // Remove "//" prefix
    if !strings.HasPrefix(line, "//") {
        return nil, nil
    }
    line = strings.TrimSpace(strings.TrimPrefix(line, "//"))

    // Check if it's a directive (starts with @)
    if !strings.HasPrefix(line, "@") {
        return nil, nil
    }

    // Extract directive name and rest
    // Format: @name: value or @name=value
    rest := strings.TrimPrefix(line, "@")

    // Find separator (: or =)
    var name, value string
    if idx := strings.IndexAny(rest, ":="); idx != -1 {
        name = strings.TrimSpace(rest[:idx])
        value = strings.TrimSpace(rest[idx+1:])
    } else {
        // Malformed: @something without separator
        return nil, fmt.Errorf("line %d: invalid directive syntax: missing ':' after @%s",
            lineNum, rest)
    }

    // Validate directive name
    if !isValidDirectiveName(name) {
        return nil, fmt.Errorf("line %d: unknown directive @%s (expected @model, @table, @http, or @policy)",
            lineNum, name)
    }

    // Value cannot be empty
    if value == "" {
        return nil, fmt.Errorf("line %d: @%s directive requires a value", lineNum, name)
    }

    // Parse properties
    properties := parseProperties(value)

    return &Annotation{
        Name:       name,
        Value:      value,
        Properties: properties,
        Raw:        "// " + rest,
        LineNumber: lineNum,
    }, nil
}
```

#### Function 3: parseProperties (Key=Value Extraction)

```go
// parseProperties extracts key=value pairs from a directive value
//
// Handles multiple formats:
//   "users" → {} (no properties)
//   "users schema=public" → {"schema": "public"}
//   "users schema=public pk=id" → {"schema": "public", "pk": "id"}
//   "GET /api/users" → {} (path not a property)
//   "method=GET path=/api/users" → {"method": "GET", "path": "/api/users"}
//
// Rules:
//   - Split on whitespace or comma
//   - Property format: key=value
//   - Key: alphanumeric + underscore
//   - Value: any non-whitespace
//   - Ignore non-property tokens (like paths)
func parseProperties(value string) map[string]string {
    props := make(map[string]string)

    // Split on whitespace/comma
    tokens := strings.FieldsFunc(value, func(r rune) bool {
        return unicode.IsSpace(r) || r == ','
    })

    for _, token := range tokens {
        if !strings.Contains(token, "=") {
            continue // Not a property
        }

        parts := strings.SplitN(token, "=", 2)
        if len(parts) != 2 {
            continue
        }

        key := strings.TrimSpace(parts[0])
        val := strings.TrimSpace(parts[1])

        // Validate key
        if key == "" || !isValidPropertyKey(key) {
            continue // Skip invalid keys
        }

        // Skip empty values
        if val == "" {
            continue
        }

        props[key] = val
    }

    return props
}
```

#### Function 4: ValidateAnnotation (Comprehensive Validation)

```go
// ValidateAnnotation checks annotation validity and returns descriptive errors
//
// Validates:
//   - Name is one of: model, table, http, policy
//   - Value is not empty
//   - Properties have valid keys (alphanumeric + underscore)
//   - Properties have non-empty values
//   - No reserved characters in values
//
// Returns error with line number and suggestion for fix
func ValidateAnnotation(ann *Annotation) error {
    if ann == nil {
        return fmt.Errorf("annotation cannot be nil")
    }

    // Validate name
    if !isValidDirectiveName(ann.Name) {
        return fmt.Errorf("invalid directive @%s: must be one of @model, @table, @http, @policy",
            ann.Name)
    }

    // Validate value
    if strings.TrimSpace(ann.Value) == "" {
        return fmt.Errorf("line %d: @%s directive requires a non-empty value",
            ann.LineNumber, ann.Name)
    }

    // Validate properties
    for key, val := range ann.Properties {
        if !isValidPropertyKey(key) {
            return fmt.Errorf("line %d: invalid property key '%s': must be alphanumeric and underscore only",
                ann.LineNumber, key)
        }
        if val == "" {
            return fmt.Errorf("line %d: property '%s' has empty value",
                ann.LineNumber, key)
        }
    }

    return nil
}
```

#### Helper Functions: Validation

```go
// isValidDirectiveName checks if name is one of the four allowed directives
func isValidDirectiveName(name string) bool {
    switch strings.ToLower(name) {
    case "model", "table", "http", "policy":
        return true
    default:
        return false
    }
}

// isValidPropertyKey validates property key format (alphanumeric + underscore)
func isValidPropertyKey(key string) bool {
    if key == "" {
        return false
    }
    for _, r := range key {
        if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
            return false
        }
    }
    return true
}
```

---

## 4. Integration with Existing Code

### 4.1 Data Flow

```
AST Parser (PO-016)
    ↓
StructDefinition.Comments ([]string)
    ↓
Annotation Parser (PO-018)
    ↓
StructDefinition.Annotations (*AnnotationSet)
    ↓
Other Modules (PO-019, PO-020, etc.)
```

### 4.2 Integration Points

#### Integration Point 1: In ast_visitor.go

When extracting comments from struct comments group:

```go
// Before: existing code
func extractComments(cg *ast.CommentGroup) []string {
    if cg == nil {
        return nil
    }
    // ... existing extraction logic ...
}

// After: keep as-is, no changes needed
// Comments are extracted in existing code
// Annotation parsing happens in separate step
```

#### Integration Point 2: In ast_parser.go ExtractStructs

When building StructDefinition:

```go
// Before: existing code
structDef := &StructDefinition{
    Name:       spec.Name.Name,
    Package:    pkg,
    File:       file,
    Comments:   extractComments(spec.Doc),
    Fields:     fields,
    IsExported: isExported(spec.Name),
    Line:       spec.Pos(),
    Column:     spec.Type.Pos(),
    // NEW: Annotations field will be nil initially
    Annotations: nil,
}

// After: Annotation parsing happens here or in Parser.Process()
// Option A: Parse immediately
if structDef.Comments != nil {
    annSet, err := ParseAnnotations(structDef.Comments)
    // Handle error
    structDef.Annotations = annSet
}

// Option B: Lazy parsing (in Parser.Process())
// Set Annotations field, parse during module phase
```

**DECISION**: Option A (parse immediately)
- **Rationale**: Annotations are lightweight, no performance impact
- **Benefit**: StructDefinition fully populated after parsing
- **Downside**: One extra pass through comments

#### Integration Point 3: In parser.go Module

The Parser module (core.Module interface):

```go
type Parser struct {
    astParser *ASTParser
}

func (p *Parser) Process(ctx *core.Context) error {
    // ... existing AST parsing ...

    // Already integrated by now:
    // Each struct has StructDefinition.Comments parsed
    // Each struct has StructDefinition.Annotations populated

    // Store in context for downstream modules
    ctx.Set("parser.output", structs)
    ctx.Set("parser.structs", structs)

    return nil
}
```

**No changes needed** - Annotations automatically populated

---

## 5. Error Handling Strategy

### 5.1 Error Types

```go
// Error categories:
//
// 1. SYNTAX ERROR - Invalid directive format
//    Example: "// @model User" (missing colon)
//    Action: Return error, abort parsing
//
// 2. VALIDATION ERROR - Invalid directive value/properties
//    Example: "// @table: " (empty value)
//    Action: Return error, abort parsing
//
// 3. DUPLICATE ERROR - Same directive appears twice
//    Example: Two @model directives in same struct
//    Action: Return error (or warning?), depends on policy
//
// 4. UNKNOWN DIRECTIVE - Unrecognized directive name
//    Example: "// @unknown: value"
//    Action: Return error or ignore, depends on policy
```

### 5.2 Error Message Format

```
line <N>: <error_type>: <description>
Expected: <expected_format>
Got: <actual_input>
Suggestion: <how_to_fix>
```

### 5.3 Example Error Messages

```
line 5: invalid directive syntax: missing ':' after @model
Expected: // @model: <value>
Got: // @model User
Suggestion: Add ':' separator between directive name and value

---

line 8: unknown directive @unknown
Expected: one of @model, @table, @http, @policy
Got: @unknown
Suggestion: Use one of the supported directives

---

line 12: @table directive requires a value
Expected: // @table: <table_name>
Got: // @table:
Suggestion: Add table name after the colon
```

### 5.4 Error Propagation

- ParseAnnotations returns `(nil, error)` on any validation failure
- No partial results (all-or-nothing)
- Caller determines how to handle errors (abort, warn, skip, etc.)
- StructDefinition.Annotations remains nil on parse failure

---

## 6. Validation Rules

### 6.1 Directive Name Validation

| Directive | Valid | Invalid | Action |
|---|---|---|---|
| `@model` | ✓ | `@Model`, `@MODEL` | Case-insensitive match |
| `@table` | ✓ | `@Table` | Case-insensitive match |
| `@http` | ✓ | `@HTTP` | Case-insensitive match |
| `@policy` | ✓ | `@Policy` | Case-insensitive match |
| `@other` | ✗ | `@unknown` | Return error |

### 6.2 Value Validation

| Directive | Valid Values | Invalid Values |
|---|---|---|
| `@model` | `User`, `Product`, `Order_v2` | Empty, multiple words |
| `@table` | `users`, `public.users`, `users_v2` | Empty |
| `@http` | `GET /path`, `/path`, `method=GET` | Empty |
| `@policy` | `authenticated`, `admin`, `role=admin` | Empty |

### 6.3 Property Validation

| Property | Valid Format | Invalid | Example |
|---|---|---|---|
| Key | `[a-zA-Z0-9_]+` | Spaces, special chars | `schema=public` ✓, `sch ema=public` ✗ |
| Value | Non-empty | Empty | `pk=id` ✓, `pk=` ✗ |
| Count | Any number | None | `schema=public pk=id` ✓ |

---

## 7. Performance Design

### 7.1 Performance Targets

- Parse 1000+ annotation sets per second
- Memory per annotation: <100 bytes
- Regex compilation: once at module init

### 7.2 Optimization Strategies

```go
// Strategy 1: Pre-compiled regex patterns
var (
    directiveRegex = regexp.MustCompile(`^\s*//\s*@([a-z]+)\s*[:=]\s*(.+)$`)
    propertyRegex  = regexp.MustCompile(`(\w+)\s*=\s*([^\s,]+)`)
)

// Strategy 2: Minimal allocations
// - Reuse strings.Fields instead of split
// - Single pass through comments
// - No unnecessary string copying

// Strategy 3: Lazy validation
// - Parse all comments first
// - Validate after collection
// - Early exit on fatal errors
```

### 7.3 Memory Efficiency

```
Memory per Annotation:
- Name: 16 bytes (string header)
- Value: 16 bytes (string header)
- Properties map: 48 bytes (map header) + ~30 bytes per entry
- Raw: 16 bytes (string header)
- LineNumber: 8 bytes (int)

Total per simple annotation: ~100 bytes
Typical struct: 1-2 annotations = 100-200 bytes overhead
```

**Optimization**: Annotations nil when not present (zero overhead)

---

## 8. Backwards Compatibility

### 8.1 No Breaking Changes

- StructDefinition.Annotations is optional (defaults to nil)
- Existing code continues to work
- Comments still available via StructDefinition.Comments
- No changes to existing public APIs

### 8.2 Graceful Degradation

- Structs without annotations: Annotations == nil
- Code can check `if struct.Annotations != nil` before access
- No errors if annotations absent

---

## 9. Testing Strategy

### 9.1 Test Structure

```
modules/parser/annotations_test.go

Test Categories:
1. Unit Tests (50-60% of tests)
   - parseAnnotation() variants
   - parseProperties() variants
   - Validation functions

2. Integration Tests (25-35% of tests)
   - ParseAnnotations() with multiple directives
   - StructDefinition.Annotations field
   - Full pipeline with AST Parser

3. Edge Case Tests (10-15% of tests)
   - Unicode, special characters
   - Very long values
   - Malformed input
```

### 9.2 Coverage Targets

- Line coverage: 80%+ (target: 85%+)
- Branch coverage: 80%+
- All error paths tested
- All directive types tested

### 9.3 Test Scenarios (from PM acceptance criteria)

```
✓ Parse single @model directive
✓ Parse @model with spaces
✓ Error on missing @model value
✓ Parse @table with properties
✓ Parse multiple properties
✓ Parse @http routes
✓ Parse @policy with properties
✓ Handle multiple @http/@policy lines
✓ Parse all 4 directives together
✓ Reject unknown directives
✓ Validate property syntax
✓ Handle non-consecutive lines
✓ Integrate with StructDefinition
✓ Handle edge cases gracefully
```

---

## 10. Design Decisions & Rationale

### Decision 1: Typed AnnotationSet vs Flat Map

**Context**: How to store grouped annotations?

**Options**:
1. Flat map: `Annotations map[string]interface{}`
2. Typed struct: `AnnotationSet` with Model, Table, HTTP, Policy

**Decision**: Use typed `AnnotationSet` struct

**Rationale**:
- Type safety: IDE autocomplete works
- Self-documenting: Clear which types are supported
- Validation: Each type validated independently
- Performance: Direct field access vs map lookup
- Extensibility: Can add methods (Has, Get, Count)

**Trade-offs**:
- Slightly more code
- Adding new directive types requires code change
- But: Stability is important, directive types are stable

### Decision 2: Annotations in StructDefinition

**Context**: Where to store parsed annotations?

**Options**:
1. Separate map: `StructAnnotations map[string]*AnnotationSet`
2. In StructDefinition: `Annotations *AnnotationSet` field
3. External cache: Store separately

**Decision**: Add field to StructDefinition

**Rationale**:
- Cohesive data: Annotations belong with struct
- Consistent access: struct.Annotations (not separate lookup)
- Simpler API: No external state management
- Performance: No extra lookups

**Trade-offs**:
- Modifies StructDefinition struct
- All downstream code sees Annotations field
- Backwards compatible (defaults to nil)

### Decision 3: Parse Immediately vs Lazy

**Context**: When to parse annotations?

**Options**:
1. Immediately: In ast_parser.go when creating StructDefinition
2. Lazy: In separate phase, only when needed
3. In module: Parser module parses during Process()

**Decision**: Parse immediately in ast_parser.go

**Rationale**:
- Fast: Comments already loaded in memory
- Simple: One-pass through comments
- Cohesive: Data complete at struct creation
- No overhead: Lightweight parsing (no I/O)

**Trade-offs**:
- Adds latency to AST parser (minimal)
- All structs pay cost even if annotations unused
- But: Most structs have no annotations anyway

### Decision 4: Error Strategy: Abort vs Continue

**Context**: How to handle invalid directives?

**Options**:
1. Abort: Return error on first invalid directive
2. Continue: Skip invalid, return partial results
3. Warn: Log warning, return partial results

**Decision**: Abort on first error (all-or-nothing)

**Rationale**:
- Fail-fast: Catch errors early
- Safety: No partial results (predictable)
- Clear: Developer knows exactly what failed
- Debugging: Easy to fix all at once

**Trade-offs**:
- One error stops entire struct parsing
- Might need multiple fixes (fix, test, repeat)
- But: Cleaner error handling, no ambiguity

---

## 11. Security & Edge Cases

### 11.1 Input Validation

- All directive names validated against whitelist
- All property keys validated (alphanumeric + underscore)
- No code injection possible (just string parsing)
- No file I/O (works with in-memory strings)

### 11.2 Resource Limits

- Regex patterns compile once at module init
- No unbounded loops (each comment processed once)
- Reasonable property count (typical <10 properties)
- No memory exhaustion risk

### 11.3 Edge Cases Handled

- Empty comment list → returns nil (safe)
- nil comments → checks before processing (safe)
- Duplicate directives → error (detected)
- Very long values → accepted (no limits)
- Unicode in values → accepted (valid in Go strings)
- Special characters → accepted (no injection risk)

---

## 12. Alternative Approaches Considered

### Alternative 1: Comment Regex Engine

```go
// One big regex to extract all directives at once
directiveRegex := regexp.MustCompile(`//\s*@(\w+)\s*[:=]\s*(.+)`)
```

**Rejected because**:
- Harder to provide detailed error messages
- Harder to handle multiple directives of same type
- Harder to validate properties separately
- Single point of failure

### Alternative 2: Full DSL Parser

```go
// Build a proper parser for annotation syntax (like YAML, JSON)
// With grammar, tokenizer, AST, etc.
```

**Rejected because**:
- Massive over-engineering
- Simple format doesn't warrant full parser
- Performance trade-off not worth it
- Maintenance burden

### Alternative 3: Store Annotations Outside StructDefinition

```go
type Parser struct {
    structs      []*StructDefinition
    annotations  map[string]*AnnotationSet  // Separate storage
}
```

**Rejected because**:
- Breaks cohesion (related data separated)
- Requires external lookups (name-based)
- Error-prone (different lifetimes)
- Harder to maintain consistency

---

## 13. Implementation Checklist

### Pre-Implementation
- [ ] Review and approve data structures
- [ ] Review and approve parsing algorithm
- [ ] Review and approve validation strategy
- [ ] Plan test scenarios (from PM criteria)

### Implementation
- [ ] Add Annotation struct to types.go
- [ ] Add AnnotationSet struct to types.go
- [ ] Add Annotations field to StructDefinition
- [ ] Create annotations.go with parser functions
- [ ] Create annotations_test.go with test cases
- [ ] Integrate with ast_parser.go (parse annotations)
- [ ] Run tests and verify coverage ≥80%
- [ ] Run race detector (zero races)
- [ ] Run benchmarks (verify performance)

### Review & Quality
- [ ] Code review (target: 9.5/10)
- [ ] Address review feedback
- [ ] Verify all acceptance criteria met
- [ ] Final sign-off

---

## 14. References & Related Documents

### Architecture References
- CLAUDE.md - Development patterns
- ARCHITECTURE.md - System architecture
- types.go - Existing StructDefinition
- ast_parser.go - Comment extraction

### Task References
- PO-016 (AST Parser) - Foundation
- PO-017 (Struct Definition) - StructDefinition type
- PO-019 (Tag Parser) - Related task
- PO-020 (Comment Extractor) - Related task

---

## Sign-Off

**Architect Review**: ✓ Complete
**Design Quality**: ✓ Comprehensive
**Integration Plan**: ✓ Clear
**Testing Strategy**: ✓ Defined

**Status**: READY FOR DEVELOPER IMPLEMENTATION

**Date**: October 30, 2025
**Version**: 1.0

---

Generated with Claude Code
Co-Authored-By: Claude <noreply@anthropic.com>
