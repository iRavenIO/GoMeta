---
title: DUAL REPO GIT WORKFLOW
type: technical-reference
description: Comprehensive documentation for dual_repo_git_workflow
audience:
- developers
- architects
- ai-systems
tags:
- dual_repo_git_workflow
- bash
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - "\u26A0\uFE0F IMPORTANT: Branch Protection Active"
  - "\U0001F4CB Table of Contents"
  - Overview
  - Repository Structure
  - Complete Workflow
  - Phase-by-Phase Git Operations
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for dual_repo_git_workflow
language: bash
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - "\u26A0\uFE0F IMPORTANT: Branch Protection Active"
  - "\U0001F4CB Table of Contents"
  - Overview
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Dual Repository Git Workflow Guide

**Version:** 2.0
**Date:** October 30, 2025
**Organization:** iRavenIO (GitHub Team)
**Purpose:** Define Git/GitHub workflow for managing GoMeta's dual-repository structure

---

## ⚠️ IMPORTANT: Branch Protection Active

**As of October 30, 2025**, both repositories have **branch protection enabled**:

### GoMeta-HTTP (main branch)

- ✅ **4 required status checks** (build-test, lint-vet, vulnerability-scan, check-dockerfile)
- ✅ **1+ PR approval required** (auto-assigned via CODEOWNERS)
- ✅ **Linear history enforced** (no merge commits)
- ✅ **Force pushes prevented**
- ❌ **Direct pushes to main BLOCKED**

### GoMeta (master branch)

- ✅ **1+ PR approval required** (auto-assigned via CODEOWNERS)
- ✅ **Linear history enforced** (no merge commits)
- ✅ **Force pushes prevented**
- ❌ **Direct pushes to master BLOCKED**

**Result**: You **MUST** use the Pull Request workflow below. Direct pushes will fail with error:

```text
remote: error: GH006: Protected branch update failed
remote: - Changes must be made through a pull request.
```text

See [BRANCH_PROTECTION_COMPLETE.md](./BRANCH_PROTECTION_COMPLETE.md) for full configuration details.

---

## 📋 Table of Contents

1. [Overview](#overview)
2. [Repository Structure](#repository-structure)
3. [Complete Workflow](#complete-workflow)
4. [Phase-by-Phase Git Operations](#phase-by-phase-git-operations)
5. [Branch Naming Conventions](#branch-naming-conventions)
6. [Commit Message Standards](#commit-message-standards)
7. [Pull Request Workflow](#pull-request-workflow)
8. [Common Scenarios](#common-scenarios)
9. [Troubleshooting](#troubleshooting)

---

## Overview

### Why Two Repositories

GoMeta uses a **dual-repository architecture** to separate concerns:

- **GoMeta Repository** (github.com:iRavenIO/GoMeta.git)
  - Purpose: Project management, documentation, workflows
  - Location: `/Users/kousha/Sites/Local/GoMeta/`
  - Default Branch: `master`

- **GoMeta-HTTP Repository** (github.com:iRavenIO/GoMeta-HTTP.git)
  - Purpose: Go code implementation
  - Location: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/`
  - Default Branch: `main`

### Design Principles

1. **Branch Protection Enforced**: Direct pushes to main/master are BLOCKED - all changes via PR
2. **Synchronized Branches**: Feature branches use the same naming pattern in both repos
3. **Parallel Operations**: Git operations happen in both repos simultaneously
4. **Coordinated Merging**: PRs for both repos are created and merged together
5. **Required Approvals**: 1+ PR approval required before merge (CODEOWNERS auto-assigns @koushamad)
6. **Automated Quality Gates**: 4 CI/CD checks must pass for GoMeta-HTTP before merge
7. **Clean Working Trees**: Always ensure both repos are clean before starting new work

---

## Repository Structure

```text
/Users/kousha/Sites/Local/GoMeta/
├── .git/                      # GoMeta repo (github.com:iRavenIO/GoMeta.git)
├── .gitignore                 # Contains: GoMeta-HTTP/
├── tasks/                     # Task definitions and tracking
├── docs/                      # Project documentation
├── reports/                   # Completion reports, summaries
├── *.md                       # Workflow guides, architecture docs
│
└── GoMeta-HTTP/               # SEPARATE REPOSITORY
    ├── .git/                  # GoMeta-HTTP repo (github.com:iRavenIO/GoMeta-HTTP.git)
    ├── core/                  # Core Go implementation
    ├── modules/               # Module implementations
    ├── errors/                # Error handling packages
    ├── docs/                  # In-code documentation
    └── *.go                   # Go source files
```text

**Key Point:** GoMeta-HTTP is **gitignored** in the parent repository because it has its own `.git` directory.

---

## Complete Workflow

### High-Level Flow

```text
┌─────────────────────────────────────────────────────────────┐
│  PHASE 0: Preparation - Create Branches in BOTH Repos      │
├─────────────────────────────────────────────────────────────┤
│  1. Switch to master/main in both repos                     │
│  2. Pull latest changes from both origins                   │
│  3. Create feature branches with same name in both repos    │
│  4. Verify clean working trees                              │
└─────────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────────┐
│  PHASES 1-4: Development - Commit to Appropriate Repo       │
├─────────────────────────────────────────────────────────────┤
│  • Task docs → GoMeta repo                                  │
│  • Go code/tests → GoMeta-HTTP repo                         │
│  • Architecture docs → GoMeta repo                          │
│  • Completion reports → GoMeta repo                         │
└─────────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────────┐
│  PHASE 5: CI/CD - Create PRs for BOTH Repos                │
├─────────────────────────────────────────────────────────────┤
│  1. Commit and push GoMeta-HTTP changes                     │
│  2. Create PR for GoMeta-HTTP                               │
│  3. Commit and push GoMeta changes                          │
│  4. Create PR for GoMeta                                    │
│  5. Link PRs together in descriptions                       │
└─────────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────────┐
│  PHASE 6-7: Pipeline & Merge - Validate and Merge BOTH     │
├─────────────────────────────────────────────────────────────┤
│  1. Monitor GoMeta-HTTP pipeline (tests, build, coverage)   │
│  2. Wait for all checks to pass                             │
│  3. Merge GoMeta-HTTP PR to main                            │
│  4. Merge GoMeta PR to master                               │
└─────────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────────┐
│  POST-MERGE: Update Local Branches in BOTH Repos           │
├─────────────────────────────────────────────────────────────┤
│  1. Switch to main in GoMeta-HTTP, pull latest              │
│  2. Switch to master in GoMeta, pull latest                 │
│  3. Delete feature branches locally and remotely            │
│  4. Verify clean state, ready for next task                 │
└─────────────────────────────────────────────────────────────┘
```text

---

## Phase-by-Phase Git Operations

### Phase 0️⃣: Preparation (DevOps Agent)

**Duration:** ~2 minutes
**Responsibility:** DevOps Infrastructure Engineer

**Actions:**

```bash
# Step 1: Navigate to GoMeta repo
cd /Users/kousha/Sites/Local/GoMeta

# Step 2: Ensure master is up to date
git checkout master
git pull origin master
git status  # Verify clean

# Step 3: Create feature branch in GoMeta
BRANCH_NAME="feature/PO-XXX-description"
git checkout -b "$BRANCH_NAME"

# Step 4: Navigate to GoMeta-HTTP repo
cd GoMeta-HTTP

# Step 5: Ensure main is up to date
git checkout main
git pull origin main
git status  # Verify clean

# Step 6: Create feature branch in GoMeta-HTTP (SAME NAME)
git checkout -b "$BRANCH_NAME"

# Step 7: Verify clean environment
cd ..
git status
cd GoMeta-HTTP && git status && cd ..
go version
cd GoMeta-HTTP && go mod tidy && cd ..
```text

**Output:**

- PREP-YYYY-MM-DD-NNN.md in `/Users/kousha/Sites/Local/GoMeta/reports/`
- Confirms both branches created successfully
- Lists current commit SHAs for both repos

**Verification:**

```bash
# Check both repos are on feature branch
cd /Users/kousha/Sites/Local/GoMeta
git branch --show-current  # Should show: feature/PO-XXX-description

cd GoMeta-HTTP
git branch --show-current  # Should show: feature/PO-XXX-description
```text

---

### Phase 1️⃣: Product Definition (Product Manager)

**Git Operations:** Create task documentation in GoMeta repo

**Actions:**

```bash
cd /Users/kousha/Sites/Local/GoMeta

# Agent creates task file
# File: tasks/phase-X/PM-YYYY-MM-DD-NNN.md

# Commit to GoMeta repo
git add tasks/phase-X/PM-YYYY-MM-DD-NNN.md
git commit -m "feat(pm): Add task definition for PO-XXX

Created detailed product requirements including:
- User story and business value
- Acceptance criteria
- Assumptions and dependencies
- Questions for architecture team

Task: PM-YYYY-MM-DD-NNN
Related: PO-XXX

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```text

**Note:** GoMeta-HTTP repo remains unchanged in this phase.

---

### Phase 2️⃣: Architecture Design (Software Architect)

**Git Operations:** Create architecture documentation in GoMeta repo

**Actions:**

```bash
cd /Users/kousha/Sites/Local/GoMeta

# Agent creates architecture review
# File: tasks/phase-X/ARCH-YYYY-MM-DD-NNN.md

# Commit to GoMeta repo
git add tasks/phase-X/ARCH-YYYY-MM-DD-NNN.md
git commit -m "feat(arch): Add architecture review for PO-XXX

Architecture decisions:
- Technical approach and design patterns
- Data models and API changes
- Developer subtasks breakdown
- Risk assessment and estimates

Task: ARCH-YYYY-MM-DD-NNN
Related: PM-YYYY-MM-DD-NNN, PO-XXX

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```text

**Note:** GoMeta-HTTP repo remains unchanged unless architect creates placeholder files.

---

### Phase 3️⃣: Development (Go Backend Developer)

**Git Operations:** Implement code in GoMeta-HTTP repo

**Actions:**

```bash
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# Agent implements feature
# Files: core/*.go, modules/*.go, errors/*.go
# Tests: core/*_test.go, etc.

# Stage all changes
git add .

# Commit to GoMeta-HTTP repo
git commit -m "feat(core): Implement feature for PO-XXX

Implementation:
- Added [component] with [functionality]
- Implemented [interface/struct/methods]
- Added comprehensive test suite
- Updated in-code documentation

Test Coverage: XX.X%
Files Changed: X files, XXX insertions(+)

Task: DEV-YYYY-MM-DD-NNN
Related: ARCH-YYYY-MM-DD-NNN, PO-XXX

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"

# Return to GoMeta repo to create development report
cd ..
# Create file: reports/DEV-YYYY-MM-DD-NNN.md

git add reports/DEV-YYYY-MM-DD-NNN.md
git commit -m "docs(dev): Add development completion report for PO-XXX

Development completed:
- Implementation files and tests in GoMeta-HTTP
- Test coverage: XX.X%
- All tests passing

Task: DEV-YYYY-MM-DD-NNN
Related: ARCH-YYYY-MM-DD-NNN, PO-XXX

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```text

**Key Point:** Code goes to GoMeta-HTTP, documentation goes to GoMeta.

---

### Phase 4️⃣: Code Review (Senior Code Reviewer)

**Git Operations:** Create review report in GoMeta repo

**Actions:**

```bash
cd /Users/kousha/Sites/Local/GoMeta

# Agent creates review document
# File: reports/REV-YYYY-MM-DD-NNN.md

git add reports/REV-YYYY-MM-DD-NNN.md
git commit -m "docs(review): Code review report for PO-XXX

Review Score: X.X/10
Status: APPROVED / CONDITIONAL / REJECTED

Detailed analysis:
- Definition of Done: X/10
- No Bugs/Regression: X/10
- Code Quality: X/10

Task: REV-YYYY-MM-DD-NNN
Related: DEV-YYYY-MM-DD-NNN, PO-XXX

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```text

**Note:** If fixes are needed, developer returns to Phase 3 and commits to GoMeta-HTTP.

---

### Phase 5️⃣: CI/CD Integration (CI/CD Tester)

**Git Operations:** Push both repos and create PRs for both

**Critical:** This is where BOTH repositories are pushed and PRs created.

**Actions:**

```bash
# ============================================
# PART A: GoMeta-HTTP Repository
# ============================================

cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# Verify all changes are committed
git status  # Should show "nothing to commit, working tree clean"

# Push feature branch to GitHub
BRANCH_NAME=$(git branch --show-current)
git push -u origin "$BRANCH_NAME"

# Create Pull Request for GoMeta-HTTP
gh pr create \
  --title "feat(PO-XXX): [Feature Description]" \
  --body "$(cat <<'EOF'
## Summary

Implementation of PO-XXX: [Feature Name]

## Changes

### Code Files
- `core/[file].go` - [Description]
- `core/[file]_test.go` - [Test coverage]

## Test Coverage

- Coverage: XX.X%
- Tests Passing: All (XX tests)
- No Race Conditions: Verified with -race flag

## Related Tasks

- Task: DEV-YYYY-MM-DD-NNN
- Architecture: ARCH-YYYY-MM-DD-NNN
- Review: REV-YYYY-MM-DD-NNN (Score: X.X/10, APPROVED)

## Related PR

- **Documentation PR**: iRavenIO/GoMeta#XXX

## Breaking Changes

None / [List breaking changes]

## Deployment Notes

[Any deployment considerations]

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
EOF
)"

# Capture PR number and URL
HTTP_PR_NUMBER=$(gh pr view --json number -q .number)
HTTP_PR_URL=$(gh pr view --json url -q .url)

echo "GoMeta-HTTP PR #$HTTP_PR_NUMBER created: $HTTP_PR_URL"

# ============================================
# PART B: GoMeta Repository
# ============================================

cd /Users/kousha/Sites/Local/GoMeta

# Verify all changes are committed
git status  # Should show "nothing to commit, working tree clean"

# Push feature branch to GitHub
git push -u origin "$BRANCH_NAME"

# Create Pull Request for GoMeta
gh pr create \
  --title "docs(PO-XXX): Documentation and task tracking for [Feature]" \
  --body "$(cat <<'EOF'
## Summary

Documentation and task tracking for PO-XXX: [Feature Name]

## Changes

### Documentation Files
- `tasks/phase-X/PM-YYYY-MM-DD-NNN.md` - Product requirements
- `tasks/phase-X/ARCH-YYYY-MM-DD-NNN.md` - Architecture review
- `reports/DEV-YYYY-MM-DD-NNN.md` - Development report
- `reports/REV-YYYY-MM-DD-NNN.md` - Code review (Score: X.X/10)

## Quality Metrics

- Code Review Score: X.X/10 (APPROVED)
- Test Coverage: XX.X%
- Implementation: Production-ready

## Related Tasks

- Product: PM-YYYY-MM-DD-NNN
- Architecture: ARCH-YYYY-MM-DD-NNN
- Development: DEV-YYYY-MM-DD-NNN
- Review: REV-YYYY-MM-DD-NNN

## Related PR

- **Implementation PR**: iRavenIO/GoMeta-HTTP#$HTTP_PR_NUMBER
- Link: $HTTP_PR_URL

## Phase Progress

Phase X: XX% → YY% (+Z points)

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
EOF
)"

# Capture PR number and URL
GOMETA_PR_NUMBER=$(gh pr view --json number -q .number)
GOMETA_PR_URL=$(gh pr view --json url -q .url)

echo "GoMeta PR #$GOMETA_PR_NUMBER created: $GOMETA_PR_URL"

# ============================================
# PART C: Update PR Descriptions (Cross-Link)
# ============================================

# This is optional but recommended for traceability
# Updates both PR descriptions to include links to each other

echo "✅ Both PRs created successfully:"
echo "   GoMeta-HTTP: PR #$HTTP_PR_NUMBER - $HTTP_PR_URL"
echo "   GoMeta:      PR #$GOMETA_PR_NUMBER - $GOMETA_PR_URL"
```text

**Output:** Creates two PRs with cross-references

---

### Phase 6️⃣: Pipeline Validation (CI/CD Tester)

**Git Operations:** Monitor GoMeta-HTTP pipeline (GoMeta has no CI pipeline)

**Actions:**

```bash
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# Monitor pipeline status
PR_NUMBER=$(gh pr view --json number -q .number)

# Check pipeline status every 30 seconds
while true; do
  STATUS=$(gh pr view "$PR_NUMBER" --json statusCheckRollup -q '.statusCheckRollup[] | select(.name == "build") | .conclusion')

  if [ "$STATUS" == "SUCCESS" ]; then
    echo "✅ Pipeline passed!"
    break
  elif [ "$STATUS" == "FAILURE" ]; then
    echo "❌ Pipeline failed!"
    # Analyze logs and create failure report
    break
  else
    echo "⏳ Pipeline running... (Status: $STATUS)"
    sleep 30
  fi
done
```text

**Key Checks:**

- ✅ Unit Tests (`go test ./...`)
- ✅ Integration Tests
- ✅ Linting (`golangci-lint run`)
- ✅ Build (`go build -o bin/gometa .`)
- ✅ Test Coverage ≥80%
- ✅ Security Scan

---

### Phase 7️⃣: Merge (CI/CD Tester)

**Git Operations:** Merge both PRs in correct order

**Merge Order:**

1. **First:** GoMeta-HTTP (implementation)
2. **Second:** GoMeta (documentation)

**Actions:**

```bash
# ============================================
# STEP 1: Merge GoMeta-HTTP PR
# ============================================

cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# Get PR number
HTTP_PR_NUMBER=$(gh pr view --json number -q .number)

# Verify all checks passed
gh pr checks "$HTTP_PR_NUMBER"

# Merge using squash merge
gh pr merge "$HTTP_PR_NUMBER" \
  --squash \
  --delete-branch \
  --subject "feat(PO-XXX): [Feature Description]" \
  --body "Implementation of PO-XXX with XX.X% test coverage

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"

echo "✅ GoMeta-HTTP PR #$HTTP_PR_NUMBER merged to main"

# ============================================
# STEP 2: Merge GoMeta PR
# ============================================

cd /Users/kousha/Sites/Local/GoMeta

# Get PR number
GOMETA_PR_NUMBER=$(gh pr view --json number -q .number)

# Merge using squash merge
gh pr merge "$GOMETA_PR_NUMBER" \
  --squash \
  --delete-branch \
  --subject "docs(PO-XXX): Documentation for [Feature]" \
  --body "Complete documentation and task tracking for PO-XXX

Related Implementation: GoMeta-HTTP PR #$HTTP_PR_NUMBER

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"

echo "✅ GoMeta PR #$GOMETA_PR_NUMBER merged to master"
```text

**Post-Merge Verification:**

```bash
# Verify GoMeta-HTTP merge
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
git checkout main
git pull origin main
git log -1  # Verify latest commit

# Verify GoMeta merge
cd /Users/kousha/Sites/Local/GoMeta
git checkout master
git pull origin master
git log -1  # Verify latest commit
```text

---

### Phase 8️⃣: Documentation (Technical Documenter)

**Git Operations:** May create additional documentation in GoMeta repo

**Actions:**

```bash
cd /Users/kousha/Sites/Local/GoMeta

# If additional documentation is needed, commit to master directly
# (or create a new documentation-only branch)

# Example: Update CHANGELOG.md
git add CHANGELOG.md docs/
git commit -m "docs: Update CHANGELOG and guides for PO-XXX

Added comprehensive documentation:
- Updated CHANGELOG.md with version X.X.X
- Created user guide for [feature]
- Updated API documentation

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"

git push origin master
```text

**Note:** Since work is already merged, this is a direct push to master.

---

## Branch Naming Conventions

### Format

```text
<type>/<task-id>-<short-description>
```text

**Examples:**

```bash
feature/PO-001-dependency-resolution
feature/PO-013-error-recovery
bugfix/PO-025-parser-crash
refactor/PO-030-registry-cleanup
hotfix/PO-042-security-patch
```text

**Type Prefixes:**

- `feature/` - New functionality
- `bugfix/` - Bug fixes
- `refactor/` - Code restructuring
- `hotfix/` - Urgent production fixes
- `docs/` - Documentation-only changes

**Rules:**

1. Use **same branch name** in both repositories
2. Include task ID (e.g., PO-001)
3. Use **kebab-case** for description
4. Keep description **short** (<40 chars)
5. No uppercase letters

---

## Commit Message Standards

### Format (Conventional Commits)

```text
<type>(<scope>): <subject>

<body>

<footer>
```text

### Types

- `feat` - New feature
- `fix` - Bug fix
- `docs` - Documentation only
- `refactor` - Code refactoring
- `test` - Adding tests
- `chore` - Maintenance tasks

### Scopes

**GoMeta-HTTP:**

- `core` - Core package
- `modules` - Module implementations
- `errors` - Error handling
- `parser` - Parser module

**GoMeta:**

- `pm` - Product management
- `arch` - Architecture
- `dev` - Development reports
- `review` - Code reviews
- `tasks` - Task tracking

### Example Commits

```bash
# GoMeta-HTTP commit
feat(core): Add priority-based module ordering

Implemented Kahn's algorithm with priority awareness. Modules are
now executed in dependency-safe order while respecting P0-P3 priorities.

Test Coverage: 89.7%
Files: core/dag.go, core/registry.go, core/dag_test.go

Task: DEV-2025-10-29-042
Related: ARCH-2025-10-29-001, PO-008

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>

# GoMeta commit
docs(review): Code review for priority system (Score: 10.0/10)

Complete code review with weighted scoring analysis. Implementation
approved for production deployment.

Review: REV-2025-10-29-012
Related: DEV-2025-10-29-042, PO-008

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
```text

---

## Pull Request Workflow

### PR Creation Checklist

**Before Creating PRs:**

- [ ] Both repos on same feature branch
- [ ] All changes committed (no uncommitted files)
- [ ] Tests passing locally in GoMeta-HTTP (`go test -race ./...`)
- [ ] Code formatted (`go fmt ./...` and `goimports -w .`)
- [ ] Linter passing (`golangci-lint run`)
- [ ] Coverage target met (80%+ for new code)

**Creating PRs:**

- [ ] Create GoMeta-HTTP PR first (get PR number)
- [ ] Create GoMeta PR second (reference GoMeta-HTTP PR number)
- [ ] Cross-link both PRs in descriptions
- [ ] Add appropriate labels (feature, bugfix, etc.)
- [ ] Verify PR descriptions are complete

**After Creating PRs (REQUIRED):**

- [ ] **GoMeta-HTTP**: Wait for 4 status checks to pass:
  - ✅ build-test (Build & Test with race detection)
  - ✅ lint-vet (golangci-lint + go vet)
  - ✅ vulnerability-scan (govulncheck)
  - ✅ check-dockerfile (Docker validation)
- [ ] **Both repos**: Wait for CODEOWNERS auto-assignment (@koushamad)
- [ ] **Both repos**: Obtain 1+ PR approval
- [ ] **Both repos**: Resolve all review conversations
- [ ] **Both repos**: Merge button will be **DISABLED** until all checks pass + approval

**Merge Strategies (Linear History Required):**

- ✅ **Squash and merge** (recommended)
- ✅ **Rebase and merge** (preserves commits)
- ❌ **Create a merge commit** (BLOCKED by branch protection)

### PR Description Template

**GoMeta-HTTP PR:**

```markdown
## Summary
[Brief description of implementation]

## Changes
- `core/[file].go` - [Description]
- `core/[file]_test.go` - [Test coverage]

## Test Coverage
- Coverage: XX.X%
- Tests: XX passing
- Race Conditions: None

## Related Tasks
- Task: DEV-YYYY-MM-DD-NNN
- Architecture: ARCH-YYYY-MM-DD-NNN
- Review: REV-YYYY-MM-DD-NNN (Score: X.X/10)

## Related PR
**Documentation PR**: iRavenIO/GoMeta#XXX

## Breaking Changes
[None or list]

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
```text

**GoMeta PR:**

```markdown
## Summary
Documentation and task tracking for [feature]

## Changes
- `tasks/phase-X/PM-XXX.md` - Product requirements
- `tasks/phase-X/ARCH-XXX.md` - Architecture
- `reports/DEV-XXX.md` - Development report
- `reports/REV-XXX.md` - Review (Score: X.X/10)

## Quality Metrics
- Review Score: X.X/10
- Test Coverage: XX.X%
- Status: Production-ready

## Related PR
**Implementation PR**: iRavenIO/GoMeta-HTTP#XXX

## Phase Progress
Phase X: XX% → YY% (+Z points)

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
```text

---

## Common Scenarios

### Scenario 1: Documentation-Only Change

**Example:** Update user guide without code changes

**Workflow:**

```bash
# Only GoMeta repo is involved
cd /Users/kousha/Sites/Local/GoMeta

git checkout master
git pull origin master
git checkout -b docs/update-user-guide

# Make changes to documentation
git add docs/USER_GUIDE.md
git commit -m "docs: Update user guide with new examples"
git push -u origin docs/update-user-guide

# Create PR (only for GoMeta)
gh pr create --title "docs: Update user guide" --body "..."
```text

**Note:** GoMeta-HTTP repo is not affected.

---

### Scenario 2: Code-Only Change (No New Tasks)

**Example:** Fix a bug in existing code

**Workflow:**

```bash
# GoMeta-HTTP for code fix
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

git checkout main
git pull origin main
git checkout -b bugfix/PO-025-parser-crash

# Fix bug and add test
git add core/parser.go core/parser_test.go
git commit -m "fix(parser): Handle nil pointer in ParseModel"
git push -u origin bugfix/PO-025-parser-crash

# Create PR
gh pr create --title "fix(PO-025): Parser nil pointer crash" --body "..."

# GoMeta for bugfix report (optional but recommended)
cd /Users/kousha/Sites/Local/GoMeta

git checkout master
git pull origin master
git checkout -b bugfix/PO-025-parser-crash

# Create bug fix report
git add reports/BUGFIX-PO-025.md
git commit -m "docs: Bug fix report for PO-025"
git push -u origin bugfix/PO-025-parser-crash

# Create PR
gh pr create --title "docs(PO-025): Bug fix documentation" --body "..."
```text

---

### Scenario 3: Feature with Multiple Iterations

**Example:** Code review requires fixes

**Workflow:**

```bash
# Initial implementation (Phase 3)
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
# ... implement feature ...
git commit -m "feat(core): Initial implementation"

# Code review identifies issues (Phase 4)
cd /Users/kousha/Sites/Local/GoMeta
# ... review report created ...
git commit -m "docs(review): Initial review (Score: 6.5/10, needs fixes)"

# Developer fixes issues (Back to Phase 3)
cd GoMeta-HTTP
# ... fix issues ...
git commit -m "fix(core): Address review feedback"

# Re-review (Phase 4 again)
cd /Users/kousha/Sites/Local/GoMeta
# ... updated review ...
git commit -m "docs(review): Updated review (Score: 9.0/10, APPROVED)"

# Continue to Phase 5 (CI/CD)
```text

**Key Point:** Multiple commits on the same branch are fine. PR will squash them on merge.

---

## Troubleshooting

### Issue 1: Repos Out of Sync

**Symptoms:**

- Feature branch exists in one repo but not the other
- Different commit states

**Solution:**

```bash
# Check status of both repos
cd /Users/kousha/Sites/Local/GoMeta
git status
git branch --show-current

cd GoMeta-HTTP
git status
git branch --show-current

# If branches don't match, create missing branch
git checkout -b <branch-name>

# If commits are missing, check if you forgot to commit in one repo
git log --oneline
```text

---

### Issue 2: Merge Conflicts

**Symptoms:**

- PR shows merge conflicts
- Cannot auto-merge

**Solution:**

```bash
# Update feature branch with latest from main/master
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
git fetch origin main
git merge origin/main

# Resolve conflicts
# ... edit files ...
git add .
git commit -m "fix: Resolve merge conflicts"
git push origin <branch-name>

# Repeat for GoMeta repo if needed
cd /Users/kousha/Sites/Local/GoMeta
git fetch origin master
git merge origin/master
# ... resolve conflicts ...
```text

---

### Issue 3: Wrong Branch Name

**Symptoms:**

- Branch names don't match between repos
- Created branch with typo

**Solution:**

```bash
# Rename branch locally
git branch -m <old-name> <new-name>

# Delete old branch remotely (if pushed)
git push origin --delete <old-name>

# Push new branch
git push -u origin <new-name>

# Repeat for both repos
```text

---

### Issue 4: Forgot to Push Both Repos

**Symptoms:**

- Created PR for only one repo
- Feature branch not pushed to GitHub

**Solution:**

```bash
# Check if branch exists remotely
git branch -r | grep <branch-name>

# If not, push it
git push -u origin <branch-name>

# Create PR for missing repo
gh pr create --title "..." --body "..."

# Update other PR description to cross-link
```text

---

## Agent Workflow Integration

### For DevOps Infrastructure Engineer

**Phase 0 Preparation:**

```markdown
## Git Branch Setup Checklist

- [ ] Switch to master/main in GoMeta repo
- [ ] Pull latest from GoMeta origin
- [ ] Create feature branch in GoMeta
- [ ] Switch to main in GoMeta-HTTP repo
- [ ] Pull latest from GoMeta-HTTP origin
- [ ] Create feature branch in GoMeta-HTTP (SAME NAME)
- [ ] Verify clean working trees (both repos)
- [ ] Run go mod tidy in GoMeta-HTTP
- [ ] Document branch names and commit SHAs in PREP report
```text

---

### For CI/CD Tester Agent

**Phase 5 CI/CD Integration:**

```markdown
## PR Creation Checklist

**GoMeta-HTTP:**
- [ ] Verify all code changes committed
- [ ] Push feature branch to origin
- [ ] Create PR with comprehensive description
- [ ] Capture PR number and URL
- [ ] Add labels (feature/bugfix/etc.)

**GoMeta:**
- [ ] Verify all documentation committed
- [ ] Push feature branch to origin
- [ ] Create PR with comprehensive description
- [ ] Reference GoMeta-HTTP PR number in description
- [ ] Add labels (docs)

**Cross-Linking:**
- [ ] Update GoMeta-HTTP PR description with GoMeta PR link
- [ ] Verify both PRs are visible on GitHub
- [ ] Confirm automated status checks are running (GoMeta-HTTP)
```text

**Phase 7 Merge:**

```markdown
## Merge Checklist

**Pre-Merge:**
- [ ] GoMeta-HTTP pipeline passed (all checks green)
- [ ] Code review approved (score ≥8.0)
- [ ] No merge conflicts in either repo

**Merge Order:**
1. [ ] Merge GoMeta-HTTP PR first (squash merge)
2. [ ] Verify GoMeta-HTTP main branch updated
3. [ ] Merge GoMeta PR second (squash merge)
4. [ ] Verify GoMeta master branch updated

**Post-Merge:**
- [ ] Switch to main in GoMeta-HTTP, pull latest
- [ ] Switch to master in GoMeta, pull latest
- [ ] Verify clean working trees (both repos)
- [ ] Confirm feature branches deleted remotely
- [ ] Ready for next task
```text

---

## Best Practices

### ✅ DO

1. **Always use the same branch name** in both repositories
2. **Create branches before making any changes**
3. **Commit frequently** with clear, descriptive messages
4. **Push both repos** before creating PRs
5. **Cross-link PRs** in descriptions for traceability
6. **Merge in order:** GoMeta-HTTP first, then GoMeta
7. **Pull latest** after merging to keep local repos in sync
8. **Verify clean state** before starting new work

### ❌ DON'T

1. **Don't commit to main/master directly** (use feature branches)
2. **Don't push without committing** in both repos
3. **Don't create PRs with uncommitted changes**
4. **Don't merge out of order** (GoMeta-HTTP must merge first)
5. **Don't skip cross-linking** PRs (causes confusion)
6. **Don't force push** without understanding the impact
7. **Don't delete branches** until both PRs are merged
8. **Don't work on master/main** (always use feature branches)

---

## Quick Reference

### Commands Summary

```bash
# PHASE 0: Create Branches
cd /Users/kousha/Sites/Local/GoMeta
git checkout master && git pull origin master
git checkout -b feature/PO-XXX-description
cd GoMeta-HTTP
git checkout main && git pull origin main
git checkout -b feature/PO-XXX-description

# PHASE 1-4: Commit Work
# GoMeta: git add <files> && git commit -m "..."
# GoMeta-HTTP: git add <files> && git commit -m "..."

# PHASE 5: Create PRs
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
git push -u origin $(git branch --show-current)
gh pr create --title "..." --body "..."
cd /Users/kousha/Sites/Local/GoMeta
git push -u origin $(git branch --show-current)
gh pr create --title "..." --body "..."

# PHASE 6: Monitor Pipeline
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
gh pr checks

# PHASE 7: Merge
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
gh pr merge <number> --squash --delete-branch
cd /Users/kousha/Sites/Local/GoMeta
gh pr merge <number> --squash --delete-branch

# POST-MERGE: Update Local
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
git checkout main && git pull origin main
cd /Users/kousha/Sites/Local/GoMeta
git checkout master && git pull origin master
```text

---

**Document Version:** 1.0
**Last Updated:** 2025-10-29
**Maintained By:** DevOps Infrastructure Engineer & CI/CD Tester agents
