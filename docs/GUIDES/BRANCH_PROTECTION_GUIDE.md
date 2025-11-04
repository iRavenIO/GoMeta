---
title: "Branch Protection Guide"
type: "Guide"
description: "Guide for Branch Protection Guide"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "guide"
audience:
  - "developers"
  - "contributors"
complexity: "intermediate"
---

     STDIN
   1 ---
   2 type: documentation
   3 purpose: Guide for configuring branch protection rules in GoMeta repositories
   4 status: active
   5 relates_to: [.github/CODEOWNERS, .github/workflows/]
   6 keywords: [branch-protection, github, security, code-review, ci-cd]
   7 ai_context_priority: high
   8 last_updated: 2025-10-30
   9 ---
  10 
  11 # Branch Protection Configuration Guide
  12 
  13 This document provides step-by-step instructions for configuring branch protection rules in both GoMeta repositories to ensure code quality and prevent unauthorized changes.
  14 
  15 ## Overview
  16 
  17 Branch protection rules enforce code review requirements, status check requirements, and other policies before code can be merged into protected branches.
  18 
  19 ## Repositories Covered
  20 
  21 1. **GoMeta** - Documentation and project management repository (master branch)
  22 2. **GoMeta-HTTP** - Go codebase repository (main branch)
  23 
  24 ---
  25 
  26 ## GoMeta Repository (master branch)
  27 
  28 ### Required Configuration
  29 
  30 Navigate to: `https://github.com/iRavenIO/GoMeta/settings/branch_protection_rules`
  31 
  32 #### 1. General Settings
  33 
  34 - ✅ **Require a pull request before merging**
  35   - Required approving reviews: **1**
  36   - ✅ Dismiss stale pull request approvals when new commits are pushed
  37   - ✅ Require review from Code Owners (requires CODEOWNERS file)
  38   
  39 - ✅ **Require status checks to pass before merging**
  40   - ✅ Require branches to be up to date before merging
  41   
  42 - ✅ **Require conversation resolution before merging**
  43 
  44 - ✅ **Require linear history**
  45   - No merge commits allowed (squash or rebase only)
  46 
  47 - ✅ **Do not allow bypassing the above settings**
  48   - Unchecked for repository owners (allow admin bypass)
  49 
  50 - ❌ **Allow force pushes**
  51   - Force pushes are disabled
  52 
  53 - ❌ **Allow deletions**
  54   - Branch deletions are disabled
  55 
  56 #### 2. Required Status Checks
  57 
  58 Add the following status checks as required:
  59 
  60 ```
  61 ✅ Validate YAML Files
  62 ✅ Validate JSON Files
  63 ✅ Check Markdown Links
  64 ✅ Lint Markdown
  65 ✅ Check Spelling
  66 ```
  67 
  68 **Workflow Files:**
  69 - `.github/workflows/config-validator.yml` (YAML and JSON validation)
  70 - `.github/workflows/docs-quality.yml` (Markdown checks)
  71 
  72 ---
  73 
  74 ## GoMeta-HTTP Repository (main branch)
  75 
  76 ### Required Configuration
  77 
  78 Navigate to: `https://github.com/iRavenIO/GoMeta-HTTP/settings/branch_protection_rules`
  79 
  80 #### 1. General Settings
  81 
  82 - ✅ **Require a pull request before merging**
  83   - Required approving reviews: **1**
  84   - ✅ Dismiss stale pull request approvals when new commits are pushed
  85   - ✅ Require review from Code Owners (requires CODEOWNERS file)
  86   
  87 - ✅ **Require status checks to pass before merging**
  88   - ✅ Require branches to be up to date before merging
  89   
  90 - ✅ **Require conversation resolution before merging**
  91 
  92 - ✅ **Require linear history**
  93   - No merge commits allowed (squash or rebase only)
  94 
  95 - ✅ **Do not allow bypassing the above settings**
  96   - Unchecked for repository owners (allow admin bypass)
  97 
  98 - ❌ **Allow force pushes**
  99   - Force pushes are disabled
 100 
 101 - ❌ **Allow deletions**
 102   - Branch deletions are disabled
 103 
 104 #### 2. Required Status Checks
 105 
 106 Add the following status checks as required:
 107 
 108 ```
 109 ✅ Build & Test
 110 ✅ Lint & Vet
 111 ✅ Vulnerability Scan
 112 ✅ Check Dockerfile Exists
 113 ```
 114 
 115 **Workflow Files:**
 116 - `.github/workflows/go-ci.yml` (Build, test, lint, vulnerability scan)
 117 - `.github/workflows/docker-build.yml` (Dockerfile check)
 118 
 119 ---
 120 
 121 ## CODEOWNERS Configuration
 122 
 123 Both repositories now have `.github/CODEOWNERS` files that specify code ownership.
 124 
 125 ### GoMeta CODEOWNERS
 126 
 127 **Owner:** @koushamad
 128 
 129 **Scope:** All files require review from @koushamad, including:
 130 - All markdown files
 131 - Task definitions
 132 - AI management files
 133 - GitHub workflows
 134 - Configuration files
 135 - Reports
 136 
 137 ### GoMeta-HTTP CODEOWNERS
 138 
 139 **Owner:** @koushamad
 140 
 141 **Scope:** All files require review from @koushamad, including:
 142 - All Go source code
 143 - Core packages
 144 - Error handling
 145 - Modules and plugins
 146 - Tests
 147 - Documentation
 148 - GitHub workflows
 149 - Configuration files
 150 
 151 ---
 152 
 153 ## Step-by-Step Setup Instructions
 154 
 155 ### For GoMeta Repository
 156 
 157 1. Go to https://github.com/iRavenIO/GoMeta/settings/branches
 158 
 159 2. Click "Add branch protection rule"
 160 
 161 3. Branch name pattern: `master`
 162 
 163 4. Enable settings:
 164    - ✅ Require a pull request before merging
 165      - Required approvals: 1
 166      - ✅ Dismiss stale reviews
 167      - ✅ Require review from Code Owners
 168    
 169    - ✅ Require status checks to pass
 170      - ✅ Require branches to be up to date
 171      - Search and add:
 172        - "Validate YAML Files"
 173        - "Validate JSON Files"
 174        - "Check Markdown Links"
 175        - "Lint Markdown"
 176        - "Check Spelling"
 177    
 178    - ✅ Require conversation resolution
 179    - ✅ Require linear history
 180    - ❌ Allow force pushes
 181    - ❌ Allow deletions
 182 
 183 5. Click "Create" or "Save changes"
 184 
 185 ### For GoMeta-HTTP Repository
 186 
 187 1. Go to https://github.com/iRavenIO/GoMeta-HTTP/settings/branches
 188 
 189 2. Click "Add branch protection rule" or edit existing rule
 190 
 191 3. Branch name pattern: `main`
 192 
 193 4. Enable settings:
 194    - ✅ Require a pull request before merging
 195      - Required approvals: 1
 196      - ✅ Dismiss stale reviews
 197      - ✅ Require review from Code Owners
 198    
 199    - ✅ Require status checks to pass
 200      - ✅ Require branches to be up to date
 201      - Search and add:
 202        - "Build & Test"
 203        - "Lint & Vet"
 204        - "Vulnerability Scan"
 205        - "Check Dockerfile Exists"
 206    
 207    - ✅ Require conversation resolution
 208    - ✅ Require linear history
 209    - ❌ Allow force pushes
 210    - ❌ Allow deletions
 211 
 212 5. Click "Create" or "Save changes"
 213 
 214 ---
 215 
 216 ## Verification
 217 
 218 After configuring branch protection, verify the rules are active:
 219 
 220 ### Verify GoMeta Protection
 221 
 222 ```bash
 223 gh api repos/iRavenIO/GoMeta/branches/master/protection \
 224   --jq '{
 225     required_status_checks: .required_status_checks.checks,
 226     require_code_owner_reviews: .required_pull_request_reviews.require_code_owner_reviews,
 227     linear_history: .required_linear_history.enabled
 228   }'
 229 ```
 230 
 231 ### Verify GoMeta-HTTP Protection
 232 
 233 ```bash
 234 gh api repos/iRavenIO/GoMeta-HTTP/branches/main/protection \
 235   --jq '{
 236     required_status_checks: .required_status_checks.checks,
 237     require_code_owner_reviews: .required_pull_request_reviews.require_code_owner_reviews,
 238     linear_history: .required_linear_history.enabled
 239   }'
 240 ```
 241 
 242 ---
 243 
 244 ## Testing the Protection
 245 
 246 ### Test GoMeta Protection
 247 
 248 1. Create a test branch:
 249    ```bash
 250    cd /Users/kousha/Sites/Local/GoMeta
 251    git checkout -b test/branch-protection
 252    echo "# Test" > test.md
 253    git add test.md
 254    git commit -m "test: verify branch protection"
 255    git push -u origin test/branch-protection
 256    ```
 257 
 258 2. Create a PR:
 259    ```bash
 260    gh pr create --title "Test: Branch Protection" --body "Testing branch protection rules"
 261    ```
 262 
 263 3. Verify:
 264    - PR cannot be merged without passing status checks
 265    - PR requires review from @koushamad
 266    - PR shows all required checks in pending/running/passed state
 267 
 268 4. Clean up:
 269    ```bash
 270    gh pr close --delete-branch
 271    git checkout master
 272    ```
 273 
 274 ### Test GoMeta-HTTP Protection
 275 
 276 1. Create a test branch:
 277    ```bash
 278    cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
 279    git checkout -b test/branch-protection
 280    echo "// Test" > test.go
 281    git add test.go
 282    git commit -m "test: verify branch protection"
 283    git push -u origin test/branch-protection
 284    ```
 285 
 286 2. Create a PR:
 287    ```bash
 288    gh pr create --title "Test: Branch Protection" --body "Testing branch protection rules"
 289    ```
 290 
 291 3. Verify:
 292    - PR cannot be merged without passing all 4 status checks
 293    - PR requires review from @koushamad
 294    - All CI/CD workflows run automatically
 295 
 296 4. Clean up:
 297    ```bash
 298    gh pr close --delete-branch
 299    git checkout main
 300    ```
 301 
 302 ---
 303 
 304 ## Troubleshooting
 305 
 306 ### Status Checks Not Appearing
 307 
 308 **Problem:** Required status checks don't appear in the dropdown when configuring branch protection.
 309 
 310 **Solution:**
 311 1. Ensure the workflow files exist in `.github/workflows/`
 312 2. Ensure at least one PR has run the workflows
 313 3. The check names must match exactly (case-sensitive)
 314 4. Wait a few minutes after the first workflow run
 315 
 316 ### CODEOWNERS Not Working
 317 
 318 **Problem:** PR doesn't request review from code owners.
 319 
 320 **Solution:**
 321 1. Verify `.github/CODEOWNERS` file exists
 322 2. Verify the username format is correct (`@koushamad`)
 323 3. Verify "Require review from Code Owners" is enabled in branch protection
 324 4. Ensure the file paths in CODEOWNERS match the changed files
 325 
 326 ### Can't Merge Despite Passing Checks
 327 
 328 **Problem:** Merge button is disabled even though all checks pass.
 329 
 330 **Solution:**
 331 1. Verify branch is up to date with base branch
 332 2. Verify all conversations are resolved
 333 3. Verify required approval count is met
 334 4. Check if admin approval is required
 335 
 336 ---
 337 
 338 ## Benefits
 339 
 340 ✅ **Code Quality:** All changes reviewed before merging
 341 ✅ **Automated Testing:** CI/CD runs on every PR
 342 ✅ **Security:** Prevents unauthorized direct pushes
 343 ✅ **History:** Linear history maintains clean git log
 344 ✅ **Documentation:** Ensures markdown quality
 345 ✅ **Standards:** Enforces linting and formatting
 346 
 347 ---
 348 
 349 ## Related Files
 350 
 351 - [.github/CODEOWNERS](../.github/CODEOWNERS) - Code ownership definitions
 352 - [.github/workflows/](../.github/workflows/) - CI/CD workflow definitions
 353 - [.github/copilot-instructions.md](../.github/copilot-instructions.md) - Copilot guidance
 354 
 355 ---
 356 
 357 **Last Updated:** 2025-10-30  
 358 **Maintained By:** @koushamad  
 359 **Status:** Active
