---
title: BRANCH PROTECTION CHECKLIST
type: technical-reference
description: Comprehensive documentation for branch_protection_checklist
audience:
- developers
- architects
- ai-systems
tags:
- branch_protection_checklist
- bash
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - GoMeta-HTTP Repository Configuration
  - GoMeta Repository Configuration
  - Testing After Configuration
  - 'Optional: GPG Signing Setup'
  - Current Status Checks (GoMeta-HTTP)
  - Important Notes
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for branch_protection_checklist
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
  - GoMeta-HTTP Repository Configuration
  - GoMeta Repository Configuration
  - Testing After Configuration
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GitHub Branch Protection Quick Reference Checklist

**Date:** October 30, 2025
**For:** GoMeta & GoMeta-HTTP Repositories

---

## GoMeta-HTTP Repository Configuration

### URL

<https://github.com/iRavenIO/GoMeta-HTTP/settings/branches>

### Branch Name Pattern

`main`

### Settings to Enable

#### Protect matching branches

- [ ] **Require a pull request before merging**
  - [ ] Require approvals: `1`
  - [ ] Dismiss stale pull request approvals when new commits are pushed
  - [ ] Require review from Code Owners (if CODEOWNERS exists)

- [ ] **Require status checks to pass before merging**
  - [ ] Require branches to be up to date before merging
  - [ ] **Status checks** (select these 4):
    - [ ] `build-test` (Build & Test)
    - [ ] `lint-vet` (Lint & Vet)
    - [ ] `vulnerability-scan` (Vulnerability Scan)
    - [ ] `check-dockerfile` (Check Dockerfile)

- [ ] **Require conversation resolution before merging**

- [ ] **Require signed commits** ⚠️ (Optional - only if GPG signing is set up)

- [ ] **Require linear history**

- [ ] **Include administrators**

- [ ] **Restrict who can push to matching branches** ❌ (Leave unchecked)

- [ ] **Allow force pushes** ❌ (MUST BE UNCHECKED)

- [ ] **Allow deletions** ❌ (MUST BE UNCHECKED)

### Additional Settings

- [ ] Navigate to Settings → Code security and analysis
  - [ ] Enable Dependency graph
  - [ ] Enable Dependabot alerts
  - [ ] Enable Dependabot security updates
  - [ ] Enable Secret scanning
  - [ ] Enable Push protection

- [ ] Navigate to Settings → General → Pull Requests
  - [ ] Allow squash merging ✅
  - [ ] Allow rebase merging ✅
  - [ ] Allow merge commits ❌
  - [ ] Automatically delete head branches ✅
  - [ ] Allow auto-merge ✅

---

## GoMeta Repository Configuration

### URL

<https://github.com/iRavenIO/GoMeta/settings/branches>

### Branch Name Pattern

`master`

### Settings to Enable

#### Protect matching branches

- [ ] **Require a pull request before merging**
  - [ ] Require approvals: `1`
  - [ ] Dismiss stale pull request approvals when new commits are pushed
  - [ ] Require review from Code Owners (if CODEOWNERS exists)

- [ ] **Require status checks to pass before merging**
  - [ ] Require branches to be up to date before merging
  - [ ] **Status checks**: ⚠️ No CI/CD yet (consider adding markdown linting)

- [ ] **Require conversation resolution before merging**

- [ ] **Require signed commits** ⚠️ (Optional - only if GPG signing is set up)

- [ ] **Require linear history**

- [ ] **Include administrators**

- [ ] **Restrict who can push to matching branches** ❌ (Leave unchecked)

- [ ] **Allow force pushes** ❌ (MUST BE UNCHECKED)

- [ ] **Allow deletions** ❌ (MUST BE UNCHECKED)

### Additional Settings

- [ ] Navigate to Settings → Code security and analysis
  - [ ] Enable Dependency graph
  - [ ] Enable Dependabot alerts
  - [ ] Enable Secret scanning
  - [ ] Enable Push protection

- [ ] Navigate to Settings → General → Pull Requests
  - [ ] Allow squash merging ✅
  - [ ] Allow rebase merging ✅
  - [ ] Allow merge commits ❌
  - [ ] Automatically delete head branches ✅
  - [ ] Allow auto-merge ✅

---

## Testing After Configuration

### Test 1: Block Direct Push

```bash
git checkout main  # or master for GoMeta
echo "test" >> test.txt
git add test.txt
git commit -m "test: Direct push"
git push origin main
```text

**Expected:** ❌ Push rejected with protection error

### Test 2: Successful PR Flow

```bash
git checkout -b test/branch-protection
echo "# Test" >> TEST.md
git add TEST.md
git commit -m "docs: Test branch protection"
git push origin test/branch-protection
```text

**Then:**

1. Create PR on GitHub
2. Wait for all status checks to pass ✅
3. Request review
4. After approval, merge PR
5. Verify feature branch is auto-deleted

### Test 3: Failed Status Checks

```bash
git checkout -b test/failing-checks
# Introduce a syntax error or failing test
git add .
git commit -m "test: Failing checks"
git push origin test/failing-checks
```text

**Then:**

1. Create PR on GitHub
2. **Expected:** ❌ Status checks fail, PR cannot be merged

---

## Optional: GPG Signing Setup

### Quick Setup Commands

```bash
# Generate key
gpg --full-generate-key

# List keys
gpg --list-secret-keys --keyid-format=long

# Export public key
gpg --armor --export YOUR_KEY_ID

# Configure Git
git config --global user.signingkey YOUR_KEY_ID
git config --global commit.gpgsign true
```text

### Add to GitHub

1. Copy the GPG public key output
2. Go to: GitHub → Settings → SSH and GPG keys → New GPG key
3. Paste and save

---

## Current Status Checks (GoMeta-HTTP)

These will appear after the first PR runs them:

1. ✅ **build-test** - Build & Test
   - Verifies go.mod integrity
   - Builds all packages
   - Runs tests with race detection
   - Generates coverage report (80%+ target)

2. ✅ **lint-vet** - Lint & Vet
   - Runs go vet
   - Runs golangci-lint

3. ✅ **vulnerability-scan** - Vulnerability Scan
   - Runs govulncheck

4. ✅ **check-dockerfile** - Check Dockerfile
   - Validates Dockerfile exists

---

## Important Notes

⚠️ **Status checks won't appear in the dropdown until they've run at least once.** Create a test PR to trigger workflows, then the checks will appear in branch protection settings.

⚠️ **GPG signing is optional but recommended.** Only enable "Require signed commits" if all team members have GPG configured.

⚠️ **Linear history** prevents merge commits. Use "Squash and merge" or "Rebase and merge" strategies.

⚠️ **Include administrators** means even admins must follow the rules. This is best practice.

---

## Completion

Configuration is complete when:

- [ ] All checkboxes above are checked
- [ ] Test PR successfully created and merged
- [ ] Direct push to main/master is blocked
- [ ] Status checks prevent merging when failing
- [ ] Team members are aware of new workflow

---

**See GITHUB_BRANCH_PROTECTION_GUIDE.md for detailed explanations and troubleshooting.**
