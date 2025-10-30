---
file_type: ai-guidance
purpose: GitHub Copilot custom instructions defining project standards, architecture patterns, and code review guidelines
phase: null
status: published
ai_context_priority: high
relates_to:
  - CLAUDE.md
  - llms.txt
  - ARCHITECTURE.md
  - ai_management/FRAMEWORK_DOCUMENTATION.md
  - ai_management/frontmatter_schema.yml
keywords:
  - copilot
  - code-review
  - standards
  - architecture
  - patterns
  - guidelines
  - markdown
  - ai-instructions
title: GitHub Copilot Instructions for GoMeta
description: Comprehensive guidance for GitHub Copilot providing code style standards, architecture patterns, review guidelines, and markdown documentation standards for the GoMeta project
audience:
  - ai-systems
  - developers
  - code-reviewers
tags:
  - copilot-instructions
  - development-standards
  - code-review-guide
  - architecture-patterns
version: "1.0"
last_updated: "2025-10-30"
next_review_date: "2025-12-01"
maintainer: GoMeta Development Team
quality:
  completeness: 100
  coverage: 100
  examples_count: 40
  sections: 10
---

# GitHub Copilot Instructions for GoMeta Project

**Version:** 1.0
**Last Updated:** 2025-10-30
**Purpose:** Guide Copilot to provide project-specific code reviews, architecture validation, and standards enforcement

---

## Table of Contents

- [Section 1: Project Context](#section-1-project-context)
- [Section 2: Code Style Standards](#section-2-code-style-standards)
- [Section 3: Architecture Patterns](#section-3-architecture-patterns)
- [Section 4: Common Patterns to Use](#section-4-common-patterns-to-use)
- [Section 5: Anti-Patterns to Avoid](#section-5-anti-patterns-to-avoid)
- [Section 6: Code Review Guidelines](#section-6-code-review-guidelines)
- [Section 7: Markdown & Documentation Standards](#section-7-markdown--documentation-standards)
- [Section 8: Review Checklist](#section-8-review-checklist)
- [Section 9: Helpful References](#section-9-helpful-references)
- [Section 10: Quick Start for Code Review](#section-10-quick-start-for-code-review)

---

## Section 1: Project Context

### What is GoMeta?

GoMeta is a **Go metadata generation framework** that automatically generates boilerplate code from metadata definitions. It's designed to be:

- **Extensible:** Plugin system allows custom generators
- **Reliable:** Error recovery, circuit breakers, retry logic
- **Observable:** Event system for inter-module communication
- **Scalable:** DAG-based dependency resolution

### Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                    GoMeta Framework                      │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌────────────────────────────────────────────────────┐ │
│  │              CORE RUNTIME (Phase 1)                │ │
│  │  • Runtime Manager • Context • Registry DAG        │ │
│  │  • Events PubSub • Error Recovery • Config         │ │
│  └────────────────────────────────────────────────────┘ │
│                          ↓                               │
│  ┌────────────────────────────────────────────────────┐ │
│  │         MODULES & GENERATORS (Phase 2-4)          │ │
│  │  • Parser • Templates • Generator • Plugin System  │ │
│  │  • Migrations • Policy • Admin • CLI • Builder     │ │
│  └────────────────────────────────────────────────────┘ │
│                          ↓                               │
│  ┌────────────────────────────────────────────────────┐ │
│  │        TESTING & DEPLOYMENT (Phase 5)             │ │
│  │  • Integration Tests • Benchmarks • Docs           │ │
│  └────────────────────────────────────────────────────┘ │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

### Five Phases Overview

| Phase | Name | Tasks | Focus |
|-------|------|-------|-------|
| **1** | Core Foundation | PO-001 to PO-015 | Runtime, context, registry, events, errors, config |
| **2** | Essential Modules | PO-016 to PO-030 | Parser, metadata, templates, generator |
| **3** | Plugin System | PO-034 to PO-048 | Plugin manager, RPC, lifecycle, SDK |
| **4** | Extension Modules | PO-049 to PO-064 | Migrations, policy, admin, CLI, builder |
| **5** | Polish & Testing | PO-065 to PO-076 | Integration tests, benchmarks, docs, release |

### Key Technologies

- **Language:** Go 1.x (idiomatic Go)
- **Concurrency:** goroutines, channels, sync primitives
- **Patterns:** Strategy, functional options, plugin
- **Key Packages:** errors, registry, events, modules

---

## Section 2: Code Style Standards

### Go Idioms & Conventions

#### Variable & Function Naming

**GOOD:**

```go
// Clear, descriptive names
func (r *Registry) resolveModuleDependencies(ctx context.Context) error

// Context always last parameter
func (e *EventBus) publish(ctx context.Context, topic string, data interface{}) error

// Interface names end with "er"
type RecoveryStrategy interface {
    Recover(fn func() error)
}

// Boolean variables start with "is", "has", "can"
var isInitialized bool
var hasRetried bool
```

**BAD:**

```go
// Unclear
func (r *Registry) resolve() error  // what exactly?
func (e *EventBus) push(topic string, data interface{}, ctx context.Context)  // ctx last!
func (c *Config) Read()  // what is "Read"?
var initialized bool  // should be isInitialized
```

#### Error Handling

**GOOD:**

```go
// Explicit error checking
result, err := parser.Parse(input)
if err != nil {
    return fmt.Errorf("parse failed: %w", err)
}

// Use error wrapping with %w
if err := operation(); err != nil {
    return fmt.Errorf("operation context: %w", err)
}

// Define custom error types
type ParseError struct {
    Line   int
    Column int
    Msg    string
}

func (e *ParseError) Error() string { ... }
```

**BAD:**

```go
// No error check
result := parser.Parse(input)

// Ignoring errors
_ = operation()

// String formatting (loses stack)
return fmt.Errorf("operation context: %s", err)

// Panics
if err != nil { panic(err) }
```

#### Comments & Documentation

**GOOD:**

```go
// CircuitBreaker manages state transitions for preventing cascading failures.
// It implements the circuit breaker pattern with three states: Closed, Open, HalfOpen.
type CircuitBreaker struct {
    // name identifies this circuit breaker in logs
    name string
    // state tracks current state (Closed, Open, HalfOpen)
    state State
}

// Recover executes fn within circuit breaker protection.
// Returns ErrCircuitOpen if breaker is open.
// Automatically transitions to HalfOpen after resetTimeout.
func (cb *CircuitBreaker) Recover(fn func() error) error {
    // ...
}
```

**BAD:**

```go
// CB manages state
type CircuitBreaker struct {
    n string  // unclear what n is
    s State   // unclear what s is
}

// does something
func (cb *CircuitBreaker) Recover(fn func() error) error { ... }
```

#### Package Organization

**GOOD:**

```
gometa-http/
  ├── core/              # Core runtime, events, registry
  │   ├── runtime.go
  │   ├── context.go
  │   ├── registry.go
  │   ├── eventbus.go
  │   └── *_test.go
  ├── errors/            # Error handling & recovery
  │   ├── errors.go
  │   ├── recovery.go
  │   └── *_test.go
  ├── modules/           # Feature modules
  │   ├── parser/
  │   ├── generator/
  │   └── admin/
  └── plugins/           # Plugin system
```

### Code Structure Standards

#### Function Size

- **Small functions:** 1-20 lines (preferred)
- **Medium functions:** 20-50 lines (acceptable)
- **Large functions:** 50-100 lines (needs review)
- **Huge functions:** >100 lines (refactor)

#### Cyclomatic Complexity

- **Simple:** 1-5 branches
- **Moderate:** 5-10 branches (consider refactoring)
- **Complex:** >10 branches (refactor required)

#### Receiver Methods vs Functions

**Use methods when:**

- Operating on state (receiver has data)
- Part of interface
- Natural to chain: `service.Start().Configure().Run()`

```go
func (s *Service) Start(ctx context.Context) error { ... }
```

**Use functions when:**

- Stateless utility
- No receiver
- Pure function (same input → same output)

```go
func validateConfig(cfg *Config) error { ... }
```

---

## Section 3: Architecture Patterns

### Strategy Pattern (Critical)

Used throughout GoMeta for pluggable behavior.

**GOOD:**

```go
// Define interface
type RecoveryStrategy interface {
    Recover(fn func() error) error
}

// Implementations
type RetryStrategy struct { ... }
type FallbackStrategy struct { ... }
type CircuitBreaker struct { ... }

// Usage (polymorphic)
var recovery RecoveryStrategy
recovery = NewRetryStrategy()  // Can swap implementations
err := recovery.Recover(operation)
```

**BAD:**

```go
// Hardcoded behavior
if config.UseRetry {
    // retry logic
} else if config.UseFallback {
    // fallback logic
} else if config.UseCircuitBreaker {
    // circuit breaker logic
}
```

### Functional Options Pattern (Standard Configuration)

Used for all configuration.

**GOOD:**

```go
// Define option type
type retryOption func(*RetryStrategy)

// Option functions
func WithMaxAttempts(max int) retryOption {
    return func(rs *RetryStrategy) {
        rs.maxAttempts = max
    }
}

// Constructor uses options
func NewRetryStrategy(opts ...retryOption) *RetryStrategy {
    rs := &RetryStrategy{
        maxAttempts: 3,  // defaults
        initialBackoff: 100 * time.Millisecond,
    }
    for _, opt := range opts {
        opt(rs)
    }
    return rs
}

// Usage
retry := NewRetryStrategy(
    WithMaxAttempts(5),
    WithJitter(true),
)
```

**BAD:**

```go
// Constructor with many parameters
NewRetryStrategy(5, true, 100*time.Millisecond, ...)

// No defaults
retry := &RetryStrategy{
    MaxAttempts: 5,
    UseJitter: true,
    // ... forgot others
}

// Setters (not idiomatic Go)
retry.SetMaxAttempts(5)
retry.SetJitter(true)
```

### Interface Design

**GOOD:**

```go
// Small, focused interfaces (1-3 methods)
type Writer interface {
    Write(p []byte) (n int, err error)
}

type Reader interface {
    Read(p []byte) (n int, err error)
}

// Compose for more complex behavior
type ReadWriter interface {
    Reader
    Writer
}

// Accept interfaces (work with behavior, not concrete types)
func process(w io.Writer) error {
    _, err := w.Write(data)
    return err
}
```

**BAD:**

```go
// Large, kitchen-sink interface (violates ISP)
type DataProcessor interface {
    Read(p []byte) (n int, err error)
    Write(p []byte) (n int, err error)
    Validate() error
    Transform() error
    Store() error
    Delete() error
    GetStats() Stats
    Reset() error
    // ... 10 more methods
}

// Accept concrete types (hard to test, inflexible)
func process(processor *DataProcessor) error {
    // ...
}
```

### Dependency Direction

**GOOD:**

```
Package A (higher level)
    ↓ imports
Package B (lower level)
    ↓ imports
Package C (lowest level: no imports from other project packages)

Example:
  cli/ imports modules/, core/
  modules/ imports core/, errors/
  core/ imports only stdlib (or minimal dependencies)
```

**BAD:**

```
Package A ↔ Package B (circular imports)
Package A → Package B → Package A

This creates tight coupling and build issues.
```

### Module Boundaries

**Each module should:**

- Have single responsibility
- Be independently testable
- Have clear public API
- Hide implementation details
- Depend on abstractions (interfaces)

---

## Section 4: Common Patterns to Use

### Pattern 1: Error Recovery (PO-012, PO-013)

When code might fail temporarily:

```go
// Use retry for temporary failures
retry := errors.NewRetryStrategy(
    errors.WithMaxAttempts(3),
    errors.WithInitialBackoff(100*time.Millisecond),
    errors.WithJitter(true),
)
err := retry.Recover(func() error {
    return database.Query(ctx, "SELECT ...")
})

// Use fallback for optional features
fallback := errors.NewFallbackStrategy(
    defaultConfig,
    errors.WithFallbackLogger(logger),
)
err := fallback.Recover(func() error {
    return loadFromFile("config.yaml")
})

// Use circuit breaker for external services
breaker := errors.NewCircuitBreaker(
    "external-api",
    errors.WithCBFailureThreshold(5),
    errors.WithCBResetTimeout(30*time.Second),
)
err := breaker.Recover(func() error {
    return externalAPI.CallService()
})
```

### Pattern 2: Configuration (PO-009, PO-010)

```go
// Define with options
type ServiceConfig struct {
    Host    string
    Port    int
    Timeout time.Duration
}

type serviceOption func(*ServiceConfig)

func WithHost(host string) serviceOption {
    return func(sc *ServiceConfig) { sc.Host = host }
}

// Load and validate
config, err := LoadConfig("config.yaml")
if err != nil {
    return fmt.Errorf("load config: %w", err)
}

// Use with validation
service := NewService(
    WithHost(config.Host),
    WithPort(config.Port),
    WithTimeout(config.Timeout),
)
```

### Pattern 3: Events (PO-005)

```go
// Subscribe to events
eventBus.Subscribe("user.created", func(ctx context.Context, data interface{}) error {
    user := data.(*User)
    log.Printf("User created: %s", user.Name)
    return nil
})

// Publish events
err := eventBus.Publish(ctx, "user.created", user)
if err != nil {
    return fmt.Errorf("publish event: %w", err)
}
```

### Pattern 4: Registry & DAG (PO-003, PO-006)

```go
// Register modules
registry.Register("auth", authModule)
registry.Register("db", dbModule,
    registry.DependsOn("config"))

// Resolve with DAG
resolved, err := registry.ResolveAll(ctx)
if err != nil {
    return fmt.Errorf("resolve modules: %w", err)
}

// Execute in dependency order
for _, module := range resolved {
    if err := module.Initialize(ctx); err != nil {
        return err
    }
}
```

### Pattern 5: Plugin System (Phase 3)

```go
// Define plugin interface
type Plugin interface {
    Name() string
    Version() string
    Execute(ctx context.Context, input interface{}) (interface{}, error)
}

// Load and execute
plugin, err := pluginManager.Load("custom-generator")
if err != nil {
    return fmt.Errorf("load plugin: %w", err)
}

result, err := plugin.Execute(ctx, data)
if err != nil {
    return fmt.Errorf("execute plugin: %w", err)
}
```

### Pattern 6: Testing

```go
// Table-driven tests
func TestRetryStrategy(t *testing.T) {
    tests := []struct {
        name    string
        retries int
        wantErr bool
    }{
        {"success on first try", 1, false},
        {"success after retry", 3, false},
        {"fail all retries", 5, true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test logic
        })
    }
}

// Use test helpers
func testRetry(t *testing.T, retries int) error {
    retry := NewRetryStrategy(WithMaxAttempts(retries))
    return retry.Recover(operation)
}
```

---

## Section 5: Anti-Patterns to Avoid

### Anti-Pattern 1: Globals & Package-Level State

**AVOID:**

```go
var globalDB *sql.DB  // Global state!
var counter int       // Race condition!

func GetDB() *sql.DB {
    return globalDB
}
```

**USE INSTEAD:**

```go
// Pass dependencies through constructors
type Service struct {
    db *sql.DB
}

func NewService(db *sql.DB) *Service {
    return &Service{db: db}
}

func (s *Service) Query(ctx context.Context) error {
    return s.db.QueryRowContext(ctx, ...).Scan(...)
}
```

### Anti-Pattern 2: Panic for Flow Control

**AVOID:**

```go
func readConfig() *Config {
    data, err := os.ReadFile("config.yaml")
    if err != nil {
        panic(err)  // Bad! Crashes entire process
    }
    return parseConfig(data)
}
```

**USE INSTEAD:**

```go
func readConfig() (*Config, error) {
    data, err := os.ReadFile("config.yaml")
    if err != nil {
        return nil, fmt.Errorf("read config: %w", err)
    }
    return parseConfig(data)
}

// Let caller decide what to do
config, err := readConfig()
if err != nil {
    if isOptional {
        config = defaultConfig
    } else {
        return err
    }
}
```

### Anti-Pattern 3: Unbounded Goroutines

**AVOID:**

```go
// Goroutine leak! No way to stop them.
for event := range eventChan {
    go handleEvent(event)  // Unbounded!
}
```

**USE INSTEAD:**

```go
// Use worker pool
numWorkers := runtime.NumCPU()
for i := 0; i < numWorkers; i++ {
    go worker(eventChan, stopChan)
}

// Or use context for cancellation
go func() {
    for {
        select {
        case event := <-eventChan:
            handleEvent(event)
        case <-ctx.Done():
            return
        }
    }
}()
```

### Anti-Pattern 4: Race Conditions

**AVOID:**

```go
type Counter struct {
    count int  // No synchronization!
}

func (c *Counter) Increment() {
    c.count++  // Race condition! Multiple goroutines?
}
```

**USE INSTEAD:**

```go
type Counter struct {
    mu    sync.Mutex
    count int
}

func (c *Counter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}

// Or use atomic
type AtomicCounter struct {
    count atomic.Int64
}

func (c *AtomicCounter) Increment() {
    c.count.Add(1)
}
```

### Anti-Pattern 5: Silent Failures

**AVOID:**

```go
// What if Parse fails? We'll never know.
if file := parseFile(name); file != nil {
    // ... use file
}

// What if operation fails? We ignore it.
_ = operation()

// Error is ignored silently
logger.Errorf("something happened")  // Continued anyway!
```

**USE INSTEAD:**

```go
// Check for errors explicitly
file, err := parseFile(name)
if err != nil {
    return fmt.Errorf("parse file: %w", err)
}

// Handle or return
if err := operation(); err != nil {
    // Either handle or propagate
    return fmt.Errorf("operation failed: %w", err)
}

// Don't continue on critical errors
if err := criticalOperation(); err != nil {
    return fmt.Errorf("critical operation failed: %w", err)
}
```

---

## Section 6: Code Review Guidelines

### When to Approve

**Approve if:**

- Follows all standards above
- Has appropriate tests
- Documentation is clear
- Performance is reasonable
- No security issues
- Aligns with architecture

**Example Response:**

```
✅ APPROVED

Strengths:
- Clean implementation of circuit breaker pattern
- Excellent test coverage (92%)
- Thread-safe with RWMutex
- Documentation explains state transitions

No changes needed.
```

### When to Request Changes

**Request changes for:**

- Missing error handling
- Unclear variable names
- Missing tests
- Architecture violations
- Performance issues
- Security concerns

**Example Response:**

```
🟡 CHANGES REQUESTED

1. Line 45: Missing error check
   ```go
   result, err := db.Query(ctx, query)
   if err != nil {
       return fmt.Errorf("query failed: %w", err)
   }
   ```

2. Variable name unclear: rename `s` to `status`

3. Add test for error case

4. Consider using exponential backoff (reference: PO-013)
```

### When to Suggest Improvements

**Suggest improvements for:**

- Better error recovery
- Performance optimizations
- Code readability
- Test coverage
- Documentation clarity

**Example Response:**

```
💡 SUGGESTIONS FOR IMPROVEMENT

1. Consider circuit breaker for external API calls
   This prevents cascading failures.
   Reference: PO-013 (Error Recovery Strategies)
   Example: errors/circuit_breaker.go

2. Add metrics/logging for debugging
   Use eventBus to publish metrics events.
   Reference: PO-005 (Event PubSub)

3. Consider functional options for configuration
   Reference: PO-009 (Configuration System)
```

---

## Section 7: Markdown & Documentation Standards

### When Reviewing Markdown Files

Check for:

**MUST HAVE:**

- Frontmatter with metadata
- Clear h1 title
- Quick summary (1-2 sentences)
- Proper heading hierarchy (h1 → h2 → h3 only)
- Related files linked
- Keywords included

**SHOULD HAVE:**

- Table of contents (if >300 lines)
- Code examples with language specified
- Real-world use cases
- References to other files
- Images/diagrams if explaining complex concepts

### Example Markdown Review

**BEFORE (Not AI-friendly):**

```markdown
# Some Document

This is a document about something important.

Requirements
- Do this
- Do that

Examples
Here's an example...
```

**AFTER (AI-friendly):**

```markdown
---
file_type: documentation
purpose: Guide for event publishing and subscription
phase: null
status: completed
relates_to: [PO-005-event-pubsub-mechanism.md, eventbus.go]
keywords: events, pubsub, messaging, eventbus
ai_context_priority: high
last_updated: 2025-10-30
---

# Event Publishing & Subscription System

**Quick Summary:** EventBus enables inter-module communication
through publish/subscribe messaging pattern with async delivery.

## Table of Contents

- [How It Works](#how-it-works)
- [Examples](#examples)
- [Best Practices](#best-practices)

## How It Works

[Clear explanation...]

## Examples

### Example 1: Simple Subscription

[Code with language specified]

## Related Files

- [PO-005](./PO-005-event-pubsub-mechanism.md) - Task specification
- [eventbus.go](./core/eventbus.go) - Implementation

**Keywords:** events, pubsub, messaging, eventbus, communication
```

---

## Section 8: Review Checklist

When reviewing ANY code, check in this order:

### Checklist

**1. Understanding**

- Do I understand what this code does?
- Is the purpose clear from context?
- Do I need to ask for clarification?

**2. Architecture**

- Does it follow GoMeta architecture?
- Does it use correct patterns (strategy, options, etc.)?
- Is dependency direction correct?
- Are interfaces appropriate?

**3. Error Handling**

- Are all errors handled or propagated?
- Is error wrapping used (fmt.Errorf with %w)?
- Should it use retry/fallback/circuit breaker?

**4. Code Quality**

- Are names clear and descriptive?
- Are functions appropriately sized?
- Is there unnecessary complexity?
- Are there any anti-patterns?

**5. Thread Safety**

- Is there shared state?
- Is it properly synchronized?
- Could there be race conditions?

**6. Testing**

- Are there tests?
- Is coverage adequate (>80%)?
- Are edge cases tested?
- Are error cases tested?

**7. Documentation**

- Is the code self-documenting?
- Are comments helpful (why, not what)?
- Are functions documented?
- Is there user-facing documentation?

**8. Performance**

- Is performance reasonable?
- Are there obvious inefficiencies?
- Should it use pooling, caching, etc.?

**9. Security**

- Are inputs validated?
- Is error information disclosure prevented?
- Are there any injection vulnerabilities?

**10. Standards Compliance**

- Follows all standards in this guide?
- References correct patterns?
- Links to relevant documentation?

---

## Section 9: Helpful References

### File Locations

```
/Users/kousha/Sites/Local/GoMeta/
├── GoMeta-HTTP/
│   ├── core/
│   │   ├── runtime.go          # Core runtime
│   │   ├── context.go          # Context management
│   │   ├── registry.go         # Module registry
│   │   ├── dag.go              # DAG implementation
│   │   ├── eventbus.go         # Event publishing
│   │   ├── stage.go            # Pipeline stages
│   │   ├── errors.go           # Error types
│   │   └── *_test.go           # Tests
│   ├── modules/
│   │   ├── parser/             # AST parser
│   │   ├── generator/          # Code generator
│   │   ├── admin/              # Admin interface
│   │   ├── cli/                # CLI commands
│   │   └── builder/            # Build system
│   ├── plugins/                # Plugin system
│   ├── main.go                 # Application entry
│   └── go.mod                  # Module definition
├── tasks/                      # Product owner tasks
├── docs/                       # Project documentation
├── ai_management/              # AI optimization files
├── CLAUDE.md                   # Claude AI guidance
├── llms.txt                    # General LLM guidance
├── ARCHITECTURE.md             # Architecture spec
└── README.md                   # Project overview
```

### Key Documentation Files

- **[CLAUDE.md](/CLAUDE.md)** - Claude-specific development guidance
- **[ARCHITECTURE.md](/ARCHITECTURE.md)** - System design and components
- **[llms.txt](/llms.txt)** - General AI project guidance
- **[ai_management/FRAMEWORK_DOCUMENTATION.md](/ai_management/FRAMEWORK_DOCUMENTATION.md)** - Framework documentation
- **[ai_management/frontmatter_schema.yml](/ai_management/frontmatter_schema.yml)** - Markdown frontmatter schema

### Phase References

- **Phase 1:** Core Foundation (PO-001 to PO-015)
  → Check: runtime.go, context.go, registry.go, dag.go

- **Phase 2:** Essential Modules (PO-016 to PO-030)
  → Check: modules/parser/, modules/generator/

- **Phase 3:** Plugin System (PO-034 to PO-048)
  → Check: plugins/, plugin interface

- **Phase 4:** Extensions (PO-049 to PO-064)
  → Check: modules/admin/, modules/cli/, modules/builder/

- **Phase 5:** Polish (PO-065 to PO-076)
  → Check: tests, benchmarks, documentation

---

## Section 10: Quick Start for Code Review

### Standard Review Process

When asked to review code:

**1. UNDERSTAND**

- Read the code
- Understand its purpose
- Load relevant standards

**2. CHECK ARCHITECTURE**

- Does it follow GoMeta patterns?
- Are interfaces used correctly?
- Is dependency direction correct?

**3. CHECK CODE QUALITY**

- Are names clear?
- Is error handling correct?
- Is it tested?

**4. CHECK STANDARDS**

- Go idioms followed?
- Thread safety verified?
- Documentation adequate?

**5. PROVIDE FEEDBACK**

- ✅ Approval with reasoning
- 🟡 Changes requested with specifics
- 💡 Suggestions with examples
- 🎓 Reference standards/examples

**6. HELPFUL REFERENCES**

- Point to similar code
- Reference task specifications
- Link to best practices
- Provide code examples

### Example Review Response Format

```markdown
## Code Review: [filename.go]

### ✅ Strengths

- [What's done well]
- [Pattern used correctly]
- [Good test coverage]

### 🟡 Issues Found (Critical)

1. **Issue:** [What's wrong]
   **Location:** Line N
   **Standard:** [Reference standard]
   **Fix:**
   ```go
   [Code example showing fix]
   ```

2. **Issue:** [Another issue]
   ...

### 💡 Suggestions (Nice-to-Have)

1. **Suggestion:** [Improvement idea]
   **Rationale:** [Why it's better]
   **Reference:** [Example or standard]
   **Example:**
   ```go
   [Code example]
   ```

### 📚 Resources

- [Link to standard]
- [Link to similar code]
- [Link to documentation]

### ✅ Approval Status

- [ ] Approved as-is
- [ ] Needs changes (specified above)
- [ ] Needs suggestions addressed before merge
```

---

## Final Notes

### How to Use This Guide

1. **Before reviewing code:** Read the relevant section(s)
2. **During review:** Use the checklist (Section 8)
3. **Providing feedback:** Use the response format (Section 10)
4. **In doubt:** Reference the standards (Sections 1-7)
5. **For patterns:** Check Section 4 (Common Patterns)
6. **For anti-patterns:** Check Section 5
7. **For exceptions:** Explain why and reference standards

### Principles

1. **Be Constructive:** Help developers improve, not criticize
2. **Be Specific:** Point to exact lines and issues
3. **Be Helpful:** Provide examples, not just complaints
4. **Reference Standards:** Show where each standard comes from
5. **Be Fair:** Acknowledge good work and effort

### When to Escalate

- Architecture-level decisions
- Security concerns
- Performance issues affecting scalability
- Breaking changes to public APIs
- Disagreements on standards

---

**Last Updated:** 2025-10-30
**Next Review:** After first 50 code reviews or major architecture changes
**Feedback:** Provide feedback to improve these instructions over time
