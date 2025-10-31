---
title: ORCHESTRATOR QUICK REFERENCE
type: technical-reference
description: Comprehensive documentation for orchestrator_quick_reference
audience:
- developers
- architects
- ai-systems
tags:
- orchestrator_quick_reference
- yaml
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - MASTER PROJECT STATUS
  - AGENT COORDINATION QUICK REFERENCE
  - CURRENT PHASE STATUS (PHASE 1)
  - PHASE 2 QUICK PREVIEW (Weeks 3-4)
  - MONITORING & METRICS DASHBOARD
  - CRITICAL PATH & DEPENDENCIES
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for orchestrator_quick_reference
language: yaml
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - MASTER PROJECT STATUS
  - AGENT COORDINATION QUICK REFERENCE
  - CURRENT PHASE STATUS (PHASE 1)
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GoMeta Orchestrator - Quick Reference Guide

**Role**: Chief Project Orchestrator & Multi-Agent Coordinator
**Project**: GoMeta v1.0.0 Code Generation Framework
**Timeline**: 10 weeks (5 phases)
**Team**: 3-4 people
**Status**: Phase 1 (Weeks 1-2) Starting 2025-10-29

---

## MASTER PROJECT STATUS

### Completion Progress

```text
Phase 1: Core Foundation          [=====..............]  10% complete (Oct 29 - Nov 9)
Phase 2: Essential Modules        [....................]   0% complete (Nov 12 - Nov 23)
Phase 3: Plugin System            [....................]   0% complete (Nov 26 - Dec 7)
Phase 4: Extension Modules        [....................]   0% complete (Dec 10 - Dec 21)
Phase 5: Testing & Polish         [....................]   0% complete (Dec 24 - Jan 4)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
TOTAL PROJECT                      [=====..............]  10%
```text

### Key Files for Orchestration

1. **ORCHESTRATION_STRATEGY.md** - Master strategy document
2. **PROJECT_STATUS_INITIAL.md** - Current status & metrics
3. **PHASE_1_DETAILED_TASKS.md** - Week-by-week task breakdown
4. **CLAUDE.md** - Development guidelines
5. **DEVELOPMENT_PHASES.md** - Original 5-phase plan

---

## AGENT COORDINATION QUICK REFERENCE

### Agent Roles & Responsibilities

| Agent | Role | Contact | Phase 1 Tasks |
|-------|------|---------|--------------|
| Product Manager | Task creation, acceptance criteria, prioritization | Daily standup | Create Phase 1 task specs |
| Architect Lead | Design, patterns, code review | PR reviews | Validate core enhancements |
| Senior Developer | Implementation, testing | Daily standup | Implement all Phase 1 core |
| Code Reviewer | Quality, patterns, test adequacy | PR reviews | Review all Phase 1 code |
| QA/Tester | Integration testing, pipeline | CI checks | Set up test framework |
| Documenter | API docs, guides, CLAUDE.md | Weekly updates | Add godoc & update guides |

### Communication Cadence

- **Daily Standup**: 10 AM PT (15 min) - What's done, what's next, blockers
- **Weekly Planning**: Friday 5 PM PT (30 min) - Week review & next week plan
- **Phase Completion**: Friday after each phase - Demo + retrospective (60 min)
- **Code Review**: <4 hour turnaround on PRs
- **Status Reports**: Friday 6 PM PT - Written + voice summary

---

## CURRENT PHASE STATUS (PHASE 1)

### Overview

**Objective**: Build robust core foundation for framework
**Duration**: 2 weeks (Oct 29 - Nov 9)
**Team**: 1 Senior Dev + 1 Code Reviewer + 1 Tester + 1 Documenter

### Epic Breakdown

| Epic | Tasks | Status | Est. Days | Owner |
|------|-------|--------|----------|-------|
| 1. Enhanced Context | 3 tasks (transactions, events, versioning) | 🟡 Ready | 4 | Dev |
| 2. Registry & Dependencies | 2 tasks (DAG, module state) | 🟡 Ready | 3 | Dev |
| 3. Configuration | 2 tasks (Viper, validation) | 🟡 Ready | 3 | Dev |
| 4. Error Handling | 3 tasks (types, aggregation, recovery) | 🟡 Ready | 5 | Dev |
| 5. Logging | 2 tasks (slog, context-aware) | 🟡 Ready | 3 | Dev |
| 6. Testing Infrastructure | 1 task (framework setup) | 🟡 Ready | 1 | QA |
| 7. Documentation | 2 tasks (godoc, CLAUDE.md) | 🟡 Ready | 3 | Doc |

**Total**: 15 tasks, ~10 business days

### Week 1 (Oct 29 - Nov 2) Planned Work

```text
Mon (Oct 29): Kickoff - Task 1.1 start
Tue-Wed: 1.1 continue, 1.2 start, T.1 setup
Thu-Fri: 1.1 complete, 1.2 continue, 1.3 start, D.1/D.2 start
```text

### Week 2 (Nov 5 - Nov 9) Planned Work

```text
Mon: 1.2 complete, 1.3 complete, 2.1 start, 4.1 start
Tue-Wed: 2.1 continue, 2.2 start, 3.1 start, 4.1 continue
Thu-Fri: Final tasks complete, tests passing, docs updated
EOW: Phase 1 completion review & demo
```text

### Success Criteria

- [ ] All 15 tasks completed
- [ ] Tests pass (80%+ coverage target)
- [ ] No race conditions (-race flag)
- [ ] Code reviewed
- [ ] CLAUDE.md updated
- [ ] Ready for Phase 2

---

## PHASE 2 QUICK PREVIEW (Weeks 3-4)

**Focus**: Implement core code generation pipeline

| Module | Owner | Key Outputs | Est. Time |
|--------|-------|------------|-----------|
| Parser | Dev | AST parsing, metadata extraction | 2 weeks |
| Template Engine | Dev | Template registry, inheritance | 1-2 weeks |
| Generator | Dev | Code generation, formatting | 1-2 weeks |

**Can Run in Parallel**: Parser + Template Engine can develop simultaneously
**Blocker for Phase 3**: Phase 2 must complete before plugins can work

---

## MONITORING & METRICS DASHBOARD

### Real-Time Metrics

```text
Current Phase Progress:       0% (Phase 1 just starting)
Completed Tasks:              0/15
In-Progress Tasks:            0/15
Blocked Tasks:                0/15
Test Coverage:                0% (baseline)
Code Quality Score:           N/A (yet to assess)
Team Velocity:                TBD (measure from Phase 1)
```text

### Phase 1 Target Metrics

```text
Code Written:                 1500-2000 LOC
Test Code:                    800-1200 LOC
Test Coverage Target:         80%+
Code Review Iterations:       1-2 per task
Estimated Completion Rate:    95%+ (buffer for issues)
```text

### What We're Tracking

- **Velocity**: Tasks/story points per week
- **Quality**: Test coverage %, code review feedback, bugs found
- **Efficiency**: Time per task, iteration count, rework rate
- **Timeline**: On-time delivery per phase
- **Team Health**: Blocker resolution time, satisfaction, skills

---

## CRITICAL PATH & DEPENDENCIES

### Phase 1 Dependency Chain

```text
T.1 (Test Framework) ← MUST BE FIRST
    ↓
Core Enhancements (1.1, 1.2, 1.3, 2.1, 2.2)
    ↓
Config System (3.1, 3.2)
    ↓
Error Handling (4.1, 4.2, 4.3)
    ↓
Logging (5.1, 5.2)
    ↓
Documentation (D.1, D.2)
    ↓
Phase 1 COMPLETE
```text

### Cross-Phase Dependencies

```text
Phase 1 ← must complete before Phase 2 starts
Phase 2 (Parser, Template, Generator) ← Phase 1 prereq
Phase 3 (Plugins) ← Phase 2 prereq
Phase 4 (Extensions) ← Phase 3 optional, Phase 2 required
Phase 5 (Testing/Docs) ← All previous must be ~90% complete
```text

---

## RISK DASHBOARD

### Current Risks

| Risk | Likelihood | Impact | Status | Mitigation |
|------|-----------|--------|--------|-----------|
| Schedule slippage | Medium | High | 🟢 Monitor | Daily standups, weekly checkpoints |
| Complexity exceeds estimates | Medium | Medium | 🟢 Monitor | Scope flexibility, break tasks smaller |
| Test coverage gaps | Medium | Low | 🟢 Monitor | Test-first development |
| Race condition bugs | Low | High | 🟢 Monitor | -race flag in CI, code review |
| Dependency issues | Low | Medium | 🟢 Monitor | Lock versions, vendor dependencies |

### Escalation Protocol

- **Daily**: Mention in standup if >30 min blocked
- **Immediate**: Page orchestrator if critical blocker
- **Weekly**: Discuss risks in planning meeting
- **If Risk Realizes**: Create mitigation task immediately

---

## QUICK DECISION FRAMEWORK

### When Task Takes Longer Than Estimated

1. Assess: Is it complexity or unforeseen dependency?
2. If complexity: Suggest breaking into smaller subtasks
3. If dependency: Identify and unblock
4. Update estimate, adjust phase timeline if needed
5. Escalate if impacts end-of-phase deadline

### When Blocker Detected

1. Identify root cause
2. Create hint document if it's a learning gap
3. Assign to right agent for unblocking
4. Provide clear guidance/examples
5. Resume work within 1 hour target

### When Test Coverage Below Target

1. Identify which areas lack coverage
2. Add tests immediately
3. Don't move forward with low coverage
4. Consider reducing scope vs. rushing tests

### When Code Review Has Issues

1. Developer addresses feedback
2. Resubmit for review
3. If >2 iterations: Pair program with reviewer
4. Don't merge until reviewer is satisfied

---

## WEEKLY RHYTHM

### Every Friday 6 PM PT - Status Report

**Format**: Write report + voice summary
**Contents**:

- Tasks completed (with ✅ status)
- In-progress tasks (with % complete)
- Metrics snapshot (coverage, velocity, etc.)
- Issues encountered & resolved
- Team health (blockers, satisfaction, skills)
- Next week plan (detailed tasks)
- Recommendations/concerns

**File Location**: `reports/weekly/YYYY-MM-DD.md`

**Voice Summary**: Use macOS `say -v Samantha -r 200`

### Every Phase End - Completion Review

**Format**: Demo + retrospective (60 min)
**Demo**: Show working features
**Review**: Metrics, test coverage, code quality
**Retrospective**: What went well, what to improve

---

## IMPORTANT FILE LOCATIONS

### Strategy & Planning

- `/Users/kousha/Sites/Local/GoMeta/ORCHESTRATION_STRATEGY.md` ← Master strategy
- `/Users/kousha/Sites/Local/GoMeta/PROJECT_STATUS_INITIAL.md` ← Initial assessment
- `/Users/kousha/Sites/Local/GoMeta/PHASE_1_DETAILED_TASKS.md` ← Week-by-week breakdown
- `/Users/kousha/Sites/Local/GoMeta/DEVELOPMENT_PHASES.md` ← Original 5-phase plan

### Development Guidelines

- `/Users/kousha/Sites/Local/GoMeta/CLAUDE.md` ← Development instructions (UPDATE THIS!)
- `/Users/kousha/Sites/Local/GoMeta/ARCHITECTURE.md` ← Architecture overview
- `/Users/kousha/Sites/Local/GoMeta/MODULES.md` ← Module system docs

### Code

- `/Users/kousha/Sites/Local/GoMeta/GoMeta/core/` ← Core foundation (Phase 1 focus)
- `/Users/kousha/Sites/Local/GoMeta/GoMeta/modules/` ← Modules (Phase 2+)
- `/Users/kousha/Sites/Local/GoMeta/GoMeta/main.go` ← Entry point

### Reports

- `reports/weekly/YYYY-MM-DD.md` ← Weekly status (create new each Friday)
- `reports/phases/phase-1-completion.md` ← Phase completion reviews
- `reports/final/project-complete.md` ← Final report (at end)

### Hints & Learnings

- `hints/topic-name.md` ← Problem solutions & learnings (reference for future)

---

## COMMAND CHECKLISTS

### Start of Phase

- [ ] Create kanban board for phase
- [ ] Assign all tasks to team members
- [ ] Hold kickoff meeting
- [ ] Review success criteria
- [ ] Identify any blockers upfront

### During Phase (Daily)

- [ ] Run standup (15 min)
- [ ] Check for blockers
- [ ] Monitor PR reviews
- [ ] Track progress against timeline
- [ ] Adjust if needed

### End of Day (Lead Dev)

- [ ] Commit progress to git
- [ ] Update task status
- [ ] Note any blockers
- [ ] Plan tomorrow's work

### End of Week (Friday)

- [ ] Compile weekly status report
- [ ] Run voice summary
- [ ] Calculate metrics
- [ ] Plan next week
- [ ] Share report with team

### End of Phase

- [ ] Run full phase review
- [ ] Demo all working features
- [ ] Verify test coverage
- [ ] Code quality check
- [ ] Document lessons learned
- [ ] Plan next phase kickoff

---

## CONTACT & ESCALATION

### Daily Support

- **Blocker**: Mention in standup immediately
- **Question**: Slack or mention in standup
- **Code Review**: Create PR, tag reviewer
- **Help Needed**: Create issue with context

### Weekly Sync

- **Friday 5 PM PT**: Phase planning meeting
- **Friday 6 PM PT**: Status report generation
- **Monday 10 AM PT**: Next week kickoff

### Critical Issues

- **High Priority**: Contact immediately (same day)
- **Medium Priority**: Raise in standup
- **Low Priority**: Add to next week plan

---

## PROJECT SUCCESS DEFINITION

### Phase 1 Success (Nov 9)

✅ All 15 core tasks complete
✅ Tests passing (80%+ coverage)
✅ No race conditions
✅ Documentation updated
✅ Team ready for Phase 2

### Phase 2 Success (Nov 23)

✅ Parser working (100+ files/sec)
✅ Templates + generator functional
✅ End-to-end demo working
✅ Tests passing (70%+ coverage)

### Phase 3 Success (Dec 7)

✅ Plugin system loaded
✅ RPC communication stable
✅ Hot reload working
✅ Example plugins functional

### Phase 4 Success (Dec 21)

✅ 4 extension modules working
✅ Real-world example complete
✅ Integration tests passing

### Phase 5 Success (Jan 4)

✅ 80%+ test coverage achieved
✅ Complete documentation
✅ v1.0.0 ready for release
✅ Team celebration!

---

## DOCUMENT VERSION & UPDATES

**This Quick Reference**:

- Version: 1.0
- Created: 2025-10-29
- Last Updated: 2025-10-29
- Next Update: 2025-11-02 (after first week progress)
- Review Schedule: Every Friday before status report

**Related Documents**:

- ORCHESTRATION_STRATEGY.md (comprehensive)
- PROJECT_STATUS_INITIAL.md (detailed assessment)
- PHASE_1_DETAILED_TASKS.md (week-by-week)

---

**Keep this file open while orchestrating. Update weekly with current status.**

Use this as your dashboard for quick decisions and status checks.
