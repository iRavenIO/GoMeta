---
title: GITHUB BRANCH PROTECTION GUIDE
type: technical-reference
description: Comprehensive documentation for github_branch_protection_guide
audience:
- developers
- architects
- ai-systems
tags:
- github_branch_protection_guide
- bash
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - GoMeta Project - Repository Security & Best Practices
  - Overview
  - 'Part 1: Available Status Checks'
  - 'Part 2: Branch Protection Configuration'
  - 'Part 3: Additional Repository Settings'
  - 'Part 4: GPG Commit Signing Setup'
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for github_branch_protection_guide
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
  - GoMeta Project - Repository Security & Best Practices
  - Overview
  - 'Part 1: Available Status Checks'
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GitHub Branch Protection Configuration Guide

## GoMeta Project - Repository Security & Best Practices

**Date:** October 30, 2025
**Repositories:**

- GoMeta-HTTP (github.com:iRavenIO/GoMeta-HTTP.git)
- GoMeta (github.com:iRavenIO/GoMeta.git)

---

## Overview

This guide provides step-by-step instructions for configuring GitHub branch protection rules and required status checks to ensure code quality, security, and a smooth development workflow for the GoMeta project.

---

## Part 1: Available Status Checks

### GoMeta-HTTP Repository Status Checks

Our CI/CD pipeline (`.github/workflows/`) provides the following automated checks:

#### From `go-ci.yml`

1. **Build & Test** (`build-test`)
   - Verifies go.mod integrity
   - Builds all packages
   - Runs tests with race detection
   - Generates coverage report (minimum 80% target)
   - Uploads coverage to Codecov

2. **Lint & Vet** (`lint-vet`)
   - Runs `go vet` for static analysis
   - Runs `golangci-lint` for comprehensive linting

3. **Vulnerability Scan** (`vulnerability-scan`)
   - Runs `govulncheck` for security vulnerabilities

#### From `docker-build.yml`

4. **Docker Build & Push** (`build-and-push`)
   - Validates Dockerfile exists
   - Builds Docker image
   - Pushes to Docker Hub (on main branch only)

5. **Trivy Scan** (`trivy-scan`)
   - Scans Docker image for critical/high vulnerabilities
   - Uploads results to GitHub Security

---

## Part 2: Branch Protection Configuration

### GoMeta-HTTP Repository (main branch)

#### Step-by-Step Instructions

1. **Navigate to Repository Settings**
   - Go to: <https://github.com/iRavenIO/GoMeta-HTTP>
   - Click "Settings" tab
   - Click "Branches" in the left sidebar

2. **Add Branch Protection Rule**
   - Click "Add rule" or "Add branch protection rule"
   - Branch name pattern: `main`

3. **Configure Protection Settings**

   ✅ **Require a pull request before merging**
   - Check this option
   - Required approvals: `1` (can increase to 2 for stricter review)
   - ✅ Dismiss stale pull request approvals when new commits are pushed
   - ✅ Require review from Code Owners (if CODEOWNERS file exists)

   ✅ **Require status checks to pass before merging**
   - Check this option
   - ✅ Require branches to be up to date before merging
   - **Select the following status checks:**
     - `build-test` (Build & Test)
     - `lint-vet` (Lint & Vet)
     - `vulnerability-scan` (Vulnerability Scan)
     - `check-dockerfile` (Check Dockerfile Exists)

   **Note:** Docker build jobs are conditional and don't block PRs

   ✅ **Require conversation resolution before merging**
   - Check this option to ensure all PR comments are resolved

   ✅ **Require signed commits**
   - Check this option to enforce GPG signatures
   - **Important:** All team members must set up GPG signing locally

   ✅ **Require linear history**
   - Check this option to prevent merge commits
   - Enforces rebase or squash merge strategies

   ✅ **Include administrators**
   - Check this option to apply rules to repository admins too

   ✅ **Restrict who can push to matching branches**
   - Leave unchecked initially (all collaborators can create PRs)
   - Can restrict later if needed

   ✅ **Allow force pushes**
   - **UNCHECK** this option to prevent force pushes
   - Force pushes to main should never be allowed

   ✅ **Allow deletions**
   - **UNCHECK** this option to prevent branch deletion
   - Main branch should never be deleted

4. **Save Changes**
   - Click "Create" or "Save changes"

---

### GoMeta Repository (master branch)

#### Step-by-Step Instructions

1. **Navigate to Repository Settings**
   - Go to: <https://github.com/iRavenIO/GoMeta>
   - Click "Settings" tab
   - Click "Branches" in the left sidebar

2. **Add Branch Protection Rule**
   - Click "Add rule" or "Add branch protection rule"
   - Branch name pattern: `master`

3. **Configure Protection Settings**

   ✅ **Require a pull request before merging**
   - Check this option
   - Required approvals: `1`
   - ✅ Dismiss stale pull request approvals when new commits are pushed
   - ✅ Require review from Code Owners (if CODEOWNERS file exists)

   ✅ **Require status checks to pass before merging**
   - Check this option
   - ✅ Require branches to be up to date before merging
   - **Note:** GoMeta is a documentation repository with no CI/CD workflows yet
   - **Action:** Consider adding basic CI checks (markdown linting, link validation)

   ✅ **Require conversation resolution before merging**
   - Check this option

   ✅ **Require signed commits**
   - Check this option (if team has GPG signing set up)

   ✅ **Require linear history**
   - Check this option

   ✅ **Include administrators**
   - Check this option

   ✅ **Allow force pushes**
   - **UNCHECK** this option

   ✅ **Allow deletions**
   - **UNCHECK** this option

4. **Save Changes**
   - Click "Create" or "Save changes"

---

## Part 3: Additional Repository Settings

### 3.1 Enable Security Features

1. **Navigate to Security Settings**
   - Repository → Settings → Code security and analysis

2. **Enable the following:**
   - ✅ Dependency graph
   - ✅ Dependabot alerts
   - ✅ Dependabot security updates
   - ✅ Secret scanning
   - ✅ Push protection (prevents secrets from being pushed)

### 3.2 Configure Pull Request Settings

1. **Navigate to General Settings**
   - Repository → Settings → General

2. **Pull Requests section:**
   - ✅ Allow squash merging (recommended for clean history)
   - ✅ Allow rebase merging (maintains linear history)
   - ❌ Allow merge commits (disable to enforce linear history)
   - ✅ Automatically delete head branches (cleanup after merge)
   - ✅ Allow auto-merge (enables PR auto-merge when checks pass)

### 3.3 Code Owners (Optional but Recommended)

1. **Create CODEOWNERS file**
   - Location: `GoMeta-HTTP/.github/CODEOWNERS`
   - Example content:

```text
   # Global owners
   *       @kousha @iRavenIO

   # Core system
   /core/  @kousha

   # Workflows
   /.github/workflows/  @kousha

   # Documentation
   *.md    @kousha
```text

2. **Create for GoMeta too**
   - Location: `GoMeta/.github/CODEOWNERS`
   - Example:

```text
   # Documentation owners
   *       @kousha @iRavenIO

   # Project documentation
   /*.md   @kousha
```text

---

## Part 4: GPG Commit Signing Setup

### For Team Members

1. **Generate GPG Key**

   ```bash
   gpg --full-generate-key
   # Choose: RSA and RSA, 4096 bits, no expiration
   # Enter your GitHub email address
```text

2. **List GPG Keys**

   ```bash
   gpg --list-secret-keys --keyid-format=long
   # Copy the key ID (after sec rsa4096/)
```text

3. **Export Public Key**

   ```bash
   gpg --armor --export YOUR_KEY_ID
   # Copy the entire output including BEGIN/END lines
```text

4. **Add to GitHub**
   - Go to: GitHub → Settings → SSH and GPG keys → New GPG key
   - Paste the public key
   - Save

5. **Configure Git**

   ```bash
   git config --global user.signingkey YOUR_KEY_ID
   git config --global commit.gpgsign true
   git config --global tag.gpgsign true
```text

6. **Test Signing**

   ```bash
   echo "test" | gpg --clearsign
   # Should work without errors
```text

---

## Part 5: Verification Checklist

### GoMeta-HTTP Repository

- [ ] Navigate to Settings → Branches
- [ ] Verify `main` branch has protection rule
- [ ] Check "Require pull request reviews" is enabled (1+ approvals)
- [ ] Check "Dismiss stale reviews" is enabled
- [ ] Check "Require status checks" is enabled
- [ ] Verify these status checks are selected:
  - [ ] `build-test`
  - [ ] `lint-vet`
  - [ ] `vulnerability-scan`
  - [ ] `check-dockerfile`
- [ ] Check "Require branches to be up to date" is enabled
- [ ] Check "Require conversation resolution" is enabled
- [ ] Check "Require signed commits" is enabled (if GPG configured)
- [ ] Check "Require linear history" is enabled
- [ ] Check "Include administrators" is enabled
- [ ] Verify "Allow force pushes" is DISABLED
- [ ] Verify "Allow deletions" is DISABLED
- [ ] Security features enabled (Dependabot, Secret scanning)
- [ ] Pull request settings configured (squash/rebase, auto-delete)
- [ ] CODEOWNERS file created (optional)

### GoMeta Repository

- [ ] Navigate to Settings → Branches
- [ ] Verify `master` branch has protection rule
- [ ] Check "Require pull request reviews" is enabled (1+ approvals)
- [ ] Check "Dismiss stale reviews" is enabled
- [ ] Check "Require status checks" is enabled (when CI added)
- [ ] Check "Require branches to be up to date" is enabled
- [ ] Check "Require conversation resolution" is enabled
- [ ] Check "Require signed commits" is enabled (if GPG configured)
- [ ] Check "Require linear history" is enabled
- [ ] Check "Include administrators" is enabled
- [ ] Verify "Allow force pushes" is DISABLED
- [ ] Verify "Allow deletions" is DISABLED
- [ ] Security features enabled
- [ ] Pull request settings configured
- [ ] CODEOWNERS file created (optional)

---

## Part 6: Testing the Configuration

### Test Scenario 1: Blocked Direct Push

1. Try to push directly to main/master:

   ```bash
   git checkout main  # or master
   echo "test" >> test.txt
   git add test.txt
   git commit -m "test: Direct push"
   git push origin main
```text

2. **Expected Result:** ❌ Push should be rejected

```text
   remote: error: GH006: Protected branch update failed for refs/heads/main.
```text

### Test Scenario 2: Failed Status Checks

1. Create a feature branch with failing tests:

   ```bash
   git checkout -b test/failing-checks
   # Introduce a failing test or linting error
   git add .
   git commit -m "test: Failing checks"
   git push origin test/failing-checks
```text

2. Create a PR on GitHub

3. **Expected Result:** ❌ PR should show failing checks and be unmergeable

### Test Scenario 3: Successful PR Workflow

1. Create a feature branch:

   ```bash
   git checkout -b feature/test-protection
   # Make valid changes
   git add .
   git commit -m "feat: Test branch protection"
   git push origin feature/test-protection
```text

2. Create a PR on GitHub

3. Wait for all checks to pass (green checkmarks)

4. Request review from a team member

5. After approval, merge the PR

6. **Expected Result:** ✅ PR merges successfully, feature branch deleted

### Test Scenario 4: Stale Review Dismissal

1. Create a PR with changes

2. Get approval from a reviewer

3. Push new commits to the PR branch

4. **Expected Result:** ✅ Previous approval should be dismissed, requiring new review

---

## Part 7: Maintenance and Updates

### Weekly Tasks

- [ ] Review Dependabot alerts
- [ ] Check for failed CI/CD runs
- [ ] Verify coverage reports (maintain 80%+)

### Monthly Tasks

- [ ] Review branch protection rules effectiveness
- [ ] Update required status checks if workflows change
- [ ] Review and update CODEOWNERS if needed
- [ ] Check for unused branches and clean up

### Quarterly Tasks

- [ ] Audit security settings
- [ ] Review and update GPG keys
- [ ] Assess if stricter rules are needed (e.g., 2+ approvals)

---

## Part 8: Troubleshooting

### Issue: Status Checks Not Appearing

**Cause:** Workflow hasn't run on a PR yet

**Solution:**

1. Create a test PR to trigger workflows
2. Once workflows run, checks will appear in branch protection settings
3. Select the checks and save the rule

### Issue: GPG Signing Failing

**Cause:** GPG key not properly configured

**Solution:**

```bash
# Check GPG configuration
git config --global user.signingkey
git config --global commit.gpgsign

# Test GPG
echo "test" | gpg --clearsign

# Restart GPG agent
gpgconf --kill gpg-agent
```text

### Issue: "Branch is out of date" Error

**Cause:** "Require branches to be up to date" is enabled

**Solution:**

1. Update your branch:

   ```bash
   git checkout your-branch
   git pull origin main --rebase
   git push origin your-branch --force-with-lease
```text

2. Or use GitHub's "Update branch" button on the PR

### Issue: Force Push Needed (Emergency)

**Cause:** Critical issue requires force push to protected branch

**Solution:**

1. Temporarily disable branch protection (Settings → Branches)
2. Perform the force push
3. **IMMEDIATELY** re-enable branch protection
4. Document the incident
5. Consider: Was there a better solution?

---

## Part 9: References

### Official Documentation

- [GitHub Branch Protection Rules](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches)
- [Required Status Checks](https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/collaborating-on-repositories-with-code-quality-features/about-status-checks)
- [GitHub Actions](https://docs.github.com/en/actions)
- [GPG Commit Signing](https://docs.github.com/en/authentication/managing-commit-signature-verification/about-commit-signature-verification)
- [CODEOWNERS](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners)

### GoMeta Project Documentation

- `HANDOVER_DOCUMENT.md` - Project overview and status
- `DUAL_REPO_GIT_WORKFLOW.md` - Git workflow documentation
- `.github/workflows/go-ci.yml` - CI/CD pipeline definition
- `.github/workflows/docker-build.yml` - Docker build pipeline

---

## Part 10: Summary Configuration Table

| Setting | GoMeta-HTTP (main) | GoMeta (master) | Purpose |
|---------|-------------------|-----------------|---------|
| **Require PR reviews** | ✅ 1+ approvals | ✅ 1+ approvals | Code quality gate |
| **Dismiss stale reviews** | ✅ Enabled | ✅ Enabled | Ensure reviews are current |
| **Require status checks** | ✅ 4 checks | ⚠️ When CI added | Automated quality gate |
| **Require up-to-date branch** | ✅ Enabled | ✅ Enabled | Prevent merge conflicts |
| **Require signed commits** | ⚠️ Optional | ⚠️ Optional | Security (if GPG set up) |
| **Require linear history** | ✅ Enabled | ✅ Enabled | Clean git history |
| **Include administrators** | ✅ Enabled | ✅ Enabled | No exceptions |
| **Prevent force pushes** | ✅ Enabled | ✅ Enabled | History protection |
| **Prevent deletions** | ✅ Enabled | ✅ Enabled | Branch protection |
| **Conversation resolution** | ✅ Enabled | ✅ Enabled | Address all feedback |

---

## Completion Checklist

### Configuration Complete When

- [x] Documentation read and understood
- [ ] GoMeta-HTTP branch protection configured
- [ ] GoMeta branch protection configured
- [ ] Security features enabled on both repos
- [ ] Pull request settings configured
- [ ] GPG signing set up (optional but recommended)
- [ ] CODEOWNERS file created (optional)
- [ ] Configuration tested with test PRs
- [ ] Team members trained on new workflow
- [ ] Emergency procedures documented
- [ ] Maintenance schedule established

---

**Document Status:** ✅ READY FOR IMPLEMENTATION
**Created:** October 30, 2025
**Next Review:** After configuration is complete

---

**Note:** This configuration ensures that all code changes go through proper review and automated quality checks before being merged to protected branches. This protects the project from accidental or malicious changes and maintains code quality standards.
