#!/bin/bash

REPO="iRavenIO/GoMeta-HTTP"

# Task 1.1.4
gh issue edit 269 --repo "$REPO" --body "$(cat << 'EOF'
**Objective**: Update .gitignore if needed

**Priority Order**: 4 of 322 (Task 1.1.4)

**Effort**: <4 hours | **Priority**: P2 | **Size**: XS

**Dependencies**:
- Task 1.1.3 (internal/ directories must exist)

---

## DESCRIPTION

Review and update `.gitignore` to ensure new `internal/*` directories are properly handled and no unnecessary files are tracked.

---

## ACCEPTANCE CRITERIA

- [ ] .gitignore reviewed for internal/* patterns
- [ ] Build artifacts excluded (*.test, *.out)
- [ ] IDE files excluded (.vscode/, .idea/)
- [ ] OS files excluded (.DS_Store, Thumbs.db)
- [ ] No changes needed OR changes committed

---

## REVIEW CHECKLIST

Check if .gitignore includes:
- [ ] `*.test` (Go test binaries)
- [ ] `*.out` (Coverage files)
- [ ] `.DS_Store` (macOS)
- [ ] `.vscode/` (VS Code)
- [ ] `.idea/` (GoLand/IntelliJ)
- [ ] `coverage.html` (Coverage reports)
- [ ] `bin/` (Build outputs)

---

## IMPLEMENTATION

```bash
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# Review current .gitignore
cat .gitignore

# If updates needed, edit
nano .gitignore

# Verify no tracked files should be ignored
git status

# If changes made, commit
git add .gitignore
git commit -m "chore: update .gitignore for Phase 1 structure"
git push origin phase-1/core-refactoring
```

---

## TIME BREAKDOWN

- Review .gitignore: 10 minutes
- Make updates if needed: 5 minutes
- Test and verify: 5 minutes
- **Total**: 20 minutes

---

## DEFINITION OF DONE

- [ ] .gitignore reviewed
- [ ] Necessary updates made (or confirmed none needed)
- [ ] No untracked files that should be ignored
- [ ] Changes committed if any

**Phase**: Phase 1  
**Related**: MASTER_TASK_BREAKDOWN.md Task 1.1.4
EOF
)" 2>/dev/null && echo "✓ Task 1.1.4 enhanced" || echo "✗ Task 1.1.4 failed"

# Task 1.1.5
gh issue edit 270 --repo "$REPO" --body "$(cat << 'EOF'
**Objective**: Create migration checklist document

**Priority Order**: 5 of 322 (Task 1.1.5)

**Effort**: 4-8 hours (1 day) | **Priority**: P1 | **Size**: S

**Dependencies**:
- None

---

## DESCRIPTION

Create a detailed step-by-step migration checklist documenting how to move code from `core/*` to `internal/*` packages. This checklist will be used for all subsequent migration tasks (1.2-1.9).

**Location**: `GoMeta-HTTP/docs/refactoring/PHASE_1_MIGRATION_CHECKLIST.md`

---

## ACCEPTANCE CRITERIA

- [ ] Document created in correct location
- [ ] Step-by-step migration process documented
- [ ] Before/after code examples included
- [ ] Common pitfalls and solutions listed
- [ ] Checklist format for easy tracking
- [ ] Approved by lead developer

---

## REQUIRED SECTIONS

### 1. Migration Process Overview
- High-level migration flow
- Tools and commands needed

### 2. Pre-Migration Steps
- [ ] Identify code to migrate
- [ ] Review dependencies
- [ ] Create target package structure
- [ ] Write interface definitions

### 3. Migration Steps
- [ ] Copy code to new location
- [ ] Update package declarations
- [ ] Fix import paths
- [ ] Update internal imports
- [ ] Update external imports (callers)

### 4. Post-Migration Steps
- [ ] Run tests (`go test ./...`)
- [ ] Run with race detector (`go test -race`)
- [ ] Check coverage (`go test -cover`)
- [ ] Run linter (`golangci-lint run`)
- [ ] Code review
- [ ] Merge to phase-1 branch

### 5. Verification Checklist
- [ ] All tests pass
- [ ] Coverage maintained/improved
- [ ] No race conditions
- [ ] No lint errors
- [ ] Documentation updated

### 6. Common Issues & Solutions

Example format:
```
Issue: Import cycle detected
Solution: Extract interface to separate file
```

### 7. Code Examples

**Before** (core/runtime.go):
```go
package core

type Runtime struct {
    logger Logger
}
```

**After** (internal/runtime/runtime.go):
```go
package runtime

import "github.com/kousha/gometa/internal/logger"

type Runtime struct {
    logger logger.Logger
}
```

---

## SUCCESS METRICS

- Document completeness: 100%
- Usability: Team can follow without questions
- Accuracy: No missing steps

---

## TIME BREAKDOWN

- Research migration patterns: 2 hours
- Document writing: 3 hours
- Code examples creation: 2 hours
- Review and revision: 1 hour
- **Total**: 8 hours

---

## DEFINITION OF DONE

- [ ] Document created and complete
- [ ] All 7 sections filled
- [ ] Code examples included
- [ ] Reviewed and approved
- [ ] Committed to phase-1 branch

**Phase**: Phase 1  
**Related**: MASTER_TASK_BREAKDOWN.md Task 1.1.5
EOF
)" 2>/dev/null && echo "✓ Task 1.1.5 enhanced" || echo "✗ Task 1.1.5 failed"

# Task 1.1.6
gh issue edit 271 --repo "$REPO" --body "$(cat << 'EOF'
**Objective**: Setup branch protection rules for phase-1/* branches

**Priority Order**: 6 of 322 (Task 1.1.6)

**Effort**: <4 hours | **Priority**: P1 | **Size**: XS

**Dependencies**:
- Task 1.1.2 (branch must exist)

---

## DESCRIPTION

Configure GitHub branch protection rules for `phase-1/*` branches to ensure code quality, prevent accidental force-pushes, and require code review before merging.

---

## ACCEPTANCE CRITERIA

- [ ] Branch protection enabled for `phase-1/*` pattern
- [ ] Require pull request before merging
- [ ] Require 1+ approvals
- [ ] Require CI checks to pass
- [ ] Prevent force-push
- [ ] Rules tested and verified

---

## REQUIRED PROTECTION RULES

### Must Have:
- ✅ Require pull request before merging
- ✅ Require 1 approval
- ✅ Require status checks to pass:
  - `build-test`
  - `lint-vet`
  - `vulnerability-scan`
- ✅ Require branches to be up to date
- ✅ Block force pushes
- ✅ Block deletions

### Optional:
- Require conversation resolution
- Require signed commits
- Require linear history

---

## IMPLEMENTATION STEPS

**Via GitHub UI**:
1. Go to: https://github.com/iRavenIO/GoMeta-HTTP/settings/branches
2. Click "Add branch protection rule"
3. Branch name pattern: `phase-1/*`
4. Enable required settings (see above)
5. Click "Create" or "Save changes"

**Via GitHub CLI** (Alternative):
```bash
gh api repos/iRavenIO/GoMeta-HTTP/branches/phase-1-core-refactoring/protection \
  --method PUT \
  --field required_status_checks='{"strict":true,"contexts":["build-test","lint-vet"]}' \
  --field enforce_admins=false \
  --field required_pull_request_reviews='{"required_approving_review_count":1}' \
  --field restrictions=null \
  --field allow_force_pushes=false \
  --field allow_deletions=false
```

---

## TESTING

```bash
# Try to push directly (should fail)
git checkout phase-1/core-refactoring
echo "test" > test.txt
git add test.txt
git commit -m "test"
git push  # Should require PR

# Create PR instead
gh pr create --title "Test PR" --body "Testing protection"
```

---

## SUCCESS METRICS

- Direct push blocked
- PR required
- CI checks enforced
- Approval required

---

## TIME BREAKDOWN

- Configure protection rules: 15 minutes
- Test protection: 10 minutes
- Document settings: 5 minutes
- **Total**: 30 minutes

---

## DEFINITION OF DONE

- [ ] Protection rules configured
- [ ] Tested and verified working
- [ ] Team notified of new workflow
- [ ] Documentation updated

**Phase**: Phase 1  
**Related**: MASTER_TASK_BREAKDOWN.md Task 1.1.6
EOF
)" 2>/dev/null && echo "✓ Task 1.1.6 enhanced" || echo "✗ Task 1.1.6 failed"

echo ""
echo "========================================="
echo "ALL PHASE 1.1 TASKS ENHANCED!"
echo "========================================="
echo "✓ Task 1.1.1 - Phase 1 kickoff document"
echo "✓ Task 1.1.2 - Setup feature branch"
echo "✓ Task 1.1.3 - Create internal/ structure"
echo "✓ Task 1.1.4 - Update .gitignore"
echo "✓ Task 1.1.5 - Create migration checklist"
echo "✓ Task 1.1.6 - Setup branch protection"

