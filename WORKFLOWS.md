---
title: "GoMeta Project Workflows"
type: "workflow-definitions"
description: "Complete workflow definitions for developing and maintaining GoMeta using Claude Code multi-agent system"
version: "1.0.0"
last_updated: "2025-10-31"
status: "active"

audience:
  - "claude-code"
  - "developers"
  - "project-managers"

tags:
  - "workflows"
  - "multi-agent"
  - "development-process"
  - "orchestration"

quality_gates:
  architecture: 9
  implementation: 8
  code_review: 8
  cicd: 10
  documentation: 7
  test_coverage: 80

---

# GoMeta Project Workflows

This document defines the complete set of workflows for developing and maintaining the GoMeta code generation framework using the Claude Code multi-agent system.

**Repository Structure:**
- Documentation: `/Users/kousha/Sites/Local/GoMeta`
- Implementation: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP`

---

## Table of Contents

1. [Workflow Overview](#workflow-overview)
2. [Standard Workflows](#standard-workflows)
   - [Feature Development](#1-feature-development-workflow)
   - [Bug Fix](#2-bug-fix-workflow)
   - [Research & Investigation](#3-research--investigation-workflow)
   - [Code Review](#4-code-review-workflow)
   - [Refactoring](#5-refactoring-workflow)
   - [Infrastructure & Deployment](#6-infrastructure--deployment-workflow)
   - [Documentation](#7-documentation-workflow)
   - [Emergency Hotfix](#8-emergency-hotfix-workflow)
   - [Task Execution](#9-task-execution-workflow)
   - [Project Maintenance](#10-project-maintenance-workflow)
3. [Quality Gates](#quality-gates)
4. [Agent Coordination Rules](#agent-coordination-rules)

---

## Workflow Overview

### Workflow Selection Logic

```
User Request → Analyze Type → Match Pattern → Generate Workflow → Execute Agents → Report
```

### Request Type Detection

| Pattern | Workflow |
|---------|----------|
| "Add...", "Implement...", "Create..." | Feature Development |
| "Fix...", "Bug...", "Issue..." | Bug Fix |
| "Research...", "Investigate...", "Compare..." | Research |
| "Review...", "Assess..." | Code Review |
| "Refactor...", "Optimize...", "Improve..." | Refactoring |
| "Deploy...", "Infrastructure...", "CI/CD..." | Infrastructure |
| "Document...", "Write guide..." | Documentation |
| "URGENT", "CRITICAL", "HOTFIX" | Emergency Hotfix |
| "Start PO-###" | Task Execution |

---

## Standard Workflows

---

## 1. Feature Development Workflow

**Trigger:** User requests new functionality for GoMeta

**Use Cases:**
- New module implementation
- API endpoint addition
- Configuration feature
- CLI command addition
- Parser enhancement

**Estimated Duration:** 4-8 hours (depending on complexity)

### Workflow Phases

#### Phase 1: Requirements Definition (Weight: 15%)
**Agent:** `product-manager`

**Actions:**
1. Analyze user request for clarity
2. Identify acceptance criteria
3. Define edge cases and constraints
4. Create user stories (if applicable)
5. Document functional requirements

**Inputs:** User request, project context

**Outputs:**
- `task_definition.md`
- `acceptance_criteria.md`
- Task ID (format: PM-YYYY-MM-DD-###)

**Success Score Target:** ≥ 9/10

**Quality Gate:** Requirements approved by user

---

#### Phase 2: Technical Design (Weight: 20%)
**Agent:** `software-architect`

**Actions:**
1. Review task definition from product-manager
2. Evaluate technical feasibility
3. Design module architecture
4. Define interfaces and dependencies
5. Create developer subtasks
6. Identify integration points

**Inputs:**
- Task definition
- Current architecture (ARCHITECTURE.md)
- Existing modules

**Outputs:**
- `architecture_design.md`
- Developer subtasks (DEV-YYYY-MM-DD-###)
- Integration plan
- Technology recommendations

**Success Score Target:** ≥ 9/10

**Quality Gate:** Architecture reviewed, no circular dependencies

**Decision Points:**
- Choose between new module vs extending existing
- Determine priority level (P0-P3)
- Define DependsOn() relationships

---

#### Phase 3A: Backend Implementation (Weight: 25%)
**Agent:** `go-backend-developer`

**Conditions:** Backend work required (most GoMeta features)

**Actions:**
1. Implement module following Module interface
2. Add all required methods (Name, DependsOn, Priority, Init, Process, Shutdown)
3. Implement business logic
4. Add context integration (ctx.Set/Get)
5. Emit events to EventBus
6. Write comprehensive tests (target 90%+ coverage)
7. Add error handling with context wrapping
8. Run `go test -race ./...`

**Inputs:**
- Architecture design
- Developer subtasks
- Module template (CLAUDE.md Part 2)

**Outputs:**
- `modules/[name]/[name].go`
- `modules/[name]/[name]_test.go`
- Test coverage report
- Implementation notes

**Success Score Target:** ≥ 8/10

**Quality Gate:** All tests pass, coverage ≥ 80%

---

#### Phase 3B: iOS Implementation (Weight: 25%)
**Agent:** `ios-swiftui-developer`

**Conditions:** iOS/SwiftUI work required (if applicable)

**Actions:**
1. Create SwiftUI views and view models
2. Implement MVVM architecture
3. Add HealthKit integration (if needed)
4. Ensure accessibility compliance
5. Support dark mode
6. Write unit and UI tests
7. Test on iOS simulator

**Inputs:**
- UI/UX design specs
- Architecture design
- Developer subtasks

**Outputs:**
- SwiftUI view files
- ViewModel implementations
- Unit tests
- UI tests

**Success Score Target:** ≥ 8/10

**Quality Gate:** Tests pass, accessibility verified

**Note:** Phases 3A and 3B can run in parallel if independent

---

#### Phase 4: Code Review (Weight: 15%)
**Agent:** `senior-code-reviewer`

**Actions:**
1. Review implementation against architecture
2. Check adherence to GoMeta patterns (CLAUDE.md)
3. Verify error handling
4. Assess test quality and coverage
5. Check for circular dependencies
6. Validate logging usage
7. Review context usage patterns
8. Identify potential bugs
9. Generate follow-up tasks if needed

**Inputs:**
- Implementation code
- Tests
- Architecture design
- Definition of Done (DoD)

**Outputs:**
- Code review report (REV-YYYY-MM-DD-###)
- Quality score (0-10)
- Required changes list
- Optional improvements list
- Follow-up tasks (if any)

**Success Score Target:** ≥ 8/10

**Quality Gate:** Score ≥ 8, no P0 issues

**Blocking Conditions:**
- Score < 8
- Circular dependencies detected
- Test coverage < 80%
- Critical security issues

---

#### Phase 5: CI/CD Integration (Weight: 15%)
**Agent:** `cicd-tester`

**Actions:**
1. Create feature branch
2. Commit changes with conventional commits
3. Create pull request
4. Monitor CI/CD pipeline:
   - build-test
   - lint-vet
   - vulnerability-scan
   - test-coverage
5. Analyze test failures (if any)
6. Coordinate fixes with developer agents
7. Verify merge readiness

**Inputs:**
- Reviewed code
- Review approval
- Task ID

**Outputs:**
- Feature branch
- Pull request URL
- CI/CD status report
- Pipeline logs (if failures)

**Success Score Target:** 10/10 (all checks pass)

**Quality Gate:** All CI checks green

**Blocking Conditions:**
- Any CI check fails
- Coverage drops below threshold
- Security vulnerabilities detected

---

#### Phase 6: Documentation (Weight: 10%)
**Agent:** `technical-documenter` || `wiki-documentation-writer`

**Parallel Execution:** Both agents can work simultaneously

**technical-documenter Actions:**
1. Create task-specific documentation
2. Update MODULES.md
3. Add API documentation
4. Document configuration options
5. Add code examples
6. Update CHANGELOG.md

**wiki-documentation-writer Actions:**
1. Create user-facing guides
2. Add how-to articles
3. Update FAQ
4. Create troubleshooting guide
5. Update release notes

**Inputs:**
- Implementation details
- Architecture design
- Test results

**Outputs:**
- Technical documentation
- User guides
- Updated MODULES.md
- CHANGELOG entry
- Wiki articles

**Success Score Target:** ≥ 7/10

**Quality Gate:** Documentation complete and reviewed

---

#### Phase 7: Final Report
**Agent:** `master-orchestrator`

**Actions:**
1. Generate workflow completion report
2. Summarize all phase results
3. Collect quality scores
4. Identify deliverables
5. Create voice summary
6. Archive workflow logs

**Outputs:**
- Workflow completion report
- Phase scores summary
- Deliverables manifest
- Voice summary (if enabled)

---

### Success Criteria

**Feature is complete when:**
- ✅ All phases scored ≥ targets
- ✅ Code review score ≥ 8/10
- ✅ All CI/CD checks pass (10/10)
- ✅ Test coverage ≥ 80%
- ✅ Documentation complete
- ✅ PR merged to main
- ✅ No regression in existing tests

### Rollback Conditions

**Abort workflow if:**
- Architecture infeasible (Phase 2 score < 7)
- Code review blocked on P0 issues
- CI/CD fails after 3 retry attempts
- Security vulnerabilities detected

---

## 2. Bug Fix Workflow

**Trigger:** User reports issue or test failure

**Use Cases:**
- Runtime errors
- Test failures
- Logic bugs
- Performance issues
- Memory leaks

**Estimated Duration:** 1-4 hours

### Workflow Phases

#### Phase 1: Issue Analysis (Weight: 20%)
**Agent:** `product-manager`

**Actions:**
1. Reproduce the issue
2. Identify affected components
3. Assess impact and severity
4. Define fix acceptance criteria
5. Create bug task (BUG-YYYY-MM-DD-###)

**Outputs:**
- Bug report
- Reproduction steps
- Impact assessment
- Acceptance criteria

**Success Score Target:** ≥ 8/10

---

#### Phase 2: Root Cause Analysis (Weight: 15%)
**Agent:** `software-architect` (if architectural) || `go-backend-developer`

**Actions:**
1. Review error logs
2. Trace execution path
3. Identify root cause
4. Design fix approach
5. Assess regression risk

**Outputs:**
- Root cause analysis
- Fix strategy
- Risk assessment

**Success Score Target:** ≥ 9/10

---

#### Phase 3: Implementation (Weight: 30%)
**Agent:** `go-backend-developer` || `ios-swiftui-developer`

**Actions:**
1. Implement fix
2. Add regression test
3. Verify original issue resolved
4. Run full test suite
5. Check for side effects

**Outputs:**
- Fix implementation
- Regression test
- Test results

**Success Score Target:** ≥ 8/10

**Quality Gate:** Bug reproduced and fixed, tests pass

---

#### Phase 4: Review (Weight: 20%)
**Agent:** `senior-code-reviewer`

**Actions:**
1. Review fix implementation
2. Verify regression test quality
3. Check for similar issues elsewhere
4. Assess completeness

**Outputs:**
- Review report
- Quality score

**Success Score Target:** ≥ 8/10

---

#### Phase 5: Integration (Weight: 10%)
**Agent:** `cicd-tester`

**Actions:**
1. Create bugfix branch
2. Run CI/CD pipeline
3. Verify no regressions
4. Merge to main

**Outputs:**
- PR merged
- CI/CD status

**Success Score Target:** 10/10

---

#### Phase 6: Documentation Update (Weight: 5%)
**Agent:** `technical-documenter`

**Actions:**
1. Update CHANGELOG
2. Add to known issues (if workaround exists)
3. Document fix details

**Outputs:**
- Updated documentation

---

### Success Criteria

- ✅ Bug reproduced and fixed
- ✅ Regression test added
- ✅ No new test failures
- ✅ Code review ≥ 8/10
- ✅ CI/CD passes

---

## 3. Research & Investigation Workflow

**Trigger:** User requests research, comparison, or investigation

**Use Cases:**
- Technology evaluation
- Architecture pattern research
- Performance analysis
- Library comparison
- Best practices investigation

**Estimated Duration:** 2-6 hours

### Workflow Phases

#### Phase 1: Research Execution (Weight: 40%)
**Agents:** `technical-researcher` || `architecture-research`

**Parallel Execution:** Both can research simultaneously

**technical-researcher Actions:**
1. Search for implementation examples
2. Review documentation
3. Test sample code
4. Benchmark performance (if applicable)
5. Document findings

**architecture-research Actions:**
1. Search scholarly sources
2. Review whitepapers
3. Analyze architectural patterns
4. Compare trade-offs
5. Cite authoritative sources

**Outputs:**
- Research findings
- Benchmark results (if applicable)
- Pros/cons analysis
- Citations and references

**Success Score Target:** ≥ 8/10

---

#### Phase 2: Synthesis (Weight: 30%)
**Agent:** `software-architect`

**Actions:**
1. Review all research findings
2. Synthesize recommendations
3. Map to GoMeta context
4. Identify implementation path
5. Assess risks and benefits

**Outputs:**
- Synthesis report
- Recommendations
- Implementation roadmap

**Success Score Target:** ≥ 9/10

---

#### Phase 3: Advisory (Weight: 20%)
**Agent:** `architecture-advisor`

**Actions:**
1. Evaluate recommendations
2. Provide architectural guidance
3. Suggest alternatives
4. Define decision framework

**Outputs:**
- Advisory report
- Decision matrix
- Alternative approaches

**Success Score Target:** ≥ 9/10

---

#### Phase 4: Handover (Weight: 10%)
**Agent:** `handover-document-generator`

**Actions:**
1. Create comprehensive handover document
2. Summarize all findings
3. Document next steps
4. Archive research artifacts

**Outputs:**
- Handover document
- Research archive

---

### Success Criteria

- ✅ Research complete and documented
- ✅ Clear recommendations provided
- ✅ Trade-offs analyzed
- ✅ Implementation path defined

---

## 4. Code Review Workflow

**Trigger:** User requests code review or PR review

**Estimated Duration:** 30 minutes - 2 hours

### Workflow Phases

#### Phase 1: Review Execution (Weight: 80%)
**Agent:** `senior-code-reviewer`

**Actions:**
1. Review code against architecture
2. Check GoMeta patterns adherence
3. Verify test coverage
4. Check error handling
5. Assess security
6. Review context usage
7. Check for circular dependencies
8. Generate quality score
9. Create follow-up tasks

**Outputs:**
- Review report
- Quality score (0-10)
- Required changes
- Optional improvements
- Follow-up tasks

**Success Score Target:** ≥ 8/10

---

#### Phase 2: Report Generation (Weight: 20%)
**Agent:** `master-orchestrator`

**Actions:**
1. Summarize review findings
2. Categorize issues by severity
3. Generate voice summary

**Outputs:**
- Review summary
- Issue categorization

---

### Success Criteria

- ✅ Complete review performed
- ✅ All issues documented
- ✅ Clear action items provided

---

## 5. Refactoring Workflow

**Trigger:** User requests code improvement without functionality change

**Use Cases:**
- Code cleanup
- Performance optimization
- Dependency reduction
- Pattern consistency

**Estimated Duration:** 2-6 hours

### Workflow Phases

#### Phase 1: Analysis (Weight: 20%)
**Agent:** `software-architect`

**Actions:**
1. Analyze current implementation
2. Identify improvement opportunities
3. Define refactoring scope
4. Assess risk level
5. Create refactoring plan

**Outputs:**
- Analysis report
- Refactoring plan
- Risk assessment

**Success Score Target:** ≥ 9/10

---

#### Phase 2: Implementation (Weight: 40%)
**Agent:** `go-backend-developer`

**Actions:**
1. Implement refactoring incrementally
2. Maintain test coverage
3. Verify no functionality changes
4. Run tests after each step

**Outputs:**
- Refactored code
- Test results

**Success Score Target:** ≥ 8/10

**Quality Gate:** All tests pass, coverage maintained

---

#### Phase 3: Verification (Weight: 30%)
**Agent:** `senior-code-reviewer`

**Actions:**
1. Verify functionality unchanged
2. Review code quality improvement
3. Check performance impact
4. Validate patterns

**Outputs:**
- Review report
- Quality delta (before/after)

**Success Score Target:** ≥ 8/10

---

#### Phase 4: Integration (Weight: 10%)
**Agent:** `cicd-tester`

**Actions:**
1. Run full CI/CD pipeline
2. Verify no regressions
3. Merge changes

**Outputs:**
- CI/CD status
- Merged PR

**Success Score Target:** 10/10

---

### Success Criteria

- ✅ Functionality unchanged
- ✅ Code quality improved
- ✅ All tests pass
- ✅ No regressions

---

## 6. Infrastructure & Deployment Workflow

**Trigger:** Infrastructure setup, deployment, or DevOps tasks

**Use Cases:**
- CI/CD pipeline setup
- Kubernetes deployment
- Docker configuration
- Monitoring setup

**Estimated Duration:** 3-8 hours

**Current CI/CD Implementation (PR #2):**

The GoMeta project now has comprehensive CI/CD workflows implemented across both repositories:

### GoMeta Repository (Documentation Quality)

**Workflows:**
1. **`docs-quality.yml`** - Documentation validation
   - Markdown link checking (Lychee)
   - Markdown linting (markdownlint)
   - Spell checking (CSpell)
   - Triggers: Push/PR to master branch (markdown files only)
   - Duration: ~2-3 minutes

2. **`config-validator.yml`** - Configuration validation
   - YAML validation (yamllint)
   - JSON validation (Python json.load)
   - Triggers: Push/PR to master branch (YAML/JSON files only)
   - Duration: ~1-2 minutes

**Configuration Files:**
- `.markdownlint.json` - Markdown linting rules (120 char line length)
- `.cspell.json` - Spell checker dictionary (38+ GoMeta terms)

### GoMeta-HTTP Repository (Code Quality)

**Workflows:**
1. **`go-ci.yml`** - Go code validation
   - Build & Test (with coverage)
   - Lint & Vet (golangci-lint)
   - Vulnerability Scan (govulncheck)
   - Triggers: Push/PR to main branch
   - Duration: ~4-5 minutes
   - Coverage: Reports to Codecov

2. **`docker-build.yml`** - Docker image builds
   - Conditional execution (only if Dockerfile exists)
   - Multi-platform support (Buildx)
   - Image tagging and metadata
   - Optional Trivy security scanning
   - Triggers: Push to main, tag creation, manual
   - Duration: Varies by image size

**Quality Gates:**
- All tests must pass
- Coverage threshold: 80%+
- No security vulnerabilities
- Lint/vet checks pass
- Documentation validation passes

### Workflow Phases

#### Phase 1: Planning (Weight: 15%)
**Agent:** `software-architect`

**Actions:**
1. Define infrastructure requirements
2. Design deployment architecture
3. Identify resource needs
4. Plan rollback strategy

**Outputs:**
- Infrastructure plan
- Architecture diagram
- Resource requirements

**Success Score Target:** ≥ 9/10

---

#### Phase 2: Implementation (Weight: 50%)
**Agent:** `devops-infrastructure-engineer`

**Actions:**
1. Create Kubernetes manifests
2. Configure Docker containers
3. Set up CI/CD pipelines
4. Configure monitoring
5. Implement security policies
6. Create rollback procedures

**Outputs:**
- K8s manifests
- Dockerfile(s)
- CI/CD configs
- Monitoring dashboards

**Success Score Target:** ≥ 8/10

---

#### Phase 3: Testing (Weight: 25%)
**Agent:** `cicd-tester`

**Actions:**
1. Test deployment pipeline
2. Verify rollback procedures
3. Load testing (if applicable)
4. Security scanning

**Outputs:**
- Test results
- Performance metrics

**Success Score Target:** 10/10

---

#### Phase 4: Documentation (Weight: 10%)
**Agent:** `technical-documenter`

**Actions:**
1. Document deployment process
2. Create runbooks
3. Document troubleshooting

**Outputs:**
- Deployment docs
- Runbooks

---

### Success Criteria

- ✅ Infrastructure deployed successfully
- ✅ Rollback tested and working
- ✅ Monitoring configured
- ✅ Documentation complete

---

## 7. Documentation Workflow

**Trigger:** Documentation creation or update request

**Use Cases:**
- New feature documentation
- User guides
- API documentation
- Architecture documentation

**Estimated Duration:** 1-4 hours

### Workflow Phases

#### Phase 1: Technical Documentation (Weight: 50%)
**Agent:** `technical-documenter`

**Actions:**
1. Document technical implementation
2. Add API references
3. Create code examples
4. Update MODULES.md
5. Update CHANGELOG.md

**Outputs:**
- Technical docs
- API docs
- Code examples

**Success Score Target:** ≥ 7/10

---

#### Phase 2: User Documentation (Weight: 50%)
**Agent:** `wiki-documentation-writer`

**Can run in parallel with Phase 1**

**Actions:**
1. Create user guides
2. Write how-to articles
3. Update FAQ
4. Create troubleshooting guides

**Outputs:**
- User guides
- How-to articles
- FAQ updates

**Success Score Target:** ≥ 7/10

---

### Success Criteria

- ✅ Technical docs complete
- ✅ User docs complete
- ✅ Examples working
- ✅ Reviewed and approved

---

## 8. Emergency Hotfix Workflow

**Trigger:** URGENT, CRITICAL, or production-down issues

**Use Cases:**
- Production bugs
- Security vulnerabilities
- Critical performance issues

**Estimated Duration:** 30 minutes - 2 hours

**Priority Override:** All other work paused

### Workflow Phases

#### Phase 1: Emergency Response (Weight: 10%)
**Agent:** `master-orchestrator`

**Actions:**
1. Assess severity and impact
2. Notify stakeholders
3. Create emergency task
4. Initiate hotfix workflow

**Outputs:**
- Severity assessment
- Emergency task (HOTFIX-YYYY-MM-DD-###)

---

#### Phase 2: Immediate Fix (Weight: 50%)
**Agent:** `go-backend-developer` || `ios-swiftui-developer`

**Actions:**
1. Identify root cause quickly
2. Implement minimal viable fix
3. Add regression test
4. Run critical path tests only

**Outputs:**
- Fix implementation
- Critical tests pass

**Success Score Target:** ≥ 7/10 (expedited threshold)

---

#### Phase 3: Expedited Review (Weight: 20%)
**Agent:** `senior-code-reviewer`

**Actions:**
1. Focus review on fix correctness
2. Verify no regressions in critical path
3. Quick security check

**Outputs:**
- Expedited review (15 min max)

**Success Score Target:** ≥ 7/10

---

#### Phase 4: Fast-Track Deployment (Weight: 15%)
**Agent:** `cicd-tester`

**Actions:**
1. Create hotfix branch
2. Run critical CI checks only
3. Deploy immediately upon pass

**Outputs:**
- Deployed hotfix

**Success Score Target:** 10/10

---

#### Phase 5: Post-Deployment (Weight: 5%)
**Agent:** `technical-documenter`

**Actions:**
1. Document hotfix details
2. Create post-mortem task
3. Schedule proper fix

**Outputs:**
- Hotfix documentation
- Post-mortem task

---

### Success Criteria

- ✅ Issue resolved in production
- ✅ Critical tests pass
- ✅ No new critical issues
- ✅ Incident documented

### Follow-up Required

- Schedule proper fix workflow
- Conduct post-mortem
- Update monitoring

---

## 9. Task Execution Workflow

**Trigger:** User requests execution of existing backlog task (PO-###)

**Use Cases:**
- Executing planned Phase 1/2/3 tasks
- Implementing from product backlog

**Estimated Duration:** Varies by task

### Workflow Phases

#### Phase 1: Task Loading (Weight: 5%)
**Agent:** `task-coordinator`

**Actions:**
1. Load task from tasks/phase-X/PO-###.md
2. Parse requirements and acceptance criteria
3. Identify task type and complexity
4. Initialize workflow tracking

**Outputs:**
- Loaded task definition
- Workflow ID

---

#### Phase 2-N: Coordinated Execution (Weight: 90%)
**Agent:** `task-coordinator` (orchestrates all subsequent agents)

**The task-coordinator manages the complete workflow:**
1. Routes to software-architect for design
2. Coordinates parallel development tracks
3. Manages code review process
4. Handles CI/CD integration
5. Ensures documentation completion

**All agents involved:**
- software-architect
- go-backend-developer || ios-swiftui-developer
- senior-code-reviewer
- cicd-tester
- technical-documenter

**Outputs:**
- Complete feature implementation
- All deliverables per task definition

---

#### Final Phase: Completion Report (Weight: 5%)
**Agent:** `task-coordinator`

**Actions:**
1. Generate task completion report
2. Update task status
3. Calculate quality scores
4. Archive artifacts

**Outputs:**
- Completion report
- Updated task file

---

### Success Criteria

- ✅ All acceptance criteria met
- ✅ Quality scores ≥ thresholds
- ✅ Task marked complete
- ✅ Deliverables archived

---

## 10. Project Maintenance Workflow

**Trigger:** Periodic maintenance, dependency updates, or housekeeping

**Use Cases:**
- Dependency updates
- Test maintenance
- Documentation updates
- Code cleanup

**Estimated Duration:** 2-8 hours

**Frequency:** Weekly or as needed

### Workflow Phases

#### Phase 1: Status Assessment (Weight: 15%)
**Agent:** `product-owner-backlog-manager`

**Actions:**
1. Sync all task statuses
2. Calculate phase scores
3. Identify completed tasks
4. Generate project status

**Outputs:**
- Project status report
- Phase completion scores

---

#### Phase 2: Dependency Updates (Weight: 30%)
**Agent:** `go-backend-developer`

**Actions:**
1. Review go.mod for updates
2. Test compatibility
3. Update dependencies
4. Run full test suite

**Outputs:**
- Updated dependencies
- Compatibility report

---

#### Phase 3: Test Maintenance (Weight: 25%)
**Agent:** `go-backend-developer`

**Actions:**
1. Review flaky tests
2. Update test data
3. Improve coverage gaps
4. Benchmark performance

**Outputs:**
- Updated tests
- Coverage report

---

#### Phase 4: Documentation Review (Weight: 20%)
**Agent:** `technical-documenter` || `wiki-documentation-writer`

**Actions:**
1. Review outdated docs
2. Update examples
3. Fix broken links
4. Update version references

**Outputs:**
- Updated documentation

---

#### Phase 5: Cleanup (Weight: 10%)
**Agent:** `go-backend-developer`

**Actions:**
1. Remove dead code
2. Clean up temp files
3. Update .gitignore
4. Archive old tasks

**Outputs:**
- Cleaned codebase

---

### Success Criteria

- ✅ Dependencies up to date
- ✅ All tests passing
- ✅ Documentation current
- ✅ Codebase clean

---

## Quality Gates

### Global Quality Thresholds

All workflows must meet these minimum standards:

| Metric | Minimum | Target | Blocking |
|--------|---------|--------|----------|
| Architecture Score | 7/10 | 9/10 | Yes (< 7) |
| Implementation Score | 7/10 | 8/10 | Yes (< 7) |
| Code Review Score | 8/10 | 9/10 | Yes (< 8) |
| CI/CD Tests | 10/10 | 10/10 | Yes (< 10) |
| Test Coverage | 80% | 90% | Yes (< 80) |
| Documentation Score | 5/10 | 7/10 | No |

### Phase-Specific Gates

#### Architecture Phase
- **Minimum:** 7/10
- **Blocker:** Design infeasible, circular dependencies detected
- **Required:** Clear module boundaries, dependency graph valid

#### Implementation Phase
- **Minimum:** 7/10
- **Blocker:** Tests failing, coverage < 80%, security issues
- **Required:** All interface methods implemented, logging present

#### Review Phase
- **Minimum:** 8/10
- **Blocker:** P0 issues present, architecture violation
- **Required:** Patterns followed, error handling correct

#### CI/CD Phase
- **Minimum:** 10/10 (all checks pass)
- **Blocker:** Any check fails
- **Required:** Build success, tests pass, no vulnerabilities, coverage met

**Automated CI/CD Checks (PR #2 Implementation):**

For GoMeta-HTTP:
- ✅ Build & Test: Go build succeeds, all tests pass with race detection
- ✅ Coverage: Test coverage ≥ 80% (reported to Codecov)
- ✅ Lint & Vet: golangci-lint and go vet pass with zero issues
- ✅ Vulnerability Scan: govulncheck reports zero vulnerabilities
- ✅ Docker Build: Image builds successfully (if Dockerfile present)
- ✅ Security Scan: Trivy scan passes (if enabled)

For GoMeta:
- ✅ Link Validation: All markdown links valid (Lychee)
- ✅ Markdown Lint: Consistent formatting (markdownlint)
- ✅ Spell Check: No spelling errors (CSpell with custom dictionary)
- ✅ YAML Validation: All YAML files syntactically valid (yamllint)
- ✅ JSON Validation: All JSON files syntactically valid (Python json.load)

#### Documentation Phase
- **Minimum:** 5/10
- **Blocker:** None (can be improved post-merge)
- **Required:** Basic documentation present

---

## Agent Coordination Rules

### Sequential Dependencies

These agents MUST run in order:

1. `product-manager` → `software-architect`
2. `software-architect` → `go-backend-developer` || `ios-swiftui-developer`
3. Developer agents → `senior-code-reviewer`
4. `senior-code-reviewer` → `cicd-tester`
5. `cicd-tester` → `technical-documenter`

### Parallel Execution Allowed

These agents CAN run simultaneously:

- `go-backend-developer` || `ios-swiftui-developer` (if independent components)
- `technical-documenter` || `wiki-documentation-writer`
- `technical-researcher` || `architecture-research`
- `devops-infrastructure-engineer` || implementation agents (if env separate)

### Master Orchestrator Rules

The `master-orchestrator` agent:
- ALWAYS receives the initial request
- Monitors progress of all workflows
- Generates reports at phase completions
- Handles stuck agents via research
- Provides voice summaries
- Creates final completion reports

### Task Coordinator Rules

The `task-coordinator` agent:
- Handles PO-### task execution
- Manages the full development lifecycle
- Coordinates all agents for a task
- Reports progress to product-owner-backlog-manager
- Ensures task completion criteria met

---

## Workflow Execution Examples

### Example 1: "Add a new validation module"

**Detected Type:** Feature Development

**Workflow Executed:**
```yaml
workflow: Feature Development
phases:
  1. product-manager: Create task definition
  2. software-architect: Design module architecture
  3. go-backend-developer: Implement module + tests
  4. senior-code-reviewer: Review code (target: 8/10)
  5. cicd-tester: Run CI/CD pipeline
  6. technical-documenter: Document module
  7. master-orchestrator: Final report
```

**Estimated Duration:** 6 hours

---

### Example 2: "Research best plugin architecture patterns"

**Detected Type:** Research & Investigation

**Workflow Executed:**
```yaml
workflow: Research & Investigation
phases:
  1. technical-researcher || architecture-research (parallel)
  2. software-architect: Synthesize findings
  3. architecture-advisor: Provide recommendations
  4. handover-document-generator: Create handover doc
```

**Estimated Duration:** 4 hours

---

### Example 3: "Start PO-034"

**Detected Type:** Task Execution

**Workflow Executed:**
```yaml
workflow: Task Execution
phases:
  1. task-coordinator: Load PO-034
  2. task-coordinator orchestrates:
     - software-architect
     - go-backend-developer
     - senior-code-reviewer
     - cicd-tester
     - technical-documenter
  3. task-coordinator: Generate completion report
```

**Estimated Duration:** Per task definition

---

### Example 4: "URGENT: Fix production memory leak"

**Detected Type:** Emergency Hotfix

**Workflow Executed:**
```yaml
workflow: Emergency Hotfix
phases:
  1. master-orchestrator: Assess severity (CRITICAL)
  2. go-backend-developer: Implement fix (expedited)
  3. senior-code-reviewer: Quick review (15 min)
  4. cicd-tester: Fast-track deployment
  5. technical-documenter: Document hotfix
```

**Estimated Duration:** 1-2 hours

**Priority:** Override all other work

---

## Workflow Customization

### Adding Custom Workflows

To add a new workflow:

1. Define workflow structure following template
2. Identify trigger patterns
3. Select appropriate agents
4. Define quality gates
5. Set success criteria
6. Document in this file

### Modifying Existing Workflows

To modify a workflow:

1. Update phase definitions
2. Adjust quality thresholds (if justified)
3. Add/remove agents as needed
4. Update success criteria
5. Document rationale

---

## Monitoring & Metrics

### Workflow Metrics Tracked

For each workflow execution:
- Total duration
- Phase durations
- Agent scores
- Quality gate pass/fail
- Blocker count
- Iteration count (for failed gates)

### Success Rate Targets

- Feature Development: 90% first-pass success
- Bug Fix: 95% resolved within SLA
- Hotfix: 100% deployed within 2 hours
- Research: 100% actionable recommendations

---

## Version History

| Version | Date | Changes | Author |
|---------|------|---------|--------|
| 1.0.0 | 2025-10-31 | Initial workflow definitions | Claude Code |

---

## Next Steps

1. **Review workflows** with project team
2. **Test workflows** with sample requests
3. **Adjust thresholds** based on experience
4. **Add custom workflows** as needed
5. **Monitor success rates** and iterate

---

**Document Status:** Active
**Review Frequency:** Monthly
**Owner:** Claude Code Multi-Agent System
**Last Review:** 2025-10-31

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
