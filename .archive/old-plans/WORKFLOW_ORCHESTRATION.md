---
title: WORKFLOW ORCHESTRATION
type: technical-reference
description: Comprehensive documentation for workflow_orchestration
audience:
- developers
- architects
- ai-systems
tags:
- workflow_orchestration
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - "\U0001F512 Branch Protection Active"
  - "\U0001F4CB Table of Contents"
  - Overview
  - Complete Workflow Diagram
  - Phase-by-Phase Breakdown
  - Summary
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for workflow_orchestration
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
  - "\U0001F512 Branch Protection Active"
  - "\U0001F4CB Table of Contents"
  - Overview
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GoMeta Agent Workflow Orchestration Guide

**Version:** 2.1 (Full Lifecycle Automation + Branch Protection)
**Date:** October 30, 2025
**Organization:** iRavenIO (GitHub Team)
**Status:** Production Ready

---

## 🔒 Branch Protection Active

**As of October 30, 2025**, both repositories enforce branch protection:

- **GoMeta-HTTP/main**: 4 required CI/CD checks + 1+ approval + linear history
- **GoMeta/master**: 1+ approval + linear history
- **Direct pushes BLOCKED** - all changes via Pull Request workflow
- **CODEOWNERS**: Automatic reviewer assignment (@koushamad)

See [BRANCH_PROTECTION_COMPLETE.md](./BRANCH_PROTECTION_COMPLETE.md) for details.

---

## 📋 Table of Contents

1. [Overview](#overview)
2. [Complete Workflow Diagram](#complete-workflow-diagram)
3. [Phase-by-Phase Breakdown](#phase-by-phase-breakdown)
4. [Agent Responsibilities Matrix](#agent-responsibilities-matrix)
5. [Communication Protocols](#communication-protocols)
6. [Success & Failure Paths](#success--failure-paths)
7. [Quick Reference Guide](#quick-reference-guide)

---

## Overview

This document defines the complete automated development lifecycle for the GoMeta project, from user request
through production deployment. The workflow integrates **17 specialized AI agents** working in concert to deliver
high-quality code with minimal human intervention.

### Design Principles

1. **Zero Manual Intervention (Happy Path)**: When all checks pass, code flows from request → production automatically
2. **Intelligent Failure Handling**: Issues are automatically categorized and routed to the correct agent
   with fix instructions
3. **Continuous Communication**: Stakeholders are notified at every significant event
4. **Quality Gates**: Multiple checkpoints ensure only high-quality code reaches production
5. **Full Traceability**: Every decision, change, and metric is documented and linked

### Success Metrics

- ✅ **Auto-merge rate**: >80% on first attempt
- ✅ **Cycle time**: Request → merge <1 day
- ✅ **Code review approval**: >90%
- ✅ **Pipeline success**: >95%
- ✅ **Test coverage**: ≥80% for all code
- ✅ **Documentation completeness**: 100%

### Dual-Repository Architecture

GoMeta uses a **dual-repository structure**:

1. **GoMeta** (github.com:iRavenIO/GoMeta.git) - `/Users/kousha/Sites/Local/GoMeta/`
   - Branch: `master`
   - Contains: Documentation, tasks, workflows, reports

2. **GoMeta-HTTP** (github.com:iRavenIO/GoMeta-HTTP.git) - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/`
   - Branch: `main`
   - Contains: Go code, tests, implementation

**Important:** All Git operations (branching, committing, PR creation, merging) must be performed on **BOTH
repositories**. See [DUAL_REPO_GIT_WORKFLOW.md](DUAL_REPO_GIT_WORKFLOW.md) for complete Git workflow procedures.

---

## Complete Workflow Diagram

```text
┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
┃                    USER REQUEST ENTRY POINT                   ┃
┃  "Add module dependency resolution to the parser"            ┃
┗━━━━━━━━━━━━━━━━━━━━━━┯━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛
                         │
                         ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 0️⃣: PREPARATION (BOTH REPOSITORIES)                     ║
║ Agent: DevOps Infrastructure Engineer                         ║
║ Duration: ~2 minutes                                           ║
╠════════════════════════════════════════════════════════════════╣
║ Actions (GoMeta repo):                                         ║
║ 1. cd /Users/kousha/Sites/Local/GoMeta                        ║
║ 2. git checkout master && git pull origin master              ║
║ 3. git checkout -b feature/<task-id>-<description>            ║
║                                                                ║
║ Actions (GoMeta-HTTP repo):                                    ║
║ 4. cd GoMeta-HTTP                                              ║
║ 5. git checkout main && git pull origin main                  ║
║ 6. git checkout -b feature/<task-id>-<description> (SAME NAME)║
║ 7. go mod tidy                                                 ║
║                                                                ║
║ Verification:                                                  ║
║ • Both repos on same feature branch name                       ║
║ • Clean working trees (git status)                             ║
║ • Go version check                                             ║
║                                                                ║
║ Output: PREP-YYYY-MM-DD-NNN report (documents both repos)     ║
║ Next: Product Owner Agent                                      ║
║                                                                ║
║ See: DUAL_REPO_GIT_WORKFLOW.md (Phase 0 section)             ║
╚════════════════════════════════════════════════════════════════╝
                         │
                         ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 1️⃣: PRODUCT DEFINITION                                   ║
║ Agents: Product Owner → Product Manager                       ║
║ Duration: ~10 minutes                                          ║
╠════════════════════════════════════════════════════════════════╣
║ Product Owner Actions:                                         ║
║ • Define business value and priority                           ║
║ • Break down into manageable tasks if needed                   ║
║ • Assign to backlog with phase                                 ║
║                                                                ║
║ Product Manager Actions:                                       ║
║ • Create user story: "As [user], I want [goal], so that..."   ║
║ • Define specific, testable acceptance criteria                ║
║ • Identify assumptions and dependencies                        ║
║ • Formulate questions for architecture team                    ║
║                                                                ║
║ Output: PM-YYYY-MM-DD-NNN task document                       ║
║ Next: Software Architect                                       ║
╚════════════════════════════════════════════════════════════════╝
                         │
                         ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 2️⃣: ARCHITECTURE & TECHNICAL DESIGN                      ║
║ Agent: Software Architect                                      ║
║ Duration: ~20-30 minutes                                       ║
╠════════════════════════════════════════════════════════════════╣
║ Actions:                                                       ║
║ 1. Evaluate technical feasibility                             ║
║    → APPROVED / NEEDS_RESEARCH / NEEDS_REDESIGN / BLOCKED     ║
║ 2. Make architecture decisions (with rationale)                ║
║ 3. Request research if needed (Technical Researcher)          ║
║ 4. Design data models and API changes                         ║
║ 5. Break down into developer subtasks (DEV-XXX-XXX-NNN)       ║
║ 6. Assign subtasks to specialist developers                   ║
║                                                                ║
║ Output: ARCH-YYYY-MM-DD-NNN architecture review               ║
║ Contains: Technical approach, subtasks, risks, estimates      ║
║ Next: Go Backend Developer (for GoMeta)                        ║
╚════════════════════════════════════════════════════════════════╝
                         │
                         ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 3️⃣: DEVELOPMENT                                          ║
║ Agent: Go Backend Developer                                    ║
║ Duration: Varies (S: <1 day, M: 1-3 days, L: 3-5 days)        ║
╠════════════════════════════════════════════════════════════════╣
║ Actions:                                                       ║
║ 1. Read architecture decisions and subtask requirements       ║
║ 2. Implement code in GoMeta/ following Go idioms               ║
║ 3. Write unit tests (table-driven, testify)                   ║
║ 4. Write integration tests if applicable                       ║
║ 5. Run tests locally: go test ./...                           ║
║ 6. Format code: goimports -w . && go fmt ./...                ║
║ 7. Update in-code documentation (Godoc comments)               ║
║ 8. Verify test coverage: go test -cover ./...                 ║
║                                                                ║
║ Quality Standards:                                             ║
║ • Proper error handling (never ignore errors)                  ║
║ • Context propagation for cancellation/timeouts                ║
║ • Structured logging (log/slog)                                ║
║ • Security: input validation, parameterized queries            ║
║ • Test coverage ≥80%                                           ║
║                                                                ║
║ Output: Development complete report with file changes          ║
║ Next: Senior Code Reviewer                                     ║
╚════════════════════════════════════════════════════════════════╝
                         │
                         ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 4️⃣: CODE REVIEW                                          ║
║ Agent: Senior Code Reviewer                                    ║
║ Duration: ~15-20 minutes                                       ║
╠════════════════════════════════════════════════════════════════╣
║ Weighted Scoring Criteria:                                     ║
║ • Definition of Done (50%): Are all acceptance criteria met?   ║
║ • No Bugs/Regression (35%): Zero bugs, no breaking changes?    ║
║ • Code Quality (15%): Follows Go idioms, clean, maintainable?  ║
║                                                                ║
║ Decision Matrix:                                               ║
║ • Score ≥8.0 → ✅ APPROVED (proceed to CI/CD)                 ║
║ • Score 6.0-7.9 → ⚠️ CONDITIONAL (minor fixes, can proceed)   ║
║ • Score <6.0 → ❌ REJECTED (return to developer with tasks)   ║
║                                                                ║
║ Automatic Rejection (any of these):                            ║
║ • Critical security vulnerability                              ║
║ • Data loss/corruption risk                                    ║
║ • Breaks authentication/authorization                          ║
║ • Crashes in main flows                                        ║
║                                                                ║
║ Output: REV-YYYY-MM-DD-NNN review document with score         ║
║ Next: CI/CD Tester (if approved) OR back to Dev (if rejected) ║
╚════════════════════════════════════════════════════════════════╝
                         │
               ┌─────────┴─────────┐
               │    APPROVED?      │
               └────┬──────────┬───┘
                    │          │
                   YES        NO
                    │          │
                    │          └──> Return to Developer
                    │               with specific fix tasks
                    ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 5️⃣: CI/CD INTEGRATION (BOTH REPOSITORIES)               ║
║ Agent: CI/CD Tester                                            ║
║ Duration: ~5 minutes (commit, push, PR creation × 2 repos)    ║
╠════════════════════════════════════════════════════════════════╣
║ PART A: GoMeta-HTTP Repository (Code)                         ║
║ 1. cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP            ║
║ 2. Verify all code changes committed                           ║
║ 3. git push -u origin feature/<task-id>-<description>         ║
║ 4. gh pr create --title "feat(PO-XXX): ..." --body "..."      ║
║ 5. Capture PR number and URL                                   ║
║                                                                ║
║ PART B: GoMeta Repository (Documentation)                     ║
║ 6. cd /Users/kousha/Sites/Local/GoMeta                        ║
║ 7. Verify all documentation committed                          ║
║ 8. git push -u origin feature/<task-id>-<description>         ║
║ 9. gh pr create --title "docs(PO-XXX): ..." --body "..."      ║
║ 10. Reference GoMeta-HTTP PR number in description             ║
║                                                                ║
║ Cross-Linking:                                                 ║
║ • GoMeta-HTTP PR references GoMeta PR                          ║
║ • GoMeta PR references GoMeta-HTTP PR                          ║
║ • Both PRs include task IDs and review scores                  ║
║                                                                ║
║ Output: TWO PRs created with cross-references                  ║
║ Next: Pipeline Validation Phase (GoMeta-HTTP only)            ║
║                                                                ║
║ See: DUAL_REPO_GIT_WORKFLOW.md (Phase 5 section)             ║
╚════════════════════════════════════════════════════════════════╝
                         │
                         ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 6️⃣: PIPELINE VALIDATION                                  ║
║ Agent: CI/CD Tester (Active Monitoring)                       ║
║ Duration: Varies (~3-10 minutes typical)                      ║
╠════════════════════════════════════════════════════════════════╣
║ Monitoring Loop:                                               ║
║ • Check pipeline status every 30 seconds                       ║
║ • Track: Unit Tests, Integration Tests, Linting, Build        ║
║ • Wait for all checks to complete                              ║
║ • Analyze logs if any failures                                 ║
║                                                                ║
║ Pipeline Checks:                                               ║
║ ✅ Unit Tests (go test ./...)                                  ║
║ ✅ Integration Tests                                           ║
║ ✅ Linting (golangci-lint run)                                 ║
║ ✅ Build (go build -o bin/gometa .)                            ║
║ ✅ Security Scan (gosec, staticcheck)                          ║
║ ✅ Test Coverage ≥80%                                          ║
║                                                                ║
║ Next: Auto-Merge (if all pass) OR Failure Analysis (if fail)  ║
╚════════════════════════════════════════════════════════════════╝
                         │
           ┌─────────────┴─────────────┐
           │   ALL CHECKS PASSED?      │
           └──────┬────────────┬───────┘
                  │            │
                 YES          NO
                  │            │
                  ▼            ▼
  ╔═══════════════════════════════╗  ╔══════════════════════════════╗
  ║ PHASE 7A: SUCCESS PATH        ║  ║ PHASE 7B: FAILURE PATH       ║
  ║ (MERGE BOTH REPOSITORIES)     ║  ║ Agent: CI/CD Tester          ║
  ║ Agent: CI/CD Tester           ║  ╠══════════════════════════════╣
  ╠═══════════════════════════════╣  ║ Failure Analysis:            ║
  ║ Auto-Merge Conditions:        ║  ║ 1. Extract failure logs      ║
  ║ ✅ All CI checks green        ║  ║ 2. Categorize issue type:    ║
  ║ ✅ Review approved            ║  ║    • Test failures           ║
  ║ ✅ No merge conflicts         ║  ║    • Build errors            ║
  ║ ✅ Coverage ≥80%              ║  ║    • Linting violations      ║
  ║ ✅ Security scan passed       ║  ║    • Security issues         ║
  ║ ✅ No manual flags            ║  ║ 3. Determine responsible:    ║
  ║                               ║  ║    • Dev (tests, code)       ║
  ║ Merge Order (CRITICAL):       ║  ║    • DevOps (infra)          ║
  ║ 1. GoMeta-HTTP first          ║  ║    • Architect (design)      ║
  ║    gh pr merge <PR#> --squash ║  ║ 4. Create fix instructions   ║
  ║ 2. GoMeta second              ║  ║ 5. Generate failure report   ║
  ║    gh pr merge <PR#> --squash ║  ║                              ║
  ║                               ║  ║ Notify:                      ║
  ║ Post-Merge (BOTH REPOS):      ║  ║ • Master Orchestrator        ║
  ║ 3. cd GoMeta-HTTP             ║  ║ • Product Owner              ║
  ║    git checkout main && pull  ║  ║ • Responsible agent          ║
  ║ 4. cd GoMeta                  ║  ║                              ║
  ║    git checkout master && pull║  ║ Output: Failure report with  ║
  ║ 5. Verify clean working trees ║  ║ root cause and fix tasks     ║
  ║ 6. Generate success report    ║  ║                              ║
  ║ 7. Notify stakeholders        ║  ║ Next: Return to Developer    ║
  ║ 8. Voice summary              ║  ║                              ║
  ║                               ║  ║                              ║
  ║ See: DUAL_REPO_GIT_WORKFLOW.md║  ║                              ║
  ║ (Phase 7 section)             ║  ║                              ║
  ║                               ║  ║                              ║
  ║ Next: Documentation           ║  ║                              ║
  ╚═══════════════════════════════╝  ║                              ║
                  │             ╚══════════════════════════════╝
                  │                          │
                  │                          │
                  │                          └─> (Loop back to Phase 3)
                  │
                  ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 8️⃣: DOCUMENTATION                                        ║
║ Agent: Technical Documenter                                    ║
║ Duration: ~10-15 minutes                                       ║
╠════════════════════════════════════════════════════════════════╣
║ Actions:                                                       ║
║ 1. Create comprehensive task documentation:                    ║
║    • Overview and business context                             ║
║    • Requirements and acceptance criteria                      ║
║    • Architecture decisions with rationale                     ║
║    • Implementation details (files, changes)                   ║
║    • API documentation (if applicable)                         ║
║    • Test coverage and test cases                              ║
║    • Configuration and environment variables                   ║
║    • Security considerations                                   ║
║    • Performance benchmarks                                    ║
║    • Known issues and future improvements                      ║
║    • Related tasks and references                              ║
║                                                                ║
║ 2. Update master task index (docs/tasks/README.md)            ║
║ 3. Update CHANGELOG.md with version history                   ║
║ 4. Update API documentation if endpoints changed               ║
║ 5. Verify all code examples are correct                        ║
║                                                                ║
║ Output: DOC-YYYY-MM-DD-NNN documentation package              ║
║ Files: docs/tasks/<phase>/<task>.md, CHANGELOG.md updates    ║
║ Next: Master Orchestrator (completion reporting)              ║
╚════════════════════════════════════════════════════════════════╝
                         │
                         ▼
╔════════════════════════════════════════════════════════════════╗
║ PHASE 9️⃣: COMPLETION & NOTIFICATION                            ║
║ Agent: Master Orchestrator                                     ║
║ Duration: ~5 minutes                                           ║
╠════════════════════════════════════════════════════════════════╣
║ Actions:                                                       ║
║ 1. Generate comprehensive completion report:                   ║
║    • Task summary and quality score                            ║
║    • Metrics: files changed, test coverage, duration           ║
║    • Agent performance analysis                                ║
║    • Lessons learned                                           ║
║                                                                ║
║ 2. Notify stakeholders:                                        ║
║    • Product Owner: Task complete, score, next steps           ║
║    • Development Team: Merge completion, docs available        ║
║    • Stakeholders: Milestone if applicable                     ║
║                                                                ║
║ 3. Voice summary playback (macOS say command)                  ║
║                                                                ║
║ 4. Update project dashboard:                                   ║
║    • Increment completed tasks counter                         ║
║    • Update velocity metrics                                   ║
║    • Track quality trends                                      ║
║                                                                ║
║ 5. Archive task files in appropriate phase directory           ║
║                                                                ║
║ 6. Trigger Product Owner to update backlog                     ║
║                                                                ║
║ Output: Completion report, notifications sent, metrics updated ║
║ Status: ✅ TASK COMPLETE                                       ║
╚════════════════════════════════════════════════════════════════╝
```text

---

## Phase-by-Phase Breakdown

### Phase 0️⃣: Preparation

**Agent:** DevOps Infrastructure Engineer
**Duration:** ~2 minutes
**Trigger:** Before any development begins

**Purpose:** Ensure developer starts with latest code and clean environment

**Actions:**

```bash
# 1. Navigate to project directory
cd /Users/kousha/Sites/Local/GoMeta/GoMeta

# 2. Sync with main
git checkout main
git pull origin main

# 3. Create feature branch
git checkout -b feature/PO-001-module-dependency-resolution

# 4. Verify environment
git status
go version
go mod tidy
```text

**Output Format:**

```json
{
  "preparation_id": "PREP-2025-10-29-001",
  "task_id": "PO-001",
  "branch_created": "feature/PO-001-module-dependency-resolution",
  "base_commit_sha": "abc123...",
  "environment_ready": true,
  "next_agent": "GO_BACKEND_DEVELOPER"
}
```text

**Skip Conditions:**

- Documentation-only tasks
- Research tasks (no implementation)
- Branch already exists and is current

---

### Phase 1️⃣: Product Definition

**Agents:** Product Owner → Product Manager
**Duration:** ~10 minutes
**Trigger:** User request received

**Purpose:** Transform user request into actionable, well-defined task

**Product Owner Responsibilities:**

- Define business value and user impact
- Assign priority (P0/P1/P2/P3)
- Break down large requests into manageable tasks
- Place task in appropriate phase of backlog

**Product Manager Responsibilities:**

- Create user story: "As a [user type], I want [goal], so that [benefit]"
- Define specific, testable acceptance criteria
- Identify assumptions and dependencies
- Document questions for architecture team
- Estimate complexity (S/M/L/XL)

**Output Format:**

```json
{
  "task_id": "PM-2025-10-29-001",
  "title": "Add Module Dependency Resolution",
  "user_story": "As a GoMeta user, I want automatic dependency resolution, so that...",
  "acceptance_criteria": [
    "Parser detects @depends directives in model files",
    "Dependency graph is built correctly",
    "Circular dependencies are detected and reported"
  ],
  "business_value": "Enables complex model relationships...",
  "priority": "P1",
  "estimated_complexity": "M",
  "questions_for_architecture": [
    "Should we use topological sort for dependency ordering?",
    "How should circular dependencies be handled?"
  ],
  "next_agent": "ARCHITECTURE"
}
```text

---

### Phase 2️⃣: Architecture & Technical Design

**Agent:** Software Architect
**Duration:** ~20-30 minutes
**Trigger:** PM task created

**Purpose:** Design technical solution and create developer-ready subtasks

**Actions:**

1. **Evaluate Feasibility:** APPROVED / NEEDS_RESEARCH / NEEDS_REDESIGN / BLOCKED
2. **Make Architecture Decisions:** Document each decision with rationale
3. **Request Research:** If new technologies or patterns needed
4. **Design Data Models:** Database schema, API changes
5. **Create Subtasks:** Break down into DEV-XXX-XXX-NNN tasks
6. **Assign Subtasks:** Route to Go Backend Developer, DevOps, etc.

**Architecture Decision Template:**

```json
{
  "decision": "Use topological sort algorithm for dependency ordering",
  "rationale": "Well-established algorithm, O(V+E) complexity, handles DAGs efficiently",
  "alternatives_considered": [
    "Simple recursive resolution (risk of stack overflow)",
    "Iterative with manual tracking (more complex to implement)"
  ],
  "trade_offs": "Pro: Efficient and proven. Con: Requires DAG validation first"
}
```text

**Subtask Example:**

```json
{
  "subtask_id": "DEV-2025-10-29-042",
  "title": "Implement topological sort for dependency graph",
  "assigned_to": "GO_BACKEND_DEVELOPER",
  "dependencies": [],
  "estimated_effort": "4 hours",
  "technical_requirements": [
    "Create graph data structure",
    "Implement Kahn's algorithm for topological sort",
    "Handle circular dependency detection"
  ],
  "files_to_modify": [
    "GoMeta/core/graph.go (create)",
    "GoMeta/modules/parser/dependency.go"
  ],
  "tests_required": [
    "Test valid DAG ordering",
    "Test circular dependency detection",
    "Test empty graph handling"
  ]
}
```text

---

### Phase 3️⃣: Development

**Agent:** Go Backend Developer
**Duration:** Varies (S: <1 day, M: 1-3 days, L: 3-5 days, XL: >5 days)
**Trigger:** Architect assigns subtask

**Purpose:** Implement the solution following architecture decisions

**Quality Standards:**

- ✅ Follow Go idioms and project conventions (see AGENTS.md)
- ✅ Proper error handling (never ignore errors)
- ✅ Context propagation for cancellation/timeouts
- ✅ Structured logging with log/slog
- ✅ Input validation and security
- ✅ Test coverage ≥80%
- ✅ Table-driven tests with testify
- ✅ Godoc comments for all exported symbols

**Development Workflow:**

```bash
# 1. Read architecture decisions
# 2. Implement core functionality
# 3. Write unit tests
cd GoMeta
go test ./core -run TestDependencyGraph
go test ./core -run TestTopologicalSort

# 4. Write integration tests if applicable
go test ./integration -run TestModuleWithDependencies

# 5. Run all tests
go test ./...

# 6. Check coverage
go test -cover ./...

# 7. Format code
goimports -w .
go fmt ./...

# 8. Lint
golangci-lint run
```text

**Output Format:**

```json
{
  "dev_task_id": "DEV-2025-10-29-042",
  "status": "COMPLETED",
  "implementation_summary": "Implemented topological sort using Kahn's algorithm...",
  "files_changed": [
    {
      "file": "GoMeta/core/graph.go",
      "changes": "Created new file with Graph struct and TopologicalSort method",
      "lines_added": 120,
      "lines_deleted": 0
    }
  ],
  "tests_written": {
    "unit_tests": ["GoMeta/core/graph_test.go"],
    "coverage_percentage": 87
  },
  "next_steps": ["Submit for code review"]
}
```text

---

### Phase 4️⃣: Code Review

**Agent:** Senior Code Reviewer
**Duration:** ~15-20 minutes
**Trigger:** Developer marks task complete

**Purpose:** Quality gate ensuring code meets standards before CI/CD

**Weighted Scoring System:**

| Criterion | Weight | What It Measures |
|-----------|--------|------------------|
| Definition of Done | 50% | Are all acceptance criteria fully met? |
| No Bugs/Regression | 35% | Zero bugs? No breaking changes? |
| Code Quality | 15% | Follows idioms? Clean? Maintainable? |

**Scoring Guide:**

- **10/10**: Perfect - exceeds all requirements
- **8-9/10**: Excellent - fully meets all requirements
- **6-7/10**: Good - meets most requirements, minor gaps
- **4-5/10**: Acceptable - significant requirements met
- **0-3/10**: Poor - many requirements missing

**Decision Thresholds:**

- **Score ≥8.0**: ✅ **APPROVED** - Proceed to CI/CD
- **Score 6.0-7.9**: ⚠️ **CONDITIONAL** - Minor fixes needed, can proceed with follow-up tasks
- **Score <6.0**: ❌ **REJECTED** - Return to developer with specific fix tasks

**Automatic Rejection (Override Score):**

- Critical security vulnerability
- Data loss or corruption risk
- Breaks authentication/authorization
- Crashes in main user flows
- Exposes sensitive information

**Output Format:**

```json
{
  "review_id": "REV-2025-10-29-012",
  "task_id": "DEV-2025-10-29-042",
  "score": {
    "definition_of_done": {
      "score": 9,
      "weight": 0.50,
      "weighted_score": 4.5,
      "comments": "All acceptance criteria fully met. Topological sort works correctly..."
    },
    "no_bugs_regression": {
      "score": 10,
      "weight": 0.35,
      "weighted_score": 3.5,
      "comments": "Zero bugs found. All edge cases handled. No breaking changes."
    },
    "code_quality": {
      "score": 8,
      "weight": 0.15,
      "weighted_score": 1.2,
      "comments": "Code is clean and follows Go idioms. Minor: could extract helper function."
    },
    "total_score": 9.2
  },
  "approval_status": "APPROVED",
  "detailed_feedback": {
    "strengths": [
      "Excellent test coverage (87%)",
      "Clear error messages",
      "Proper Godoc comments"
    ],
    "suggestions": [
      "Consider extracting validateDAG helper function for readability"
    ]
  },
  "next_steps": {
    "if_approved": "Proceed to CI/CD for integration",
    "estimated_time_to_approval": "0 minutes (approved)"
  }
}
```text

---

### Phase 5️⃣: CI/CD Integration

**Agent:** CI/CD Tester
**Duration:** ~5 minutes
**Trigger:** Code review approved

**Purpose:** Commit code, create PR, prepare for pipeline validation

**Actions:**

```bash
cd /Users/kousha/Sites/Local/GoMeta/GoMeta

# 1. Stage changes
git add .

# 2. Create conventional commit
git commit -m "feat(core): add dependency graph with topological sort

Implements module dependency resolution using Kahn's algorithm for
topological sorting. Detects circular dependencies and provides clear
error messages.

- Create Graph data structure in core/graph.go
- Implement TopologicalSort method
- Add comprehensive unit tests with 87% coverage
- Handle edge cases: empty graph, circular deps, isolated nodes

Closes: PM-2025-10-29-001, DEV-2025-10-29-042
Reviewed-by: REV-2025-10-29-012"

# 3. Push to remote
git push origin feature/PO-001-module-dependency-resolution

# 4. Create Pull Request (using gh CLI or GitHub API)
gh pr create \
  --title "feat(core): add dependency graph with topological sort" \
  --body "$(cat <<EOF
## Summary
Implements module dependency resolution using topological sorting.

## Related Tasks
- PM Task: PM-2025-10-29-001
- Architecture Review: ARCH-2025-10-29-003
- Dev Task: DEV-2025-10-29-042
- Code Review: REV-2025-10-29-012 (Approved: 9.2/10)

## Changes Made
- Created Graph data structure
- Implemented topological sort (Kahn's algorithm)
- Added circular dependency detection
- Comprehensive unit tests

## Test Coverage
- Coverage: 87%
- Tests: 12 unit tests, all passing
- Edge cases covered: empty graph, cycles, isolated nodes

## Breaking Changes
None

## Deployment Notes
No special deployment steps required.
EOF
)" \
  --label feature
```text

**PR Description Template:**

```markdown
## Summary
Brief overview of changes

## Related Tasks
- PM Task: PM-XXX
- Architecture Review: ARCH-XXX
- Dev Task: DEV-XXX
- Code Review: REV-XXX (Score: X.X/10)

## Type of Change
- [x] New feature
- [ ] Bug fix
- [ ] Refactor
- [ ] Documentation

## Changes Made
- Bullet list of specific changes

## Testing
- Coverage: XX%
- Tests added: X unit, X integration
- All tests passing: ✅

## Breaking Changes
None / List if any

## Deployment Notes
Any special steps needed
```text

---

### Phase 6️⃣: Pipeline Validation

**Agent:** CI/CD Tester (Active Monitoring)
**Duration:** ~3-10 minutes (typical)
**Trigger:** PR created

**Purpose:** Ensure all automated checks pass before merge

**Pipeline Checks:**

1. ✅ **Unit Tests**: `go test ./...`
2. ✅ **Integration Tests**: `go test ./integration/...`
3. ✅ **Linting**: `golangci-lint run`
4. ✅ **Build**: `go build -o bin/gometa .`
5. ✅ **Security Scan**: `gosec ./...`, `staticcheck ./...`
6. ✅ **Test Coverage**: Must be ≥80%

**Monitoring Loop:**

```pseudocode
Every 30 seconds:
  1. Query pipeline status (GitHub API or CI system)
  2. Log progress
  3. If all complete:
     - If all pass: Proceed to auto-merge
     - If any fail: Proceed to failure analysis
  4. Continue monitoring
```text

---

### Phase 7A: Success Path (Auto-Merge)

**Agent:** CI/CD Tester
**Duration:** ~2 minutes
**Trigger:** All pipeline checks pass

**Purpose:** Automatically merge PR when all conditions met

**Auto-Merge Conditions (ALL must be true):**

- ✅ All CI checks green
- ✅ Code review approved (score ≥8.0)
- ✅ No merge conflicts
- ✅ Test coverage ≥80%
- ✅ Security scan passed (no critical/high)
- ✅ Documentation updated
- ✅ No manual merge flags (draft, "DO NOT MERGE" label)

**Auto-Merge Process:**

```bash
cd /Users/kousha/Sites/Local/GoMeta/GoMeta

# 1. Pre-merge validation
git checkout main
git pull origin main

# 2. Check for conflicts
git merge --no-commit --no-ff feature/PO-001-module-dependency-resolution
# If conflicts: ABORT, notify for manual resolution

# 3. Execute merge
git merge --squash feature/PO-001-module-dependency-resolution
git commit -m "feat(core): add dependency graph with topological sort (#123)

Implements module dependency resolution using Kahn's algorithm.

Closes: PM-2025-10-29-001, DEV-2025-10-29-042
Reviewed-by: REV-2025-10-29-012
Tested-by: CI Pipeline"

# 4. Push to main
git push origin main

# 5. Clean up
git branch -d feature/PO-001-module-dependency-resolution
git push origin --delete feature/PO-001-module-dependency-resolution
```text

**Post-Merge Actions:**

1. Generate success report (MERGE-YYYY-MM-DD-NNN)
2. Notify Master Orchestrator (event: MERGE_SUCCESS)
3. Notify stakeholders (Product Owner, Dev Team)
4. Trigger Technical Documenter
5. Update metrics dashboard
6. Voice summary playback

**Success Report Format:**

```json
{
  "merge_id": "MERGE-2025-10-29-001",
  "pr_number": 123,
  "merged_at": "2025-10-29T14:30:00Z",
  "merge_commit_sha": "abc123def456...",
  "branch_merged": "feature/PO-001-module-dependency-resolution",
  "task_ids_closed": ["PM-2025-10-29-001", "DEV-2025-10-29-042"],
  "files_changed": 3,
  "lines_added": 240,
  "lines_deleted": 15,
  "test_coverage": "87.3%",
  "pipeline_duration": "3m 42s",
  "review_score": 9.2
}
```text

---

### Phase 7B: Failure Path (Fix & Retry)

**Agent:** CI/CD Tester
**Duration:** Varies
**Trigger:** Any pipeline check fails

**Purpose:** Analyze failure, route to correct agent with fix instructions

**Failure Analysis Workflow:**

1. **Extract Logs**: Get detailed failure information
2. **Categorize Issue**:
   - Test failures → Go Backend Developer
   - Build errors → Go Backend Developer
   - Linting violations → Go Backend Developer
   - Security issues → DevOps + Security Team
   - Infrastructure issues → DevOps
   - Design issues → Software Architect

3. **Generate Fix Instructions**:

   ```json
   {
     "failure_analysis_id": "FAIL-2025-10-29-001",
     "pr_number": 123,
     "failed_check": "Unit Tests",
     "failure_type": "TEST_FAILURE",
     "root_cause": "TestTopologicalSort_CircularDependency failing",
     "error_details": {
       "test_name": "TestTopologicalSort_CircularDependency",
       "file": "GoMeta/core/graph_test.go:87",
       "error_message": "Expected error for circular dependency, got nil"
     },
     "assigned_to": "GO_BACKEND_DEVELOPER",
     "priority": "HIGH",
     "fix_instructions": [
       "Review circular dependency detection logic in graph.go:142",
       "Ensure error is returned when cycle detected",
       "Verify test case in graph_test.go:87 has correct setup"
     ],
     "estimated_fix_time": "30 minutes"
   }
```text

4. **Notify Stakeholders**:
   - Master Orchestrator (event: PIPELINE_FAIL)
   - Product Owner (notify of delay)
   - Responsible agent (with fix instructions)

5. **Wait for Fix**: Agent implements fix
6. **Re-run Pipeline**: Automatically triggered by new commit
7. **Repeat Until Pass**: Loop back to Phase 6

**Failure Report Format:**

```json
{
  "event_type": "PIPELINE_FAIL",
  "severity": "ERROR",
  "recipients": ["GO_BACKEND_DEVELOPER", "PRODUCT_OWNER", "MASTER_ORCHESTRATOR"],
  "subject": "❌ Pipeline failed: Unit tests failing",
  "body": "The pipeline for PR #123 failed due to 1 failing test in the graph module. The test expects an error for circular dependencies but received nil. This indicates the circular dependency detection logic may not be functioning correctly.",
  "action_required": true,
  "estimated_fix_time": "30 minutes",
  "fix_instructions": [/* as above */]
}
```text

---

### Phase 8️⃣: Documentation

**Agent:** Technical Documenter
**Duration:** ~10-15 minutes
**Trigger:** Auto-merge success

**Purpose:** Create comprehensive developer documentation

**Documentation Sections:**

1. **Overview**: Business context, problem, solution, impact
2. **Requirements**: Original PM task, acceptance criteria
3. **Architecture Decisions**: Technical approach, rationale, alternatives, trade-offs
4. **Implementation Details**: Files changed, code structure, key algorithms
5. **API Documentation**: Endpoints, request/response schemas, examples (if applicable)
6. **Testing**: Test coverage, test cases, how to run tests
7. **Configuration**: Environment variables, feature flags, config options
8. **Security Considerations**: Security measures, potential vulnerabilities
9. **Performance**: Benchmarks, optimization notes
10. **Known Issues**: Limitations, future improvements
11. **Related Tasks**: Dependencies, blocking tasks, related work
12. **References**: External docs, standards, RFCs
13. **Changelog**: Document history, status updates

**Files Updated:**

- `docs/tasks/<phase>/<task-id>-<title>.md` (main task doc)
- `docs/tasks/README.md` (task index)
- `CHANGELOG.md` (version history)
- `docs/API.md` (if API changes)

**Output Format:**

```json
{
  "documentation_id": "DOC-2025-10-29-001",
  "task_id": "PM-2025-10-29-001",
  "files_created": [
    {
      "path": "docs/tasks/phase-1-core-foundation/PO-001-dependency-resolution.md",
      "type": "TASK_DOCUMENTATION",
      "word_count": 1247,
      "sections": 13
    }
  ],
  "files_updated": [
    {
      "path": "docs/tasks/README.md",
      "update_type": "TASK_INDEX_UPDATE"
    },
    {
      "path": "CHANGELOG.md",
      "update_type": "VERSION_HISTORY"
    }
  ],
  "documentation_quality": {
    "completeness": "100%",
    "code_examples": "3 examples, all tested",
    "api_documentation": "Complete"
  },
  "next_agent": "MASTER_ORCHESTRATOR"
}
```text

---

### Phase 9️⃣: Completion & Notification

**Agent:** Master Orchestrator
**Duration:** ~5 minutes
**Trigger:** Documentation complete

**Purpose:** Finalize task, notify stakeholders, update metrics

**Actions:**

1. **Generate Completion Report**:

   ```json
   {
     "completion_report_id": "COMPLETE-2025-10-29-001",
     "task_id": "PM-2025-10-29-001",
     "task_title": "Add Module Dependency Resolution",
     "completion_timestamp": "2025-10-29T15:00:00Z",
     "total_duration": "4 hours 32 minutes",
     "quality_score": 9.2,
     "metrics": {
       "files_changed": 3,
       "lines_added": 240,
       "lines_deleted": 15,
       "test_coverage": "87.3%",
       "pipeline_success_rate": "100%",
       "review_iterations": 1
     },
     "agent_performance": {
       "go_backend_developer": "Completed in 3h 15m, excellent quality",
       "senior_code_reviewer": "Review in 18m, approved 9.2/10",
       "cicd_tester": "Pipeline monitoring 4m, auto-merge successful"
     },
     "lessons_learned": [
       "Topological sort was right choice for dependency resolution",
       "Circular dependency detection caught edge case early"
     ]
   }
```text

2. **Notify Stakeholders**:

   **To Product Owner:**

```text
   ✅ Task PM-2025-10-29-001 Complete (Score: 9.2/10)

   Module dependency resolution has been implemented, reviewed, tested,
   and merged to main. All acceptance criteria met with excellent quality.

   Metrics: 87.3% test coverage, 0 bugs, 4h 32m total time
   Documentation: docs/tasks/phase-1-core-foundation/PO-001-...

   Phase 1 Progress: 45% → 52% (+7%)
```text

   **To Development Team:**

```text
   🎉 Merged: feat(core): add dependency graph (#123)

   Branch: feature/PO-001-module-dependency-resolution
   Review Score: 9.2/10
   Coverage: 87.3%
   Documentation: Available in docs/tasks/
```text

3. **Voice Summary Playback**:

   ```bash
   say -v Samantha -r 200 "Task P M two thousand twenty-five ten twenty-nine zero zero one has been successfully completed with a quality score of nine point two out of ten. The module dependency resolution feature is now merged to main with eighty-seven point three percent test coverage. Excellent work team!"
```text

4. **Update Project Dashboard**:
   - Increment completed tasks: 11 → 12
   - Update velocity: +1 task this week
   - Phase 1 progress: 45% → 52%
   - Average quality score: 8.7 → 8.8

5. **Archive Task**:
   - Move task files to completed/ directory
   - Update task status to MERGED in tracking system

6. **Trigger Product Owner Sync**:
   - Update backlog
   - Recalculate phase scores
   - Check for phase completion (≥80%)

---

## Agent Responsibilities Matrix

| Phase | Primary Agent | Supporting Agents | Handoff To | Duration |
|-------|---------------|-------------------|------------|----------|
| 0️⃣ Preparation | DevOps Infrastructure Engineer | None | Product Owner | ~2 min |
| 1️⃣ Product Definition | Product Manager | Product Owner | Software Architect | ~10 min |
| 2️⃣ Architecture & Design | Software Architect | Technical Researcher, Architecture Advisor | Go Backend Developer | ~20-30 min |
| 3️⃣ Development | Go Backend Developer | None | Senior Code Reviewer | Varies (hours-days) |
| 4️⃣ Code Review | Senior Code Reviewer | None | CI/CD Tester (if approved) OR Dev (if rejected) | ~15-20 min |
| 5️⃣ CI/CD Integration | CI/CD Tester | None | Pipeline Validation | ~5 min |
| 6️⃣ Pipeline Validation | CI/CD Tester (monitoring) | None | Auto-Merge (success) OR Fix (failure) | ~3-10 min |
| 7A Success | CI/CD Tester | None | Technical Documenter | ~2 min |
| 7B Failure | CI/CD Tester | Go Backend Developer, DevOps, or Architect | Phase 3 (retry) | Varies |
| 8️⃣ Documentation | Technical Documenter | None | Master Orchestrator | ~10-15 min |
| 9️⃣ Completion | Master Orchestrator | Product Owner | None (end) | ~5 min |

---

## Communication Protocols

### Inter-Agent Communication Format

All agents communicate using structured JSON messages:

```json
{
  "message_id": "MSG-YYYY-MM-DD-NNN",
  "timestamp": "ISO 8601",
  "message_type": "HANDOFF | NOTIFICATION | REQUEST | RESPONSE | ESCALATION",
  "from_agent": "Source agent name",
  "to_agent": "Target agent name or ALL",
  "reference_id": "Task/PR/Review ID",
  "priority": "CRITICAL | HIGH | MEDIUM | LOW",
  "subject": "Clear message subject",
  "body": "Detailed message content",
  "action_required": true/false,
  "deadline": "ISO 8601 (if urgent)",
  "attachments": {
    "files": [],
    "reports": [],
    "metrics": {}
  }
}
```text

### Event Types

**HANDOFF**: Agent passing work to next agent
**NOTIFICATION**: Informing agent(s) of event
**REQUEST**: Requesting information or action
**RESPONSE**: Replying to a request
**ESCALATION**: Critical issue requiring attention

### Priority Levels

**CRITICAL**: Immediate attention required (production down, security breach)
**HIGH**: Urgent (pipeline failure, blocker)
**MEDIUM**: Important but not blocking (code review feedback)
**LOW**: Informational (task completion)

---

## Success & Failure Paths

### Success Path Summary

```text
User Request
  ↓
Phase 0: Prep (2 min)
  ↓
Phase 1: Product Definition (10 min)
  ↓
Phase 2: Architecture (30 min)
  ↓
Phase 3: Development (hours-days)
  ↓
Phase 4: Code Review ≥8.0 ✅
  ↓
Phase 5: CI/CD Integration (5 min)
  ↓
Phase 6: Pipeline ALL PASS ✅
  ↓
Phase 7A: Auto-Merge ✅ (2 min)
  ↓
Phase 8: Documentation (15 min)
  ↓
Phase 9: Completion & Notification (5 min)
  ↓
✅ TASK COMPLETE IN MAIN BRANCH
```text

**Total Time (Typical M-sized task):**

- Fast path: 4-6 hours (if dev completes in ~3 hours)
- Average path: 1 day (dev takes longer, or minor review feedback)

---

### Failure Path Summary

```text
Phase 4: Code Review <6.0 ❌
  ↓
Generate specific fix tasks
  ↓
Return to Phase 3 (Developer)
  ↓
Developer implements fixes
  ↓
Return to Phase 4 (Review again)
```text

**OR**

```text
Phase 6: Pipeline FAIL ❌
  ↓
Failure Analysis
  ↓
Categorize issue type
  ↓
Route to responsible agent:
  • Tests failing → Developer
  • Build error → Developer
  • Security issue → DevOps + Security
  • Infra issue → DevOps
  ↓
Agent implements fix
  ↓
Push fix, re-run pipeline
  ↓
Return to Phase 6 (retry)
```text

**Failure Recovery Time:**

- Minor issues (lint, simple test): ~30 minutes
- Moderate issues (logic bug): ~2 hours
- Complex issues (design flaw): ~1 day

---

## Quick Reference Guide

### For Developers

**Starting a New Task:**

1. Wait for DevOps agent to prepare branch
2. Read PM task: `docs/tasks/phase-X/PM-YYYY-MM-DD-NNN.md`
3. Read Architecture review: `docs/tasks/phase-X/ARCH-YYYY-MM-DD-NNN.md`
4. Implement assigned subtask: `DEV-YYYY-MM-DD-NNN`
5. Write tests (≥80% coverage)
6. Run locally: `go test ./...`, `golangci-lint run`
7. Submit for review

**Handling Review Feedback:**

- Score ≥8.0: ✅ Approved, proceed to CI/CD
- Score 6.0-7.9: ⚠️ Conditional, minor fixes (can proceed)
- Score <6.0: ❌ Rejected, implement fix tasks, re-submit

**Handling Pipeline Failures:**

1. CI/CD agent will notify you with specific failure details
2. Read failure report with fix instructions
3. Implement fixes
4. Push to feature branch (pipeline auto-runs)
5. Repeat until green

---

### For Product Owners

**Creating a New Task:**

1. Define business value and user impact
2. Assign priority (P0/P1/P2/P3)
3. Place in appropriate backlog phase
4. Product Manager will create detailed task

**Monitoring Progress:**

- Check dashboard for real-time status
- Receive notifications on key events:
  - Task completed (with quality score)
  - Phase completed (≥80%)
  - Blockers requiring decisions
  - Critical failures

**Phase Completion:**

- Automatically detected when score ≥80%
- Notification sent with celebration message
- Next phase automatically unblocked

---

### For Reviewers

**Conducting a Review:**

1. Receive review request with implementation details
2. Evaluate against weighted criteria:
   - Definition of Done (50%)
   - No Bugs/Regression (35%)
   - Code Quality (15%)
3. Calculate total score
4. Apply approval thresholds
5. Generate detailed feedback
6. Create follow-up tasks if needed (score <8.0)

**Approval Thresholds:**

- ≥8.0: ✅ APPROVED
- 6.0-7.9: ⚠️ CONDITIONAL
- <6.0: ❌ REJECTED

---

### For CI/CD / DevOps

**Pipeline Monitoring:**

1. Create PR after code review approval
2. Monitor pipeline every 30 seconds
3. Wait for all checks to complete
4. If all pass: Auto-merge (if conditions met)
5. If any fail: Analyze failure, route to agent

**Auto-Merge Conditions:**

- All CI checks green ✅
- Code review approved ✅
- No merge conflicts ✅
- Coverage ≥80% ✅
- Security passed ✅
- No manual flags ✅

**Failure Handling:**

1. Extract failure logs
2. Categorize issue type
3. Determine responsible agent
4. Create fix instructions
5. Notify stakeholders
6. Wait for fix, re-run

---

### For Master Orchestrator

**Monitoring Workflow:**

- Track all tasks through all phases
- Generate step reports after major phases
- Generate daily reports at 6 PM
- Monitor agent performance and velocity

**Notification Hub:**

- Receive events from all agents
- Route notifications to stakeholders
- Generate voice summaries
- Update metrics dashboard
- Escalate critical issues

**Problem Solving:**

- Detect stuck agents (>30-45 min no progress)
- Perform web research
- Consult Gemini AI
- Create hint documents
- Unblock agents

---

## Appendix: File Locations

**Agent Definitions:**
`.claude/agents/<agent-name>.md`

**Task Documentation:**
`docs/tasks/<phase>/<task-id>-<title>.md`

**Task Index:**
`docs/tasks/README.md`

**Architecture Decisions:**
`docs/tasks/<phase>/ARCH-YYYY-MM-DD-NNN-<title>.md`

**Code Reviews:**
`docs/tasks/<phase>/REV-YYYY-MM-DD-NNN-<title>.md`

**Reports:**

- Daily: `reports/daily/YYYY-MM-DD.md`
- Step: `reports/steps/YYYY-MM-DD-step-N.md`
- Final: `reports/final/project-complete.md`
- Notifications: `reports/notifications/YYYY-MM-DD-HH-MM-<event>.md`

**Changelog:**
`CHANGELOG.md`

---

## Conclusion

This workflow orchestration guide defines a **complete, automated development lifecycle** for the GoMeta project. By following these processes, the multi-agent system can deliver high-quality code from user request through production deployment with **minimal human intervention in the happy path** and **intelligent failure handling** when issues arise.

**Key Takeaways:**

✅ **Preparation Phase (0)** ensures clean environment before development
✅ **Auto-Merge (7A)** eliminates manual merging when all checks pass
✅ **Notification System (9)** keeps all stakeholders informed
✅ **Failure Routing (7B)** categorizes and routes issues to correct agents
✅ **Full Traceability** from user request through merge with comprehensive documentation

**Next Steps:**

1. Review this guide with the development team
2. Test workflow with sample task (low-risk)
3. Monitor and iterate based on real-world usage
4. Refine thresholds and timings as needed

---

**Document Version:** 2.0 (Full Lifecycle Automation)
**Last Updated:** 2025-10-29
**Maintained By:** Master Orchestrator + Product Owner
