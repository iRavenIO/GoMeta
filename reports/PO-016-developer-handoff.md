---
title: "PO-016: AST Parser Implementation - Developer Handoff"
type: "Report"
description: "**Handoff ID**: DEV-HANDOFF-PO-016-20251030"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "project-reporting"
audience:
  - "developers"
complexity: "intermediate"
---

# PO-016: AST Parser Implementation - Developer Handoff

**Handoff ID**: DEV-HANDOFF-PO-016-20251030
**Task ID**: PO-016
**Title**: AST Parser Implementation
**Status**: READY FOR IMPLEMENTATION
**Date**: October 30, 2025
**Duration**: 8-12 hours
**Target Completion**: November 1-2, 2025

## DEVELOPER BRIEF

You are implementing the core AST parser module for GoMeta. This is a **P0 critical** Phase 2 foundation task that blocks 17+ downstream tasks. The design is complete and ready for implementation.

**Success Criteria**:
- Deliver all code by Nov 2
- Pass code review (score ≥9.5/10)
- Achieve ≥85% test coverage
- Meet 100+ files/second performance
- Zero race conditions
- Zero memory leaks

---

## QUICK START

### 1. Review Design Documents (1 hour)
Read these in order:
1. `/Users/kousha/Sites/Local/GoMeta/reports/PO-016-architecture-design.md` (Architecture)
2. `/Users/kousha/Sites/Local/GoMeta/reports/PO-016-pm-analysis.md` (Requirements)
3. `/Users/kousha/Sites/Local/GoMeta/CLAUDE.md` (Phase 1 patterns)

### 2. Prepare Environment (15 minutes)
```bash
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# Create feature branch
git checkout -b feature/PO-016-ast-parser

# Verify dependencies
go mod tidy
go test ./...  # Ensure Phase 1 tests still pass
```

### 3. Create Directory Structure (5 minutes)
```bash
# Ensure parser module directory exists
mkdir -p modules/parser/testdata
```

### 4. Start Implementation (Begin Now)
Follow the Implementation Roadmap below

---

## IMPLEMENTATION ROADMAP

### Phase 1: Type Definitions (1-2 hours)

**File**: `modules/parser/types.go`

```go
package parser

import (
    "fmt"
    "strings"
)

// StructDefinition represents a parsed Go struct definition
type StructDefinition struct {
    // Name is the struct's identifier
    Name string

    // Package is the package this struct belongs to
    Package string

    // File is the source file path
    File string

    // Comments are documentation comments
    Comments []string

    // Fields are the struct fields
    Fields []*FieldDefinition

    // IsExported indicates if struct name starts with uppercase
    IsExported bool

    // Position information
    Line   int
    Column int
}

// FieldDefinition represents a struct field
type FieldDefinition struct {
    // Name is the field identifier
    Name string

    // Type is the Go type (e.g., "string", "*User", "[]int")
    Type string

    // Tags are parsed struct tags
    Tags map[string]string

    // Comments are field documentation
    Comments []string

    // IsExported indicates uppercase start
    IsExported bool

    // IsEmbedded indicates anonymous/embedded field
    IsEmbedded bool

    // Position information
    Line   int
    Column int
}

// Helper Methods for StructDefinition

// String returns formatted struct representation
func (s *StructDefinition) String() string {
    return fmt.Sprintf("Struct{Name: %s, Package: %s, Fields: %d}",
        s.Name, s.Package, len(s.Fields))
}

// Validate checks struct definition validity
func (s *StructDefinition) Validate() error {
    if s.Name == "" {
        return fmt.Errorf("struct name cannot be empty")
    }
    if s.Package == "" {
        return fmt.Errorf("struct package cannot be empty")
    }
    for _, field := range s.Fields {
        if err := field.Validate(); err != nil {
            return fmt.Errorf("field %s: %w", field.Name, err)
        }
    }
    return nil
}

// FieldCount returns the number of fields
func (s *StructDefinition) FieldCount() int {
    return len(s.Fields)
}

// ExportedFields returns only exported fields
func (s *StructDefinition) ExportedFields() []*FieldDefinition {
    var exported []*FieldDefinition
    for _, f := range s.Fields {
        if f.IsExported {
            exported = append(exported, f)
        }
    }
    return exported
}

// GetField finds a field by name
func (s *StructDefinition) GetField(name string) *FieldDefinition {
    for _, f := range s.Fields {
        if f.Name == name {
            return f
        }
    }
    return nil
}

// Helper Methods for FieldDefinition

// String returns formatted field representation
func (f *FieldDefinition) String() string {
    return fmt.Sprintf("Field{Name: %s, Type: %s}", f.Name, f.Type)
}

// Validate checks field definition validity
func (f *FieldDefinition) Validate() error {
    if f.Name == "" && !f.IsEmbedded {
        return fmt.Errorf("field name cannot be empty for non-embedded field")
    }
    if f.Type == "" {
        return fmt.Errorf("field type cannot be empty")
    }
    return nil
}

// GetTag retrieves tag value for key
func (f *FieldDefinition) GetTag(key string) string {
    return f.Tags[key]
}

// HasTag checks if tag exists
func (f *FieldDefinition) HasTag(key string) bool {
    _, ok := f.Tags[key]
    return ok
}

// TagList returns all tags
func (f *FieldDefinition) TagList() map[string]string {
    return f.Tags
}
```

**Acceptance Criteria Check**:
- [ ] StructDefinition type defined
- [ ] FieldDefinition type defined
- [ ] All helper methods implemented
- [ ] Tests can compile against these types

**Testing**: Unit test all methods in ast_parser_test.go

### Phase 2: AST Parser Core (3-4 hours)

**File**: `modules/parser/ast_parser.go`

```go
package parser

import (
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "io/ioutil"
    "os"
    "path/filepath"
)

// ASTParser is the main parser implementation
type ASTParser struct {
    // fileSet is shared across all parsed files
    fileSet *token.FileSet
}

// NewASTParser creates a new parser instance
func NewASTParser() *ASTParser {
    return &ASTParser{
        fileSet: token.NewFileSet(),
    }
}

// ParseFile parses a single Go source file
func (p *ASTParser) ParseFile(path string) (*ast.File, error) {
    // Check file exists
    if _, err := os.Stat(path); err != nil {
        return nil, fmt.Errorf("failed to read file '%s': %w", path, err)
    }

    // Read file content
    src, err := ioutil.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read file '%s': %w", path, err)
    }

    // Parse file
    file, err := parser.ParseFile(p.fileSet, path, src, parser.ParseComments)
    if err != nil {
        return nil, fmt.Errorf("syntax error in '%s': %w", path, err)
    }

    return file, nil
}

// ParsePackage parses all Go files in a directory
func (p *ASTParser) ParsePackage(dir string) ([]*ast.File, error) {
    // Check directory exists
    if _, err := os.Stat(dir); err != nil {
        return nil, fmt.Errorf("failed to read directory '%s': %w", dir, err)
    }

    // List Go files
    entries, err := ioutil.ReadDir(dir)
    if err != nil {
        return nil, fmt.Errorf("failed to read directory '%s': %w", dir, err)
    }

    var files []*ast.File
    for _, entry := range entries {
        // Skip non-.go files and test files
        if entry.IsDir() || !filepath.Ext(entry.Name()) == ".go" {
            continue
        }
        if filepath.Ext(entry.Name()) == "_test.go" {
            continue
        }

        // Parse file
        filePath := filepath.Join(dir, entry.Name())
        file, err := p.ParseFile(filePath)
        if err != nil {
            return nil, err  // Return first error encountered
        }

        files = append(files, file)
    }

    return files, nil
}

// ExtractStructs extracts struct definitions from parsed file
func (p *ASTParser) ExtractStructs(file *ast.File) ([]*StructDefinition, error) {
    return p.visitFile(file, "")
}

// ExtractStructsFromPackage extracts structs from all files in directory
func (p *ASTParser) ExtractStructsFromPackage(dir string) ([]*StructDefinition, error) {
    files, err := p.ParsePackage(dir)
    if err != nil {
        return nil, err
    }

    var allStructs []*StructDefinition
    for _, file := range files {
        structs, err := p.ExtractStructs(file)
        if err != nil {
            return nil, err
        }
        allStructs = append(allStructs, structs...)
    }

    return allStructs, nil
}

// visitFile traverses AST and extracts structs
func (p *ASTParser) visitFile(file *ast.File, filePath string) ([]*StructDefinition, error) {
    structs := make([]*StructDefinition, 0)

    if file == nil || file.Decls == nil {
        return structs, nil
    }

    // Get package name
    pkgName := ""
    if file.Name != nil {
        pkgName = file.Name.Name
    }

    // Iterate through declarations
    for _, decl := range file.Decls {
        genDecl, ok := decl.(*ast.GenDecl)
        if !ok || genDecl.Tok != token.TYPE {
            continue  // Skip non-type declarations
        }

        // Process type specifications
        for _, spec := range genDecl.Specs {
            typeSpec, ok := spec.(*ast.TypeSpec)
            if !ok {
                continue
            }

            // Check if this is a struct type
            structType, ok := typeSpec.Type.(*ast.StructType)
            if !ok {
                continue  // Skip non-struct types
            }

            // Extract struct definition
            structDef := p.extractStruct(typeSpec, structType, genDecl.Doc, pkgName, filePath)
            structs = append(structs, structDef)
        }
    }

    return structs, nil
}

// extractStruct extracts a single struct definition
func (p *ASTParser) extractStruct(
    typeSpec *ast.TypeSpec,
    structType *ast.StructType,
    doc *ast.CommentGroup,
    pkgName string,
    filePath string,
) *StructDefinition {
    return &StructDefinition{
        Name:       typeSpec.Name.Name,
        Package:    pkgName,
        File:       filePath,
        Comments:   extractComments(doc),
        Fields:     p.extractFields(structType.Fields),
        IsExported: isExported(typeSpec.Name.Name),
        Line:       p.fileSet.Position(typeSpec.Pos()).Line,
        Column:     p.fileSet.Position(typeSpec.Pos()).Column,
    }
}

// extractFields extracts fields from field list
func (p *ASTParser) extractFields(fieldList *ast.FieldList) []*FieldDefinition {
    fields := make([]*FieldDefinition, 0)

    if fieldList == nil || fieldList.List == nil {
        return fields  // Handle empty structs
    }

    for _, field := range fieldList.List {
        // Handle multiple field names
        names := field.Names
        if len(names) == 0 {
            // Embedded field - use type name
            if ident, ok := field.Type.(*ast.Ident); ok {
                names = []*ast.Ident{ident}
            }
        }

        // Extract field information
        fieldName := ""
        isEmbedded := len(field.Names) == 0

        if len(names) > 0 {
            fieldName = names[0].Name
        }

        fieldDef := &FieldDefinition{
            Name:       fieldName,
            Type:       formatExpr(field.Type),
            Tags:       parseTags(field.Tag),
            Comments:   extractComments(field.Comment),
            IsExported: isExported(fieldName),
            IsEmbedded: isEmbedded,
            Line:       p.fileSet.Position(field.Pos()).Line,
            Column:     p.fileSet.Position(field.Pos()).Column,
        }

        fields = append(fields, fieldDef)
    }

    return fields
}
```

**Implementation Notes**:
- Follow error wrapping pattern from Phase 1
- Use context strings in errors ("file 'X':", "syntax error in 'X':")
- Handle edge cases (nil checks, empty files)
- Reuse FileSet across all parses (critical for performance)

**Acceptance Criteria Check**:
- [ ] ParseFile works with valid .go files
- [ ] ParseFile returns error for non-existent files
- [ ] ParseFile returns error for syntax errors
- [ ] ParsePackage parses all .go files
- [ ] ExtractStructs returns all structs found
- [ ] Performance is good (benchmark later)

### Phase 3: AST Visitor & Helpers (2-3 hours)

**File**: `modules/parser/ast_visitor.go`

```go
package parser

import (
    "fmt"
    "go/ast"
    "regexp"
    "strings"
)

// formatExpr converts ast.Expr to string representation
func formatExpr(expr ast.Expr) string {
    if expr == nil {
        return ""
    }

    switch e := expr.(type) {
    case *ast.Ident:
        return e.Name

    case *ast.StarExpr:
        return "*" + formatExpr(e.X)

    case *ast.ArrayType:
        return "[]" + formatExpr(e.Elt)

    case *ast.MapType:
        return "map[" + formatExpr(e.Key) + "]" + formatExpr(e.Value)

    case *ast.SelectorExpr:
        return formatExpr(e.X) + "." + e.Sel.Name

    case *ast.InterfaceType:
        return "interface{}"

    case *ast.StructType:
        return "struct{}"

    case *ast.FuncType:
        return "func"

    case *ast.ChanType:
        return "chan"

    case *ast.IndexExpr:
        // Generic type: List[T] or similar
        return formatExpr(e.X) + "[" + formatExpr(e.Index) + "]"

    case *ast.IndexListExpr:
        // Multiple type parameters: Map[K, V]
        var parts []string
        for _, idx := range e.Indices {
            parts = append(parts, formatExpr(idx))
        }
        return formatExpr(e.X) + "[" + strings.Join(parts, ", ") + "]"

    default:
        return fmt.Sprintf("%T", expr)
    }
}

// parseTags parses struct tags into key-value map
func parseTags(tag *ast.BasicLit) map[string]string {
    tags := make(map[string]string)

    if tag == nil {
        return tags
    }

    // Remove backticks from tag value
    tagStr := strings.TrimPrefix(strings.TrimSuffix(tag.Value, "`"), "`")

    // Parse tags: key:"value" key2:"value2"
    // Use regex to extract key:"value" pairs
    re := regexp.MustCompile(`(\w+):"([^"]*)"`)
    matches := re.FindAllStringSubmatch(tagStr, -1)

    for _, match := range matches {
        if len(match) >= 3 {
            key := match[1]
            value := match[2]
            tags[key] = value
        }
    }

    return tags
}

// extractComments extracts comment text from CommentGroup
func extractComments(doc *ast.CommentGroup) []string {
    comments := make([]string, 0)

    if doc == nil || doc.List == nil {
        return comments
    }

    for _, comment := range doc.List {
        // Remove // or /* */ and trim whitespace
        text := strings.TrimPrefix(comment.Text, "//")
        text = strings.TrimPrefix(text, "/*")
        text = strings.TrimSuffix(text, "*/")
        text = strings.TrimSpace(text)

        if text != "" {
            comments = append(comments, text)
        }
    }

    return comments
}

// isExported checks if identifier starts with uppercase
func isExported(name string) bool {
    if len(name) == 0 {
        return false
    }
    return name[0] >= 'A' && name[0] <= 'Z'
}
```

**Implementation Notes**:
- formatExpr handles all common Go type patterns
- parseTags uses regex for robust parsing
- extractComments handles both `//` and `/* */` styles
- isExported is simple and fast

**Testing**: Create unit tests for each helper function

### Phase 4: Test Fixtures (1-2 hours)

Create these files in `modules/parser/testdata/`:

**testdata/simple.go**:
```go
package models

// User represents a system user
type User struct {
    ID   int
    Name string
}
```

**testdata/complex.go**:
```go
package models

// Order represents a customer order
type Order struct {
    ID       int
    UserID   int
    Items    []OrderItem
    Metadata map[string]interface{}
    Total    float64
}

// OrderItem represents an item in an order
type OrderItem struct {
    ProductID int
    Quantity  int
    Price     float64
}
```

**testdata/embedded.go**:
```go
package models

// Address represents a physical address
type Address struct {
    Street string
    City   string
    State  string
    ZIP    string
}

// Person represents a person
type Person struct {
    Name    string
    Address  // Embedded
}

// Employee represents an employee
type Employee struct {
    Person      // Embedded
    EmployeeID  string
    Department  string
}
```

**testdata/comments.go**:
```go
package models

// Product represents a product in inventory
type Product struct {
    // ID is the unique identifier
    ID int `json:"id" db:"id"`

    // Name is the product name
    Name string `json:"name" db:"name"`

    // Price is in cents
    Price int64 `json:"price" db:"price"`

    // InStock indicates availability
    InStock bool `json:"in_stock" db:"in_stock"`
}
```

**testdata/invalid.go**:
```go
package models

type BadStruct struct {
    ID int
    Name string
    // Intentional syntax error - missing closing brace
```

**Acceptance Criteria Check**:
- [ ] All 5 test fixture files created
- [ ] Each has valid Go syntax (except invalid.go)
- [ ] Covers various struct patterns

### Phase 5: Comprehensive Tests (2-3 hours)

**File**: `modules/parser/ast_parser_test.go`

Start with this structure:

```go
package parser

import (
    "path/filepath"
    "testing"
)

// Helper to get testdata path
func getTestdataPath(filename string) string {
    return filepath.Join("testdata", filename)
}

// TestParseFileSimple tests parsing a simple file
func TestParseFileSimple(t *testing.T) {
    parser := NewASTParser()

    path := getTestdataPath("simple.go")
    file, err := parser.ParseFile(path)

    if err != nil {
        t.Fatalf("ParseFile failed: %v", err)
    }
    if file == nil {
        t.Fatal("Expected non-nil file")
    }
    if file.Name.Name != "models" {
        t.Fatalf("Expected package 'models', got '%s'", file.Name.Name)
    }
}

// TestParseFileNotFound tests error handling for missing file
func TestParseFileNotFound(t *testing.T) {
    parser := NewASTParser()

    file, err := parser.ParseFile("/nonexistent/file.go")

    if err == nil {
        t.Fatal("Expected error for missing file")
    }
    if file != nil {
        t.Fatal("Expected nil file on error")
    }
}

// TestParseFileInvalid tests error handling for syntax errors
func TestParseFileInvalid(t *testing.T) {
    parser := NewASTParser()

    path := getTestdataPath("invalid.go")
    file, err := parser.ParseFile(path)

    if err == nil {
        t.Fatal("Expected error for invalid syntax")
    }
    if file != nil {
        t.Fatal("Expected nil file on syntax error")
    }
}

// TestExtractStructsSimple tests extracting from simple file
func TestExtractStructsSimple(t *testing.T) {
    parser := NewASTParser()

    file, _ := parser.ParseFile(getTestdataPath("simple.go"))
    structs, err := parser.ExtractStructs(file)

    if err != nil {
        t.Fatalf("ExtractStructs failed: %v", err)
    }
    if len(structs) != 1 {
        t.Fatalf("Expected 1 struct, got %d", len(structs))
    }
    if structs[0].Name != "User" {
        t.Fatalf("Expected 'User', got '%s'", structs[0].Name)
    }
    if len(structs[0].Fields) != 2 {
        t.Fatalf("Expected 2 fields, got %d", len(structs[0].Fields))
    }
}

// TestExtractStructsMultiple tests extracting multiple structs
func TestExtractStructsMultiple(t *testing.T) {
    parser := NewASTParser()

    file, _ := parser.ParseFile(getTestdataPath("complex.go"))
    structs, err := parser.ExtractStructs(file)

    if err != nil {
        t.Fatalf("ExtractStructs failed: %v", err)
    }
    if len(structs) != 2 {
        t.Fatalf("Expected 2 structs, got %d", len(structs))
    }
}

// TestExtractFieldTypes tests field type extraction
func TestExtractFieldTypes(t *testing.T) {
    parser := NewASTParser()

    file, _ := parser.ParseFile(getTestdataPath("complex.go"))
    structs, _ := parser.ExtractStructs(file)

    // Find Order struct
    var orderStruct *StructDefinition
    for _, s := range structs {
        if s.Name == "Order" {
            orderStruct = s
            break
        }
    }

    if orderStruct == nil {
        t.Fatal("Order struct not found")
    }

    // Verify field types
    tests := []struct {
        name string
        expectedType string
    }{
        {"ID", "int"},
        {"UserID", "int"},
        {"Items", "[]OrderItem"},
        {"Metadata", "map[string]interface{}"},
        {"Total", "float64"},
    }

    for _, tt := range tests {
        field := orderStruct.GetField(tt.name)
        if field == nil {
            t.Fatalf("Field %s not found", tt.name)
        }
        if field.Type != tt.expectedType {
            t.Fatalf("Field %s: expected type %s, got %s", tt.name, tt.expectedType, field.Type)
        }
    }
}

// TestExtractTags tests struct tag parsing
func TestExtractTags(t *testing.T) {
    parser := NewASTParser()

    file, _ := parser.ParseFile(getTestdataPath("comments.go"))
    structs, _ := parser.ExtractStructs(file)

    // Find Product struct
    var productStruct *StructDefinition
    for _, s := range structs {
        if s.Name == "Product" {
            productStruct = s
            break
        }
    }

    if productStruct == nil {
        t.Fatal("Product struct not found")
    }

    // Check ID field tags
    idField := productStruct.GetField("ID")
    if idField == nil {
        t.Fatal("ID field not found")
    }

    if idField.GetTag("json") != "id" {
        t.Fatalf("Expected json tag 'id', got '%s'", idField.GetTag("json"))
    }
    if idField.GetTag("db") != "id" {
        t.Fatalf("Expected db tag 'id', got '%s'", idField.GetTag("db"))
    }
}

// TestEmbeddedStructs tests embedded field detection
func TestEmbeddedStructs(t *testing.T) {
    parser := NewASTParser()

    file, _ := parser.ParseFile(getTestdataPath("embedded.go"))
    structs, _ := parser.ExtractStructs(file)

    // Find Employee struct
    var employeeStruct *StructDefinition
    for _, s := range structs {
        if s.Name == "Employee" {
            employeeStruct = s
            break
        }
    }

    if employeeStruct == nil {
        t.Fatal("Employee struct not found")
    }

    // Check for embedded Person field
    var hasEmbeddedPerson bool
    for _, f := range employeeStruct.Fields {
        if f.IsEmbedded && f.Type == "Person" {
            hasEmbeddedPerson = true
            break
        }
    }

    if !hasEmbeddedPerson {
        t.Fatal("Embedded Person field not found")
    }
}

// TestEmptyStruct tests handling of empty structs
func TestEmptyStruct(t *testing.T) {
    parser := NewASTParser()

    // Create inline test file
    // (or add to testdata)

    // Should not crash on empty struct
}

// TestParsePackage tests parsing multiple files
func TestParsePackage(t *testing.T) {
    parser := NewASTParser()

    dir := "testdata"
    files, err := parser.ParsePackage(dir)

    if err == nil && len(files) == 0 {
        t.Fatal("Expected to parse files from testdata")
    }
}

// BenchmarkParseFile benchmarks single file parsing
func BenchmarkParseFile(b *testing.B) {
    parser := NewASTParser()
    path := getTestdataPath("complex.go")

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        parser.ParseFile(path)
    }
}

// BenchmarkExtractStructs benchmarks struct extraction
func BenchmarkExtractStructs(b *testing.B) {
    parser := NewASTParser()
    file, _ := parser.ParseFile(getTestdataPath("complex.go"))

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        parser.ExtractStructs(file)
    }
}
```

**Acceptance Criteria Check**:
- [ ] Tests for parsing (valid, not found, invalid)
- [ ] Tests for struct extraction (simple, multiple)
- [ ] Tests for field details (types, tags, comments)
- [ ] Tests for edge cases (empty, embedded)
- [ ] Performance benchmarks included
- [ ] Run with -race flag: `go test -race ./modules/parser/`
- [ ] Coverage ≥85%: `go test -cover ./modules/parser/`

---

## VERIFICATION CHECKLIST

### Before Code Review

- [ ] All files created in correct location
- [ ] All code compiles: `go build ./modules/parser/`
- [ ] All tests pass: `go test ./modules/parser/`
- [ ] Tests pass with race flag: `go test -race ./modules/parser/`
- [ ] Coverage ≥85%: `go test -cover ./modules/parser/`
- [ ] Benchmark shows good performance
- [ ] No lint errors: `golint ./modules/parser/`
- [ ] Code formatted: `go fmt ./modules/parser/...`
- [ ] All acceptance criteria met (see below)

### Acceptance Criteria Verification

1. **Parse Valid Go Files**
   - [ ] TestParseFileSimple passes
   - [ ] ParseFile returns ast.File successfully
   - [ ] No errors on valid files

2. **Extract All Structs**
   - [ ] TestExtractStructsSimple passes (1 struct found)
   - [ ] TestExtractStructsMultiple passes (2 structs found)
   - [ ] ExtractStructs gets all structs without missing any

3. **Capture Field Details**
   - [ ] TestExtractFieldTypes passes
   - [ ] Field names extracted correctly
   - [ ] Field types identified correctly (string, int, *User, []int, map[string]interface{})
   - [ ] Field order preserved

4. **Handle Syntax Errors Gracefully**
   - [ ] TestParseFileInvalid passes
   - [ ] Returns error (not nil)
   - [ ] Error message includes file name
   - [ ] No panic occurs

5. **Parse 100+ Files/Second**
   - [ ] BenchmarkParseFile shows <10ms per file
   - [ ] BenchmarkExtractStructs is fast
   - [ ] Performance calculation: 100 files / (avg_time_per_file) ≥ 100

6. **Test Coverage >85%**
   - [ ] Run: `go test -coverprofile=coverage.out ./modules/parser/`
   - [ ] Check: `go tool cover -html=coverage.out`
   - [ ] Coverage percentage ≥85%

7. **Documentation with Examples**
   - [ ] API documented in code comments
   - [ ] Examples provided in comments
   - [ ] Helper functions documented

8. **No Memory Leaks**
   - [ ] Race detection: `go test -race ./modules/parser/` (pass)
   - [ ] No reported goroutine leaks
   - [ ] FileSet properly reused

---

## COMMIT STRATEGY

Commit frequently to show progress:

```bash
# After types.go
git add modules/parser/types.go
git commit -m "feat(parser): add type definitions for AST parser"

# After ast_parser.go
git add modules/parser/ast_parser.go
git commit -m "feat(parser): implement core AST parser"

# After ast_visitor.go
git add modules/parser/ast_visitor.go
git commit -m "feat(parser): add AST visitor pattern and helpers"

# After test fixtures
git add modules/parser/testdata/
git commit -m "test(parser): add comprehensive test fixtures"

# After tests
git add modules/parser/ast_parser_test.go
git commit -m "test(parser): add comprehensive unit tests"

# Final integration
git add modules/parser/parser.go  # Update main module if needed
git commit -m "feat(parser): integrate AST parser into module"
```

---

## COMMON PITFALLS TO AVOID

1. **NOT Reusing FileSet** (Critical Performance Issue)
   - ❌ Bad: Creating new FileSet for each file
   - ✓ Good: Single FileSet shared across all files

2. **Losing Error Context**
   - ❌ Bad: `return err` (original error only)
   - ✓ Good: `return fmt.Errorf("parsing %s: %w", filename, err)`

3. **Assuming Data Exists**
   - ❌ Bad: Accessing nil pointers without checking
   - ✓ Good: Check before access (`if field.Tag != nil { ... }`)

4. **Incomplete Type Handling**
   - ❌ Bad: Only handling *ast.Ident
   - ✓ Good: Handle all type variations (`*StarExpr`, `*ArrayType`, etc.)

5. **Forgetting Edge Cases**
   - ❌ Bad: Not handling empty structs
   - ✓ Good: Test and handle all edge cases

6. **Race Conditions in Tests**
   - ❌ Bad: Ignoring -race flag failures
   - ✓ Good: Run all tests with -race flag

---

## PERFORMANCE TARGETS

**Must Achieve**:
- Single file parse: <10ms
- 100 files parse: <1 second
- Test coverage: ≥85%

**Should Aim For**:
- Single file parse: <5ms
- 100 files parse: <500ms
- Test coverage: ≥92.5% (match Phase 1)

---

## GETTING HELP

### If You're Stuck

1. **Review the Design Doc**: `/Users/kousha/Sites/Local/GoMeta/reports/PO-016-architecture-design.md`
2. **Check Phase 1 Examples**: Look at similar code in Phase 1 modules
3. **Consult CLAUDE.md**: Development patterns and best practices
4. **Run Benchmarks**: `go test -bench=. ./modules/parser/`
5. **Check Coverage**: `go test -cover ./modules/parser/`

### Blockers

If you encounter blockers:
1. Document the issue
2. Escalate immediately (don't wait 30+ minutes)
3. Include: what you tried, what error you got, what you expect

---

## SUCCESS CRITERIA SUMMARY

✓ Implementation must:
- Parse valid Go files successfully
- Extract all struct declarations
- Capture field details (type, tags, comments)
- Handle errors gracefully
- Achieve 100+ files/second performance
- Have ≥85% test coverage
- Include comprehensive documentation
- Have zero race conditions
- Have zero memory leaks
- Pass code review (9.5/10 target)

✓ Code must:
- Follow CLAUDE.md patterns
- Have clear error messages
- Include helpful comments
- Pass linting
- Have no TODOs in final submission

---

**Status**: READY FOR IMPLEMENTATION

**Next Steps**:
1. Read design documents (1 hour)
2. Implement Phase 1 (types, 1-2 hours)
3. Implement Phase 2 (parser, 3-4 hours)
4. Implement Phase 3 (visitor, 2-3 hours)
5. Create Phase 4 (fixtures, 1-2 hours)
6. Write Phase 5 (tests, 2-3 hours)
7. Verify all criteria
8. Request code review

**Target Completion**: November 1-2, 2025

---

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
