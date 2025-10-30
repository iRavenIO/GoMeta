---
title: "PO-018 Annotation Parser - Product Manager Acceptance Criteria"
type: "acceptance-criteria"
description: "Detailed acceptance criteria and test scenarios for annotation parser implementation"
date: 2025-10-30
phase: "Phase 2 - Essential Modules"
task: "PO-018"
priority: "P0 (Critical)"
status: "REVIEW"
role: "Product Manager"
---

# PO-018 Annotation Parser - Acceptance Criteria

**Task**: Parse special directive comments from Go source files
**Directives**: @model, @table, @http, @policy
**Quality Target**: 80%+ test coverage, 9.5/10 code review

---

## Detailed Acceptance Criteria

### Criterion 1: @model Directive Parsing

**Scenario**: Struct with @model directive indicating model name

**Format**: `// @model: <name>`

**Valid Examples**:
```go
// @model: User
// @model: Product
// @model: Order
```

**Invalid Examples**:
```go
// @model:               (missing value)
// @model User           (missing colon)
// @model: User Product  (multiple values not allowed)
```

**Expected Behavior**:
- Extract directive name: "model"
- Extract value: "User" (or given value)
- Set Properties to empty map
- Return successfully with no errors

**Test Cases**:
- [ ] `test_parse_model_simple` - Parse simple model directive
- [ ] `test_parse_model_with_spaces` - Handle leading/trailing spaces
- [ ] `test_parse_model_mixed_case` - Handle @Model (capitalized)
- [ ] `test_parse_model_missing_value` - Error when value missing
- [ ] `test_parse_model_multiple_values` - Error when multiple values

**Pass Condition**:
```
Annotation.Name == "model"
Annotation.Value == "<expected_value>"
Annotation.Properties == {} (empty)
Annotation.Raw == original_line
Error == nil (for valid cases)
```

---

### Criterion 2: @table Directive Parsing

**Scenario**: Struct with @table directive indicating database table name

**Format**: `// @table: <name>` or `// @table: <name> key=value ...`

**Valid Examples**:
```go
// @table: users
// @table: users schema=public
// @table: users schema=public pk=id
// @table: orders name=orders schema=public
```

**Invalid Examples**:
```go
// @table:                 (missing value)
// @table users            (missing colon)
// @table: users schema    (incomplete key=value)
// @table: users schema=   (empty property value)
```

**Expected Behavior**:
- Extract directive name: "table"
- Extract value: "users" (first value)
- Parse key=value properties: {"schema": "public", "pk": "id"}
- Return successfully with no errors

**Test Cases**:
- [ ] `test_parse_table_simple` - Parse simple table directive
- [ ] `test_parse_table_with_schema` - Parse with schema property
- [ ] `test_parse_table_multiple_properties` - Parse multiple key=value pairs
- [ ] `test_parse_table_missing_value` - Error when value missing
- [ ] `test_parse_table_incomplete_property` - Error when property missing value
- [ ] `test_parse_table_property_order` - Properties in any order
- [ ] `test_parse_table_with_spaces` - Handle spaces around properties

**Pass Condition**:
```
Annotation.Name == "table"
Annotation.Value == "users"
Annotation.Properties["schema"] == "public"
Annotation.Properties["pk"] == "id"
len(Annotation.Properties) == (number of properties)
Error == nil (for valid cases)
```

---

### Criterion 3: @http Directive Parsing

**Scenario**: Struct with @http directive indicating HTTP endpoints

**Format**: `// @http: <method> <path>` or multiple routes

**Valid Examples**:
```go
// @http: GET /api/users
// @http: POST /api/users
// @http: GET /api/users/:id PUT /api/users/:id
// @http: /api/users method=GET path=/api/users
```

**Invalid Examples**:
```go
// @http:                   (missing route)
// @http /api/users         (missing colon)
// @http: /api/users        (missing method)
// @http: method=           (empty method value)
```

**Expected Behavior**:
- Extract directive name: "http"
- Extract value: first route/method combination
- Parse multiple routes when separated by commas or spaces
- Parse key=value properties if present
- Return successfully with no errors

**Note**: @http can appear multiple times for different routes

**Test Cases**:
- [ ] `test_parse_http_simple_get` - Parse simple GET route
- [ ] `test_parse_http_simple_post` - Parse simple POST route
- [ ] `test_parse_http_multiple_methods` - Multiple methods on same route
- [ ] `test_parse_http_with_path_params` - Routes with :id parameters
- [ ] `test_parse_http_with_properties` - Parse method=GET path=/api
- [ ] `test_parse_http_missing_route` - Error when route missing
- [ ] `test_parse_http_multiple_directives` - Multiple @http lines

**Pass Condition**:
```
Annotation.Name == "http"
Annotation.Value contains expected route
(for multiple @http lines): AnnotationSet.HTTP is []Annotation with all routes
Error == nil (for valid cases)
```

---

### Criterion 4: @policy Directive Parsing

**Scenario**: Struct with @policy directive indicating access policies

**Format**: `// @policy: <policy_name>` or `// @policy: role=admin permission=write`

**Valid Examples**:
```go
// @policy: authenticated
// @policy: admin
// @policy: authenticated role=admin
// @policy: authenticated role=admin permission=write
```

**Invalid Examples**:
```go
// @policy:                (missing value)
// @policy authenticated    (missing colon)
// @policy: role=           (empty property value)
```

**Expected Behavior**:
- Extract directive name: "policy"
- Extract value: policy name
- Parse key=value properties (role, permission, etc.)
- Return successfully with no errors

**Note**: @policy can appear multiple times for different policies

**Test Cases**:
- [ ] `test_parse_policy_simple` - Parse simple policy name
- [ ] `test_parse_policy_with_role` - Parse with role property
- [ ] `test_parse_policy_with_permission` - Parse with permission property
- [ ] `test_parse_policy_multiple_properties` - Multiple key=value pairs
- [ ] `test_parse_policy_missing_value` - Error when value missing
- [ ] `test_parse_policy_multiple_directives` - Multiple @policy lines

**Pass Condition**:
```
Annotation.Name == "policy"
Annotation.Value == expected_policy
Annotation.Properties["role"] == expected_role
Annotation.Properties["permission"] == expected_permission
Error == nil (for valid cases)
```

---

### Criterion 5: Multiple Directives Per Struct

**Scenario**: Single struct with multiple different directive types

**Format**: Multiple comment lines with different directives

**Valid Example**:
```go
// @model: User
// @table: users schema=public
// @http: GET /api/users POST /api/users/:id
// @policy: authenticated role=admin
type User struct {
    ID uint
}
```

**Expected Behavior**:
- Parse all directives from comment slice
- Group by type into AnnotationSet
- Return complete AnnotationSet with all populated fields
- Each directive independently validated

**Test Cases**:
- [ ] `test_parse_all_directives_together` - Parse all 4 types in one struct
- [ ] `test_parse_partial_directives` - Parse subset of directives
- [ ] `test_parse_directives_any_order` - Directives in any order
- [ ] `test_parse_no_directives` - No directives returns empty AnnotationSet

**Pass Condition**:
```
AnnotationSet.Model != nil
AnnotationSet.Table != nil
AnnotationSet.HTTP != nil && len(AnnotationSet.HTTP) > 0
AnnotationSet.Policy != nil && len(AnnotationSet.Policy) > 0
All annotations parsed correctly
```

---

### Criterion 6: Directive Syntax Validation

**Scenario**: Invalid directive syntax is rejected with clear error

**Invalid Patterns**:
- Malformed directive: `// @ model: User` (space after @)
- Wrong separator: `// @model = User` (equals instead of colon)
- Unknown directive: `// @unknown: value` (not one of 4 types)
- Incomplete property: `// @table: users schema` (missing =value)
- Empty directive: `// @: value` (no name after @)

**Expected Behavior**:
- Detect invalid syntax
- Return error with descriptive message
- Include line number in error (if available)
- Suggest fix (if possible)

**Error Message Format**:
```
invalid directive syntax: expected '@<name>: <value>' but got '<actual>'
Line: <line_number>
Suggestion: Remove space after @ character
```

**Test Cases**:
- [ ] `test_validate_unknown_directive` - Reject unknown directive names
- [ ] `test_validate_wrong_separator` - Reject wrong separator
- [ ] `test_validate_incomplete_property` - Reject incomplete key=value
- [ ] `test_validate_empty_directive_name` - Reject empty name
- [ ] `test_validate_malformed_syntax` - Reject clearly malformed syntax
- [ ] `test_validate_special_characters` - Reject invalid characters

**Pass Condition**:
```
Error != nil (for invalid cases)
Error.Error() contains descriptive message
No partial/incorrect parsing occurs
```

---

### Criterion 7: Key=Value Property Parsing

**Scenario**: Directives with key=value properties are correctly parsed

**Valid Property Examples**:
```go
// @table: users schema=public
// @table: users schema=public pk=id version=2
// @http: method=GET path=/api/users timeout=30s
// @policy: role=admin permission=write:read:delete
```

**Property Parsing Rules**:
1. Format: `key=value`
2. Keys are alphanumeric + underscore
3. Values can contain alphanumeric, symbols, paths
4. Multiple properties separated by space or comma
5. No spaces around `=` sign

**Expected Behavior**:
- Split each property on `=`
- Validate key format (alphanumeric + underscore)
- Trim whitespace from key and value
- Store in Properties map
- Preserve original value format

**Test Cases**:
- [ ] `test_parse_properties_single` - Parse one property
- [ ] `test_parse_properties_multiple` - Parse multiple properties
- [ ] `test_parse_properties_with_paths` - Parse paths as values
- [ ] `test_parse_properties_with_numbers` - Parse numeric values
- [ ] `test_parse_properties_case_sensitive` - Keys/values are case-sensitive
- [ ] `test_parse_properties_no_spaces` - Reject spaces around =
- [ ] `test_parse_properties_empty_value` - Error on empty property value

**Pass Condition**:
```
Properties["key"] == "value"
len(Properties) == expected_count
All key=value pairs parsed correctly
Invalid properties return error
```

---

### Criterion 8: Non-Consecutive Directive Lines

**Scenario**: Comments between directives don't break parsing

**Valid Example**:
```go
// User represents a system user
// @model: User
//
// @table: users schema=public
// This is a database table
type User struct {
    ID uint
}
```

**Expected Behavior**:
- Parse all directive lines regardless of position
- Ignore non-directive comment lines
- Ignore empty comment lines
- Preserve all directive information

**Test Cases**:
- [ ] `test_parse_non_consecutive_directives` - Directives separated by comments
- [ ] `test_parse_empty_comment_lines` - Empty // lines between directives
- [ ] `test_parse_mixed_comment_types` - Regular comments + directives

**Pass Condition**:
```
All directives found and parsed
Non-directive comments ignored
Result unchanged vs consecutive case
```

---

### Criterion 9: Directive Integration with StructDefinition

**Scenario**: Parsed annotations are properly stored in StructDefinition

**Expected Behavior**:
- StructDefinition has `Annotations *AnnotationSet` field
- Annotations populated during struct parsing
- Nil when no annotations present (backwards compatible)
- Accessible via struct field

**Integration Points**:
- AST Parser extracts comments → StructDefinition.Comments
- Annotation Parser processes comments → StructDefinition.Annotations
- Other modules can access annotations via StructDefinition

**Test Cases**:
- [ ] `test_struct_definition_has_annotations_field` - Field exists and accessible
- [ ] `test_struct_definition_annotations_populated` - Annotations set correctly
- [ ] `test_struct_definition_no_annotations` - Nil when not present
- [ ] `test_struct_definition_annotations_accessible` - Can read from field

**Pass Condition**:
```
StructDefinition.Annotations != nil (when directives present)
StructDefinition.Annotations == nil (when no directives)
All annotation data correctly accessible
No regressions in existing StructDefinition functionality
```

---

### Criterion 10: Edge Cases and Error Handling

**Scenario**: Unusual but valid inputs are handled gracefully

**Edge Cases**:
```go
// @model: User123_v2
// @table: "public.users"
// @http: /api/v1/users/:id/:action
// @policy: role.admin.super role.user.standard
```

**Expected Behavior**:
- Handle alphanumeric + underscore + numbers in values
- Handle quoted values if needed
- Handle path parameters (:id, :action)
- Handle dot notation (role.admin)
- No crashes on unexpected input
- Graceful error or acceptance

**Test Cases**:
- [ ] `test_edge_case_alphanumeric_values` - Parse values with numbers
- [ ] `test_edge_case_quoted_values` - Handle quoted strings
- [ ] `test_edge_case_path_parameters` - Parse :id style parameters
- [ ] `test_edge_case_dot_notation` - Parse role.admin style values
- [ ] `test_edge_case_very_long_value` - Handle long directive values
- [ ] `test_edge_case_unicode_handling` - Handle unicode in values
- [ ] `test_edge_case_empty_comment_list` - Handle nil/empty comments

**Pass Condition**:
```
No panics on any input
Error handling for invalid cases
Graceful behavior for edge cases
Clear error messages when needed
```

---

## Test Scenario Matrix

| Test Category | Test Case | Input | Expected Output | Pass Criteria |
|---|---|---|---|---|
| @model | Simple | `// @model: User` | Name="model", Value="User" | ✓ |
| @model | With spaces | `// @model:  User  ` | Name="model", Value="User" | ✓ |
| @model | Missing value | `// @model:` | Error | Error != nil |
| @table | Simple | `// @table: users` | Name="table", Value="users" | ✓ |
| @table | With property | `// @table: users schema=public` | Properties["schema"]="public" | ✓ |
| @table | Multiple props | `// @table: users pk=id schema=public` | len(Properties)=2 | ✓ |
| @http | GET route | `// @http: GET /api/users` | Value contains route | ✓ |
| @http | Multiple | 2x lines | AnnotationSet.HTTP length=2 | ✓ |
| @policy | Simple | `// @policy: admin` | Name="policy", Value="admin" | ✓ |
| @policy | Multiple | 2x lines | AnnotationSet.Policy length=2 | ✓ |
| Integration | All 4 types | All directives | All fields populated | ✓ |
| Validation | Unknown | `// @unknown: val` | Error | Error != nil |
| Properties | Parsing | `schema=public` | map["schema"]="public" | ✓ |
| Edge Case | Long value | Long string | Parsed correctly | ✓ |

---

## Success Metrics

### Code Implementation
- [ ] All directive types parse correctly
- [ ] Property parsing works for all cases
- [ ] Validation catches all invalid syntax
- [ ] Integration with StructDefinition complete
- [ ] Zero panics on edge cases

### Testing
- [ ] ≥80% test coverage (target: ≥85%)
- [ ] 20+ test cases written and passing
- [ ] All edge cases covered
- [ ] No flaky tests

### Code Quality
- [ ] Code review score ≥9.0/10
- [ ] Zero race conditions
- [ ] Zero vulnerabilities
- [ ] Clean, readable code

### Performance
- [ ] Parse 1000+ annotations per second
- [ ] No memory leaks
- [ ] Efficient regex patterns

---

## Sign-Off

**Product Manager Review**: ✓ Complete
**Requirements Clarity**: ✓ Clear and comprehensive
**Test Scenarios**: ✓ 10 major criteria, 30+ test cases
**Acceptance**: Ready for developer implementation

**Date**: October 30, 2025
**Status**: READY FOR DEVELOPMENT

---

Generated with Claude Code
Co-Authored-By: Claude <noreply@anthropic.com>
