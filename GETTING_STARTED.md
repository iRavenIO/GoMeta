---
title: GETTING STARTED
type: tutorial
description: Comprehensive documentation for getting_started
audience:
- beginners
- developers
tags:
- getting_started
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - Overview
  - Details
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for getting_started
language: go
complexity: intermediate
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: implementation-guide
  context_importance: 6
  key_concepts: []
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---







     STDIN
   1 # Getting Started with GoMeta Development
   2
   3 **Last Updated:** October 30, 2025  
   4 **Project Status:** Phase 1 - 70% Complete | 91.4% Test Coverage | Branch Protection Active
   5
   6 ---
   7
   8 ## Quick Reference for Developers
   9
  10 This guide helps you start contributing to GoMeta immediately using our professional development workflow
  11 with branch protection and automated CI/CD.
  11
  12 ## Prerequisites
  13
  14 - **Go**: 1.22 or higher
  15 - **Git**: For version control
  16 - **GitHub CLI**: `gh` command (for PR workflow)
  17 - **IDE**: GoLand, VS Code, or your preferred editor
  18 - **Tools**: goimports, golangci-lint (recommended)
  19
  20 ## Dual Repository Structure
  21
  22 GoMeta uses a dual repository setup:
  23
  24 **GoMeta** (Documentation & Tasks)
  25 - Location: `/Users/kousha/Sites/Local/GoMeta`
  26 - Branch: `master`
  27 - Purpose: Project documentation, tasks, reports
  28 - Repository: <https://github.com/iRavenIO/GoMeta>
  29
  30 **GoMeta-HTTP** (Implementation)
  31 - Location: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP`
  32 - Branch: `main`
  33 - Purpose: Go code, tests, CI/CD workflows
  34 - Repository: <https://github.com/iRavenIO/GoMeta-HTTP>
  35
  36 **IMPORTANT**: All Go commands should be run from the `GoMeta-HTTP/` directory.
  37
  38 ---
  39
  40 ## Initial Setup
  41
  42 ### 1. Clone the Repositories
  43
  44 ```bash
  45 # Clone documentation repository
  46 git clone https://github.com/iRavenIO/GoMeta.git
  47 cd GoMeta
  48
  49 # Clone implementation repository  
  50 git clone https://github.com/iRavenIO/GoMeta-HTTP.git
  51 cd GoMeta-HTTP
  52
  53 # Verify Go version
  54 go version  # Should show 1.22 or higher
  55
  56 # Download dependencies
  57 go mod tidy
  58```
  59
  60 ### 2. Install Development Tools
  61
  62 ```bash
  63 # Code formatting
  64 go install golang.org/x/tools/cmd/goimports@latest
  65
  66 # Linting (version used in CI)
  67 go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
  68
  69 # GitHub CLI (for PR workflow)
  70 brew install gh  # macOS
  71 # or download from https://cli.github.com/
  72```
  73
  74 ### 3. Verify Setup
  75
  76 ```bash
  77 # From GoMeta-HTTP directory
  78 cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
  79
  80 # Run all tests (should pass 250+ tests)
  81 go test ./...
  82
  83 # Run with race detection (required for PRs)
  84 go test -race ./...
  85
  86 # Check test coverage (should be 90%+)
  87 go test -coverprofile=coverage.out ./...
  88 go tool cover -html=coverage.out
  89
  90 # Run linter (should pass with no errors)
  91 golangci-lint run
  92
  93 # Build project
  94 go build -o bin/gometa .
  95 ./bin/gometa
  96```
  97
  98 ---
  99
 100 ## Current Project Status
 101
 102 **Phase 1: Core Foundation (70.0% Complete)**
 103
 104 ### ✅ Completed Features
 105 - **PO-007:** Circular Dependency Detection (10/10)
 106 - **PO-008:** Module Priority System (10/10)
 107 - **PO-011:** Pipeline Stage Management (10/10)
 108 - **PO-012:** Error Handling System (10/10)
 109 - **PO-013:** Error Recovery Strategies (10/10)
 110 - **PO-015:** Core Test Suite (10/10) - **91.4% Coverage**
 111
 112 ### 📊 Current Metrics
 113 - **Code:** 29,401 lines (implementation + tests + docs)
 114 - **Tests:** 250+ passing (100% success rate)
 115 - **Coverage:** 91.4% overall (93.0% core, 88.6% errors)
 116 - **Quality:** 10.0/10.0 code review scores
 117 - **Security:** Zero race conditions, zero vulnerabilities
 118
 119 ### 🏗️ Infrastructure
 120 - ✅ GitHub Actions CI/CD (4 automated workflows)
 121 - ✅ Branch Protection (main/master branches)
 122 - ✅ Security Features (Dependabot, Secret Scanning)
 123 - ✅ CODEOWNERS Enforcement (@koushamad)
 124
 125 ### 🎯 To 80% Completion
 126 Approximately 15 points remaining (1-2 tasks, ~3-5 days)
 127
 128 ---
 129
 130 ## Implemented Core Features ✅
 131
 132 The following core features are **complete and production-ready**:
 133
 134 ### 1. Enhanced Context System ✅
 135 **Files**: `core/context.go`, `core/transaction.go`, `core/eventbus.go`
 136
 137 **Implemented**:
 138 - Thread-safe data storage with mutex protection
 139 - Transaction support with Begin/Commit/Rollback
 140 - Event bus for pub/sub communication (`Publish`, `Subscribe`)
 141 - Structured logging with `log/slog` integration
 142
 143 ### 2. Advanced Registry with DAG ✅
 144 **Files**: `core/registry.go`, `core/dag.go`
 145
 146 **Implemented**:
 147 - DAG-based dependency resolution
 148 - Circular dependency detection
 149 - Priority-aware execution (P0 Critical → P3 Low)
 150 - Parallel execution groups
 151 - Module lifecycle management
 152
 153 ### 3. Configuration System ✅
 154 **Files**: `core/config.go`, `core/validators.go`
 155
 156 **Implemented**:
 157 - Viper integration (YAML/JSON/TOML support)
 158 - Environment variable overrides (`GOMETA_*`)
 159 - Two-phase validation (struct + business rules)
 160 - Custom validators (direxists, loglevel, logformat, etc.)
 161 - Default configuration with `gometa.{env}.yaml` files
 162
 163 ### 4. Error Handling System ✅
 164 **Files**: `errors/` package, `core/errors.go`
 165
 166 **Implemented**:
 167 - Structured error types with context
 168 - Error wrapping with stack traces
 169 - Recovery mechanisms via stage hooks
 170 - Production-ready error handling
 171
 172 ### 5. Pipeline Stage Management ✅
 173 **Files**: `core/stage.go`, `core/runtime.go`
 174
 175 **Implemented**:
 176 - Lifecycle hooks (BeforeStage, AfterStage, OnError)
 177 - Per-stage metrics tracking
 178 - Dual execution modes (Module-based, Stage-based)
 179 - 100% backward compatible
 180
 181 ---
 182
 183 ## Current Development Priorities
 184
 185 **Next Tasks to Reach 80% Phase 1 Completion:**
 186
 187 1. **PO-009: Configuration System Enhancements**
 188    - Hot reload support
 189    - Configuration profiles (dev, staging, prod)
 190    - Runtime configuration updates
 191    - **Points:** 10 | **Est:** 3 days
 192
 193 2. **PO-014: Structured Logging Improvements**
 194    - Log rotation
 195    - Remote logging backends
 196    - Performance monitoring integration
 197    - **Points:** 10 | **Est:** 2 days
 198
 199 See [tasks/phase-1-core-foundation/](./tasks/phase-1-core-foundation/) for all Phase 1 tasks.
 200
 201 ---
 202
 203 ## Development Workflow (Branch Protection Active)
 204
 205 **IMPORTANT**: Both `GoMeta-HTTP/main` and `GoMeta/master` are protected branches. You **MUST** use the PR
 206 workflow below.
 206
 207 ### Overview
 208
 209 ```
210 Feature Branch → Push → Create PR → CI/CD Checks → Code Review → Merge
 211 ```
 212
 213 ### Step-by-Step Workflow
 214
 215 #### 1. Pick a Task
 216 ```bash
 217 # Check available tasks
 218 ls tasks/phase-1-core-foundation/
 219
 220 # Or check project board
 221 open https://github.com/iRavenIO/GoMeta-HTTP/issues
 222```
 223
 224 #### 2. Create Feature Branch (REQUIRED)
 225 ```bash
 226 # For GoMeta-HTTP (code changes)
 227 cd GoMeta-HTTP
 228 git checkout main
 229 git pull origin main
 230 git checkout -b feature/your-feature-name
 231
 232 # For GoMeta (documentation changes)
 233 cd GoMeta
 234 git checkout master
 235 git pull origin master
 236 git checkout -b docs/your-doc-name
 237```
 238
 239 #### 3. Write Tests First (TDD)
 240 ```bash
 241 # Navigate to GoMeta-HTTP
 242 cd GoMeta-HTTP
 243
 244 # Create test file
 245 touch core/myfeature_test.go
 246
 247 # Write failing tests
 248 # Run tests to see them fail
 249 go test ./core -v -run TestMyFeature
 250```
 251
 252 #### 4. Implement Feature
 253 ```bash
 254 # Implement in source file
 255 vim core/myfeature.go
 256
 257 # Run tests to see them pass
 258 go test ./core -v -run TestMyFeature
 259
 260 # Format code
 261 gofmt -w .
 262 goimports -w .
 263```
 264
 265 #### 5. Verify Quality (Matches CI/CD Checks)
 266 ```bash
 267 # Run all tests with race detection (REQUIRED)
 268 go test -race ./...
 269
 270 # Check test coverage (target: 80%+)
 271 go test -coverprofile=coverage.out ./...
 272 go tool cover -func=coverage.out
 273
 274 # Run linter (REQUIRED - must pass)
 275 golangci-lint run
 276
 277 # Run go vet (REQUIRED)
 278 go vet ./...
 279```
 280
 281 #### 6. Commit Changes
 282 ```bash
 283 # Stage your changes
 284 git add .
 285
 286 # Commit with conventional commit message
 287 git commit -m "feat(core): add hot reload support to config system
 288
 289 - Implement file watcher for config changes
 290 - Add reload hooks for modules
 291 - Update tests with 95% coverage
 292 - Add documentation in core/config.go
 293
 294 Fixes #42
 295 "
 296```
 297
 298 #### 7. Push to GitHub
 299 ```bash
 300 # Push your feature branch
 301 git push origin feature/your-feature-name
 302```
 303
 304 #### 8. Create Pull Request
 305 ```bash
 306 # Using GitHub CLI (recommended)
 307 gh pr create \
 308   --title "feat(core): Add hot reload support to config system" \
 309   --body "## Summary
 310 - Implement file watcher for configuration changes
 311 - Add reload hooks for dynamic updates
 312 - 95% test coverage
 313
 314 ## Test Plan
 315 - [x] Unit tests passing (250+ tests)
 316 - [x] Race detection clean
 317 - [x] Linter passing
 318 - [x] Manual testing complete
 319
 320 ## Related Issues
 321 Fixes #42
 322
 323 🤖 Generated with [Claude Code](https://claude.com/claude-code)"
 324
 325 # Or create via web UI
 326 open https://github.com/iRavenIO/GoMeta-HTTP/compare
 327```
 328
 329 #### 9. Wait for CI/CD Checks (REQUIRED)
 330
 331 Your PR will automatically trigger **4 required status checks**:
 332
 333 1. **build-test** - Build & Test with race detection
 334    - `go test -race ./...`
 335    - Coverage check (80%+ required)
 336
 337 2. **lint-vet** - Code quality checks
 338    - `golangci-lint run`
 339    - `go vet ./...`
 340
 341 3. **vulnerability-scan** - Security scanning
 342    - `govulncheck ./...`
 343
 344 4. **check-dockerfile** - Docker validation
 345    - Dockerfile syntax check
 346
 347 **All checks must pass** before you can merge. Monitor status:
 348 ```bash
 349 gh pr checks
 350```
 351
 352 #### 10. Request Code Review (REQUIRED)
 353
 354 **CODEOWNERS** automatically assigns reviewers:
 355 - Core changes: @koushamad
 356 - Error handling: @koushamad
 357 - CI/CD: @koushamad
 358 - Documentation: @koushamad
 359
 360 **Minimum 1 approval required** before merge.
 361
 362 #### 11. Address Review Feedback
 363 ```bash
 364 # Make requested changes
 365 vim core/myfeature.go
 366
 367 # Commit changes (triggers re-review)
 368 git add .
 369 git commit -m "refactor: address review feedback
 370
 371 - Simplify error handling
 372 - Add nil checks
 373 - Update documentation
 374 "
 375
 376 # Push changes
 377 git push origin feature/your-feature-name
 378```
 379
 380 #### 12. Merge Pull Request
 381
 382 Once **all checks pass** and **1+ approval received**:
 383
 384 ```bash
 385 # Merge via CLI (squash merge recommended)
 386 gh pr merge --squash --delete-branch
 387
 388 # Or merge via web UI
 389 # - Click "Squash and merge" button
 390 # - Branch will auto-delete
 391```
 392
 393 **Allowed merge strategies**:
 394 - ✅ **Squash and merge** (recommended - clean history)
 395 - ✅ **Rebase and merge** (preserves commits)
 396 - ❌ **Create a merge commit** (blocked by linear history requirement)
 397
 398 ---
 399
 400 ## Branch Protection Rules
 401
 402 ### GoMeta-HTTP (main branch)
 403 - ✅ 4 required status checks
 404 - ✅ 1+ PR approval required
 405 - ✅ Linear history enforced
 406 - ✅ Force pushes prevented
 407 - ✅ Branch deletions prevented
 408 - ✅ Enforced for administrators
 409
 410 ### GoMeta (master branch)
 411 - ✅ 1+ PR approval required
 412 - ✅ Linear history enforced
 413 - ✅ Force pushes prevented
 414 - ✅ Branch deletions prevented
 415 - ✅ Enforced for administrators
 416
 417 **Result**: You **cannot** push directly to main/master. All changes **must** go through PR workflow.
 418
 419 ---
 420
 421 ## Testing Strategy
 422
 423 ### Test Coverage Requirements
 424
 425 **Overall Target**: 80%+ coverage  
 426 **Current Status**: 91.4% overall
 427
 428 | Package | Coverage | Status |
 429 |---------|----------|--------|
 430 | core/ | 93.0% | ✅ Excellent |
 431 | errors/ | 88.6% | ✅ Excellent |
 432
 433 ### Running Tests
 434
 435 ```bash
 436 # All tests
 437 go test ./...
 438
 439 # Specific package
 440 go test ./core -v
 441
 442 # Single test
 443 go test ./core -run TestContext_Set -v
 444
 445 # With race detection (REQUIRED for PRs)
 446 go test -race ./...
 447
 448 # With coverage
 449 go test -coverprofile=coverage.out ./...
 450 go tool cover -html=coverage.out
 451
 452 # Benchmarks
 453 go test -bench=. ./core
 454```
 455
 456 ### Test-Driven Development (TDD)
 457
 458 **Always write tests first**:
 459
 460 1. Write failing test
 461 2. Run test to verify it fails
 462 3. Write minimum code to pass
 463 4. Run test to verify it passes
 464 5. Refactor code
 465 6. Run test to verify still passes
 466
 467 Example:
 468 ```go
 469 // core/myfeature_test.go
 470 func TestMyFeature_Process(t *testing.T) {
 471     tests := []struct {
 472         name    string
 473         input   string
 474         want    string
 475         wantErr bool
 476     }{
 477         {"basic case", "input", "output", false},
 478         {"empty input", "", "", true},
 479         {"invalid input", "bad", "", true},
 480     }
 481
 482     for _, tt := range tests {
 483         t.Run(tt.name, func(t *testing.T) {
 484             got, err := ProcessMyFeature(tt.input)
 485             if (err != nil) != tt.wantErr {
 486                 t.Errorf("ProcessMyFeature() error = %v, wantErr %v", err, tt.wantErr)
 487                 return
 488             }
 489             if got != tt.want {
 490                 t.Errorf("ProcessMyFeature() = %v, want %v", got, tt.want)
 491             }
 492         })
 493     }
 494 }
 495```
 496
 497 ---
 498
 499 ## Code Style Guidelines
 500
 501 ### Naming Conventions
 502 - **Types**: PascalCase (e.g., `ModuleRegistry`)
 503 - **Functions**: camelCase for private, PascalCase for public
 504 - **Constants**: UPPER_SNAKE_CASE for exported, camelCase for private
 505 - **Interfaces**: Usually noun or adjective (e.g., `Module`, `Validator`)
 506
 507 ### Documentation
 508 Every exported symbol must have a godoc comment:
 509
 510 ```go
 511 // Context holds shared state between all modules.
 512 // It provides thread-safe access to data with events and transactions.
 513 type Context struct {
 514     // ...
 515 }
 516
 517 // Set stores a value in the context.
 518 // If a transaction is active, the change is staged until commit.
 519 func (c *Context) Set(key string, value interface{}) {
 520     // ...
 521 }
 522```
 523
 524 ### Error Handling
 525 Always wrap errors with context:
 526
 527 ```go
 528 if err != nil {
 529     return fmt.Errorf("failed to load config: %w", err)
 530 }
 531```
 532
 533 ### Testing Patterns
 534 Use table-driven tests:
 535
 536 ```go
 537 func TestContext_Set(t *testing.T) {
 538     tests := []struct {
 539         name    string
 540         key     string
 541         value   interface{}
 542         wantErr bool
 543     }{
 544         {"basic set", "key1", "value1", false},
 545         {"empty key", "", "value", true},
 546         // ...
 547     }
 548
 549     for _, tt := range tests {
 550         t.Run(tt.name, func(t *testing.T) {
 551             ctx := NewContext(nil, nil)
 552             ctx.Set(tt.key, tt.value)
 553             // assertions
 554         })
 555     }
 556 }
 557```
 558
 559 ---
 560
 561 ## Common Commands
 562
 563 ### Development
 564 ```bash
 565 # Run tests
 566 go test ./...
 567
 568 # Run specific test
 569 go test ./core -run TestContext_Set
 570
 571 # Run with coverage
 572 go test -cover ./...
 573 go test -coverprofile=coverage.out ./...
 574 go tool cover -html=coverage.out
 575
 576 # Run with race detector
 577 go test -race ./...
 578
 579 # Benchmark
 580 go test -bench=. ./...
 581```
 582
 583 ### Code Quality
 584 ```bash
 585 # Format code
 586 gofmt -w .
 587 goimports -w .
 588
 589 # Lint
 590 golangci-lint run
 591
 592 # Vet
 593 go vet ./...
 594```
 595
 596 ### Building
 597 ```bash
 598 # Build main binary
 599 go build -o bin/gometa .
 600
 601 # Build with flags
 602 go build -ldflags="-s -w" -o bin/gometa .
 603
 604 # Cross-compile
 605 GOOS=linux GOARCH=amd64 go build -o bin/gometa-linux .
 606```
 607
 608 ---
 609
 610 ## Project-Specific Patterns
 611
 612 ### 1. Module Implementation Template
 613 ```go
 614 package mymodule
 615
 616 import "github.com/kousha/gometa/core"
 617
 618 type MyModule struct {
 619     // module-specific fields
 620 }
 621
 622 func New() *MyModule {
 623     return &MyModule{}
 624 }
 625
 626 func (m *MyModule) Name() string {
 627     return "mymodule"
 628 }
 629
 630 func (m *MyModule) DependsOn() []string {
 631     return []string{"parser"}  // Declare dependencies
 632 }
 633
 634 func (m *MyModule) Priority() core.ModulePriority {
 635     return core.PriorityNormal  // P0-P3
 636 }
 637
 638 func (m *MyModule) Init(ctx *core.Context) error {
 639     ctx.Logger.Info("initializing", "module", m.Name())
 640     // initialization logic
 641     return nil
 642 }
 643
 644 func (m *MyModule) Process(ctx *core.Context) error {
 645     ctx.Logger.Info("processing", "module", m.Name())
 646     // main logic
 647     return nil
 648 }
 649
 650 func (m *MyModule) Shutdown(ctx *core.Context) error {
 651     ctx.Logger.Info("shutting down", "module", m.Name())
 652     // cleanup logic
 653     return nil
 654 }
 655```
 656
 657 ### 2. Context Access Pattern
 658 ```go
 659 // Always check if key exists
 660 if models, ok := ctx.Get("models"); ok {
 661     // use models
 662 } else {
 663     return errors.New("models not found in context")
 664 }
 665```
 666
 667 ### 3. Using Transactions
 668 ```go
 669 tx := ctx.BeginTransaction()
 670 tx.Set("key1", "value1")
 671 tx.Set("key2", "value2")
 672 if err := validate(tx); err != nil {
 673     tx.Rollback()
 674     return err
 675 }
 676 tx.Commit()
 677```
 678
 679 ### 4. Event Bus Pattern
 680 ```go
 681 // Subscribe to events
 682 ctx.EventBus.Subscribe("parser.complete", func(data interface{}) {
 683     models := data.([]Model)
 684     // Process models
 685 })
 686
 687 // Publish events
 688 ctx.EventBus.Publish("parser.complete", parsedModels)
 689```
 690
 691 ---
 692
 693 ## Resources
 694
 695 ### Documentation
 696 - [README.md](./README.md) - Project overview
 697 - [ARCHITECTURE.md](./ARCHITECTURE.md) - System architecture
 698 - [DUAL_REPO_GIT_WORKFLOW.md](./DUAL_REPO_GIT_WORKFLOW.md) - Git workflow
 699 - [WORKFLOW_ORCHESTRATION.md](./WORKFLOW_ORCHESTRATION.md) - Agent workflow
 700 - [BRANCH_PROTECTION_COMPLETE.md](./BRANCH_PROTECTION_COMPLETE.md) - Branch protection
 701 - [TESTING_SUMMARY.md](./TESTING_SUMMARY.md) - Test suite overview
 702
 703 ### Feature Documentation
 704 - [PIPELINE_STAGES.md](https://github.com/iRavenIO/GoMeta-HTTP/blob/master/docs/PIPELINE_STAGES.md) - Stage management
 705 - [MODULE_PRIORITY_SYSTEM.md](https://github.com/iRavenIO/GoMeta-HTTP/blob/master/docs/MODULE_PRIORITY_SYSTEM.md) - Priority system
 706 - [CIRCULAR_DEPENDENCY_DETECTION.md](https://github.com/iRavenIO/GoMeta-HTTP/blob/master/docs/CIRCULAR_DEPENDENCY_DETECTION.md) - Dependency detection
 707
 708 ### External References
 709 - [Go AST Primer](https://eli.thegreenplace.net/2021/rewriting-go-source-code-with-ast-tooling/)
 710 - [Effective Go](https://go.dev/doc/effective_go)
 711 - [Viper Documentation](https://github.com/spf13/viper)
 712 - [Validator Documentation](https://github.com/go-playground/validator)
 713
 714 ---
 715
 716 ## Getting Help
 717
 718 ### Questions?
 719 1. Check existing documentation
 720 2. Search GitHub issues
 721 3. Create an issue with detailed context
 722
 723 ### Found a Bug?
 724 1. Check if it's already reported
 725 2. Create minimal reproduction
 726 3. Include Go version, OS, and error messages
 727 4. Submit GitHub issue with all CI/CD logs
 728
 729 ---
 730
 731 ## Phase 1 Completion Checklist
 732
 733 Progress toward Phase 1 completion (80% target):
 734
 735 ### ✅ Completed (70% - 105/150 points)
 736 - [x] Context with transactions
 737 - [x] Context pub/sub events
 738 - [x] Registry with DAG dependency resolution
 739 - [x] Registry circular dependency detection
 740 - [x] Config loaded from YAML with Viper
 741 - [x] Environment variables override config
 742 - [x] Config validation with go-playground/validator
 743 - [x] Error handling system
 744 - [x] Error recovery strategies
 745 - [x] Structured logging throughout
 746 - [x] Module priority system (P0-P3)
 747 - [x] Pipeline stage management
 748 - [x] 90%+ test coverage on core (91.4% achieved)
 749 - [x] No race conditions
 750 - [x] All tests passing (250+)
 751 - [x] Code passes golangci-lint
 752 - [x] CI/CD workflows (4 automated)
 753 - [x] Branch protection active
 754 - [x] CODEOWNERS configured
 755
 756 ### ⏳ Remaining (15 points to 80%)
 757 - [ ] Config hot reload support (PO-009, 10 points)
 758 - [ ] Advanced logging features (PO-014, 10 points)
 759
 760 ---
 761
 762 **Ready to code?** Pick a task from [tasks/phase-1-core-foundation/](./tasks/phase-1-core-foundation/) and create a PR!
 763
 764 **Need help?** Check [ARCHITECTURE.md](./ARCHITECTURE.md) for design decisions.
 765
 766 **Want the big picture?** Read [README.md](./README.md) for project overview.
 767
 768 **Last Updated:** October 30, 2025 | **Organization:** iRavenIO (GitHub Team)
