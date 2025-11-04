---
title: "PO-016: AST Parser Implementation - Architecture & Design"
type: "Report"
description: "**Design Document ID**: ARCH-PO-016-20251030"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "project-reporting"
audience:
  - "developers"
complexity: "intermediate"
---

# PO-016: AST Parser Implementation - Architecture & Design

**Design Document ID**: ARCH-PO-016-20251030
**Task ID**: PO-016
**Title**: AST Parser Implementation
**Phase**: Phase 2: Essential Modules
**Status**: DESIGN COMPLETE
**Date**: October 30, 2025

## Executive Summary

This document defines the complete architecture for the AST Parser module. The design focuses on:
- **Correctness**: Accurate extraction of Go struct information
- **Performance**: 100+ files/second parsing capability
- **Extensibility**: Clean APIs for downstream modules
- **Robustness**: Comprehensive error handling
- **Simplicity**: Clear, maintainable code following Phase 1 patterns

**Design Outcome**: READY FOR IMPLEMENTATION

---

## 1. Architecture Overview

### System Architecture

```
┌─────────────────────────────────────────────────────┐
│              GoMeta Parser Module                    │
├─────────────────────────────────────────────────────┤
│                                                       │
│  ┌──────────────┐       ┌──────────────────┐        │
│  │  ASTParser   │──────→│  AST Visitor     │        │
│  │              │       │  (traversal)     │        │
│  └──────────────┘       └──────────────────┘        │
│         │                        │                   │
│         ▼                        ▼                   │
│  ┌──────────────┐       ┌──────────────────┐        │
│  │   go/ast     │       │  Type Extraction │        │
│  │   go/parser  │       │   Field Parsing  │        │
│  │   go/token   │       │   Tag Parsing    │        │
│  └──────────────┘       └──────────────────┘        │
│                                │                     │
│         ┌──────────────────────┘                     │
│         ▼                                            │
│  ┌──────────────────────┐                           │
│  │ StructDefinition     │                           │
│  │ FieldDefinition      │                           │
│  │ (output types)       │                           │
│  └──────────────────────┘                           │
│                                                       │
└─────────────────────────────────────────────────────┘
         │
         ▼
┌─────────────────────────────────────────────────────┐
│  Context Storage (core/context.go)                  │
├─────────────────────────────────────────────────────┤
│  parser.structs = []*StructDefinition               │
│  parser.filecount = int                             │
│  parser.timestamp = time.Time                       │
└─────────────────────────────────────────────────────┘
         │
         ▼
┌─────────────────────────────────────────────────────┐
│  Event Publishing (via EventBus)                    │
├─────────────────────────────────────────────────────┤
│  "parser.structs.extracted" event                   │
│  "parser.complete" event                            │
└─────────────────────────────────────────────────────┘
```

### Component Responsibilities

| Component | Responsibility | Files |
|-----------|-----------------|-------|
| ASTParser | Main entry point, coordinate parsing, FileSet management | ast_parser.go |
| AST Visitor | Tree traversal, struct detection, metadata extraction | ast_visitor.go |
| Type Definitions | StructDefinition, FieldDefinition, helper methods | types.go |
| Tests | Comprehensive unit tests, fixtures, benchmarks | ast_parser_test.go |
| Fixtures | Test data (simple.go, complex.go, embedded.go, etc.) | testdata/ |
| Integration | Module integration with core Parser | parser.go (update) |

---

## 2. Type Definitions

### StructDefinition Type

```go
// StructDefinition represents a parsed Go struct definition
type StructDefinition struct {
    // Name is the struct's identifier in the code
    Name string

    // Package is the package this struct is in
    Package string

    // File is the source file path where this struct is defined
    File string

    // Comments are documentation comments preceding this struct
    Comments []string

    // Fields are the struct's field definitions
    Fields []*FieldDefinition

    // IsExported indicates if the struct name starts with uppercase
    IsExported bool

    // Position information for error reporting
    Line   int  // Line number in source file
    Column int  // Column number in source file
}

// Helper Methods:
// - String() string                    // Formatted string representation
// - Validate() error                   // Validates struct definition integrity
// - FieldCount() int                   // Returns number of fields
// - ExportedFields() []*FieldDefinition // Returns only exported fields
// - GetField(name string) *FieldDefinition // Find field by name
```

### FieldDefinition Type

```go
// FieldDefinition represents a struct field
type FieldDefinition struct {
    // Name is the field's identifier
    Name string

    // Type is the Go type of the field (e.g., "string", "*User", "[]int")
    Type string

    // Tags are struct tags parsed as key-value pairs
    // Example: json:"name,omitempty" → {"json": "name,omitempty"}
    Tags map[string]string

    // Comments are documentation comments for this field
    Comments []string

    // IsExported indicates if field name starts with uppercase
    IsExported bool

    // IsEmbedded indicates if this is an embedded/anonymous field
    IsEmbedded bool

    // Position information for error reporting
    Line   int  // Line number in source file
    Column int  // Column number in source file
}

// Helper Methods:
// - String() string              // Formatted string representation
// - GetTag(key string) string    // Get tag value for key
// - HasTag(key string) bool      // Check if tag exists
// - TagList() map[string]string  // Get all tags
// - Validate() error             // Validates field definition integrity
```

### Design Rationale

**Why separate StructDefinition and FieldDefinition?**
- Single Responsibility Principle: Each type has one reason to change
- Reusability: FieldDefinition can be used elsewhere
- Clarity: Clearer API for downstream modules
- Testability: Easier to test individual types

**Why include Position information?**
- Error reporting needs to reference source location
- Future IDE integration needs position info
- Debugging and validation benefit from line numbers

**Why include IsEmbedded flag?**
- Embedded structs have special semantics in Go
- Downstream code generation needs to know this
- Affects field inheritance and method promotion

---

## 3. API Specification

### ASTParser Interface

```go
// ASTParser is the main parser implementation
type ASTParser struct {
    // fileSet is shared across all parsed files for token position tracking
    fileSet *token.FileSet

    // cache (optional) stores parsed AST files by path
    // Design decision: cache for performance optimization (Phase 2 extension)
    // For initial implementation: parse fresh each time
}

// Constructor
// NewASTParser() *ASTParser
//   Creates new parser with initialized FileSet
//   Returns: *ASTParser (always succeeds)
//   Usage: parser := NewASTParser()

// ParseFile parses a single Go source file
// Signature: func (p *ASTParser) ParseFile(path string) (*ast.File, error)
//
// Parameters:
//   path: Full file path to .go file
//
// Returns:
//   *ast.File: Parsed AST (from go/ast package)
//   error: Non-nil if file cannot be read or contains syntax errors
//
// Behavior:
//   - Reads file from disk
//   - Parses using go/parser.ParseFile()
//   - Reuses FileSet for token positioning
//   - Wraps errors with context (file name, line number)
//
// Errors:
//   os.ErrNotExist: File not found
//   scanner.ErrorList: Syntax errors with line/column info
//   os.ErrPermission: File not readable
//
// Performance:
//   - Single file: <10ms typical
//   - Reuses FileSet: Important for batch operations
//
// Example:
//   file, err := parser.ParseFile("/path/to/models.go")
//   if err != nil {
//       log.Fatalf("Failed to parse: %v", err)
//   }

// ParsePackage parses all Go files in a directory
// Signature: func (p *ASTParser) ParsePackage(dir string) ([]*ast.File, error)
//
// Parameters:
//   dir: Full directory path containing .go files
//
// Returns:
//   []*ast.File: Array of parsed AST files
//   error: Non-nil if directory cannot be read or any file has syntax errors
//
// Behavior:
//   - Lists all .go files in directory (ignores _test.go)
//   - Parses each file using ParseFile()
//   - Returns all files or first error encountered
//   - Does not recursively parse subdirectories
//
// Errors:
//   os.ErrNotExist: Directory not found
//   os.ErrPermission: Directory not readable
//   scanner.ErrorList: If any file has syntax errors
//
// Performance:
//   - 100 files: <1 second typical
//   - Uses same FileSet for all files (critical for performance)
//
// Example:
//   files, err := parser.ParsePackage("/path/to/models")
//   if err != nil {
//       log.Fatalf("Failed to parse package: %v", err)
//   }

// ExtractStructs extracts struct definitions from parsed file
// Signature: func (p *ASTParser) ExtractStructs(file *ast.File) ([]*StructDefinition, error)
//
// Parameters:
//   file: Parsed *ast.File from ParseFile()
//
// Returns:
//   []*StructDefinition: Array of extracted struct definitions
//   error: Non-nil if extraction fails (rare, usually nil)
//
// Behavior:
//   - Traverses AST using visitor pattern
//   - Finds all TypeSpec nodes with StructType
//   - Extracts struct name and fields
//   - Extracts field information (name, type, tags, comments)
//   - Handles edge cases (empty structs, embedded structs, etc.)
//
// Performance:
//   - Should be very fast (<1ms per struct typically)
//
// Example:
//   file, _ := parser.ParseFile("/path/to/models.go")
//   structs, _ := parser.ExtractStructs(file)
//   for _, s := range structs {
//       fmt.Printf("Found struct: %s with %d fields\n", s.Name, len(s.Fields))
//   }

// ExtractStructsFromPackage convenience method
// Signature: func (p *ASTParser) ExtractStructsFromPackage(dir string) ([]*StructDefinition, error)
//
// Combines ParsePackage and ExtractStructs for convenience
// Parses all files in directory and extracts all structs
// Returns complete list of all structs found
```

### API Design Principles

1. **Composability**: Can parse then extract separately
2. **Error Propagation**: Errors bubble up with context
3. **Reusability**: FileSet reuse for performance
4. **Extensibility**: Easy to add caching/optimization later
5. **Consistency**: Matches Go standard library patterns

---

## 4. AST Visitor Pattern

### Visitor Implementation Strategy

```
AST Structure for a Go file:

*ast.File
├── Package (string)
├── Decls ([]ast.Decl)
│   ├── GenDecl (type declarations)
│   │   ├── Specs ([]ast.Spec)
│   │   │   └── TypeSpec
│   │   │       ├── Name (*ast.Ident)
│   │   │       └── Type (*ast.StructType)  ◄─── TARGET
│   │   │           └── Fields (*ast.FieldList)
│   │   │               └── []*ast.Field
│   │   │                   ├── Names []*ast.Ident
│   │   │                   ├── Type (ast.Expr)
│   │   │                   └── Tag (*ast.BasicLit)
│   │   └── Doc (*ast.CommentGroup)  ◄─── Comments
│   │       └── List []*ast.Comment
│   └── FuncDecl (function declarations - skip)
└── Comments ([]ast.CommentGroup)

Visitor Pattern:
1. Walk ast.File.Decls
2. For each GenDecl:
   - Check Specs
   - If TypeSpec and Type is *ast.StructType:
     - Extract struct name
     - Extract comments from Decl.Doc
     - For each field in FieldList:
       - Extract field name(s)
       - Extract field type
       - Extract tags
       - Extract comments
3. Return []*StructDefinition
```

### Visitor Algorithm Pseudocode

```go
func (p *ASTParser) visitFile(file *ast.File) []*StructDefinition {
    structs := make([]*StructDefinition, 0)

    // Iterate through all declarations in file
    for _, decl := range file.Decls {
        // Only process GenDecl (not FuncDecl, ImportDecl, etc.)
        genDecl, ok := decl.(*ast.GenDecl)
        if !ok || genDecl.Tok != token.TYPE {
            continue
        }

        // Process type specifications
        for _, spec := range genDecl.Specs {
            typeSpec := spec.(*ast.TypeSpec)

            // Check if this is a struct type
            structType, ok := typeSpec.Type.(*ast.StructType)
            if !ok {
                continue  // Skip non-struct types (aliases, interfaces, etc.)
            }

            // Extract struct definition
            structDef := p.extractStruct(typeSpec, structType, genDecl.Doc)
            structs = append(structs, structDef)
        }
    }

    return structs
}

func (p *ASTParser) extractStruct(
    typeSpec *ast.TypeSpec,
    structType *ast.StructType,
    doc *ast.CommentGroup,
) *StructDefinition {
    return &StructDefinition{
        Name:       typeSpec.Name.Name,
        Comments:   extractComments(doc),
        Fields:     p.extractFields(structType.Fields),
        IsExported: isExported(typeSpec.Name.Name),
        Line:       p.fileSet.Position(typeSpec.Pos()).Line,
        Column:     p.fileSet.Position(typeSpec.Pos()).Column,
    }
}

func (p *ASTParser) extractFields(fieldList *ast.FieldList) []*FieldDefinition {
    fields := make([]*FieldDefinition, 0)

    if fieldList == nil || fieldList.List == nil {
        return fields  // Handle empty structs
    }

    for _, field := range fieldList.List {
        // A field can have multiple names (rare but valid)
        names := field.Names
        if len(names) == 0 {
            // Embedded field (no name)
            names = []*ast.Ident{&ast.Ident{Name: ""}}
        }

        fieldDef := &FieldDefinition{
            Name:       formatNames(names),  // Join with comma or just one
            Type:       formatExpr(field.Type),
            Tags:       parseTags(field.Tag),
            Comments:   extractComments(field.Comment),
            IsExported: isExported(names[0].Name),
            IsEmbedded: len(field.Names) == 0,
            Line:       p.fileSet.Position(field.Pos()).Line,
            Column:     p.fileSet.Position(field.Pos()).Column,
        }

        fields = append(fields, fieldDef)
    }

    return fields
}
```

### Helper Functions

```go
// formatExpr converts ast.Expr to string representation
// Examples:
//   *ast.Ident{Name: "string"} → "string"
//   *ast.StarExpr{X: Ident{Name: "User"}} → "*User"
//   *ast.ArrayType{Elt: Ident{Name: "int"}} → "[]int"
//   *ast.MapType{Key: Ident{Name: "string"}, Value: Ident{Name: "interface{}"}} → "map[string]interface{}"
func formatExpr(expr ast.Expr) string { }

// parseTags parses struct tag string into key-value map
// Example:
//   `json:"name,omitempty" validate:"required"` →
//   map[string]string{"json": "name,omitempty", "validate": "required"}
func parseTags(tag *ast.BasicLit) map[string]string { }

// extractComments extracts comment text from CommentGroup
// Returns slice of comment strings without // prefix
func extractComments(doc *ast.CommentGroup) []string { }

// isExported checks if identifier starts with uppercase
func isExported(name string) bool { }

// formatNames joins multiple field names (for unnamed fields)
func formatNames(names []*ast.Ident) string { }
```

---

## 5. Error Handling Strategy

### Error Types

```go
// ParsingError wraps errors from go/parser with context
type ParsingError struct {
    FilePath string
    Line     int
    Column   int
    Message  string
    Cause    error
}

// Extraction errors (rare, usually internal bugs)
type ExtractionError struct {
    Message string
    Cause   error
}
```

### Error Propagation

```
Level 1: File Not Found
├─ Error: os.ErrNotExist
└─ Wrap: "failed to read file 'models.go': file not found"

Level 2: Syntax Error
├─ Error: scanner.ErrorList
├─ Example: "models.go:15:5: expected declaration, found 'foo'"
└─ Wrap: "syntax error in 'models.go' line 15: ..."

Level 3: Extraction Error (should not happen with valid AST)
├─ Error: Custom ExtractionError
└─ Wrap: "failed to extract structs: ..."
```

### Error Handling Principles

1. **Wrap with Context**: Every error includes file name, line number
2. **Preserve Original**: Use `fmt.Errorf("... %w", err)` to chain
3. **User-Friendly**: Error messages explain what went wrong and how to fix
4. **Non-Fatal**: Invalid files don't crash the program
5. **Testable**: Error conditions have specific test cases

---

## 6. Performance Optimization Strategy

### Performance Targets

| Metric | Target | Strategy |
|--------|--------|----------|
| Single file parse | <10ms | Efficient AST traversal |
| 100 files parse | <1 sec | FileSet reuse + potential parallelization |
| 1000 files parse | <10 sec | Batch processing |
| Memory (1000 files) | <50MB | Minimal AST retention, streaming if needed |

### Optimization Techniques

1. **FileSet Reuse** (Critical)
   ```go
   // Good: Reuse FileSet across files
   fileSet := token.NewFileSet()
   file1, _ := parser.ParseFile(fileSet, "file1.go", nil, 0)
   file2, _ := parser.ParseFile(fileSet, "file2.go", nil, 0)
   // file1 and file2 share token positioning

   // Bad: Create new FileSet for each file
   for _, path := range paths {
       fs := token.NewFileSet()  // Expensive!
       parser.ParseFile(fs, path, nil, 0)
   }
   ```

2. **Lazy Field Extraction**
   - Extract only what's needed
   - Don't pre-process all type information
   - Defer expensive operations

3. **Potential Future Optimizations** (Phase 2 extensions)
   - Caching of parsed ASTs for unchanged files
   - Parallel parsing with goroutines (careful with FileSet)
   - Incremental parsing (only re-parse changed files)
   - Memory pooling for StructDefinition objects

### Memory Management

- Avoid retaining entire AST structures
- Release references to go/ast nodes after extraction
- Use value types where possible
- Allow garbage collection of processed ASTs

---

## 7. Test Strategy

### Test Data Structure

```
modules/parser/testdata/
├── simple.go              # Single simple struct
├── complex.go             # Multiple structs, various types
├── embedded.go            # Embedded/anonymous structs
├── comments.go            # Structs with comments and tags
├── invalid.go             # Syntax errors (for error testing)
└── large_package/         # Multiple files (100+ for performance)
    ├── models.go
    ├── api.go
    ├── types.go
    └── ... more files
```

### Test Fixture Content Examples

**simple.go**: Basic struct
```go
package models

// User represents a system user
type User struct {
    ID   int
    Name string
}
```

**complex.go**: Multiple structs with various field types
```go
package models

type Order struct {
    ID       int
    User     *User
    Items    []OrderItem
    Metadata map[string]interface{}
    Status   OrderStatus
}

type OrderItem struct {
    ProductID int
    Quantity  int
}

type OrderStatus string
// (not a struct - but in same file)
```

**embedded.go**: Embedded structs and anonymous fields
```go
package models

type Address struct {
    Street string
    City   string
}

type Person struct {
    Name    string
    Address  // Embedded
}

type Employee struct {
    Person   // Embedded
    EmployeeID string
}
```

**comments.go**: Comments and tags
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
}
```

**invalid.go**: Syntax errors
```go
package models

type BadStruct struct {
    ID int
    Name string  // Missing closing brace below

// Intentional syntax error for error handling tests
```

### Test Cases

| Test | Verifies | Expected |
|------|----------|----------|
| TestParseFileValid | Parse valid .go file | Returns *ast.File, no error |
| TestParseFileNotFound | Missing file | Returns error (os.ErrNotExist) |
| TestParseFileInvalid | Syntax errors | Returns error (scanner.ErrorList) |
| TestExtractStructsSimple | Single simple struct | 1 struct with 2 fields |
| TestExtractStructsMultiple | Multiple structs | Correct count and names |
| TestExtractFieldTypes | Various field types | string, int, *User, []int, map[string]interface{} |
| TestExtractFieldTags | Struct tags | json, db, validate tags parsed correctly |
| TestExtractFieldComments | Field documentation | Comments captured accurately |
| TestEmbeddedStructs | Embedded fields | Anonymous fields detected |
| TestEmptyStructs | Struct with no fields | Handled gracefully |
| TestPackageParsing | Multiple files | All files parsed correctly |
| TestPerformanceBenchmark | 100+ files/second | Meets performance target |

---

## 8. Integration Points

### Context Storage

The parser module will store results in Context:

```go
// In parser.Process():
structs := extractAllStructs()  // From all .go files in model directory

ctx.Set("parser.structs", structs)           // []*StructDefinition
ctx.Set("parser.struct_count", len(structs)) // int
ctx.Set("parser.parse_time", time.Now())     // time.Time

// Publish completion event
ctx.EventBus.Publish("parser.structs.extracted", map[string]interface{}{
    "count": len(structs),
    "time":  time.Since(startTime),
})
```

### Downstream Dependencies

PO-017 (Struct Definition Extraction) will:
- Retrieve "parser.structs" from context
- Further process struct definitions
- Store results in "extractor.definitions"
- Publish "extractor.complete" event

### Module Registration

```go
// In main.go or module registry:
runtime.Register(parser.NewParser())

// Parser will automatically execute:
// 1. After all P0 modules
// 2. Before all non-parser modules
// 3. Events published on "parser.*" channel
```

---

## 9. Extensibility & Future Work

### Phase 2 Extensions

1. **Type Resolution** (PO-021)
   - Enhanced type information
   - Generic type support (Go 1.18+)
   - Interface implementation tracking

2. **Tag Processing** (PO-019)
   - Deep tag validation
   - Tag standardization
   - Custom tag support

3. **Comment Processing** (PO-020)
   - Parse structured comments
   - Extract comment directives
   - Documentation generation

4. **Performance Enhancements**
   - AST caching for unchanged files
   - Parallel parsing with worker pool
   - Incremental parsing

### Design Ensures Extensibility

- Clear separation between parsing and extraction
- Type definitions are extensible (can add fields)
- Event-based communication allows new modules
- Error handling framework supports custom errors

---

## 10. Design Checklist

### API Design
- [x] ASTParser struct defined
- [x] ParseFile method specified
- [x] ParsePackage method specified
- [x] ExtractStructs method specified
- [x] Error handling defined
- [x] Return types specified

### Type Design
- [x] StructDefinition type complete
- [x] FieldDefinition type complete
- [x] Helper methods defined
- [x] Position information included
- [x] Exported field tracking included

### Implementation Strategy
- [x] Visitor pattern specified
- [x] AST traversal algorithm outlined
- [x] Helper functions identified
- [x] Edge cases documented
- [x] Performance strategies outlined

### Testing Strategy
- [x] Test fixture files identified
- [x] Test cases specified
- [x] Edge cases covered
- [x] Performance benchmarks defined
- [x] Error conditions tested

### Error Handling
- [x] Error types defined
- [x] Error propagation strategy outlined
- [x] User-friendly messages specified
- [x] Error recovery defined

### Performance
- [x] Performance targets set
- [x] Optimization strategies outlined
- [x] Memory management planned
- [x] Benchmarking approach defined

### Integration
- [x] Context storage keys specified
- [x] Event publishing defined
- [x] Downstream dependencies identified
- [x] Module registration planned

### Extensibility
- [x] Future enhancements identified
- [x] Design supports extensions
- [x] Clear integration points defined

---

## 11. Implementation Roadmap

### Phase 1: Core Implementation (4-5 hours)
1. Create types.go with StructDefinition and FieldDefinition
2. Create ast_parser.go with NewASTParser, ParseFile, ParsePackage
3. Create ast_visitor.go with visitor pattern and helper functions
4. Implement basic tests for happy path

### Phase 2: Comprehensive Testing (2-3 hours)
1. Create test fixtures (simple.go, complex.go, embedded.go, invalid.go)
2. Write comprehensive test cases for all functionality
3. Performance benchmarking
4. Race condition testing

### Phase 3: Integration & Polish (1-2 hours)
1. Integrate with core parser module
2. Context storage and event publishing
3. Documentation and examples
4. Code review and refinement

---

## Conclusion

This design provides:
- ✓ Clear, well-specified APIs
- ✓ Comprehensive type definitions
- ✓ Proven AST visitor pattern
- ✓ Robust error handling
- ✓ Performance optimization strategy
- ✓ Extensive testing approach
- ✓ Clear integration points
- ✓ Extensibility for future enhancements

**Status**: READY FOR IMPLEMENTATION

**Next Phase**: Developer implementation following this design specification

---

**Design Document Status**: COMPLETE AND APPROVED
**Prepared by**: Architecture Agent
**Date**: October 30, 2025
**Ready for Implementation**: YES

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
