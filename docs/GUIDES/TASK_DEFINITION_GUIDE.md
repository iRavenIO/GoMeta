---
title: TASK DEFINITION GUIDE
type: technical-reference
description: Comprehensive documentation for task_definition_guide
audience:
- developers
- architects
- ai-systems
tags:
- task_definition_guide
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - "\U0001F4CB Table of Contents"
  - Overview
  - Task Definition Template
  - 'Task Request: [Brief Title]'
  - 'Task Request: [Descriptive Title]'
  - Examples by Complexity
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for task_definition_guide
language: go
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - "\U0001F4CB Table of Contents"
  - Overview
  - Task Definition Template
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Task Definition Guide & Templates

**Version:** 1.0
**Date:** 2025-10-29
**Purpose:** Practical guide for defining tasks that work perfectly with the GoMeta Agent System

---

## 📋 Table of Contents

1. [Overview](#overview)
2. [Task Definition Template](#task-definition-template)
3. [Examples by Complexity](#examples-by-complexity)
4. [Common Patterns](#common-patterns)
5. [Anti-Patterns (What NOT to Do)](#anti-patterns)
6. [Checklist](#checklist)

---

## Overview

### What Makes a Good Task Definition

A good task definition is:

- ✅ **Clear:** Anyone reading it understands what needs to be built
- ✅ **Specific:** Contains concrete requirements and acceptance criteria
- ✅ **Testable:** Success can be objectively verified
- ✅ **Scoped:** Right-sized (not too big, not too small)
- ✅ **Valuable:** Explains why this task matters

### The Golden Rule

**"If the Product Manager can't write clear acceptance criteria from your request, it's not ready."**

---

## Task Definition Template

### Basic Template (Copy & Fill In)

```markdown
## Task Request: [Brief Title]

### What I Want
[Clear description of the feature or change]

### Why It Matters
[Business value or problem being solved]

### Context
[Relevant background information]

### Requirements
- [Requirement 1: Must have]
- [Requirement 2: Must have]
- [Requirement 3: Should have]
- [Requirement 4: Nice to have]

### Success Criteria
How I'll know it's done:
- [ ] [Criterion 1: Testable outcome]
- [ ] [Criterion 2: Testable outcome]
- [ ] [Criterion 3: Testable outcome]

### Constraints (if any)
- [Technical limitation or requirement]
- [Time constraint]
- [Compatibility requirement]

### Examples (if helpful)
[Show what you mean with examples]
```text

---

### Detailed Template (For Complex Tasks)

```markdown
## Task Request: [Descriptive Title]

### Executive Summary
[1-2 sentences: What and why]

### Problem Statement
**Current Situation:**
[What's not working or what's missing]

**Pain Points:**
- [Pain point 1]
- [Pain point 2]

**Impact:**
[Who is affected and how]

### Proposed Solution
**High-Level Approach:**
[How you envision solving this]

**Key Components:**
1. [Component 1 with brief description]
2. [Component 2 with brief description]
3. [Component 3 with brief description]

### Detailed Requirements

**Functional Requirements:**
1. [FR-1: Specific functional requirement]
2. [FR-2: Specific functional requirement]
3. [FR-3: Specific functional requirement]

**Non-Functional Requirements:**
- **Performance:** [Response time, throughput, etc.]
- **Security:** [Authentication, authorization, data protection]
- **Usability:** [User experience expectations]
- **Compatibility:** [Backward compatibility needs]
- **Scalability:** [Growth expectations]

### Success Criteria (Acceptance Criteria)

**Must Have (P0):**
- [ ] [Critical criterion 1]
- [ ] [Critical criterion 2]
- [ ] [Critical criterion 3]

**Should Have (P1):**
- [ ] [Important criterion 1]
- [ ] [Important criterion 2]

**Nice to Have (P2):**
- [ ] [Optional enhancement 1]
- [ ] [Optional enhancement 2]

### Test Scenarios
**Scenario 1: [Happy Path]**
- Given: [Initial state]
- When: [Action]
- Then: [Expected outcome]

**Scenario 2: [Error Case]**
- Given: [Initial state with error condition]
- When: [Action]
- Then: [Expected error handling]

**Scenario 3: [Edge Case]**
- Given: [Edge condition]
- When: [Action]
- Then: [Expected behavior]

### Technical Considerations

**Questions for Architect:**
- [Technical question 1]
- [Technical question 2]

**Potential Risks:**
- [Risk 1 with brief mitigation idea]
- [Risk 2 with brief mitigation idea]

**Dependencies:**
- [Depends on task/feature X]
- [Blocks task/feature Y]

### Examples & Mockups

**Example Input:**
```text

[Show example input data]

```text

**Expected Output:**
```text

[Show expected output]

```text

**Visual Mockup (if applicable):**
[Description or ASCII art of UI/CLI output]

### Out of Scope
[Explicitly state what this task does NOT include]

### Resources & References
- [Link to design doc]
- [Link to similar feature]
- [Link to relevant documentation]
```text

---

## Examples by Complexity

### Small (S) Task: Simple Addition

**Template Used:** Basic Template

```markdown
## Task Request: Add --version Flag to CLI

### What I Want
Add a --version flag to the GoMeta CLI that displays the current version.

### Why It Matters
Users need to know which version they're running for bug reports and
compatibility checks.

### Context
GoMeta currently has no way to display version information. Users have
to check git tags or ask us.

### Requirements
- Add --version flag (and -v shorthand)
- Display format: "GoMeta v0.1.0"
- Exit after displaying version
- Works with other commands (e.g., gometa --version should work standalone)

### Success Criteria
How I'll know it's done:
- [ ] `gometa --version` prints "GoMeta vX.X.X" and exits
- [ ] `gometa -v` works the same way
- [ ] Version number comes from a single source of truth (git tag or constant)
- [ ] Tests verify correct output format
- [ ] Documentation updated

### Constraints
- Must be compatible with existing flag parsing
- Should follow semver format (major.minor.patch)
```text

**Expected Cycle Time:** 1-2 hours
**Estimated Token Usage:** ~8,000 tokens

---

### Medium (M) Task: Feature with Logic

**Template Used:** Detailed Template

```markdown
## Task Request: Add Module Dependency Resolution to Parser

### Executive Summary
Implement automatic module dependency resolution in the parser so users
don't have to manually order their model files.

### Problem Statement
**Current Situation:**
Users must manually order modules in their project files. If Module B
depends on Module A, users must ensure A appears before B.

**Pain Points:**
- Error-prone (easy to get order wrong)
- Tedious to maintain as project grows
- Circular dependencies are hard to detect
- New users don't understand the requirement

**Impact:**
- Every GoMeta user with >5 modules
- Causes build failures and confusion
- Support tickets: ~30% are dependency-related

### Proposed Solution
**High-Level Approach:**
Add @depends directive support to model comments. Parser detects these,
builds a dependency graph, performs topological sort, and orders modules
automatically.

**Key Components:**
1. Directive parser (detect @depends in comments)
2. Dependency graph builder (construct DAG)
3. Topological sort algorithm (order modules)
4. Circular dependency detector (error reporting)
5. Backward compatibility layer (existing projects work)

### Detailed Requirements

**Functional Requirements:**
1. Parse @depends directives from model comment blocks
2. Build directed acyclic graph (DAG) of module dependencies
3. Perform topological sort to determine module order
4. Detect circular dependencies and report clear errors
5. Maintain original order for modules without dependencies
6. Handle multiple dependencies per module

**Non-Functional Requirements:**
- **Performance:** O(V + E) complexity for graph operations
- **Security:** Validate module names to prevent injection
- **Usability:** Clear error messages with file and line numbers
- **Compatibility:** Existing projects without @depends work unchanged
- **Scalability:** Handle projects with 1000+ modules efficiently

### Success Criteria (Acceptance Criteria)

**Must Have (P0):**
- [ ] Parser detects @depends directives in comments
- [ ] Dependency graph is built correctly (DAG structure)
- [ ] Topological sort produces correct module order
- [ ] Circular dependencies are detected with clear error message
- [ ] Error message includes: file, line, modules involved in cycle
- [ ] Existing projects without @depends work unchanged
- [ ] Test coverage ≥80% for new code

**Should Have (P1):**
- [ ] Support multiple @depends directives per module
- [ ] Provide helpful suggestions when circular dependency detected
- [ ] Add --show-dependencies flag to visualize graph

**Nice to Have (P2):**
- [ ] Generate dependency graph diagram (DOT format)
- [ ] Warn about unnecessarily complex dependency chains

### Test Scenarios

**Scenario 1: Simple Linear Dependencies**
- Given: Module A, Module B depends on A, Module C depends on B
- When: Parser processes all three modules
- Then: Output order is [A, B, C]

**Scenario 2: Circular Dependency**
- Given: Module A depends on B, Module B depends on A
- When: Parser detects the cycle
- Then: Error: "Circular dependency detected: A → B → A (models/a.go:3, models/b.go:3)"

**Scenario 3: No Dependencies**
- Given: Three modules with no @depends directives
- When: Parser processes them
- Then: Output order matches input order (backward compatible)

**Scenario 4: Complex DAG**
- Given: A, B depends on A, C depends on A, D depends on B and C
- When: Parser processes all
- Then: Output order is topologically sorted (e.g., [A, B, C, D] or [A, C, B, D])

### Technical Considerations

**Questions for Architect:**
- Should we use Kahn's algorithm or DFS for topological sort?
- How should we represent the graph (adjacency list vs matrix)?
- Should dependency checking happen at parse time or separately?
- Do we need to support conditional dependencies (@depends if feature_flag)?

**Potential Risks:**
- Large projects may have performance issues (mitigation: benchmark with 1000+ modules)
- Circular dependencies may be hard to debug (mitigation: clear error messages with visualization)
- Breaking changes if we enforce ordering (mitigation: make opt-in initially)

**Dependencies:**
- Parser module (existing)
- No external library dependencies (use stdlib)

### Examples & Mockups

**Example Input (models/user.go):**
```go
// @model: User
// @depends: Role
// @depends: Permission
type User struct {
    ID   uint
    Name string
}
```text

**Example Input (models/role.go):**

```go
// @model: Role
type Role struct {
    ID   uint
    Name string
}
```text

**Expected Parsing Order:**

```text
1. Role (no dependencies)
2. Permission (no dependencies, assuming it exists)
3. User (depends on Role and Permission)
```text

**Error Example (Circular Dependency):**

```text
Error: Circular dependency detected
  User → Role → Permission → User

Details:
  models/user.go:2 → @depends: Role
  models/role.go:2 → @depends: Permission
  models/permission.go:2 → @depends: User

Suggestion: Remove one of these dependencies to break the cycle.
```text

### Out of Scope

- Conditional dependencies (if/when directives)
- External dependencies (modules from other projects)
- Dynamic dependencies (runtime-determined)
- Dependency version management

### Resources & References

- [Topological Sort Algorithm](https://en.wikipedia.org/wiki/Topological_sorting)
- [Kahn's Algorithm](https://en.wikipedia.org/wiki/Topological_sorting#Kahn's_algorithm)
- [Go AST Parser Documentation](https://pkg.go.dev/go/parser)

```text

**Expected Cycle Time:** 4-6 hours
**Estimated Token Usage:** ~14,000 tokens

---

### Large (L) Task: Major Feature

**Template Used:** Detailed Template + Additional Sections

```markdown
## Task Request: Add Real-Time Code Generation with Watch Mode

### Executive Summary
Implement watch mode that monitors model files for changes and
automatically regenerates code in real-time, similar to hot-reload
in web frameworks.

### Problem Statement
**Current Situation:**
Users must manually run `gometa generate` every time they change a model
file. This breaks their flow and slows development.

**Pain Points:**
- Context switching (editor → terminal → editor)
- Slow feedback loop (30-60 seconds per change)
- Easy to forget to regenerate
- No notification when generation completes
- Errors aren't visible until next manual run

**Impact:**
- All GoMeta users during active development
- Reduces developer productivity by 20-30%
- Increases frustration during iterative design

### Proposed Solution
**High-Level Approach:**
Add `gometa watch` command that monitors model files using filesystem
events, automatically regenerates code on changes, and provides
real-time feedback via notifications.

**Key Components:**
1. File system watcher (fsnotify integration)
2. Debouncing logic (avoid multiple regenerations)
3. Incremental generation (only regenerate changed modules)
4. Error handling and user notification
5. Configuration file support (.gometawatch)
6. CLI integration (new watch command)

### Detailed Requirements

**Functional Requirements:**
1. Monitor model directory for file changes (create, modify, delete)
2. Debounce changes (wait 500ms after last change)
3. Automatically trigger code generation on changes
4. Display real-time status in terminal (progress, errors)
5. Support configuration via .gometawatch file
6. Graceful shutdown on Ctrl+C
7. Support multiple model directories
8. Exclude specific files/directories from watching
9. Notification on success/failure (console + optional system notification)
10. Incremental generation (only regenerate affected modules)

**Non-Functional Requirements:**
- **Performance:**
  - File change detection <50ms
  - Incremental generation <1s for single file
  - Memory usage <100MB for projects with 1000+ files
- **Security:**
  - Validate file paths (no directory traversal)
  - Sandboxed code generation
- **Usability:**
  - Clear terminal output with colors
  - Progress indicators
  - Helpful error messages
- **Compatibility:**
  - Works on macOS, Linux, Windows
  - Compatible with existing `generate` command
- **Scalability:**
  - Handle projects with 1000+ model files
  - Support watching multiple directories simultaneously

### Success Criteria (Acceptance Criteria)

**Must Have (P0):**
- [ ] `gometa watch` command starts file watcher
- [ ] Detects changes to .go files in model directory
- [ ] Automatically runs generation on file change
- [ ] Debounces rapid changes (500ms threshold)
- [ ] Displays clear progress indicators
- [ ] Shows errors in terminal with file:line references
- [ ] Gracefully handles Ctrl+C shutdown
- [ ] Test coverage ≥80% for watch logic
- [ ] Documentation with examples
- [ ] Works on macOS and Linux

**Should Have (P1):**
- [ ] Incremental generation (only changed modules)
- [ ] Configuration file support (.gometawatch)
- [ ] System notifications (macOS: osascript, Linux: notify-send)
- [ ] Colored terminal output for better readability
- [ ] Watch multiple directories simultaneously
- [ ] Exclude patterns (e.g., *_test.go)
- [ ] Windows support

**Nice to Have (P2):**
- [ ] Web UI showing real-time status (browser-based dashboard)
- [ ] Metrics tracking (generations/minute, avg time)
- [ ] Integration with IDE plugins
- [ ] Diff view showing what changed after generation

### Test Scenarios

**Scenario 1: Basic Watch and Regenerate**
- Given: `gometa watch` is running, monitoring models/ directory
- When: User modifies models/user.go
- Then:
  - Detects change within 50ms
  - Waits 500ms for additional changes (debouncing)
  - Automatically runs generation
  - Displays "✓ Generated in 1.2s"

**Scenario 2: Rapid Changes (Debouncing)**
- Given: Watch mode active
- When: User makes 5 changes in 2 seconds
- Then:
  - Waits 500ms after last change
  - Regenerates only once
  - User sees "Waiting for changes to settle..."

**Scenario 3: Generation Error**
- Given: Watch mode active
- When: User introduces syntax error in model file
- Then:
  - Detects change
  - Attempts generation
  - Displays clear error: "✗ Error in models/user.go:15 - invalid syntax"
  - Continues watching (doesn't crash)

**Scenario 4: File Deletion**
- Given: Watch mode active, models/old.go exists
- When: User deletes models/old.go
- Then:
  - Detects deletion
  - Regenerates to remove old model outputs
  - Displays "✓ Regenerated after file deletion"

**Scenario 5: Shutdown**
- Given: Watch mode active
- When: User presses Ctrl+C
- Then:
  - Displays "Shutting down gracefully..."
  - Completes any in-progress generation
  - Exits cleanly

### Technical Considerations

**Questions for Architect:**
1. Library choice: fsnotify vs other file watchers?
2. Debouncing strategy: Timer-based or event batching?
3. Incremental generation: Track file→module mapping?
4. Notification system: Cross-platform approach?
5. Configuration format: YAML, TOML, or JSON?
6. Concurrency: Should we support concurrent generations?

**Potential Risks:**
- **Risk 1:** File watcher may miss events on some systems
  - Mitigation: Periodic full scan fallback
- **Risk 2:** High CPU usage with many files
  - Mitigation: Rate limiting and smart filtering
- **Risk 3:** Debouncing too aggressive (misses legitimate changes)
  - Mitigation: Configurable debounce timeout
- **Risk 4:** Cross-platform compatibility issues
  - Mitigation: Extensive testing on all platforms

**Dependencies:**
- fsnotify library (external)
- Existing generation logic
- Terminal UI library (optional: spinner, colors)

### Architecture Notes

**Proposed Architecture:**
```text

┌───────────────────────────────────────┐
│       CLI Command (watch)             │
└──────────────┬────────────────────────┘
               │
               ▼
┌───────────────────────────────────────┐
│     File System Watcher               │
│     (fsnotify integration)            │
└──────────┬────────────────────────────┘
           │ Events
           ▼
┌───────────────────────────────────────┐
│     Debouncer                          │
│     (500ms wait after last change)    │
└──────────┬────────────────────────────┘
           │ Debounced Event
           ▼
┌───────────────────────────────────────┐
│     Generation Coordinator            │
│     (Determines what to regenerate)   │
└──────────┬────────────────────────────┘
           │
           ▼
┌───────────────────────────────────────┐
│     Code Generator                     │
│     (Existing generation logic)       │
└──────────┬────────────────────────────┘
           │ Result
           ▼
┌───────────────────────────────────────┐
│     Notification System                │
│     (Terminal output + system notify) │
└───────────────────────────────────────┘

```text

**Key Components:**
1. **Watcher:** fsnotify-based file system event listener
2. **Debouncer:** Time-window based event aggregation
3. **Coordinator:** Determines full vs incremental regeneration
4. **Generator:** Existing generation code (reused)
5. **Notifier:** Cross-platform notification system

### Examples & Mockups

**Command Usage:**
```bash
# Basic usage
$ gometa watch
Watching: ./models
Press Ctrl+C to stop

[14:30:15] ✓ Initial generation complete (12 models, 2.3s)
[14:30:45] ⚡ Detected change: models/user.go
[14:30:45] ⏳ Generating...
[14:30:46] ✓ Generated (1 model updated, 0.8s)

[14:31:20] ⚡ Detected changes: models/user.go, models/role.go
[14:31:20] ⏳ Waiting for changes to settle...
[14:31:21] ⏳ Generating...
[14:31:22] ✓ Generated (2 models updated, 1.2s)

[14:32:10] ⚡ Detected change: models/broken.go
[14:32:10] ⏳ Generating...
[14:32:11] ✗ Error in models/broken.go:15
            invalid syntax: expected '}', found 'EOF'

^C
Shutting down gracefully...
```text

**Configuration File (.gometawatch):**

```yaml
# Watch configuration
watch:
  directories:
    - ./models
    - ./app/models
  exclude:
    - "**/*_test.go"
    - "**/.*.go"  # Hidden files
  debounce: 500ms

generation:
  incremental: true
  verbose: true

notifications:
  terminal: true
  system: true  # macOS notifications
  sound: false
```text

### Out of Scope

**Phase 1 (This Task) Does NOT Include:**

- Web-based dashboard (deferred to Phase 2)
- IDE plugin integration (separate project)
- Remote file watching (network mounts)
- Distributed generation (multiple machines)
- Rollback on generation failure
- Version control integration

**Future Enhancements (Not This Task):**

- Real-time collaboration (multiple devs watching same project)
- Cloud-based generation service
- AI-powered error suggestions

### Implementation Phases

**Phase 1: Core Watch Mode (This Task)**

- File watcher integration
- Basic debouncing
- Terminal output
- Error handling

**Phase 2: Incremental Generation (Next Task)**

- Dependency tracking
- Smart regeneration
- Performance optimization

**Phase 3: Advanced Features (Future)**

- Configuration file support
- System notifications
- Multi-directory watching

### Resources & References

- [fsnotify Documentation](https://github.com/fsnotify/fsnotify)
- [Debouncing Strategies](https://css-tricks.com/debouncing-throttling-explained-examples/)
- [Cross-Platform Notifications](https://github.com/gen2brain/beeep)
- [Terminal UI Libraries](https://github.com/charmbracelet/bubbletea)

```text

**Expected Cycle Time:** 2-3 days
**Estimated Token Usage:** ~25,000 tokens
**Subtasks:** 5-8 developer subtasks

---

## Common Patterns

### Pattern 1: CLI Flag Addition

**Use Case:** Add a command-line flag

**Template:**
```markdown
## Add [Flag Name] Flag to CLI

### What
Add --[flag] flag that [action]

### Why
[Reason users need this]

### Requirements
- Flag name: --[long] and -[short]
- Behavior: [what it does]
- Default: [default value if applicable]
- Validation: [any validation rules]

### Success
- [ ] Flag works as specified
- [ ] Help text updated
- [ ] Tests added
```text

**Examples:** --version, --verbose, --config, --dry-run

---

### Pattern 2: Parser Enhancement

**Use Case:** Add parsing capability

**Template:**

```markdown
## Add [Directive/Tag/Feature] Support to Parser

### What
Parse [new syntax] from [source]

### Why
[Why users need to express this]

### Requirements
- Syntax: [show the syntax]
- Location: [where it appears]
- Validation: [validation rules]
- Error handling: [error cases]

### Success
- [ ] Parses correctly
- [ ] Validates inputs
- [ ] Clear errors on invalid syntax
- [ ] Test coverage ≥80%
```text

**Examples:** @depends, @http, field tags

---

### Pattern 3: Generator Addition

**Use Case:** Generate new code artifact

**Template:**

```markdown
## Generate [Artifact Type]

### What
Generate [artifact] from parsed model metadata

### Why
[Value to users]

### Requirements
- Input: [what metadata is needed]
- Output: [what files/code is generated]
- Template: [template approach]
- Customization: [how users customize]

### Success
- [ ] Generates correct [artifact]
- [ ] Follows Go idioms
- [ ] Handles edge cases
- [ ] Regenerates idempotently
```text

**Examples:** HTTP handlers, database migrations, CLI commands

---

### Pattern 4: Bug Fix

**Use Case:** Fix a specific bug

**Template:**

```markdown
## Fix: [Brief Bug Description]

### Problem
[What's broken and how it manifests]

### Root Cause
[Why it's happening - if known]

### Requirements
- Fix the bug
- Add regression test
- Verify no other impacts

### Success
- [ ] Bug no longer occurs
- [ ] Regression test added
- [ ] No other functionality broken
```text

**Examples:** Fix crash on empty input, fix incorrect ordering

---

### Pattern 5: Refactoring

**Use Case:** Improve code structure without changing behavior

**Template:**

```markdown
## Refactor: [Component Name]

### Goal
[What you want to improve: readability, performance, maintainability]

### Why
[Why this refactoring is valuable]

### Requirements
- Extract [pattern] into [abstraction]
- Improve [specific aspect]
- Maintain 100% backward compatibility
- No behavior changes

### Success
- [ ] Code is more [readable/performant/maintainable]
- [ ] All existing tests still pass
- [ ] No API changes
- [ ] Code coverage maintained or improved
```text

**Examples:** Extract interface, simplify algorithm, remove duplication

---

## Anti-Patterns (What NOT to Do)

### ❌ Anti-Pattern 1: Vague Requirements

**Bad Example:**

```text
"Make the parser better"
```text

**Why It's Bad:**

- No specific goal
- No measurable success
- Product Manager can't write acceptance criteria
- Architect can't design a solution

**Fix It:**

```text
"Improve parser performance for large files (>10,000 lines) by
implementing parallel parsing. Target: 50% reduction in parse time."
```text

---

### ❌ Anti-Pattern 2: Too Many Features in One Task

**Bad Example:**

```text
"Add watch mode, incremental generation, web dashboard, IDE plugins,
and cloud sync all in one task"
```text

**Why It's Bad:**

- Too large (would take weeks)
- Mixing unrelated features
- Impossible to estimate
- High failure risk

**Fix It:**
Break into phases:

1. Task 1: Add watch mode (core functionality)
2. Task 2: Add incremental generation
3. Task 3: Add web dashboard
4. Task 4: Add IDE plugins

---

### ❌ Anti-Pattern 3: No Business Value

**Bad Example:**

```text
"Rewrite the parser using a different algorithm"
```text

**Why It's Bad:**

- No clear user benefit
- Risky (what if it breaks?)
- Time-consuming without clear value

**Fix It:**

```text
"Rewrite parser using recursive descent algorithm to fix bug #45
(incorrect precedence) and enable future features like lookahead"
```text

---

### ❌ Anti-Pattern 4: Missing Context

**Bad Example:**

```text
"Add @http directive support"
```text

**Why It's Bad:**

- What does @http do?
- What syntax?
- What gets generated?

**Fix It:**

```text
"Add @http directive support to generate RESTful API endpoints.

Example: @http: base=/api/users method=GET,POST
Generates: HTTP handlers with routing, validation, and error handling.

Why: Users manually write boilerplate HTTP handlers. This automates it."
```text

---

### ❌ Anti-Pattern 5: Implementation Details Instead of Requirements

**Bad Example:**

```text
"Use fsnotify library to watch files and call generation function
when onChange event fires with debouncing using time.After channel"
```text

**Why It's Bad:**

- Prescribes implementation (architect's job)
- Might not be the best approach
- Limits creativity

**Fix It:**

```text
"Add watch mode that automatically regenerates code when model files
change. Should handle rapid changes gracefully (debouncing) and
provide real-time feedback."
```text

---

## Checklist

### Before Submitting Your Task Request

Use this checklist to verify your task is ready:

**✅ Clarity**

- [ ] Title is descriptive and action-oriented
- [ ] "What I want" is clear and specific
- [ ] No ambiguous terms like "better," "faster," "improve" without specifics

**✅ Value**

- [ ] "Why it matters" explains business value or user problem
- [ ] Clear who benefits (users, developers, business)
- [ ] Justifies the effort

**✅ Specificity**

- [ ] Requirements are concrete and measurable
- [ ] Success criteria are testable (can objectively verify)
- [ ] Examples provided where helpful
- [ ] Edge cases considered

**✅ Scope**

- [ ] Right-sized (not too big, not too small)
- [ ] S: <1 day, M: 1-3 days, L: 3-5 days, XL: >5 days
- [ ] Out of scope explicitly stated
- [ ] No feature creep (extra features added mid-description)

**✅ Technical Context**

- [ ] Relevant technical constraints mentioned
- [ ] Dependencies identified
- [ ] Questions for architect listed
- [ ] Risks acknowledged

**✅ Testability**

- [ ] Can write tests to verify success
- [ ] Test scenarios provided
- [ ] Clear pass/fail criteria

**✅ Documentation**

- [ ] Includes examples where helpful
- [ ] References to related work
- [ ] Mockups or diagrams if visual

**✅ Completeness**

- [ ] Nothing crucial left unstated
- [ ] Assumptions explicit, not implicit
- [ ] Follows appropriate template for complexity

---

## Quick Reference: When to Use Which Template

| Task Complexity | Template | Example | Cycle Time |
|----------------|----------|---------|------------|
| **Small (S)** | Basic Template | Add CLI flag | 1-2 hours |
| **Medium (M)** | Detailed Template | Add parser feature | 3-6 hours |
| **Large (L)** | Detailed + Phases | Add major feature | 1-2 days |
| **XL** | Detailed + Architecture Doc | System redesign | 3-5 days |

---

## Final Tips

**1. Start Simple**

- Use Basic Template first
- Add details only if needed
- Don't over-engineer the request

**2. Provide Examples**

- Show, don't just tell
- Use code examples for technical features
- Include error examples

**3. Think Like a Tester**

- How would you test this?
- What could go wrong?
- What are the edge cases?

**4. Be Realistic**

- Don't pack too much into one task
- Better to have 3 medium tasks than 1 impossible task
- Break down if you're unsure of size

**5. Iterate**

- It's okay if Product Manager asks for clarification
- It's okay if Architect needs more details
- Use their feedback to improve future requests

---

## Conclusion

Good task definitions are the foundation of successful automated workflows. By following the templates and patterns in this guide, you'll create tasks that:

✅ Product Managers can easily specify
✅ Architects can confidently design
✅ Developers can efficiently implement
✅ Reviewers can objectively evaluate
✅ Pipelines can automatically validate

**Remember:** Time spent on a clear task definition saves hours (or days) later in the workflow.

---

**Document Version:** 1.0
**Last Updated:** 2025-10-29
**Next Review:** After first 20 tasks to incorporate lessons learned
