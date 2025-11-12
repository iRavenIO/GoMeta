# GoMeta Project Structure Overview

## Executive Summary

GoMeta is a production-ready Go code generation framework with:
- **91.4% test coverage** across core packages
- **Zero vulnerabilities** (verified)
- **Modular, plugin-based architecture** with DAG-based dependency resolution
- **Phase 5 complete** with comprehensive documentation
- **80.6KB total module code** across 12 primary modules
- **6.4KB of integration tests** (25 test files)
- **Full CI/CD pipeline** with automated testing and release workflows

---

## Project Structure Overview

```
/Users/kousha/Sites/Local/GoMeta/
├── core/                    # Public API layer & module interfaces
├── internal/                # Internal implementation packages
├── modules/                 # Primary code generation modules (12 modules)
├── pkg/                     # Shared runtime packages & utilities
├── plugins/                 # Plugin system & plugin implementations
├── tests/                   # Integration & E2E test suites
├── cmd/                     # CLI commands and entry points
├── deployments/             # Deployment configurations
├── dashboards/              # Observability dashboards
├── scripts/                 # Build and utility scripts
├── .github/workflows/       # CI/CD pipelines (GitHub Actions)
└── [documentation files]    # CLAUDE.md, ARCHITECTURE.md, README.md, etc.
```

---

## Core Architecture

### 1. Module System (core/)

**Location:** `/Users/kousha/Sites/Local/GoMeta/core/`

**Files:**
- `module.go` - Module interface definition
- `base_module.go` - Default implementation for modules
- `base_config.go` - Common configuration fields
- `registry.go` - DAG-based dependency resolver
- `errors.go` - Structured error types (CoreError, ModuleError)
- `events.go` - Event bus for pub/sub communication
- `helpers.go` - Helper functions

**Key Components:**

```go
// Module Interface - all GoMeta modules implement this
type Module interface {
    Name() string                    // Unique identifier
    DependsOn() []string             // Dependencies
    Priority() int                   // Execution priority (0-3)
    Init(ctx *Context) error         // Initialization
    Process(ctx *Context) error      // Main processing
    Shutdown(ctx *Context) error     // Cleanup
}

// Priority Levels
PriorityCritical = 0  // Infrastructure (logging, config)
PriorityHigh = 1      // Core business logic (parser, generator)
PriorityNormal = 2    // Extension features (policy, admin, CLI)
PriorityLow = 3       // Optional features (metrics)
```

**Design Pattern:** Module Pattern with fluent API for configuration
- Uses `BaseModule` to reduce boilerplate
- Implements immutable configuration pattern (thread-safe)
- All modules execute via dependency-ordered DAG

---

### 2. Internal Packages (internal/)

**Location:** `/Users/kousha/Sites/Local/GoMeta/internal/`

#### Runtime & Execution
- **runtime/** (150+ lines) - Module orchestration and execution engine
  - Coordinates module registration and execution
  - DAG-based dependency resolution (topological sort)
  - Pipeline orchestration with staged execution
  - Recovery strategies and error handling
  
#### Context & State Management
- **context/** - Thread-safe shared state carrier
  - RWMutex-protected data storage
  - Transaction support with MVCC (Multi-Version Concurrency Control)
  - Isolation levels for data consistency
  
#### DAG & Dependency Resolution
- **dag/** - Directed Acyclic Graph implementation
  - Kahn's algorithm for topological sorting
  - Circular dependency detection
  - O(V+E) performance for dependency ordering
  
#### Pipeline & Stages
- **pipeline/** - Stage-based execution coordination
  - Stage lifecycle hooks (BeforeStage, AfterStage, OnError)
  - Metrics collection and reporting
  - Coordinator for multi-stage workflows
  
#### Configuration System
- **config/** - YAML/JSON/TOML configuration loading
  - Schema validation with go-playground/validator
  - Environment variable substitution
  - File watcher for live config changes
  - Configuration defaults and fallbacks
  
#### Logging & Observability
- **logger/** - Structured logging with adapters
- **observability/** - Metrics and performance tracking
- **events/** - Event bus for pub/sub communication
- **output/** - Console/UI output formatting
- **version/** - Version management

---

## Modules (modules/)

**Location:** `/Users/kousha/Sites/Local/GoMeta/modules/`

12 primary modules implementing the code generation pipeline:

### Module Breakdown

| Module | Purpose | Dependencies | Priority | LOC |
|--------|---------|-------------|----------|-----|
| **parser** | Go AST parsing & metadata extraction | None | HIGH | 4,000+ |
| **template** | Template engine & custom functions | None | HIGH | 4,000+ |
| **generator** | Template-based code generation | parser | HIGH | 3,500+ |
| **scaffold** | Project structure generation | generator | NORMAL | 2,305 |
| **builder** | Binary compilation & build management | scaffold | NORMAL | 1,500+ |
| **migration** | Database migration management | generator | NORMAL | 1,000+ |
| **policy** | RBAC policy generator | parser | NORMAL | 1,300+ |
| **plugin** | Plugin system orchestration | - | NORMAL | 5,000+ |
| **compiler** | Compilation pipeline orchestration | All core | HIGH | 1,500+ |
| **admin** | Admin UI & CLI tools | generator | NORMAL | 1,200+ |
| **cli** | CLI interface & command handling | - | NORMAL | 800+ |
| **commandreg** | Command registration framework | - | NORMAL | 2,500+ |

### Core Pipeline Modules

#### 1. Parser Module (modules/parser/)
**Phase:** Phase 1 (Core)
**Function:** Extract struct metadata from Go source code

```
Input: Go source files with @model annotations
↓
Process:
  1. File discovery (.go files)
  2. AST parsing via go/parser
  3. Struct extraction via ast.Inspect
  4. Annotation processing (@model, @http, @policy, @table)
  5. Field analysis & type classification
  6. Relationship detection (HasOne, HasMany, BelongsTo)
  7. Metadata generation
↓
Output: ModelMetadata slices stored in context
```

**Key Annotations:**
- `@model table=users generate=crud,api` - Model declaration
- `@table name=users schema=public index=email` - DB configuration
- `@http path=/api/users methods=GET,POST` - API configuration
- `@policy resource=user actions=read,write` - RBAC configuration

**Test Coverage:** 521+ lines of integration tests

#### 2. Template Module (modules/template/)
**Phase:** Phase 1 (Core)
**Function:** Template engine with custom functions & inheritance

**Features:**
- 810+ lines of built-in template functions
- Custom functions: toLower, toSnake, toCamel, toPlural, isPrimitive, etc.
- Template inheritance support
- Dynamic registry for runtime templates
- go/text/template engine with enhancements

#### 3. Generator Module (modules/generator/)
**Phase:** Phase 1 (Core)
**Function:** Template-based code generation

**Generation Targets:**
1. Models (database structs with GORM tags)
2. Handlers (HTTP CRUD endpoints)
3. Services (business logic layer)
4. Repositories (data access layer)
5. Migrations (database schema evolution)
6. DTOs (data transfer objects)
7. Validators (input validation)
8. Tests (unit test stubs)

**Process:**
```
Input: Parser models + Templates
↓
1. Load templates from disk
2. For each model:
   - For each target type:
     - Render template with model data
     - Format with gofmt/goimports
     - Write to output directory
3. Emit events for downstream modules
↓
Output: Generated .go files in paths.generated
```

**Test Coverage:** E2E tests with multiple targets

#### 4. Scaffold Module (modules/scaffold/)
**Phase:** Phase 2 (Extension)
**Function:** Project structure generation

**Outputs:**
- main.go with Echo server setup
- Route registration code
- Provider/dependency injection code
- Configuration files

**Key Components:**
- RouteGenerator (412 LOC) - HTTP route registration
- Server (666 LOC) - Echo server setup & middleware
- Scaffold (1,227 LOC) - Main orchestration

#### 5. Builder Module (modules/builder/)
**Phase:** Phase 2 (Extension)
**Function:** Binary compilation & artifact management

**Responsibilities:**
- Go build orchestration
- Output binary management
- Artifact validation
- Cross-platform builds

#### 6. Migration Module (modules/migration/)
**Phase:** Phase 4 (Extension)
**Function:** Database schema management with versioning & rollback

**Features:**
- Version tracking (PO-051) - Complete migration history
- Rollback support (PO-052) - Safe rollback operations
- Migration validation & integrity checking
- Backup before rollback
- Foreign key constraint validation

**Schema:**
```sql
CREATE TABLE schema_migrations (
    version VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMP NOT NULL
);

CREATE TABLE migration_history (
    version VARCHAR(255),
    name VARCHAR(255),
    applied_at TIMESTAMP,
    status VARCHAR(50),
    checksum VARCHAR(64),
    execution_time BIGINT,
    error TEXT
);
```

#### 7. Policy Module (modules/policy/)
**Phase:** Phase 3 (Extension)
**Function:** RBAC policy generator

**Components:**
- Parser (305 LOC) - Parse @policy annotations
- Engine (300+ LOC) - Policy application engine
- RbacExporter (282 LOC) - RBAC policy export
- Store (157 LOC) - Policy persistence
- Types (123 LOC) - Domain types

**Features:**
- Resource-based access control
- Role-based access lists
- Policy validation & enforcement

#### 8. Plugin Module (modules/plugin/)
**Phase:** Phase 3 (Extension)
**Function:** Plugin system orchestration

**Architecture:**
- Process isolation (separate process per plugin)
- RPC communication (gRPC)
- Hot reload support
- Health monitoring
- Resource limiting
- Security sandboxing

**Key Files:**
- discovery.go (19KB) - Plugin discovery mechanism
- rpc_grpc.go (24KB) - gRPC plugin protocol
- validation.go (13KB) - Plugin validation
- manager/ (40+ KB) - Plugin lifecycle management

---

## Packages (pkg/)

**Location:** `/Users/kousha/Sites/Local/GoMeta/pkg/`

### Shared Runtime Packages (pkg/shared/)

Used by generated projects to avoid code duplication:

1. **database/** - Database connection management
   - Connection pooling
   - Multi-dialect support (SQLite, PostgreSQL, MySQL)
   - GORM integration
   
2. **logger/** - Structured logging
   - Slog integration
   - Color-coded output
   - Multiple output targets
   
3. **provider/** - Application bootstrapping
   - Service provider pattern
   - Middleware registry
   - Dependency injection setup

### Utility Packages

1. **resolver/** - Module & plugin path resolution
2. **validator/** - Input validation wrapper
3. **utils/**
   - files/ - File operations (create, backup, exists, paths)
   - strings/ - String transformations (pluralize, snake_case, templates)
   - types/ - Type utilities
   - validation/ - Validation helpers

---

## Plugins Architecture (plugins/)

**Location:** `/Users/kousha/Sites/Local/GoMeta/plugins/`

### Built-in Plugins

1. **auth/** - Authentication plugin
2. **events/** - Event dispatcher & management
   - Dispatcher (event routing)
   - Registry (event type registration)
   - Filters (event filtering)
   - Manager (lifecycle management)
   
3. **manager/** - Plugin lifecycle management (5 subpackages)
   - Lifecycle hooks (startup, shutdown, reload)
   - Health checking
   - Observability & metrics
   - State management
   - Dependency tracking
   
4. **reload/** - Hot reload & versioning
   - Backup manager
   - Health checker
   - Hot reload engine
   - Version manager
   - State store
   
5. **testing/** - Plugin testing framework
   - Builder pattern for test setup
   - Assertions and matchers
   - Mocks and fixtures
   - Harness for plugin testing

### Plugin Protocol

- **proto/** - gRPC protocol buffers
  - plugin.proto - Plugin interface definition
  - plugin_grpc.pb.go - Generated gRPC stubs
  
- **rpc.go** - RPC communication layer
- **interface.go** - Plugin interface specification
- **discovery.go** - Plugin discovery & loading
- **validation.go** - Plugin validation rules

---

## Testing Infrastructure (tests/)

**Location:** `/Users/kousha/Sites/Local/GoMeta/tests/`

### Test Organization

#### Integration Tests (tests/integration/) - 6.4KB

25 test files covering multi-module interactions:

| Test File | Lines | Focus |
|-----------|-------|-------|
| full_pipeline_test.go | 698 | End-to-end pipeline execution |
| compiler_builder_integration_test.go | 657 | Build compilation & artifacts |
| parser_integration_test.go | 521 | Parser module with real files |
| migration_integration_test.go | 479 | Migration versioning & rollback |
| complete_pipeline_integration_test.go | 435 | Full compilation pipeline |
| admin_cli_integration_test.go | 434 | Admin UI & CLI tools |
| template_generator_integration_test.go | 429 | Template & generation pipeline |
| policy_integration_test.go | 382 | RBAC policy generation |
| error_observability_integration_test.go | 377 | Error tracking & metrics |
| sqlite_migration_test.go | 311 | SQLite-specific migrations |
| pipeline_enhanced_test.go | 271 | Pipeline stage coordination |
| transaction_test.go | 203 | Context transactions & MVCC |
| module_lifecycle_test.go | 194 | Module Init/Process/Shutdown |
| concurrency_test.go | 181 | Thread-safety & race conditions |
| config_test.go | 172 | Configuration loading & validation |
| eventbus_test.go | 154 | Event pub/sub system |
| error_test.go | 88 | Error handling & recovery |
| [7 more files] | 500+ | Specialized test coverage |

#### E2E Tests (tests/e2e/) - ~2,000 lines

```
e2e/
├── blog_application_e2e_test.go         # Blog app generation
├── ecommerce_application_e2e_test.go    # E-commerce app
├── saas_application_e2e_test.go         # SaaS multi-tenant app
├── migration_e2e_test.go                # Migration workflows
├── error_scenarios_e2e_test.go          # Error handling
└── framework.go                         # E2E test framework
```

#### Unit Tests
- Located alongside source files (e.g., `parser_test.go`)
- 91.4% coverage target
- Table-driven test pattern
- Mock helpers for dependencies

### Test Helpers

**Location:** tests/integration/helpers.go (302 LOC)
- Test context setup
- Fixture generation
- Assertion helpers
- Model builders

**Framework:** tests/integration/framework.go (155 LOC)
- Test suite setup
- Resource cleanup
- Logging configuration
- Mock implementations

---

## CLI Commands (cmd/)

**Location:** `/Users/kousha/Sites/Local/GoMeta/cmd/`

### Main Commands

| Command | File | Purpose |
|---------|------|---------|
| `gometa init` | cmd/init.go | Initialize new project |
| `gometa create` | cmd/make.go | Create application |
| `gometa make model` | cmd/make.go | Interactive model creation |
| `gometa compile` | cmd/compile.go | Generate & compile |
| `gometa vendor` | cmd/vendor.go | Vendor shared packages |
| `gometa version` | cmd/root.go | Display version |

### Root Command (cmd/root.go)
- Cobra-based CLI framework
- Global flags (verbose, config, environment)
- Command registration
- Help & documentation

### Compiler Command (cmd/compile.go)
```
gometa compile [flags]
  --no-build         Skip binary build
  --verbose          Enable debug logging
  --profile          Collect performance metrics
  --env=dev|prod|... Load environment-specific config
```

### Special Tools

#### Reviewer (cmd/reviewer/)
Code review assistant with analyzer & fetcher

#### TestGen (cmd/testgen/)
Automatic test generation with coverage analysis

---

## Templates System (modules/scaffold/templates/)

**Location:** `/Users/kousha/Sites/Local/GoMeta/modules/scaffold/templates/`

### Template Files

```
templates/
├── main.go.tmpl                      # Application entry point
├── logger.go.tmpl                    # Logger configuration
├── domain_*.go.tmpl                  # Domain layer templates
├── provider_*.go.tmpl                # Provider/DI templates
├── lib_provider_*.go.tmpl            # Library-style providers
└── provider_yaml.tmpl                # YAML config template
```

**Template Features:**
- Go text/template syntax
- Custom functions (toLower, toSnake, toPlural, etc.)
- Conditional rendering ({{- if .Field }})
- Loop iteration ({{- range .Fields }})
- Helper functions for code generation

---

## Build & Deployment Workflows

### GitHub Actions Workflows (.github/workflows/)

#### test.yml (7.5KB)
Comprehensive test pipeline:
```yaml
Jobs:
  - lint: golangci-lint, go vet, go fmt
  - unit-tests: go test ./... -cover
  - integration-tests: go test ./tests/integration/...
  - e2e-tests: go test ./tests/e2e/...
  - race-detector: go test -race ./...
  - coverage: Coverage reporting
```

#### release.yml (6.7KB)
Release automation:
```yaml
Jobs:
  - validate: Version & changelog checks
  - test: Full test suite
  - build: Cross-platform builds
  - release: GitHub release creation
  - publish: Version tagging
```

### Build Commands

```bash
# Development build
go build -o bin/gometa .

# Production build with version
go build -ldflags="-s -w -X main.version=v1.0.0" -o bin/gometa .

# Test execution
go test ./...           # All tests
go test -cover ./...    # With coverage
go test -race ./...     # Race detector
go test -v ./...        # Verbose
```

---

## Configuration System

### Configuration Files

- `gometa.yaml` - Development configuration
- `gometa.dev.yaml` - Development overrides
- `gometa.prod.yaml` - Production configuration
- `gometa.example.yaml` - Example template

### Configuration Schema

```yaml
project:
  name: string              # Project name
  module: string            # Go module path
  root: string              # Project root

paths:
  models: string            # Model source directory
  generated: string         # Generated output directory
  templates: string         # Template directory
  plugins: string           # Plugins directory

database:
  dialect: string           # sqlite3, postgres, mysql
  dsn: string               # Database connection string

logging:
  level: string             # debug, info, warn, error
  format: string            # text, json
  output: string            # stdout, stderr

server:
  host: string              # Server hostname
  port: int                 # Server port
```

### Environment-Specific Loading

```bash
GOMETA_ENV=prod ./bin/gometa compile  # Loads gometa.prod.yaml
GOMETA_ENV=dev ./bin/gometa compile   # Loads gometa.dev.yaml
```

---

## Key Design Patterns

### 1. Module Pattern
All components implement `core.Module` interface with standard lifecycle:
```go
Init(ctx) → Process(ctx) → Shutdown(ctx)
```

### 2. Fluent API / Builder Pattern
Configuration uses method chaining:
```go
NewBaseModule("parser").
    WithDependencies("config").
    WithPriority(PriorityHigh).
    WithTimeout(30 * time.Second)
```

### 3. Context Pattern
Thread-safe state carrier:
```go
ctx.Set("models", data)
data, ok := ctx.Get("models")
```

### 4. Event Bus Pattern
Decoupled pub/sub communication:
```go
ctx.EventBus.Subscribe("parser.after", handler)
ctx.EventBus.Publish("parser.after", data)
```

### 5. Functional Options Pattern
Standard for all constructors:
```go
func New(opts ...Option) *Type {
    t := &Type{defaults}
    for _, opt := range opts {
        opt(t)
    }
    return t
}
```

### 6. DAG-Based Dependency Resolution
Topological sorting with circular dependency detection:
```
Registry → DAG Graph → Kahn's Algorithm → Sorted Modules
```

---

## Code Statistics

### Module Statistics

Total Module Code: **80.6KB**

| Package | Files | LOC | Purpose |
|---------|-------|-----|---------|
| modules/ | 150+ | 80,657 | Code generation pipeline |
| internal/ | 80+ | 40,000+ | Runtime & orchestration |
| core/ | 12 | 2,500+ | Public API |
| pkg/ | 25 | 5,000+ | Shared utilities |
| plugins/ | 60+ | 15,000+ | Plugin system |
| tests/ | 25 | 6,400+ | Test suites |
| cmd/ | 17 | 3,000+ | CLI commands |

### Test Coverage

- **Unit Tests:** 91.4% coverage across core packages
- **Integration Tests:** 25 test files with 6.4KB of code
- **E2E Tests:** 5 complete application scenarios
- **Total Tests:** 200+ test cases

---

## Specialized Agents Definition

Based on this structure, the following specialized agents could be defined:

### 1. **Parser Agent** (modules/parser/)
- AST manipulation and analysis
- Annotation processing
- Metadata extraction
- Relationship detection

### 2. **Generator Agent** (modules/generator/)
- Template rendering
- Code formatting
- Multi-target generation
- File management

### 3. **Template Agent** (modules/template/)
- Template engine operations
- Custom function development
- Template inheritance
- Dynamic registry management

### 4. **Migration Agent** (modules/migration/)
- Database schema evolution
- Version management
- Rollback operations
- Integrity validation

### 5. **Plugin Agent** (modules/plugin/)
- Plugin discovery & loading
- RPC communication
- Lifecycle management
- Hot reload operations

### 6. **Testing Agent** (tests/)
- Test infrastructure
- Integration test development
- E2E test orchestration
- Coverage analysis

### 7. **CLI Agent** (cmd/)
- Command development
- Flag handling
- User interaction
- Help documentation

### 8. **Runtime Agent** (internal/runtime/)
- Module orchestration
- DAG resolution
- Pipeline execution
- Error handling & recovery

### 9. **Configuration Agent** (internal/config/)
- Config loading & validation
- Schema management
- Environment handling
- Defaults & fallbacks

### 10. **Observability Agent** (internal/observability/)
- Metrics collection
- Performance tracking
- Error observability
- Tracing & profiling

---

## Quality Metrics

- **Test Coverage:** 91.4% (target: >90%)
- **Vulnerabilities:** Zero confirmed
- **Go Version:** 1.24.0 (toolchain: go1.24.9)
- **Code Completeness:** 95%
- **Production Ready:** Phase 5 Complete
- **Last Review:** 2025-10-30 (Score: 9.5/10)

---

## Key Dependencies

| Dependency | Version | Purpose |
|------------|---------|---------|
| spf13/cobra | v1.10.1 | CLI framework |
| spf13/viper | v1.21.0 | Configuration management |
| go-playground/validator | v10.28.0 | Input validation |
| hashicorp/go-plugin | v1.7.0 | Plugin system |
| labstack/echo | v4 | Web framework |
| prometheus/client_golang | v1.23.2 | Metrics |
| stretchr/testify | v1.11.1 | Testing assertions |
| golang.org/x/tools | v0.38.0 | Code generation tools |
| google.golang.org/grpc | v1.76.0 | RPC communication |
| google.golang.org/protobuf | v1.36.10 | Protocol buffers |

---

## Navigation Guide

### For Architecture Understanding
1. Read: CLAUDE.md (project instructions)
2. Read: README.md (overview with frontmatter)
3. Read: core/doc.go (module system)
4. Read: ARCHITECTURE.md (system design)

### For Module Development
1. Reference: modules/[module]/doc.go
2. Study: modules/[module]/*_test.go
3. Check: tests/integration/ for integration patterns
4. Use: .github/copilot-instructions.md for standards

### For Plugin Development
1. Read: modules/plugin/README.md
2. Study: plugins/*/README.md
3. Reference: modules/plugin/INTERFACE_SPEC.md
4. Check: plugins/examples/

### For Testing
1. Reference: tests/integration/framework.go
2. Study: tests/integration/helpers.go
3. Check: tests/e2e/ for E2E patterns
4. Read: TESTING_SUMMARY.md

---

## File Locations Reference

| Purpose | Location |
|---------|----------|
| Module interfaces | /core/module.go |
| Base implementation | /core/base_module.go |
| Runtime engine | /internal/runtime/runtime.go |
| Dependency resolver | /internal/dag/ |
| Context system | /internal/context/context.go |
| Event bus | /internal/events/events.go |
| Configuration | /internal/config/config.go |
| Parser module | /modules/parser/ |
| Generator module | /modules/generator/ |
| Template engine | /modules/template/ |
| Plugin system | /modules/plugin/ |
| Test framework | /tests/integration/framework.go |
| CLI commands | /cmd/ |
| Shared packages | /pkg/shared/ |
| GitHub workflows | /.github/workflows/ |

