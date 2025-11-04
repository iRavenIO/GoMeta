---
title: "Branch Protection Configuration Guide"
type: "Guide"
description: "Step-by-step instructions for configuring branch protection rules in GoMeta repositories to ensure code quality and prevent unauthorized changes"
status: "published"
phase: "1"
priority: "P1"
created: "2025-10-30"
updated: "2025-11-04"
tags:
  - "branch-protection"
  - "github"
  - "security"
  - "code-review"
  - "ci-cd"
audience:
  - "developers"
  - "contributors"
  - "maintainers"
complexity: "intermediate"
related_documents:
  - "../TECHNICAL/INDEX.md"
  - "../../.github/CODEOWNERS"
---

# Branch Protection Configuration Guide

This document provides step-by-step instructions for configuring branch protection rules in both GoMeta repositories to ensure code quality and prevent unauthorized changes.

## Overview

Branch protection rules enforce code review requirements, status check requirements, and other policies before code can be merged into protected branches.

## Repositories Covered

1. **GoMeta** - Documentation and project management repository (master branch)
2. **GoMeta-HTTP** - Go codebase repository (main branch)

---

## GoMeta Repository (master branch)

### Required Configuration

Navigate to: `https://github.com/iRavenIO/GoMeta/settings/branch_protection_rules`

#### 1. General Settings

- ✅ **Require a pull request before merging**
- Required approving reviews: **1**
- ✅ Dismiss stale pull request approvals when new commits are pushed
- ✅ Require review from Code Owners (requires CODEOWNERS file)

- ✅ **Require status checks to pass before merging**
- ✅ Require branches to be up to date before merging

- ✅ **Require conversation resolution before merging**

- ✅ **Require linear history**
- No merge commits allowed (squash or rebase only)

- ✅ **Do not allow bypassing the above settings**
- Unchecked for repository owners (allow admin bypass)

- ❌ **Allow force pushes**
- Force pushes are disabled

- ❌ **Allow deletions**
- Branch deletions are disabled

#### 2. Required Status Checks

Add the following status checks as required:

```
✅ Validate YAML Files
✅ Validate JSON Files
✅ Check Markdown Links
✅ Lint Markdown
✅ Check Spelling
```

**Workflow Files:**
- `.github/workflows/config-validator.yml` (YAML and JSON validation)
- `.github/workflows/docs-quality.yml` (Markdown checks)

---

## GoMeta-HTTP Repository (main branch)

### Required Configuration

Navigate to: `https://github.com/iRavenIO/GoMeta-HTTP/settings/branch_protection_rules`

#### 1. General Settings

- ✅ **Require a pull request before merging**
- Required approving reviews: **1**
- ✅ Dismiss stale pull request approvals when new commits are pushed
- ✅ Require review from Code Owners (requires CODEOWNERS file)

- ✅ **Require status checks to pass before merging**
- ✅ Require branches to be up to date before merging

- ✅ **Require conversation resolution before merging**

- ✅ **Require linear history**
- No merge commits allowed (squash or rebase only)

- ✅ **Do not allow bypassing the above settings**
- Unchecked for repository owners (allow admin bypass)

- ❌ **Allow force pushes**
- Force pushes are disabled

- ❌ **Allow deletions**
- Branch deletions are disabled

#### 2. Required Status Checks

Add the following status checks as required:

```
✅ Build & Test
✅ Lint & Vet
✅ Vulnerability Scan
✅ Check Dockerfile Exists
```

**Workflow Files:**
- `.github/workflows/go-ci.yml` (Build, test, lint, vulnerability scan)
- `.github/workflows/docker-build.yml` (Dockerfile check)

---

## CODEOWNERS Configuration

Both repositories now have `.github/CODEOWNERS` files that specify code ownership.

### GoMeta CODEOWNERS

**Owner:** @koushamad

**Scope:** All files require review from @koushamad, including:
- All markdown files
- Task definitions
- AI management files
- GitHub workflows
- Configuration files
- Reports

### GoMeta-HTTP CODEOWNERS

**Owner:** @koushamad

**Scope:** All files require review from @koushamad, including:
- All Go source code
- Core packages
- Error handling
- Modules and plugins
- Tests
- Documentation
- GitHub workflows
- Configuration files

---

## Step-by-Step Setup Instructions

### For GoMeta Repository

1. Go to https://github.com/iRavenIO/GoMeta/settings/branches

2. Click "Add branch protection rule"

3. Branch name pattern: `master`

4. Enable settings:
- ✅ Require a pull request before merging
- Required approvals: 1
- ✅ Dismiss stale reviews
- ✅ Require review from Code Owners

- ✅ Require status checks to pass
- ✅ Require branches to be up to date
- Search and add:
- "Validate YAML Files"
- "Validate JSON Files"
- "Check Markdown Links"
- "Lint Markdown"
- "Check Spelling"

- ✅ Require conversation resolution
- ✅ Require linear history
- ❌ Allow force pushes
- ❌ Allow deletions

5. Click "Create" or "Save changes"

### For GoMeta-HTTP Repository

1. Go to https://github.com/iRavenIO/GoMeta-HTTP/settings/branches

2. Click "Add branch protection rule" or edit existing rule

3. Branch name pattern: `main`

4. Enable settings:
- ✅ Require a pull request before merging
- Required approvals: 1
- ✅ Dismiss stale reviews
- ✅ Require review from Code Owners

- ✅ Require status checks to pass
- ✅ Require branches to be up to date
- Search and add:
- "Build & Test"
- "Lint & Vet"
- "Vulnerability Scan"
- "Check Dockerfile Exists"

- ✅ Require conversation resolution
- ✅ Require linear history
- ❌ Allow force pushes
- ❌ Allow deletions

5. Click "Create" or "Save changes"

---

## Verification

After configuring branch protection, verify the rules are active:

### Verify GoMeta Protection

```bash
gh api repos/iRavenIO/GoMeta/branches/master/protection \
--jq '{
required_status_checks: .required_status_checks.checks,
require_code_owner_reviews: .required_pull_request_reviews.require_code_owner_reviews,
linear_history: .required_linear_history.enabled
}'
```

### Verify GoMeta-HTTP Protection

```bash
gh api repos/iRavenIO/GoMeta-HTTP/branches/main/protection \
--jq '{
required_status_checks: .required_status_checks.checks,
require_code_owner_reviews: .required_pull_request_reviews.require_code_owner_reviews,
linear_history: .required_linear_history.enabled
}'
```

---

## Testing the Protection

### Test GoMeta Protection

1. Create a test branch:
```bash
cd /Users/kousha/Sites/Local/GoMeta
git checkout -b test/branch-protection
echo "# Test" > test.md
git add test.md
git commit -m "test: verify branch protection"
git push -u origin test/branch-protection
```

2. Create a PR:
```bash
gh pr create --title "Test: Branch Protection" --body "Testing branch protection rules"
```

3. Verify:
- PR cannot be merged without passing status checks
- PR requires review from @koushamad
- PR shows all required checks in pending/running/passed state

4. Clean up:
```bash
gh pr close --delete-branch
git checkout master
```

### Test GoMeta-HTTP Protection

1. Create a test branch:
```bash
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
git checkout -b test/branch-protection
echo "// Test" > test.go
git add test.go
git commit -m "test: verify branch protection"
git push -u origin test/branch-protection
```

2. Create a PR:
```bash
gh pr create --title "Test: Branch Protection" --body "Testing branch protection rules"
```

3. Verify:
- PR cannot be merged without passing all 4 status checks
- PR requires review from @koushamad
- All CI/CD workflows run automatically

4. Clean up:
```bash
gh pr close --delete-branch
git checkout main
```

---

## Troubleshooting

### Status Checks Not Appearing

**Problem:** Required status checks don't appear in the dropdown when configuring branch protection.

**Solution:**
1. Ensure the workflow files exist in `.github/workflows/`
2. Ensure at least one PR has run the workflows
3. The check names must match exactly (case-sensitive)
4. Wait a few minutes after the first workflow run

### CODEOWNERS Not Working

**Problem:** PR doesn't request review from code owners.

**Solution:**
1. Verify `.github/CODEOWNERS` file exists
2. Verify the username format is correct (`@koushamad`)
3. Verify "Require review from Code Owners" is enabled in branch protection
4. Ensure the file paths in CODEOWNERS match the changed files

### Can't Merge Despite Passing Checks

**Problem:** Merge button is disabled even though all checks pass.

**Solution:**
1. Verify branch is up to date with base branch
2. Verify all conversations are resolved
3. Verify required approval count is met
4. Check if admin approval is required

---

## Benefits

✅ **Code Quality:** All changes reviewed before merging
✅ **Automated Testing:** CI/CD runs on every PR
✅ **Security:** Prevents unauthorized direct pushes
✅ **History:** Linear history maintains clean git log
✅ **Documentation:** Ensures markdown quality
✅ **Standards:** Enforces linting and formatting

---

## Related Files

- [.github/CODEOWNERS](../.github/CODEOWNERS) - Code ownership definitions
- [.github/workflows/](../.github/workflows/) - CI/CD workflow definitions
- [.github/copilot-instructions.md](../.github/copilot-instructions.md) - Copilot guidance

---

**Last Updated:** 2025-10-30  
**Maintained By:** @koushamad  
**Status:** Active
