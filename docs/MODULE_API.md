---
title: "Module API Reference"
type: "api-reference"
description: "Comprehensive API reference for GoMeta-HTTP modules including Parser, Generator, Migration, and Policy with detailed examples"
audience:
  - "developers"
  - "module-authors"
  - "integrators"
tags:
  - "api"
  - "modules"
  - "reference"
  - "parser"
  - "generator"
  - "migration"
  - "policy"
status: "published"
structure:
  has_toc: true
  sections:
    - "Parser Module"
    - "Generator Module"
    - "Migration Module"
    - "Policy Module"
  has_code_examples: true
  has_diagrams: false
  has_tables: true
coverage: "Complete module API reference with examples and integration patterns"
language: "go"
complexity: "intermediate"
version: "1.0"
last_updated: "2025-11-04"
maintainer: "GoMeta Development Team"
---

# Module API Reference

Comprehensive API reference for GoMeta-HTTP pipeline modules. This document provides detailed documentation for all major modules including Parser, Generator, Migration, and Policy.

---

## Table of Contents

- [Parser Module](#parser-module)
- [Generator Module](#generator-module)
- [Migration Module](#migration-module)
- [Policy Module](#policy-module)

---

## Parser Module

The Parser module reads Go source files and extracts struct definitions, annotations, and metadata.

**Package**: `github.com/kousha/gometa/modules/parser`

**Dependencies**: None

**Priority**: High (PriorityP1)

### Module Interface

```go
type Parser struct{}

func NewParser() *Parser
func (p *Parser) Name() string // Returns "parser"
func (p *Parser) DependsOn() []string // Returns []
func (p *Parser) Priority() int // Returns core.PriorityHigh
func (p *Parser) Init(ctx *core.Context) error
func (p *Parser) Process(ctx *core.Context) error
func (p *Parser) Shutdown(ctx *core.Context) error
```

### Core Types

#### Struct

Represents a parsed Go struct with all metadata.

```go
type Struct struct {
    Name        string           // Struct name (e.g., "User")
    Package     string           // Package name (e.g., "models")
    File        string           // Source file path
    Fields      []*Field         // Struct fields
    DocComments []string         // Doc comment lines
    Annotations *AnnotationSet   // Parsed annotations
    Position    token.Position   // Source position
}
```

**Example**:
```go
structs, ok := ctx.Get("parser.structs")
if ok {
    for _, s := range structs.([]*parser.Struct) {
        fmt.Printf("Struct: %s (%d fields)\n", s.Name, len(s.Fields))
    }
}
```

#### Field

Represents a struct field with type and tags.

```go
type Field struct {
    Name string          // Field name
    Type string          // Go type (e.g., "string", "[]Post")
    Tag  string          // Raw struct tag
    Tags map[string]string // Parsed tags
    Doc  []string        // Field doc comments
}
```

**Example**:
```go
for _, field := range struct.Fields {
    jsonTag, hasJSON := field.Tags["json"]
    dbTag, hasDB := field.Tags["db"]
    fmt.Printf("Field: %s %s", field.Name, field.Type)
    if hasJSON {
        fmt.Printf(" json:\"%s\"", jsonTag)
    }
    if hasDB {
        fmt.Printf(" db:\"%s\"", dbTag)
    }
    fmt.Println()
}
```

#### Annotation

Represents a parsed directive comment.

```go
type Annotation struct {
    Name       string            // Directive name ("model", "table", etc.)
    Value      string            // Primary value
    Properties map[string]string // Key-value pairs
    Raw        string            // Original comment
    LineNumber int               // Source line number
}
```

**Supported Directives**:
- `@model` - Identifies struct as data model
- `@table` - Database table configuration
- `@http` - HTTP route definitions
- `@policy` - Authorization policy rules

**Example**:
```go
// @model: User
// @table: users schema=public pk=id
// @http: GET /api/users
// @policy: authenticated role=admin

annotations := struct.Annotations
if annotations.Has("model") {
    modelName := annotations.Model.Value
    fmt.Printf("Model: %s\n", modelName)
}

if annotations.Has("table") {
    tableName := annotations.Table.Properties["name"]
    schema := annotations.Table.Properties["schema"]
    pk := annotations.Table.Properties["pk"]
    fmt.Printf("Table: %s.%s (pk=%s)\n", schema, tableName, pk)
}
```

#### EnrichedStruct

Struct with type classification and cardinality.

```go
type EnrichedStruct struct {
    *Struct
    Fields []*EnrichedField
}

type EnrichedField struct {
    *Field
    TypeClass    string // "primitive", "reference", "collection"
    Cardinality  string // "one", "many"
    ReferencedType string // Referenced struct name
}
```

**Type Classification**:
- **Primitive**: `string`, `int`, `bool`, `time.Time`, etc.
- **Reference**: `*User`, `*Post` (pointer to struct)
- **Collection**: `[]User`, `[]Post` (slice of struct)

**Example**:
```go
enrichedStructs, _ := ctx.Get("parser.enriched_structs")
for _, es := range enrichedStructs.([]*parser.EnrichedStruct) {
    for _, field := range es.Fields {
        fmt.Printf("Field: %s (type=%s, class=%s, cardinality=%s)\n",
            field.Name,
            field.Type,
            field.TypeClass,
            field.Cardinality)
    }
}
```

#### Relationship

Inter-struct relationship detection.

```go
type Relationship struct {
    Type          string // "one-to-one", "one-to-many", "many-to-many"
    SourceStruct  string // Source struct name
    TargetStruct  string // Target struct name
    SourceField   string // Field name in source
    ForeignKey    string // Foreign key field name
}
```

**Example**:
```go
relationships, _ := ctx.Get("parser.relationships")
relMap := relationships.(map[string][]parser.Relationship)

for structName, rels := range relMap {
    fmt.Printf("Struct: %s\n", structName)
    for _, rel := range rels {
        fmt.Printf("  %s -> %s (%s via %s)\n",
            rel.SourceStruct,
            rel.TargetStruct,
            rel.Type,
            rel.SourceField)
    }
}
```

### Functions

#### NewASTParser() *ASTParser

Creates AST parser for Go source files.

**Example**:
```go
parser := parser.NewASTParser()
structs, err := parser.ExtractStructsFromPackage("./models")
if err != nil {
    log.Fatal(err)
}
```

#### ExtractStructsFromPackage(path string) ([]*Struct, error)

Extracts all structs from a package directory.

**Parameters**:
- `path` - Directory containing Go files

**Returns**:
- Slice of Struct pointers
- Error if parsing fails

**Example**:
```go
astParser := parser.NewASTParser()
structs, err := astParser.ExtractStructsFromPackage("./models")
if err != nil {
    log.Fatalf("Failed to parse models: %v", err)
}

for _, s := range structs {
    fmt.Printf("Found struct: %s with %d fields\n", s.Name, len(s.Fields))
}
```

#### ParseAnnotations(comments []string) *AnnotationSet

Parses directive comments into AnnotationSet.

**Parameters**:
- `comments` - Slice of comment lines

**Returns**: AnnotationSet with parsed directives

**Example**:
```go
comments := []string{
    "// @model: User",
    "// @table: users schema=public",
}

annotations := parser.ParseAnnotations(comments)
if annotations.Has("model") {
    fmt.Printf("Model: %s\n", annotations.Model.Value)
}
```

#### DetectRelationships(structs `[]*EnrichedStruct`) `map[string][]Relationship`

Detects relationships between structs.

**Parameters**:
- `structs` - Slice of enriched structs

**Returns**: Map of struct name to relationships

**Example**:
```go
enrichedStructs, _ := ctx.Get("parser.enriched_structs")
relationships := parser.DetectRelationships(enrichedStructs.([]*parser.EnrichedStruct))

for structName, rels := range relationships {
    fmt.Printf("%s has %d relationships\n", structName, len(rels))
}
```

#### ToJSONString(metadata *StructMetadata) (string, error)

Serializes metadata to JSON.

**Parameters**:
- `metadata` - Struct metadata

**Returns**:
- JSON string
- Error if serialization fails

**Example**:
```go
jsonStr, err := parser.ToJSONString(metadata)
if err != nil {
    log.Fatal(err)
}

fmt.Println(jsonStr)
```

### Context Data

#### Input (from parser module)

None - parser has no dependencies.

#### Output (stored by parser)

| Key | Type | Description |
|-----|------|-------------|
| `parser.structs` | `[]*Struct` | Raw parsed structs |
| `parser.struct_count` | `int` | Number of structs |
| `parser.enriched_structs` | `[]*EnrichedStruct` | Structs with type metadata |
| `parser.struct_metadata` | `[]*StructMetadata` | Complete metadata with relationships |
| `parser.json_schemas` | `[]string` | JSON-serialized metadata |
| `parser.relationships` | `map[string][]Relationship` | Relationship map |

### Events

| Event | When | Data |
|-------|------|------|
| `before.parse` | Before parsing | `{model_dir: string}` |
| `after.parse` | After parsing | `{struct_count: int}` |

### Usage Example

```go
// Create parser
parser := parser.NewParser()

// Initialize
if err := parser.Init(ctx); err != nil {
    log.Fatal(err)
}

// Process
if err := parser.Process(ctx); err != nil {
    log.Fatal(err)
}

// Access results
structs, _ := ctx.Get("parser.structs")
for _, s := range structs.([]*parser.Struct) {
    fmt.Printf("Parsed: %s\n", s.Name)
}
```

---

## Generator Module

The Generator module transforms parsed struct metadata into code using templates.

**Package**: `github.com/kousha/gometa/modules/generator`

**Dependencies**: `parser`, `template`

**Priority**: Critical (PriorityP0)

### Module Interface

```go
type GeneratorModule struct{}

func New() *GeneratorModule
func NewWithConfig(config *GeneratorConfig) *GeneratorModule
func (g *GeneratorModule) Name() string // Returns "generator"
func (g *GeneratorModule) DependsOn() []string // Returns ["parser", "template"]
func (g *GeneratorModule) Priority() int // Returns core.PriorityCritical
func (g *GeneratorModule) Init(ctx *core.Context) error
func (g *GeneratorModule) Process(ctx *core.Context) error
func (g *GeneratorModule) Shutdown(ctx *core.Context) error
```

### Core Types

#### GeneratorConfig

Configuration for generation behavior.

```go
type GeneratorConfig struct {
    OutputDir        string              // Base output directory
    Targets          []GenerationTarget  // What to generate
    TemplateOverrides map[GenerationTarget]string // Custom templates
    EnableFormatting bool               // Run gofmt
    EnableImports    bool               // Run goimports
    DryRun           bool               // Don't write files
    Overwrite        bool               // Overwrite existing files
}
```

**Example**:
```go
config := &generator.GeneratorConfig{
    OutputDir: "./generated",
    Targets: []generator.GenerationTarget{
        generator.TargetModel,
        generator.TargetHandler,
        generator.TargetService,
    },
    EnableFormatting: true,
    EnableImports: true,
    DryRun: false,
    Overwrite: false,
}

gen := generator.NewWithConfig(config)
```

#### GenerationTarget

Type of code to generate.

```go
type GenerationTarget string

const (
    TargetModel      GenerationTarget = "model"
    TargetHandler    GenerationTarget = "handler"
    TargetService    GenerationTarget = "service"
    TargetMigration  GenerationTarget = "migration"
    TargetRepository GenerationTarget = "repository"
    TargetValidator  GenerationTarget = "validator"
    TargetDTO        GenerationTarget = "dto"
    TargetTest       GenerationTarget = "test"
)
```

**Example**:
```go
targets := []generator.GenerationTarget{
    generator.TargetModel,
    generator.TargetHandler,
}

config.Targets = targets
```

#### ResultCollector

Aggregates generation results and statistics.

```go
type ResultCollector struct {
    FileCount    int
    LineCount    int
    SkippedCount int
    Errors       []error
    Duration     time.Duration
}
```

**Example**:
```go
results, _ := ctx.Get("generator.results")
res := results.(*generator.GenerationResults)

fmt.Printf("Generated %d files (%d lines)\n", res.FileCount, res.LineCount)
fmt.Printf("Skipped: %d, Errors: %d\n", res.SkippedCount, len(res.Errors))
```

### Functions

#### DefaultGeneratorConfig() *GeneratorConfig

Returns config with sensible defaults.

**Example**:
```go
config := generator.DefaultGeneratorConfig()
config.OutputDir = "./api/generated"
```

#### AllTargets() []GenerationTarget

Returns all available targets.

**Example**:
```go
allTargets := generator.AllTargets()
fmt.Printf("Available targets: %v\n", allTargets)
```

#### IsValidTarget(target GenerationTarget) bool

Checks if a target is valid.

**Example**:
```go
if generator.IsValidTarget(target) {
    // Use target
}
```

### Context Data

#### Input (requires)

| Key | Type | Description |
|-----|------|-------------|
| `parser.enriched_structs` | `[]*parser.EnrichedStruct` | Parsed structs |
| `template.registry` | `*template.Registry` | Template registry |

#### Output (stores)

| Key | Type | Description |
|-----|------|-------------|
| `generator.config` | `*GeneratorConfig` | Generator configuration |
| `generator.results` | `*GenerationResults` | Generation results |
| `generator.file_count` | `int` | Total files generated |
| `generator.targets_completed` | `[]GenerationTarget` | Completed targets |

### Events

| Event | When | Data |
|-------|------|------|
| `before.generate` | Before generation | `{output_dir, targets, dry_run}` |
| `target.start` | Before each target | `{target}` |
| `target.complete` | After each target | `{target, file_count}` |
| `after.generate` | After generation | `{results}` |

### Usage Example

```go
// Create generator
gen := generator.New()

// Initialize
if err := gen.Init(ctx); err != nil {
    log.Fatal(err)
}

// Process
if err := gen.Process(ctx); err != nil {
    log.Fatal(err)
}

// Access results
results, _ := ctx.Get("generator.results")
fmt.Printf("Generated %d files\n", results.(*generator.GenerationResults).FileCount)
```

---

## Migration Module

The Migration module manages database schema evolution with versioning and rollback support.

**Package**: `github.com/kousha/gometa/modules/migration`

**Dependencies**: `parser`

**Priority**: Normal (PriorityP2)

### Module Interface

```go
type MigrationModule struct{}

func NewMigrationModule() *MigrationModule
func (m *MigrationModule) Name() string // Returns "migration"
func (m *MigrationModule) DependsOn() []string // Returns ["parser"]
func (m *MigrationModule) Priority() int // Returns core.PriorityNormal
func (m *MigrationModule) Init(ctx *core.Context) error
func (m *MigrationModule) Process(ctx *core.Context) error
func (m *MigrationModule) Shutdown(ctx *core.Context) error
```

### Core Types

#### Migration

Single database migration with up and down operations.

```go
type Migration struct {
    Version     string                         // Unique version identifier
    Name        string                         // Human-readable name
    Description string                         // Migration purpose
    Up          func(*core.Context) error     // Forward migration
    Down        func(*core.Context) error     // Backward migration
    Timestamp   time.Time                      // Creation time
}
```

**Example**:
```go
migration := &migration.Migration{
    Version: "001",
    Name: "create_users_table",
    Description: "Create users table with basic fields",
    Up: func(ctx *core.Context) error {
        ctx.Logger.Info("Creating users table")
        // Execute: CREATE TABLE users (...)
        return nil
    },
    Down: func(ctx *core.Context) error {
        ctx.Logger.Info("Dropping users table")
        // Execute: DROP TABLE users
        return nil
    },
    Timestamp: time.Now(),
}
```

#### MigrationRegistry

Thread-safe migration storage.

```go
type MigrationRegistry struct {
    migrations map[string]*Migration
    mu         sync.RWMutex
}
```

**Methods**:
```go
func NewMigrationRegistry() *MigrationRegistry
func (r *MigrationRegistry) Register(migration *Migration) error
func (r *MigrationRegistry) Get(version string) (*Migration, bool)
func (r *MigrationRegistry) GetAll() []*Migration
func (r *MigrationRegistry) GetRange(from, to string) []*Migration
func (r *MigrationRegistry) Has(version string) bool
func (r *MigrationRegistry) Count() int
func (r *MigrationRegistry) GetVersions() []string
func (r *MigrationRegistry) Clear()
```

**Example**:
```go
registry := migration.NewMigrationRegistry()

// Register migrations
registry.Register(migration001)
registry.Register(migration002)

// Get all migrations (sorted by version)
migrations := registry.GetAll()

// Get specific migration
m, exists := registry.Get("001")
if exists {
    fmt.Printf("Migration: %s\n", m.Name)
}

// Get version range
ranged := registry.GetRange("001", "005")
```

#### VersionManager (PO-051)

Tracks migration version history and state.

```go
type VersionManager struct {
    appliedVersions map[string]*MigrationRecord
    mu              sync.RWMutex
}

type MigrationRecord struct {
    Version   string
    Name      string
    AppliedAt time.Time
    Status    MigrationStatus
    ErrorMsg  string
}

type MigrationStatus string
const (
    StatusPending     MigrationStatus = "pending"
    StatusApplied     MigrationStatus = "applied"
    StatusFailed      MigrationStatus = "failed"
    StatusRolledBack  MigrationStatus = "rolled_back"
)
```

**Methods**:
```go
func NewVersionManager() *VersionManager
func (vm *VersionManager) MarkAsApplied(version, name string) error
func (vm *VersionManager) MarkAsFailed(version, name, errorMsg string) error
func (vm *VersionManager) MarkAsRolledBack(version, name string) error
func (vm *VersionManager) IsApplied(version string) bool
func (vm *VersionManager) GetCurrentVersion() string
func (vm *VersionManager) GetAppliedVersions() []string
func (vm *VersionManager) GetRecord(version string) (*MigrationRecord, bool)
func (vm *VersionManager) GetHistory() []*MigrationRecord
```

**Example**:
```go
vm := migration.NewVersionManager()

// Mark migration as applied
vm.MarkAsApplied("001", "create_users_table")

// Check if applied
if vm.IsApplied("001") {
    fmt.Println("Migration 001 already applied")
}

// Get current version
current := vm.GetCurrentVersion()
fmt.Printf("Current database version: %s\n", current)

// Get complete history
history := vm.GetHistory()
for _, record := range history {
    fmt.Printf("%s: %s (%s) - %s\n",
        record.Version,
        record.Name,
        record.Status,
        record.AppliedAt)
}
```

#### RollbackManager (PO-052)

Handles safe migration rollback operations.

```go
type RollbackManager struct {
    registry       *MigrationRegistry
    versionManager *VersionManager
}
```

**Methods**:
```go
func NewRollbackManager(registry *MigrationRegistry, vm *VersionManager) *RollbackManager
func (rm *RollbackManager) RollbackToVersion(ctx *core.Context, targetVersion string) error
func (rm *RollbackManager) RollbackLast(ctx *core.Context) error
func (rm *RollbackManager) RollbackAll(ctx *core.Context) error
func (rm *RollbackManager) CanRollback(version string) (bool, string)
func (rm *RollbackManager) GetRollbackPlan(targetVersion string) ([]*Migration, error)
```

**Example**:
```go
registry := migration.NewMigrationRegistry()
vm := migration.NewVersionManager()
rm := migration.NewRollbackManager(registry, vm)

// Check if rollback is safe
can, reason := rm.CanRollback("003")
if !can {
    log.Printf("Cannot rollback: %s", reason)
    return
}

// Preview rollback plan
plan, err := rm.GetRollbackPlan("003")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Will rollback %d migrations:\n", len(plan))
for _, m := range plan {
    fmt.Printf("  - %s: %s\n", m.Version, m.Name)
}

// Execute rollback
if err := rm.RollbackToVersion(ctx, "003"); err != nil {
    log.Fatalf("Rollback failed: %v", err)
}

// Rollback last migration only
if err := rm.RollbackLast(ctx); err != nil {
    log.Fatalf("Rollback last failed: %v", err)
}
```

#### MigrationPlan

Execution strategy for migrations.

```go
type MigrationPlan struct {
    Migrations []*Migration
    Direction  MigrationDirection
    CreatedAt  time.Time
}

type MigrationDirection string
const (
    DirectionUp   MigrationDirection = "up"
    DirectionDown MigrationDirection = "down"
)
```

**Methods**:
```go
func (p *MigrationPlan) Execute(ctx *core.Context) error
func (p *MigrationPlan) Validate() error
```

**Example**:
```go
plan := &migration.MigrationPlan{
    Migrations: registry.GetRange("001", "005"),
    Direction:  migration.DirectionUp,
    CreatedAt:  time.Now(),
}

// Validate plan
if err := plan.Validate(); err != nil {
    log.Fatal(err)
}

// Execute migrations
if err := plan.Execute(ctx); err != nil {
    log.Fatal(err)
}
```

### Context Data

#### Input (requires)

| Key | Type | Description |
|-----|------|-------------|
| `parser.struct_metadata` | `[]*parser.StructMetadata` | Struct definitions for SQL generation |

#### Output (stores)

| Key | Type | Description |
|-----|------|-------------|
| `migration.all` | `[]*Migration` | All registered migrations |
| `migration.count` | `int` | Total migration count |
| `migration.plan` | `*MigrationPlan` | Current execution plan |
| `migration.version_manager` | `*VersionManager` | Version manager instance |
| `migration.rollback_manager` | `*RollbackManager` | Rollback manager instance |
| `migration.applied` | `[]string` | Applied migration versions |
| `migration.current_version` | `string` | Current database version |

### Events

| Event | When | Data |
|-------|------|------|
| `before.migrate` | Before migration execution | `{migration_count}` |
| `migration.up.start` | Before up migration | `{version, name}` |
| `migration.up.complete` | After up migration | `{version, name}` |
| `migration.down.start` | Before down migration | `{version, name}` |
| `migration.down.complete` | After down migration | `{version, name}` |
| `migration.failed` | Migration failure | `{version, name, error}` |
| `rollback.start` | Before rollback | `{target_version}` |
| `rollback.complete` | After rollback | `{rollback_count}` |
| `after.migrate` | After migration execution | `{applied_count}` |

### Usage Example

```go
// Create migration module
module := migration.NewMigrationModule()

// Register migrations
module.Register(&migration.Migration{
    Version: "001",
    Name: "create_users",
    Up: func(ctx *core.Context) error {
        // Create table
        return nil
    },
    Down: func(ctx *core.Context) error {
        // Drop table
        return nil
    },
})

// Initialize and process
module.Init(ctx)
module.Process(ctx)

// Version management (PO-051)
vm, _ := ctx.Get("migration.version_manager")
versionManager := vm.(*migration.VersionManager)
currentVersion := versionManager.GetCurrentVersion()
fmt.Printf("Database at version: %s\n", currentVersion)

// Rollback support (PO-052)
rm, _ := ctx.Get("migration.rollback_manager")
rollbackManager := rm.(*migration.RollbackManager)
if err := rollbackManager.RollbackLast(ctx); err != nil {
    log.Fatal(err)
}
```

---

## Policy Module

The Policy module provides Role-Based Access Control (RBAC) with export and middleware generation.

**Package**: `github.com/kousha/gometa/modules/policy`

**Dependencies**: `parser`

**Priority**: Normal (PriorityP2)

### Module Interface

```go
type PolicyModule struct{}

func NewPolicyModule() *PolicyModule
func (p *PolicyModule) Name() string // Returns "policy"
func (p *PolicyModule) DependsOn() []string // Returns ["parser"]
func (p *PolicyModule) Priority() int // Returns core.PriorityNormal
func (p *PolicyModule) Init(ctx *core.Context) error
func (p *PolicyModule) Process(ctx *core.Context) error
func (p *PolicyModule) Shutdown(ctx *core.Context) error
```

### Core Types

#### Policy (PO-053)

Top-level policy definition with rules.

```go
type Policy struct {
    ID          string
    Name        string
    Description string
    Enabled     bool
    Rules       []Rule
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

**Example**:
```go
policy := &policy.Policy{
    ID: "user-policy",
    Name: "User Access Policy",
    Description: "Controls access to user resources",
    Enabled: true,
    Rules: []policy.Rule{
        {
            ID: "admin-full-access",
            Resource: "User",
            Action: policy.ActionRead,
            Effect: policy.EffectAllow,
            Priority: 100,
            Condition: &policy.RoleCondition{Role: "admin"},
        },
    },
}
```

#### Rule

Individual authorization rule.

```go
type Rule struct {
    ID        string
    Resource  string
    Action    Action
    Effect    Effect
    Priority  int
    Condition Condition
}

type Action string
const (
    ActionCreate Action = "create"
    ActionRead   Action = "read"
    ActionUpdate Action = "update"
    ActionDelete Action = "delete"
    ActionList   Action = "list"
    ActionExecute Action = "execute"
)

type Effect string
const (
    EffectAllow Effect = "allow"
    EffectDeny  Effect = "deny"
)
```

**Example**:
```go
rule := policy.Rule{
    ID: "user-read-own",
    Resource: "User",
    Action: policy.ActionRead,
    Effect: policy.EffectAllow,
    Priority: 50,
    Condition: &policy.OwnerCondition{OwnerField: "ID"},
}
```

#### Condition

Constraint for rule application.

```go
type Condition interface {
    Evaluate(ctx *EvaluationContext) bool
}

// Role-based condition
type RoleCondition struct {
    Role string
}

// Ownership condition
type OwnerCondition struct {
    OwnerField string
}

// Time-based condition
type TimeCondition struct {
    StartTime time.Time
    EndTime   time.Time
}

// Composite condition
type CompositeCondition struct {
    Operator   Operator
    Conditions []Condition
}

type Operator string
const (
    OperatorAND Operator = "and"
    OperatorOR  Operator = "or"
    OperatorNOT Operator = "not"
)
```

**Example**:
```go
// Role condition
roleCondition := &policy.RoleCondition{Role: "admin"}

// Owner condition
ownerCondition := &policy.OwnerCondition{OwnerField: "UserID"}

// Composite condition (admin OR owner)
compositeCondition := &policy.CompositeCondition{
    Operator: policy.OperatorOR,
    Conditions: []policy.Condition{
        &policy.RoleCondition{Role: "admin"},
        &policy.OwnerCondition{OwnerField: "UserID"},
    },
}
```

#### PolicyStore

Thread-safe policy storage (registry).

```go
type PolicyStore struct {
    policies map[string]*Policy
    mu       sync.RWMutex
}
```

**Methods**:
```go
func NewPolicyStore() *PolicyStore
func (s *PolicyStore) AddPolicy(policy *Policy) error
func (s *PolicyStore) GetPolicy(id string) (*Policy, bool)
func (s *PolicyStore) ListPolicies() []*Policy
func (s *PolicyStore) RemovePolicy(id string) error
func (s *PolicyStore) Clear()
```

**Example**:
```go
store := policy.NewPolicyStore()

// Add policy
if err := store.AddPolicy(userPolicy); err != nil {
    log.Fatal(err)
}

// Get policy
p, exists := store.GetPolicy("user-policy")
if exists {
    fmt.Printf("Policy: %s\n", p.Name)
}

// List all policies
policies := store.ListPolicies()
for _, p := range policies {
    fmt.Printf("Policy: %s (%d rules)\n", p.Name, len(p.Rules))
}
```

#### PolicyEngine

Evaluates authorization requests.

```go
type PolicyEngine struct {
    store  *PolicyStore
    logger *slog.Logger
}

type EvaluationContext struct {
    Subject     map[string]interface{}
    Resource    string
    Action      Action
    Environment map[string]interface{}
}

type EvaluationResult struct {
    Decision     Effect
    MatchedRules []string
    Reason       string
    Metadata     map[string]interface{}
}
```

**Methods**:
```go
func NewPolicyEngine(store *PolicyStore, logger *slog.Logger) *PolicyEngine
func (e *PolicyEngine) Evaluate(ctx *EvaluationContext) (*EvaluationResult, error)
```

**Example**:
```go
store := policy.NewPolicyStore()
engine := policy.NewPolicyEngine(store, logger)

// Create evaluation context
evalCtx := &policy.EvaluationContext{
    Subject: map[string]interface{}{
        "user_id": "123",
        "roles": []string{"admin"},
    },
    Resource: "User",
    Action: policy.ActionRead,
    Environment: map[string]interface{}{
        "time": time.Now(),
    },
}

// Evaluate policy
result, err := engine.Evaluate(evalCtx)
if err != nil {
    log.Fatal(err)
}

if result.Decision == policy.EffectAllow {
    fmt.Println("Access granted")
} else {
    fmt.Printf("Access denied: %s\n", result.Reason)
}
```

#### RBACExporter (PO-054)

Exports policies to YAML/JSON files.

```go
type RBACExporter struct {
    registry *PolicyStore
    logger   *slog.Logger
}

type ExportFormat string
const (
    FormatYAML ExportFormat = "yaml"
    FormatJSON ExportFormat = "json"
)

type ExportOptions struct {
    Format          ExportFormat
    OutputDir       string
    PerPolicy       bool
    IncludeMetadata bool
    Compact         bool // JSON only
}
```

**Methods**:
```go
func NewRBACExporter(registry *PolicyStore, logger *slog.Logger) *RBACExporter
func (e *RBACExporter) ExportPolicy(policy *Policy, format ExportFormat, includeMetadata bool) ([]byte, error)
func (e *RBACExporter) ExportAllPolicies(options *ExportOptions) error
func (e *RBACExporter) ExportToFile(policy *Policy, filePath string, format ExportFormat, includeMetadata bool) error
```

**Example**:
```go
exporter := policy.NewRBACExporter(store, logger)

// Export single policy to YAML
yamlData, err := exporter.ExportPolicy(userPolicy, policy.FormatYAML, true)
if err != nil {
    log.Fatal(err)
}
fmt.Println(string(yamlData))

// Export all policies to files
options := &policy.ExportOptions{
    Format: policy.FormatYAML,
    OutputDir: "generated/rbac",
    PerPolicy: true,  // One file per policy
    IncludeMetadata: true,
}

if err := exporter.ExportAllPolicies(options); err != nil {
    log.Fatal(err)
}
```

#### MiddlewareGenerator (PO-055)

Generates policy enforcement middleware.

```go
type MiddlewareGenerator struct {
    config *PolicyConfig
    logger *slog.Logger
}
```

**Methods**:
```go
func NewMiddlewareGenerator(config *PolicyConfig, logger *slog.Logger) *MiddlewareGenerator
func (g *MiddlewareGenerator) GenerateEchoMiddleware(store *PolicyStore) ([]byte, error)
func (g *MiddlewareGenerator) GenerateGinMiddleware(store *PolicyStore) ([]byte, error)
func (g *MiddlewareGenerator) GenerateChiMiddleware(store *PolicyStore) ([]byte, error)
```

**Example**:
```go
generator := policy.NewMiddlewareGenerator(config, logger)

// Generate Echo middleware
middlewareCode, err := generator.GenerateEchoMiddleware(store)
if err != nil {
    log.Fatal(err)
}

// Write to file
os.WriteFile("middleware/policy.go", middlewareCode, 0644)
```

### Context Data

#### Input (requires)

| Key | Type | Description |
|-----|------|-------------|
| `parser.structs` | `[]*parser.Struct` | Structs with policy annotations |

#### Output (stores)

| Key | Type | Description |
|-----|------|-------------|
| `policy.store` | `*PolicyStore` | Policy storage |
| `policy.engine` | `*PolicyEngine` | Authorization engine |
| `policy.generator` | `*PolicyGenerator` | Code generator |
| `policy.config` | `*PolicyConfig` | Policy configuration |
| `policy.enabled` | `bool` | Policy system enabled flag |
| `policy.parsed` | `[]*Policy` | Parsed policies |
| `policy.count` | `int` | Number of policies |

### Events

| Event | When | Data |
|-------|------|------|
| `policy.before_process` | Before policy processing | `{module}` |
| `policy.parsed` | After parsing | `{count, policies, stored}` |
| `policy.registered` | After registration | `{policy_id}` |
| `policy.evaluated` | After evaluation | `{subject, resource, action, decision}` |
| `policy.exported` | After export | `{format, file_count}` |
| `policy.middleware_generated` | After middleware generation | `{framework}` |

### Usage Example

```go
// Create policy module
module := policy.NewPolicyModule()

// Initialize
module.Init(ctx)

// Process (parses annotations and registers policies)
module.Process(ctx)

// Get policy engine
engineRaw, _ := ctx.Get("policy.engine")
engine := engineRaw.(*policy.PolicyEngine)

// Evaluate authorization
evalCtx := &policy.EvaluationContext{
    Subject: map[string]interface{}{
        "user_id": "123",
        "roles": []string{"user"},
    },
    Resource: "User",
    Action: policy.ActionRead,
}

result, _ := engine.Evaluate(evalCtx)
if result.Decision == policy.EffectAllow {
    // Grant access
}

// Export to YAML (PO-054)
storeRaw, _ := ctx.Get("policy.store")
store := storeRaw.(*policy.PolicyStore)
exporter := policy.NewRBACExporter(store, logger)

options := &policy.ExportOptions{
    Format: policy.FormatYAML,
    OutputDir: "generated/rbac",
    PerPolicy: true,
    IncludeMetadata: true,
}
exporter.ExportAllPolicies(options)

// Generate middleware (PO-055)
generator := policy.NewMiddlewareGenerator(config, logger)
middlewareCode, _ := generator.GenerateEchoMiddleware(store)
os.WriteFile("middleware/policy.go", middlewareCode, 0644)
```

---

## See Also

- [API Reference](API_REFERENCE.md) - Master API index
- [Core API Reference](CORE_API.md) - Core component APIs
- [Parser doc.go](../GoMeta-HTTP/modules/parser/doc.go) - Parser package documentation
- [Generator doc.go](../GoMeta-HTTP/modules/generator/doc.go) - Generator package documentation
- [Migration doc.go](../GoMeta-HTTP/modules/migration/doc.go) - Migration package documentation (PO-051, PO-052)
- [Policy doc.go](../GoMeta-HTTP/modules/policy/doc.go) - Policy package documentation (PO-053, PO-054, PO-055)
- [ARCHITECTURE.md](../ARCHITECTURE.md) - System architecture
- [CLAUDE.md](../CLAUDE.md) - Development patterns

---

**Document Version**: 1.0
**Last Updated**: 2025-11-04
**Maintained By**: GoMeta Development Team

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
