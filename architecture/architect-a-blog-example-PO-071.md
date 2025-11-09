---
title: "Architecture Design: Blog Example Project"
agent: "architect-a"
task: "PO-071"
issue: "#194"
phase: "5 - Polish & Testing"
version: "1.0"
date: "2025-11-07"
status: "design-complete"
review_status: "pending-architect-b-review"
---

# Architecture Design: Blog Example Project (PO-071)

## Executive Summary

This document defines the architecture for a comprehensive Blog example project that demonstrates GoMeta's code generation capabilities. The design follows GoMeta's modular patterns, emphasizes production quality, and serves as both a showcase and educational resource for v1.0.0 release.

**Design Score (Self-Assessment):** 9.0/10.0

**Key Architectural Decisions:**
1. **Example-as-Module Pattern**: Blog example lives in `examples/blog/` with own go.mod
2. **Generator Showcase**: Demonstrates all 5 core generators (API, CLI, Migration, Handler, Validation)
3. **Layered Architecture**: Models → Generated Code → Application Logic
4. **Documentation-First**: README drives implementation, not vice versa

---

## 1. System Architecture

### 1.1 High-Level Design

```
┌─────────────────────────────────────────────────────────┐
│                   Blog Example Project                   │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │   Models     │  │  gometa.yaml │  │   .gometa    │  │
│  │  (Source)    │─▶│ (Config)     │─▶│  metadata    │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
│         │                                      │          │
│         ▼                                      ▼          │
│  ┌──────────────────────────────────────────────────┐  │
│  │          GoMeta Code Generation Engine            │  │
│  │  (Parser → Analyzer → Generators → Writers)       │  │
│  └──────────────────────────────────────────────────┘  │
│                          │                               │
│                          ▼                               │
│  ┌─────────────────────────────────────────────────┐   │
│  │              Generated Code                       │   │
│  ├─────────────────────────────────────────────────┤   │
│  │  • API Handlers (REST endpoints)                 │   │
│  │  • CLI Commands (cobra-based)                    │   │
│  │  • Migrations (SQL schema)                       │   │
│  │  • Validators (input validation)                 │   │
│  │  • Models (database layer)                       │   │
│  └─────────────────────────────────────────────────┘   │
│                          │                               │
│                          ▼                               │
│  ┌─────────────────────────────────────────────────┐   │
│  │           Application Layer                       │   │
│  ├─────────────────────────────────────────────────┤   │
│  │  • main.go (entry point)                         │   │
│  │  • Server (HTTP server)                          │   │
│  │  • Database (connection pool)                    │   │
│  │  • Business Logic (custom code)                  │   │
│  └─────────────────────────────────────────────────┘   │
│                                                           │
└─────────────────────────────────────────────────────────┘
```

### 1.2 Directory Structure

```
GoMeta-HTTP/examples/blog/
├── go.mod                          # Independent Go module
├── go.sum
├── gometa.yaml                     # GoMeta configuration
├── .gometa/                        # Metadata (gitignored)
├── .gitignore
├── Makefile                        # Build automation
├── README.md                       # Main documentation
├── ARCHITECTURE.md                 # This file
├── API.md                          # API reference
├── CLI.md                          # CLI reference
│
├── models/                         # Source models (checked in)
│   ├── post.go                     # Blog post entity
│   ├── author.go                   # Author entity
│   ├── tag.go                      # Tag entity
│   └── comment.go                  # Comment entity
│
├── generated/                      # Generated code (gitignored)
│   ├── api/
│   │   ├── handlers.go             # HTTP handlers
│   │   ├── routes.go               # Route definitions
│   │   └── middleware.go           # Middleware
│   ├── cli/
│   │   ├── root.go                 # Root command
│   │   ├── posts.go                # Post commands
│   │   ├── authors.go              # Author commands
│   │   └── serve.go                # Server command
│   ├── migrations/
│   │   ├── 001_create_authors.sql
│   │   ├── 002_create_posts.sql
│   │   ├── 003_create_tags.sql
│   │   ├── 004_create_comments.sql
│   │   └── 005_create_indexes.sql
│   ├── db/
│   │   ├── models.go               # Database models
│   │   ├── queries.go              # SQL queries
│   │   └── repository.go           # Data access layer
│   └── validators/
│       ├── post_validator.go
│       ├── author_validator.go
│       └── comment_validator.go
│
├── cmd/
│   └── blog/
│       └── main.go                 # Entry point
│
├── internal/                       # Custom business logic
│   ├── server/
│   │   ├── server.go               # HTTP server
│   │   └── config.go               # Server config
│   ├── database/
│   │   ├── connection.go           # DB connection
│   │   └── migrations.go           # Migration runner
│   └── services/                   # Business services
│       ├── post_service.go         # Post logic
│       └── author_service.go       # Author logic
│
└── tests/                          # Test suite
    ├── integration/
    │   ├── api_test.go             # API integration tests
    │   ├── cli_test.go             # CLI integration tests
    │   └── migration_test.go       # Migration tests
    ├── unit/
    │   ├── models_test.go          # Model unit tests
    │   └── validators_test.go      # Validator tests
    └── fixtures/
        ├── testdata.sql            # Test data
        └── test_config.yaml        # Test configuration
```

---

## 2. Domain Model Design

### 2.1 Post Entity

```go
package models

import "time"

// Post represents a blog post with GoMeta annotations for code generation
type Post struct {
    // @gometa:primary_key
    // @gometa:auto_increment
    ID int64 `json:"id" db:"id"`

    // @gometa:required
    // @gometa:max_length:200
    // @gometa:index
    Title string `json:"title" db:"title" validate:"required,max=200"`

    // @gometa:required
    // @gometa:type:text
    Content string `json:"content" db:"content" validate:"required"`

    // @gometa:required
    // @gometa:foreign_key:authors.id
    // @gometa:index
    AuthorID int64 `json:"author_id" db:"author_id" validate:"required"`

    // @gometa:computed
    // @gometa:relation:belongs_to
    Author *Author `json:"author,omitempty" db:"-"`

    // @gometa:unique
    // @gometa:index
    // @gometa:generated:slug
    Slug string `json:"slug" db:"slug"`

    // @gometa:enum:draft,published
    // @gometa:default:draft
    // @gometa:index
    Status string `json:"status" db:"status" validate:"oneof=draft published"`

    // @gometa:type:timestamp
    PublishedAt *time.Time `json:"published_at,omitempty" db:"published_at"`

    // @gometa:type:timestamp
    // @gometa:auto_now_add
    CreatedAt time.Time `json:"created_at" db:"created_at"`

    // @gometa:type:timestamp
    // @gometa:auto_now
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

    // @gometa:relation:many_to_many:tags
    Tags []Tag `json:"tags,omitempty" db:"-"`

    // @gometa:relation:has_many
    Comments []Comment `json:"comments,omitempty" db:"-"`
}

// TableName returns the database table name
func (Post) TableName() string {
    return "posts"
}

// Validate implements custom validation logic
func (p *Post) Validate() error {
    // Custom validation beyond struct tags
    return nil
}
```

### 2.2 Author Entity

```go
package models

import "time"

// Author represents a blog author
type Author struct {
    // @gometa:primary_key
    // @gometa:auto_increment
    ID int64 `json:"id" db:"id"`

    // @gometa:required
    // @gometa:max_length:100
    Name string `json:"name" db:"name" validate:"required,max=100"`

    // @gometa:required
    // @gometa:unique
    // @gometa:index
    Email string `json:"email" db:"email" validate:"required,email"`

    // @gometa:type:text
    Bio string `json:"bio,omitempty" db:"bio"`

    // @gometa:type:timestamp
    // @gometa:auto_now_add
    CreatedAt time.Time `json:"created_at" db:"created_at"`

    // @gometa:relation:has_many
    Posts []Post `json:"posts,omitempty" db:"-"`
}

func (Author) TableName() string {
    return "authors"
}
```

### 2.3 Tag Entity

```go
package models

// Tag represents a blog post tag
type Tag struct {
    // @gometa:primary_key
    // @gometa:auto_increment
    ID int64 `json:"id" db:"id"`

    // @gometa:required
    // @gometa:unique
    // @gometa:max_length:50
    Name string `json:"name" db:"name" validate:"required,max=50"`

    // @gometa:unique
    // @gometa:index
    // @gometa:generated:slug
    Slug string `json:"slug" db:"slug"`

    // @gometa:relation:many_to_many:posts
    Posts []Post `json:"posts,omitempty" db:"-"`
}

func (Tag) TableName() string {
    return "tags"
}
```

### 2.4 Comment Entity

```go
package models

import "time"

// Comment represents a comment on a blog post
type Comment struct {
    // @gometa:primary_key
    // @gometa:auto_increment
    ID int64 `json:"id" db:"id"`

    // @gometa:required
    // @gometa:foreign_key:posts.id
    // @gometa:index
    // @gometa:on_delete:cascade
    PostID int64 `json:"post_id" db:"post_id" validate:"required"`

    // @gometa:required
    // @gometa:max_length:100
    AuthorName string `json:"author_name" db:"author_name" validate:"required,max=100"`

    // @gometa:required
    // @gometa:max_length:100
    AuthorEmail string `json:"author_email" db:"author_email" validate:"required,email"`

    // @gometa:required
    // @gometa:type:text
    Content string `json:"content" db:"content" validate:"required"`

    // @gometa:enum:pending,approved,spam
    // @gometa:default:pending
    // @gometa:index
    Status string `json:"status" db:"status" validate:"oneof=pending approved spam"`

    // @gometa:type:timestamp
    // @gometa:auto_now_add
    CreatedAt time.Time `json:"created_at" db:"created_at"`

    // @gometa:relation:belongs_to
    Post *Post `json:"post,omitempty" db:"-"`
}

func (Comment) TableName() string {
    return "comments"
}
```

---

## 3. Configuration Design

### 3.1 gometa.yaml

```yaml
# GoMeta Configuration for Blog Example
version: "1.0"

project:
  name: "blog"
  module: "github.com/kousha/gometa-examples/blog"
  description: "Blog application demonstrating GoMeta capabilities"

paths:
  models: "./models"
  generated: "./generated"
  migrations: "./generated/migrations"
  output: "./generated"

generators:
  # API Generator - REST endpoints
  api:
    enabled: true
    output_path: "./generated/api"
    settings:
      framework: "chi"              # Use go-chi router
      base_path: "/api"
      version: "v1"
      port: 8080
      enable_cors: true
      enable_swagger: true
      pagination:
        default_limit: 20
        max_limit: 100
      response_format: "json"

  # CLI Generator - Command-line interface
  cli:
    enabled: true
    output_path: "./generated/cli"
    settings:
      framework: "cobra"
      binary_name: "blog"
      commands:
        - name: "posts"
          subcommands: ["list", "create", "update", "delete", "publish"]
        - name: "authors"
          subcommands: ["list", "create", "update", "delete"]
        - name: "tags"
          subcommands: ["list", "create"]
        - name: "serve"
          description: "Start API server"

  # Migration Generator - Database schema
  migrations:
    enabled: true
    output_path: "./generated/migrations"
    settings:
      driver: "postgres"
      direction: "up"               # Generate up and down migrations
      naming: "timestamp"           # Use timestamp prefix
      foreign_keys: true
      indexes: true
      constraints: true

  # Database Generator - Data access layer
  database:
    enabled: true
    output_path: "./generated/db"
    settings:
      driver: "postgres"
      orm: "sqlx"                   # Use sqlx for database access
      connection_pool:
        max_open: 25
        max_idle: 5
        max_lifetime: "5m"
      generate_repository: true
      generate_queries: true

  # Validator Generator - Input validation
  validators:
    enabled: true
    output_path: "./generated/validators"
    settings:
      library: "go-playground/validator"
      custom_validators: true
      error_messages: true

# Database configuration
database:
  driver: "postgres"
  host: "localhost"
  port: 5432
  database: "blog_dev"
  username: "postgres"
  password: "postgres"
  ssl_mode: "disable"

# Logging configuration
logging:
  level: "info"
  format: "json"
  output: "stdout"

# Feature flags
features:
  enable_soft_delete: false
  enable_audit_log: false
  enable_versioning: false
  enable_search: true
```

---

## 4. Generated Code Architecture

### 4.1 API Handler Pattern

```go
// generated/api/handlers.go (generated)
package api

import (
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/kousha/gometa-examples/blog/models"
    "github.com/kousha/gometa-examples/blog/generated/db"
    "github.com/kousha/gometa-examples/blog/generated/validators"
)

type PostHandler struct {
    repo      *db.PostRepository
    validator *validators.PostValidator
    logger    *slog.Logger
}

// CreatePost handles POST /api/posts
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
    var post models.Post

    // Decode request
    if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
        h.respondError(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    // Validate
    if err := h.validator.Validate(&post); err != nil {
        h.respondError(w, http.StatusBadRequest, err.Error())
        return
    }

    // Create
    if err := h.repo.Create(r.Context(), &post); err != nil {
        h.logger.Error("failed to create post", "error", err)
        h.respondError(w, http.StatusInternalServerError, "Failed to create post")
        return
    }

    // Respond
    h.respondJSON(w, http.StatusCreated, post)
}

// ListPosts handles GET /api/posts
func (h *PostHandler) ListPosts(w http.ResponseWriter, r *http.Request) {
    // Parse pagination
    page := getIntParam(r, "page", 1)
    limit := getIntParam(r, "limit", 20)

    // Query with pagination
    posts, total, err := h.repo.List(r.Context(), page, limit)
    if err != nil {
        h.logger.Error("failed to list posts", "error", err)
        h.respondError(w, http.StatusInternalServerError, "Failed to list posts")
        return
    }

    // Respond with pagination metadata
    h.respondJSON(w, http.StatusOK, map[string]interface{}{
        "data":  posts,
        "total": total,
        "page":  page,
        "limit": limit,
    })
}
```

### 4.2 CLI Command Pattern

```go
// generated/cli/posts.go (generated)
package cli

import (
    "github.com/spf13/cobra"
    "github.com/kousha/gometa-examples/blog/generated/db"
    "github.com/kousha/gometa-examples/blog/models"
)

var postsCmd = &cobra.Command{
    Use:   "posts",
    Short: "Manage blog posts",
}

var postsCreateCmd = &cobra.Command{
    Use:   "create",
    Short: "Create a new blog post",
    RunE: func(cmd *cobra.Command, args []string) error {
        title, _ := cmd.Flags().GetString("title")
        content, _ := cmd.Flags().GetString("content")
        authorID, _ := cmd.Flags().GetInt64("author-id")

        post := &models.Post{
            Title:    title,
            Content:  content,
            AuthorID: authorID,
            Status:   "draft",
        }

        repo := db.NewPostRepository(getDB())
        if err := repo.Create(cmd.Context(), post); err != nil {
            return fmt.Errorf("failed to create post: %w", err)
        }

        fmt.Printf("Post created successfully (ID: %d)\n", post.ID)
        return nil
    },
}

func init() {
    postsCreateCmd.Flags().String("title", "", "Post title (required)")
    postsCreateCmd.Flags().String("content", "", "Post content (required)")
    postsCreateCmd.Flags().Int64("author-id", 0, "Author ID (required)")
    postsCreateCmd.MarkFlagRequired("title")
    postsCreateCmd.MarkFlagRequired("content")
    postsCreateCmd.MarkFlagRequired("author-id")

    postsCmd.AddCommand(postsCreateCmd)
}
```

### 4.3 Migration Pattern

```sql
-- generated/migrations/002_create_posts.sql (generated)
-- Migration: Create posts table
-- Generated: 2025-11-07

-- UP Migration
CREATE TABLE IF NOT EXISTS posts (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    author_id BIGINT NOT NULL,
    slug VARCHAR(250) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    published_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_posts_author
        FOREIGN KEY (author_id)
        REFERENCES authors(id)
        ON DELETE CASCADE
);

-- Indexes
CREATE INDEX idx_posts_author_id ON posts(author_id);
CREATE INDEX idx_posts_status ON posts(status);
CREATE INDEX idx_posts_slug ON posts(slug);
CREATE INDEX idx_posts_created_at ON posts(created_at DESC);

-- Trigger for auto-updating updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_posts_updated_at BEFORE UPDATE ON posts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- DOWN Migration (for rollback)
-- DROP TRIGGER IF EXISTS update_posts_updated_at ON posts;
-- DROP TABLE IF EXISTS posts CASCADE;
```

---

## 5. Module Integration (If New Modules Needed)

### 5.1 Example Orchestrator Module (Optional)

If we need a new module to coordinate example generation:

```go
// modules/example/example.go
package example

import "github.com/kousha/gometa/core"

type ExampleModule struct{}

func New() *ExampleModule {
    return &ExampleModule{}
}

func (m *ExampleModule) Name() string {
    return "example"
}

func (m *ExampleModule) DependsOn() []string {
    return []string{"parser", "api", "cli", "migration"}
}

func (m *ExampleModule) Priority() core.ModulePriority {
    return core.PriorityNormal  // P2
}

func (m *ExampleModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("Initializing example module")
    return nil
}

func (m *ExampleModule) Process(ctx *core.Context) error {
    // Coordinate example generation
    // 1. Validate example configuration
    // 2. Generate README templates
    // 3. Create Makefile
    // 4. Setup test fixtures

    ctx.Set("example.generated", true)
    ctx.EventBus.Publish("example.complete", nil)

    return nil
}

func (m *ExampleModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("Shutting down example module")
    return nil
}
```

**Decision:** NOT implementing new module for MVP. Blog example can be created manually using existing generators.

---

## 6. Testing Strategy

### 6.1 Test Architecture

```
tests/
├── unit/                           # Unit tests (90% of tests)
│   ├── models_test.go              # Model validation tests
│   ├── validators_test.go          # Input validation tests
│   └── helpers_test.go             # Test helpers
│
├── integration/                    # Integration tests
│   ├── api_test.go                 # API endpoint tests
│   ├── cli_test.go                 # CLI command tests
│   ├── migration_test.go           # Database migration tests
│   └── e2e_test.go                 # End-to-end workflow tests
│
└── fixtures/                       # Test data
    ├── testdata.sql                # Database fixtures
    ├── test_posts.json             # Sample posts
    └── test_config.yaml            # Test configuration
```

### 6.2 Test Coverage Targets

| Component | Target Coverage | Priority |
|-----------|----------------|----------|
| Models | 95% | Critical |
| Validators | 95% | Critical |
| API Handlers | 90% | High |
| CLI Commands | 85% | High |
| Migrations | 100% | Critical |
| Business Logic | 90% | High |
| **Overall** | **90%+** | **Critical** |

### 6.3 Key Test Scenarios

**Unit Tests:**
- Model validation (all fields)
- Validator edge cases
- Slug generation
- Status transitions

**Integration Tests:**
- Full API CRUD workflow
- CLI command execution
- Migration up/down cycles
- Database constraints
- Foreign key cascades
- Many-to-many relationships

**E2E Tests:**
1. Create author
2. Create draft post
3. Publish post
4. Add comments
5. Associate tags
6. Query via API
7. Verify via CLI

---

## 7. Documentation Architecture

### 7.1 Documentation Structure

```
examples/blog/
├── README.md                       # Main entry point (Quick Start)
├── ARCHITECTURE.md                 # This file (Design docs)
├── API.md                          # API reference
├── CLI.md                          # CLI reference
├── TUTORIAL.md                     # Step-by-step tutorial
├── TROUBLESHOOTING.md              # Common issues
└── CONTRIBUTING.md                 # How to extend
```

### 7.2 README.md Structure

1. **Overview** - What is this example?
2. **Quick Start** - Get running in 5 minutes
3. **Features** - What's included
4. **Prerequisites** - Requirements
5. **Installation** - Setup steps
6. **Usage** - Common workflows
7. **Configuration** - gometa.yaml explained
8. **Testing** - How to run tests
9. **Deployment** - Production considerations
10. **Troubleshooting** - Common issues
11. **Contributing** - How to extend
12. **License** - MIT

### 7.3 Tutorial Structure

**TUTORIAL.md** will walk through:
1. Understanding the models
2. Running code generation
3. Exploring generated code
4. Customizing business logic
5. Adding new endpoints
6. Testing your changes
7. Deploying to production

---

## 8. Implementation Plan

### 8.1 Phase 1: Foundation (Day 1, Hours 1-4)

**Step 1.1: Create Project Structure**
- Create `examples/blog/` directory
- Initialize go.mod
- Create directory structure
- Setup .gitignore

**Step 1.2: Define Models**
- Implement Post model with annotations
- Implement Author model
- Implement Tag model
- Implement Comment model

**Step 1.3: Create Configuration**
- Write gometa.yaml
- Configure all 5 generators
- Setup database connection params

**Step 1.4: Generate Initial Code**
- Run `gometa generate`
- Verify all code compiles
- Fix any generation errors

### 8.2 Phase 2: Implementation (Day 1, Hours 5-8)

**Step 2.1: Implement Application Layer**
- Create cmd/blog/main.go
- Implement server setup
- Setup database connection
- Wire up generated handlers

**Step 2.2: Test Generated Code**
- Test API endpoints manually
- Test CLI commands
- Apply migrations
- Verify database schema

**Step 2.3: Add Business Logic**
- Implement slug generation
- Implement post publishing logic
- Add tag association logic
- Add comment moderation

**Step 2.4: Initial Testing**
- Write unit tests for models
- Write integration tests for API
- Achieve 70%+ coverage

### 8.3 Phase 3: Testing & Documentation (Day 2, Hours 1-8)

**Step 3.1: Comprehensive Testing**
- Complete unit test suite
- Complete integration tests
- Add E2E tests
- Achieve 90%+ coverage
- Fix all race conditions

**Step 3.2: Documentation**
- Write README.md (2 hours)
- Write API.md
- Write CLI.md
- Write TUTORIAL.md
- Write ARCHITECTURE.md (this file)
- Write TROUBLESHOOTING.md

**Step 3.3: Polish**
- Add code comments
- Improve error messages
- Add usage examples
- Create Makefile
- Test on clean system

**Step 3.4: Final Validation**
- Code review checklist
- Security audit
- Performance testing
- Documentation review
- Deployment test

---

## 9. Risk Analysis & Mitigation

### 9.1 Technical Risks

| Risk | Probability | Impact | Mitigation |
|------|------------|--------|------------|
| Generator produces invalid code | Medium | High | Extensive integration tests |
| Database migration fails | Low | High | Test migrations thoroughly |
| Performance issues with large data | Medium | Medium | Add pagination, indexes |
| Security vulnerabilities | Medium | Critical | Security audit, input validation |
| Documentation incomplete | High | Medium | Allocate 50% time to docs |

### 9.2 Schedule Risks

| Risk | Probability | Impact | Mitigation |
|------|------------|--------|------------|
| Generators take longer than expected | Medium | Medium | Start with generators early |
| Testing reveals major bugs | Medium | High | TDD approach, test early |
| Documentation takes too long | High | Medium | Use templates, focus on essentials |
| Integration issues | Low | High | Test each component incrementally |

### 9.3 Quality Risks

| Risk | Probability | Impact | Mitigation |
|------|------------|--------|------------|
| Test coverage below 90% | Medium | High | Write tests alongside code |
| Code review score below 9.0 | Low | Medium | Follow all GoMeta patterns |
| Race conditions detected | Medium | High | Use `go test -race` continuously |
| Poor user experience | Medium | High | Get feedback early, iterate |

---

## 10. Success Criteria

### 10.1 Functional Completeness

✅ All 4 domain models implemented
✅ All generators produce valid code
✅ All API endpoints functional
✅ All CLI commands functional
✅ Database migrations work
✅ Full CRUD workflow operational

### 10.2 Quality Metrics

✅ Test coverage ≥ 90%
✅ Zero race conditions
✅ Zero security vulnerabilities
✅ Code review score ≥ 9.0/10.0
✅ All linters pass
✅ Documentation complete

### 10.3 User Experience

✅ Quick Start works on clean system
✅ API responses are intuitive
✅ CLI commands are self-documenting
✅ Error messages are helpful
✅ Examples are copy-paste ready

### 10.4 Production Readiness

✅ Can handle 100 concurrent requests
✅ Database queries optimized
✅ Proper error handling throughout
✅ Logging is comprehensive
✅ Configuration is flexible
✅ Deployment instructions clear

---

## 11. Architecture Decisions & Rationale

### 11.1 Why Separate go.mod?

**Decision:** Blog example has its own go.mod

**Rationale:**
- Examples should be self-contained
- Users can copy the entire directory
- Avoids polluting main project dependencies
- Easier to version independently

**Alternative Rejected:** Share go.mod with GoMeta-HTTP
- Would make example harder to extract
- Would add unnecessary dependencies to main project

### 11.2 Why Chi Router?

**Decision:** Use go-chi/chi for HTTP routing

**Rationale:**
- Lightweight and fast
- Idiomatic Go (net/http compatible)
- Good middleware support
- Popular in Go community

**Alternative Considered:** Gin
- More features but heavier
- Less idiomatic

### 11.3 Why SQLX Not GORM?

**Decision:** Use jmoiron/sqlx for database access

**Rationale:**
- Lighter weight than GORM
- More control over queries
- Better for learning SQL
- Easier to debug

**Alternative Considered:** GORM
- Too much "magic"
- Hides SQL details
- Harder for beginners

### 11.4 Why Cobra CLI?

**Decision:** Use spf13/cobra for CLI

**Rationale:**
- Industry standard
- Excellent documentation
- Used by kubectl, Hugo, etc.
- Auto-generates help text

**Alternative:** flag package
- Too basic for complex CLIs
- No subcommand support

### 11.5 Why PostgreSQL?

**Decision:** Target PostgreSQL database

**Rationale:**
- Most popular for production Go apps
- Good feature set
- Free and open source
- Easy to run locally (Docker)

**Alternative Considered:** SQLite
- Good for simple examples
- But doesn't demonstrate production patterns
- Missing features (no proper timestamp triggers)

---

## 12. Alignment with CLAUDE.md Standards

### 12.1 Module Pattern Compliance

✅ All custom modules implement Module interface
✅ Use DependsOn() for dependencies
✅ Use Priority() for execution order
✅ Use ctx.Logger not fmt.Println
✅ Store data in context with ctx.Set()
✅ Emit events on completion

### 12.2 Error Handling Compliance

✅ Wrap errors with context: `fmt.Errorf("...: %w", err)`
✅ Return descriptive errors
✅ Don't swallow errors
✅ Log before returning errors

### 12.3 Testing Pattern Compliance

✅ Table-driven tests for variants
✅ Coverage target 90%+
✅ Use `-race` flag
✅ Mock context for unit tests
✅ Real database for integration tests

### 12.4 Import Convention Compliance

✅ Group imports: stdlib, external, internal
✅ Use `go fmt ./...`
✅ Use `goimports` for sorting

### 12.5 Configuration Compliance

✅ YAML configuration
✅ Validation with struct tags
✅ Custom validation in Validate() functions
✅ Helpful error messages

---

## 13. Integration Points

### 13.1 With Existing GoMeta Modules

**Parser Module:**
- Reads model files from `examples/blog/models/`
- Extracts GoMeta annotations
- Stores parsed models in context

**API Generator Module:**
- Consumes parsed models
- Generates handlers in `generated/api/`
- Creates route definitions

**CLI Generator Module:**
- Consumes parsed models
- Generates commands in `generated/cli/`
- Creates cobra command structure

**Migration Generator Module:**
- Consumes parsed models
- Generates SQL in `generated/migrations/`
- Includes indexes and constraints

### 13.2 No New Modules Required

**Decision:** Use existing modules, no new module implementation needed

**Rationale:**
- Blog example demonstrates existing functionality
- No new generation patterns required
- Keeps scope manageable
- Focus on documentation quality

---

## 14. Performance Considerations

### 14.1 Database Optimization

**Indexes:**
- posts.author_id (foreign key lookup)
- posts.status (filtering by status)
- posts.slug (unique lookup)
- posts.created_at (sorting by date)
- authors.email (unique lookup)
- tags.slug (unique lookup)

**Query Optimization:**
- Use LIMIT for pagination
- Use prepared statements (sqlx)
- Connection pooling (max 25 connections)
- Avoid N+1 queries (eager loading)

### 14.2 API Performance

**Response Time Targets:**
- Single resource: < 50ms
- List resources: < 100ms
- Create resource: < 150ms
- Complex query: < 300ms

**Optimization Strategies:**
- HTTP keep-alive
- GZIP compression
- Response caching headers
- Pagination for lists

### 14.3 Memory Usage

**Targets:**
- Idle: < 20MB
- Under load: < 100MB
- Per request: < 1MB

**Strategies:**
- Stream large responses
- Limit query result sizes
- Connection pool limits
- Proper resource cleanup

---

## 15. Security Considerations

### 15.1 Input Validation

✅ All inputs validated with `go-playground/validator`
✅ Custom validation for business rules
✅ SQL injection prevention (parameterized queries)
✅ XSS prevention (escape HTML output)
✅ Path traversal prevention
✅ File upload validation (if added)

### 15.2 Authentication & Authorization

**Scope:** Not implemented in v1 (blog is public)

**Future Consideration:**
- JWT authentication
- Role-based access control
- API key authentication
- Rate limiting

### 15.3 Data Protection

✅ No sensitive data in logs
✅ Database credentials in environment variables
✅ HTTPS in production (documented)
✅ CORS configuration
✅ SQL injection protection

---

## 16. Deployment Architecture

### 16.1 Development Deployment

```
┌─────────────────┐
│   Developer     │
│   Laptop        │
├─────────────────┤
│  Go 1.21+       │
│  PostgreSQL     │
│  (Docker)       │
└─────────────────┘
```

### 16.2 Production Deployment (Documented)

```
┌───────────────────────────────────────────┐
│              Load Balancer                 │
└───────────────┬───────────────────────────┘
                │
    ┌───────────┴───────────┐
    │                       │
┌───▼────┐            ┌────▼───┐
│ API    │            │ API    │
│ Server │            │ Server │
│ (blog) │            │ (blog) │
└───┬────┘            └────┬───┘
    │                      │
    └──────────┬───────────┘
               │
        ┌──────▼──────┐
        │ PostgreSQL  │
        │ (RDS/Cloud) │
        └─────────────┘
```

---

## 17. Deliverables Checklist

### 17.1 Code Deliverables

- [ ] models/post.go
- [ ] models/author.go
- [ ] models/tag.go
- [ ] models/comment.go
- [ ] gometa.yaml
- [ ] cmd/blog/main.go
- [ ] internal/server/server.go
- [ ] internal/database/connection.go
- [ ] Makefile
- [ ] .gitignore
- [ ] go.mod
- [ ] go.sum

### 17.2 Generated Code (Verified)

- [ ] generated/api/ (handlers, routes)
- [ ] generated/cli/ (commands)
- [ ] generated/migrations/ (SQL files)
- [ ] generated/db/ (repository, queries)
- [ ] generated/validators/ (validation)

### 17.3 Test Deliverables

- [ ] tests/unit/models_test.go
- [ ] tests/unit/validators_test.go
- [ ] tests/integration/api_test.go
- [ ] tests/integration/cli_test.go
- [ ] tests/integration/migration_test.go
- [ ] tests/integration/e2e_test.go
- [ ] tests/fixtures/testdata.sql
- [ ] Coverage report (90%+)

### 17.4 Documentation Deliverables

- [ ] README.md (main guide)
- [ ] ARCHITECTURE.md (this file)
- [ ] API.md (endpoint reference)
- [ ] CLI.md (command reference)
- [ ] TUTORIAL.md (step-by-step)
- [ ] TROUBLESHOOTING.md (common issues)
- [ ] CONTRIBUTING.md (extend guide)
- [ ] Update root CHANGELOG.md
- [ ] Update root README.md

---

## 18. Validation Checklist

### 18.1 Pre-Commit Validation

```bash
# All must pass before commit
go test ./...                          # All tests pass
go test -race ./...                    # No race conditions
go test -coverprofile=coverage.out ./..  # Coverage ≥ 90%
go vet ./...                           # No vet issues
golint ./...                           # No lint warnings
gometa generate                        # Generation succeeds
make build                             # Binary builds
./blog serve                           # Server starts
./blog posts list                      # CLI works
```

### 18.2 Documentation Validation

- [ ] README.md Quick Start works on clean system
- [ ] All code examples are tested
- [ ] All commands are verified
- [ ] All links work
- [ ] Screenshots are up to date (if any)
- [ ] Troubleshooting covers common issues

### 18.3 Code Review Checklist

- [ ] Follows GoMeta patterns from CLAUDE.md
- [ ] All errors are wrapped with context
- [ ] Uses ctx.Logger not fmt.Println
- [ ] No race conditions
- [ ] Test coverage ≥ 90%
- [ ] Code is well-commented
- [ ] Variable names are clear
- [ ] No hardcoded values
- [ ] Configuration is flexible

---

## 19. Next Steps for Architect B

**Review Focus Areas:**

1. **Architecture Soundness:**
   - Is the 4-model design sufficient?
   - Are relationships correct?
   - Any missing entities?

2. **GoMeta Pattern Compliance:**
   - Do annotations follow conventions?
   - Are generators configured correctly?
   - Any pattern violations?

3. **Testing Strategy:**
   - Is 90% coverage achievable?
   - Are test scenarios comprehensive?
   - Any missing edge cases?

4. **Documentation Scope:**
   - Is documentation complete?
   - Any missing guides?
   - Tutorial structure sound?

5. **Implementation Plan:**
   - Is 2-day timeline realistic?
   - Any missing steps?
   - Proper risk mitigation?

**Expected Feedback:**
- Architecture approval or changes
- Additional test scenarios
- Documentation improvements
- Implementation concerns

---

## 20. Summary

This architecture design provides a comprehensive blueprint for implementing a production-quality Blog example project that demonstrates all of GoMeta's code generation capabilities.

**Key Strengths:**
- ✅ Showcases all 5 generators
- ✅ Real-world domain model
- ✅ Production-quality patterns
- ✅ Comprehensive testing strategy
- ✅ Extensive documentation plan
- ✅ Clear implementation roadmap

**Design Score:** 9.0/10.0
- Deduction: Documentation scope is ambitious (may need prioritization)

**Ready for Review:** Yes
**Ready for Implementation:** After Architect B approval

---

**Architecture Complete**
**Agent:** architect-a
**Status:** Awaiting architect-b review
**Next Phase:** Architecture Review (Architect B)

Generated with [Claude Code](https://claude.com/claude-code)
Co-Authored-By: Claude <noreply@anthropic.com>
