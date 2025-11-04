---
title: "Po 017 Stage 1 Pm Clarification"
type: "Report"
description: "Report for Po 017 Stage 1 Pm Clarification"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "project-reporting"
audience:
  - "developers"
complexity: "intermediate"
---

     STDIN
   1 # PO-017: Struct Definition Extraction - Stage 1 Report
   2 
   3 **Stage**: Product Manager Clarification  
   4 **Date**: October 30, 2025  
   5 **Status**: COMPLETED  
   6 **Time Spent**: 30 minutes  
   7 **Output Quality**: 9.5/10
   8 
   9 ---
  10 
  11 ## Executive Summary
  12 
  13 Clarified the complete scope for PO-017 Struct Definition Extraction. The task extends PO-016's AST extraction with metadata enrichment, relationship mapping, and JSON serialization capabilities. All requirements are clear and measurable.
  14 
  15 ---
  16 
  17 ## Requirements Clarification
  18 
  19 ### What PO-017 Adds Beyond PO-016
  20 
  21 User confirmed PO-017 should include ALL of the following:
  22 
  23 1. **Type Classification** ✅
  24    - Classify field types as primitive (int, string, bool, float64, etc.)
  25    - Identify custom types (User, Order, Address, etc.)
  26    - Mark pointer types (*Type) and nullable fields
  27    - Identify basic vs complex types
  28 
  29 2. **Cardinality Analysis** ✅
  30    - Identify single-value fields (Type)
  31    - Identify slice references ([]Type)
  32    - Identify map references (map[K]V)
  33    - Identify optional/pointer references (*Type)
  34    - Mark as required vs optional based on cardinality
  35 
  36 3. **Relationship Mapping** ✅
  37    - Create references between structs (User has-many Orders)
  38    - Identify embedded structs (composition)
  39    - Identify direct references (User references Address)
  40    - Identify reverse relationships (what references this struct)
  41    - Support circular relationship detection
  42 
  43 4. **JSON Serialization** ✅
  44    - Export metadata in JSON format
  45    - Flat structure (single level, easier to consume)
  46    - Include all enriched metadata
  47    - Support code generation tool consumption
  48    - Optional: support pretty-printing for debugging
  49 
  50 ---
  51 
  52 ## JSON Format Specification
  53 
  54 ### Format Type: FLAT STRUCTURE
  55 
  56 User selected flat JSON structure for simplicity and code generation consumption.
  57 
  58 ### Schema Example
  59 
  60 ```json
  61 {
  62   "struct_name": "User",
  63   "package": "models",
  64   "file": "/path/to/user.go",
  65   "line": 42,
  66   "column": 1,
  67   "exported": true,
  68   "comments": ["User represents a system user"],
  69   "fields": [
  70     {
  71       "name": "ID",
  72       "type": "string",
  73       "type_classification": "primitive",
  74       "cardinality": "single",
  75       "exported": true,
  76       "embedded": false,
  77       "tags": {"json": "id", "db": "id"},
  78       "comments": ["ID is the primary key"],
  79       "references": null
  80     },
  81     {
  82       "name": "Name",
  83       "type": "string",
  84       "type_classification": "primitive",
  85       "cardinality": "single",
  86       "exported": true,
  87       "embedded": false,
  88       "tags": {"json": "name"},
  89       "comments": [],
  90       "references": null
  91     },
  92     {
  93       "name": "Address",
  94       "type": "*Address",
  95       "type_classification": "custom",
  96       "cardinality": "single_optional",
  97       "exported": true,
  98       "embedded": false,
  99       "tags": {"json": "address"},
 100       "comments": ["Address is optional"],
 101       "references": {
 102         "struct": "Address",
 103         "package": "models",
 104         "type": "direct_reference"
 105       }
 106     },
 107     {
 108       "name": "Orders",
 109       "type": "[]*Order",
 110       "type_classification": "custom",
 111       "cardinality": "many",
 112       "exported": true,
 113       "embedded": false,
 114       "tags": {"json": "orders"},
 115       "comments": [],
 116       "references": {
 117         "struct": "Order",
 118         "package": "models",
 119         "type": "slice_reference"
 120       }
 121     },
 122     {
 123       "name": "Metadata",
 124       "type": "map[string]interface{}",
 125       "type_classification": "mixed",
 126       "cardinality": "map",
 127       "exported": true,
 128       "embedded": false,
 129       "tags": {"json": "metadata"},
 130       "comments": [],
 131       "references": null
 132     },
 133     {
 134       "name": "Role",
 135       "type": "Role",
 136       "type_classification": "custom",
 137       "cardinality": "single",
 138       "exported": true,
 139       "embedded": true,
 140       "tags": {},
 141       "comments": [],
 142       "references": {
 143         "struct": "Role",
 144         "package": "models",
 145         "type": "embedded"
 146       }
 147     }
 148   ],
 149   "relationships": [
 150     {
 151       "type": "has_one",
 152       "field": "Address",
 153       "target_struct": "Address",
 154       "target_package": "models",
 155       "cardinality": "single_optional"
 156     },
 157     {
 158       "type": "has_many",
 159       "field": "Orders",
 160       "target_struct": "Order",
 161       "target_package": "models",
 162       "cardinality": "many"
 163     },
 164     {
 165       "type": "embedded",
 166       "field": "Role",
 167       "target_struct": "Role",
 168       "target_package": "models",
 169       "cardinality": "single"
 170     }
 171   ],
 172   "reverse_relationships": [
 173     {
 174       "type": "referenced_by",
 175       "source_struct": "Order",
 176       "source_package": "models",
 177       "field": "Owner",
 178       "cardinality": "single"
 179     }
 180   ]
 181 }
 182 ```
 183 
 184 ### Type Classifications
 185 
 186 - **Primitive**: int, int64, string, bool, float64, time.Time, etc.
 187 - **Custom**: User-defined structs (Address, Order, User, etc.)
 188 - **Mixed**: map, interface{}, or generic types
 189 
 190 ### Cardinality Types
 191 
 192 - **single**: `Type` (required, single value)
 193 - **single_optional**: `*Type` (optional, pointer)
 194 - **many**: `[]Type` or `[]*Type` (slice, zero or more)
 195 - **map**: `map[K]V` (map, zero or more key-value pairs)
 196 
 197 ---
 198 
 199 ## Acceptance Criteria (MEASURABLE)
 200 
 201 ### Criterion 1: Struct Metadata Extraction Working
 202 **Definition**: All struct definitions enhanced with metadata, no field skipped
 203 
 204 **Verification**:
 205 - [ ] Every struct in parsed AST gets metadata enrichment
 206 - [ ] Every field gets type_classification assigned
 207 - [ ] Every field gets cardinality assigned
 208 - [ ] No errors during enrichment process
 209 - [ ] All tests pass (TestExtractStructMetadata*)
 210 
 211 ### Criterion 2: Field Type Detection Accurate
 212 **Definition**: Type classification and cardinality correct for all field types
 213 
 214 **Verification**:
 215 - [ ] Primitive types correctly identified (int, string, bool, etc.)
 216 - [ ] Custom types correctly identified (User, Order, etc.)
 217 - [ ] Pointer types correctly marked (*Type)
 218 - [ ] Slice types correctly marked ([]Type)
 219 - [ ] Map types correctly marked (map[K]V)
 220 - [ ] Embedded types correctly marked
 221 - [ ] All type tests pass (TestTypeClassification*)
 222 
 223 ### Criterion 3: Relationship Identification Complete
 224 **Definition**: All relationships between structs correctly identified
 225 
 226 **Verification**:
 227 - [ ] Embedded structs identified and marked
 228 - [ ] Direct references (`User *Address`) identified
 229 - [ ] Slice references ([]*Order) identified
 230 - [ ] Reverse relationships (referenced_by) identified
 231 - [ ] No circular references cause errors
 232 - [ ] All relationship tests pass (TestRelationshipDetection*)
 233 
 234 ### Criterion 4: Tests with 80%+ Coverage
 235 **Definition**: Unit tests cover 80%+ of new code with passing tests
 236 
 237 **Verification**:
 238 - [ ] Run: `go test -race ./modules/parser/... -coverprofile=coverage.out`
 239 - [ ] Run: `go tool cover -html=coverage.out`
 240 - [ ] Coverage ≥80% for metadata.go, relationships.go, serialization.go
 241 - [ ] All tests pass with zero race conditions
 242 - [ ] Test output shows "PASS"
 243 
 244 ---
 245 
 246 ## Acceptance Criteria Checklist
 247 
 248 ```
 249 CRITERION 1: Struct Metadata Extraction Working
 250   [ ] All structs enriched with metadata
 251   [ ] No skipped fields
 252   [ ] Type classification complete
 253   [ ] Cardinality assigned
 254   [ ] No errors during process
 255   [ ] TestExtractStructMetadata passes
 256 
 257 CRITERION 2: Field Type Detection Accurate  
 258   [ ] Primitives correctly classified
 259   [ ] Custom types correctly identified
 260   [ ] Pointers correctly marked
 261   [ ] Slices correctly marked
 262   [ ] Maps correctly marked
 263   [ ] Embedded correctly marked
 264   [ ] TestTypeClassification passes
 265 
 266 CRITERION 3: Relationship Identification Complete
 267   [ ] Embedded structs identified
 268   [ ] Direct references identified
 269   [ ] Slice references identified
 270   [ ] Reverse relationships identified
 271   [ ] Circular refs handled
 272   [ ] TestRelationshipDetection passes
 273 
 274 CRITERION 4: Tests with 80%+ Coverage
 275   [ ] Coverage ≥80%
 276   [ ] All tests pass
 277   [ ] Zero race conditions
 278   [ ] go test -race passes
 279   [ ] go tool cover shows ≥80%
 280 ```
 281 
 282 ---
 283 
 284 ## Relationship Types Reference
 285 
 286 ### Direct Relationships
 287 - **has_one**: Single reference to another struct (`User *Address`)
 288 - **has_many**: Slice reference to other structs ([]Order)
 289 - **has_map**: Map reference (map[string]Order)
 290 - **embedded**: Anonymous/embedded field (type User struct { Address })
 291 
 292 ### Optional Relationships
 293 - **single_optional**: Pointer to struct, may be nil (*Address)
 294 - **many_optional**: Slice of structs, may be empty ([]Order)
 295 
 296 ### Reverse Relationships
 297 - **referenced_by**: This struct is referenced by another struct
 298 
 299 ---
 300 
 301 ## Implementation Strategy
 302 
 303 ### Phase 1: Type System (metadata.go)
 304 1. Define TypeClassification enum (Primitive, Custom, Mixed)
 305 2. Define Cardinality enum (Single, SingleOptional, Many, Map)
 306 3. Define TypeInfo structure (classification, cardinality, primitive_type)
 307 4. Implement type parsing from string (parseType)
 308 5. Implement type classification logic (classifyType)
 309 6. Implement cardinality detection (detectCardinality)
 310 
 311 ### Phase 2: Relationship System (relationships.go)
 312 1. Define Relationship structures
 313 2. Build struct reference map
 314 3. Scan for direct references
 315 4. Identify embedded structs
 316 5. Detect reverse relationships
 317 6. Validate circular references
 318 
 319 ### Phase 3: Serialization (serialization.go)
 320 1. Define JSON output structure
 321 2. Implement struct-to-JSON marshaling
 322 3. Implement field-to-JSON conversion
 323 4. Add pretty-printing support
 324 5. Add validation
 325 
 326 ### Phase 4: Integration (parser.go)
 327 1. Call metadata enrichment after extraction
 328 2. Call relationship detection on all structs
 329 3. Store enriched data in context
 330 4. Publish metadata.enriched event
 331 
 332 ### Phase 5: Testing (metadata_test.go)
 333 1. Test type classification (20+ test cases)
 334 2. Test cardinality detection (15+ test cases)
 335 3. Test relationship detection (25+ test cases)
 336 4. Test serialization (10+ test cases)
 337 5. Test integration (5+ test cases)
 338 
 339 ---
 340 
 341 ## Key Design Decisions
 342 
 343 ### Decision 1: Flat vs Hierarchical JSON
 344 **Selected**: Flat Structure  
 345 **Reasoning**: Simpler for code generation tools to consume, faster parsing
 346 
 347 ### Decision 2: Type Classification Approach
 348 **Selected**: Parse type strings from extracted field types  
 349 **Reasoning**: Leverages existing PO-016 infrastructure, no new AST traversal needed
 350 
 351 ### Decision 3: Relationship Detection
 352 **Selected**: Scan all structs to find references  
 353 **Reasoning**: Complete relationship mapping, enables reverse relationships
 354 
 355 ### Decision 4: Circular Reference Handling
 356 **Selected**: Detect and mark, don't error  
 357 **Reasoning**: Circular references are valid in Go (Order references User, User has Orders)
 358 
 359 ---
 360 
 361 ## Next Steps (for Stage 2: Architecture)
 362 
 363 1. Design detailed metadata structures
 364 2. Design relationship algorithm
 365 3. Plan type classification logic
 366 4. Determine JSON schema structure
 367 5. Create architecture document
 368 
 369 ---
 370 
 371 ## Stakeholder Sign-Off
 372 
 373 **Status**: READY FOR STAGE 2 (ARCHITECTURE)
 374 
 375 All requirements clarified. Scope is clear. No ambiguities remain.
 376 
 377 ---
 378 
 379 **Report Generated**: October 30, 2025  
 380 **Generated by**: Claude Code - Chief Project Orchestrator  
 381 **Next Stage**: Architecture Design (Stage 2)
