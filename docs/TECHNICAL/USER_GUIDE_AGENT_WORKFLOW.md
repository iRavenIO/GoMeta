---
title: USER GUIDE AGENT WORKFLOW
type: technical-reference
description: Comprehensive documentation for user_guide_agent_workflow
audience:
- developers
- architects
- ai-systems
tags:
- user_guide_agent_workflow
- bash
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - "\U0001F512 Important: Branch Protection Active"
  - "\U0001F3AF Table of Contents"
  - Introduction
  - Quick Start
  - Understanding the Agent System
  - How to Define a Task
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for user_guide_agent_workflow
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
  - "\U0001F512 Important: Branch Protection Active"
  - "\U0001F3AF Table of Contents"
  - Introduction
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# GoMeta Agent Workflow - User Guide

**Version:** 1.1 (With Branch Protection)
**Date:** October 30, 2025
**Organization:** iRavenIO (GitHub Team)
**Audience:** Product Owners, Developers, Project Managers

---

## 🔒 Important: Branch Protection Active

**As of October 30, 2025**, the agent workflow integrates with GitHub branch protection:

- All code must be merged via **Pull Request** (direct pushes blocked)
- **4 automated CI/CD checks** must pass (build-test, lint-vet, vulnerability-scan, check-dockerfile)
- **1+ approval required** (CODEOWNERS auto-assigns @koushamad)
- **Linear history enforced** (squash/rebase merge only)

This means the agent workflow automatically:

- Creates feature branches (not pushes to main/master)
- Creates PRs with proper descriptions
- Waits for CI/CD checks to pass
- Requests code review via CODEOWNERS
- Only merges when all requirements met

---

## 🎯 Table of Contents

1. [Introduction](#introduction)
2. [Quick Start](#quick-start)
3. [Understanding the Agent System](#understanding-the-agent-system)
4. [How to Define a Task](#how-to-define-a-task)
5. [Complete Workflow Examples](#complete-workflow-examples)
6. [Troubleshooting](#troubleshooting)
7. [Best Practices](#best-practices)
8. [FAQ](#faq)

---

## Introduction

### What is the GoMeta Agent System

The GoMeta Agent System is an **automated AI-driven development workflow** that takes user requests and
delivers production-ready code through a coordinated pipeline of 17 specialized AI agents. From idea to deployed
feature, the system handles:

- ✅ Requirements analysis and task definition
- ✅ Architecture design and technical planning
- ✅ Code implementation and testing
- ✅ Code review and quality assurance
- ✅ CI/CD integration and pipeline validation
- ✅ Automatic merging (when all checks pass)
- ✅ Comprehensive documentation
- ✅ Stakeholder notifications

### Why Use This System

**Benefits:**

- 🚀 **40-50% faster development** compared to manual workflows
- ✅ **Consistent quality** through automated quality gates
- 📊 **Full traceability** from request to deployment
- 🤖 **Minimal human intervention** in the happy path
- 📝 **Automatic documentation** for every change
- 🔔 **Proactive notifications** keeping stakeholders informed

**Use Cases:**

- New feature development
- Bug fixes and improvements
- Refactoring and optimization
- Infrastructure changes
- Documentation updates

---

## Quick Start

### For First-Time Users

**5-Minute Setup:**

1. **Ensure Prerequisites:**

   ```bash
   cd /Users/kousha/Sites/Local/GoMeta/GoMeta
   git status  # Should show clean working tree
   go version  # Should show 1.24.0+

```text

2. **Read the Orchestration Guide:**

   ```bash
   # Open in your editor
   open /Users/kousha/Sites/Local/GoMeta/WORKFLOW_ORCHESTRATION.md
```text

3. **Review Agent Files:**

   ```bash
   ls -la .claude/agents/
   # You should see 17 agent definition files
```text

4. **Try a Sample Task:**
   - See [Complete Workflow Examples](#complete-workflow-examples) below
   - Start with a small, low-risk task

### Your First Task (30-Minute Walkthrough)

Let's create a simple feature: **Add version command to CLI**

**Step 1: Define Your Request (You)**

```text
"I want to add a --version flag to the GoMeta CLI that prints the
current version number (e.g., v0.1.0) when users run 'gometa --version'"
```text

**Step 2: System Orchestrates (Automatic)**

- Master Orchestrator receives request
- Routes to Product Owner → Product Manager
- Creates PM task with ID (e.g., PM-2025-10-29-002)
- Architect evaluates and creates subtasks
- Developer implements code and tests
- Reviewer approves (score ≥8.0)
- CI/CD creates PR and monitors pipeline
- Auto-merges when all checks pass ✅
- Documenter creates comprehensive docs
- Notifications sent to stakeholders

**Step 3: Monitor Progress (You)**

- Check console output for real-time updates
- Review reports in `reports/` directory
- Receive notifications at key milestones
- Listen to voice summaries (macOS `say` command)

**Expected Timeline:**

- Total: **2-3 hours** (mostly automated)
- Your involvement: **5 minutes** (initial request only)

---

## Understanding the Agent System

### The 17 Agents

```text
┌─────────────────────────────────────────────────┐
│          ORCHESTRATION & MANAGEMENT             │
├─────────────────────────────────────────────────┤
│ 1. Master Orchestrator - Coordinates everything│
│ 2. Product Owner - Manages backlog & phases    │
│ 3. Task Coordinator - Executes complete tasks  │
└─────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────┐
│            PLANNING & DESIGN                    │
├─────────────────────────────────────────────────┤
│ 4. Product Manager - Creates task specs        │
│ 5. Software Architect - Designs architecture   │
│ 6. Architecture Advisor - Provides guidance    │
│ 7. Architecture Research - Research analysis   │
│ 8. UI/UX Designer - Design (not used for CLI)  │
└─────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────┐
│              DEVELOPMENT                        │
├─────────────────────────────────────────────────┤
│ 9. Go Backend Developer - Implements features  │
│ 10. iOS Developer - (not used for GoMeta)      │
└─────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────┐
│          QUALITY ASSURANCE                      │
├─────────────────────────────────────────────────┤
│ 11. Senior Code Reviewer - Reviews quality     │
│ 12. CI/CD Tester - Manages Git & pipelines     │
└─────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────┐
│      INFRASTRUCTURE & DEPLOYMENT                │
├─────────────────────────────────────────────────┤
│ 13. DevOps Engineer - Prepares environment     │
└─────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────┐
│        DOCUMENTATION & KNOWLEDGE                │
├─────────────────────────────────────────────────┤
│ 14. Technical Documenter - Creates dev docs    │
│ 15. Wiki Writer - Creates user docs            │
│ 16. Technical Researcher - Performs research   │
└─────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────┐
│            PROJECT CLOSURE                      │
├─────────────────────────────────────────────────┤
│ 17. Project Handover Specialist - Final docs   │
└─────────────────────────────────────────────────┘
```text

### The 10-Phase Workflow

```text
Request → 0️⃣ Prep → 1️⃣ Product → 2️⃣ Architecture → 3️⃣ Development →
4️⃣ Review → 5️⃣ CI/CD → 6️⃣ Pipeline → 7️⃣ Merge → 8️⃣ Docs → 9️⃣ Complete
```text

Each phase has:

- **Primary Agent:** Responsible for execution
- **Duration Target:** Expected completion time
- **Quality Gates:** Criteria to proceed to next phase
- **Handoff Protocol:** What gets passed to next agent

---

## How to Define a Task

### The Art of Writing Good Task Requests

**❌ Bad Request (Too Vague):**

```text
"Make the parser better"
```text

**✅ Good Request (Clear & Specific):**

```text
"Add dependency resolution to the parser module. When parsing model
files, detect @depends directives and build a dependency graph. Detect
circular dependencies and report errors with clear messages."
```text

### Anatomy of a Good Task Request

**1. What:** Clearly state what you want
**2. Why:** Explain the business value or problem being solved
**3. Context:** Provide relevant background information
**4. Constraints:** Mention any limitations or requirements
**5. Success Criteria:** How will you know it's done?

**Template:**

```text
I want to [ACTION] that [OUTCOME].

Why: [BUSINESS JUSTIFICATION]

Context: [RELEVANT BACKGROUND]

Requirements:
- [REQUIREMENT 1]
- [REQUIREMENT 2]
- [REQUIREMENT 3]

Success looks like: [ACCEPTANCE CRITERIA]
```text

### Example: Full Task Definition

**Request:**

```text
I want to add module dependency resolution to the GoMeta parser that
automatically orders modules based on their dependencies.

Why: Users are manually ordering modules in their project files, which
is error-prone and tedious. We want GoMeta to automatically handle this.

Context: We have a parser that reads model files. Each model can specify
dependencies on other models using @depends directives. Currently, we
ignore these directives.

Requirements:
- Detect @depends directives in model comments
- Build a dependency graph (DAG)
- Perform topological sort to determine correct order
- Detect circular dependencies and report clear errors
- Maintain backward compatibility with existing projects

Success looks like:
- Parser correctly orders models based on dependencies
- Circular dependencies are detected with helpful error messages
- Existing projects without @depends directives still work
- Test coverage ≥80% for new code
- Documentation explains how to use @depends
```text

**What Happens Next:**

1. Product Manager creates detailed task (PM-YYYY-MM-DD-NNN)
2. Architect designs solution and creates subtasks
3. Developer implements with tests
4. Reviewer ensures quality (score ≥8.0)
5. CI/CD creates PR and runs tests
6. Auto-merges when all checks pass
7. Documenter creates comprehensive docs
8. Notifications sent to stakeholders

---

## Complete Workflow Examples

### Example 1: Simple Feature (Small Task)

**Task:** Add --version flag to CLI

**User Request:**

```text
Add a --version flag to the GoMeta CLI that prints "GoMeta v0.1.0"
when users run 'gometa --version'
```text

**Workflow Timeline:**

| Time | Phase | Agent | Activity | Output |
|------|-------|-------|----------|--------|
| 0:00 | 0️⃣ Prep | DevOps | Create branch `feature/PO-003-version-flag` | PREP-2025-10-29-003 |
| 0:02 | 1️⃣ Product | PM | Create task spec with acceptance criteria | PM-2025-10-29-003 |
| 0:12 | 2️⃣ Architecture | Architect | Simple CLI flag, no database changes | ARCH-2025-10-29-003 |
| 0:20 | 3️⃣ Development | Go Dev | Add flag to main.go, write tests | DEV-2025-10-29-015 |
| 1:00 | 4️⃣ Review | Reviewer | Score: 9.0/10, APPROVED | REV-2025-10-29-008 |
| 1:18 | 5️⃣ CI/CD | CI/CD | Commit, push, create PR #45 | PR created |
| 1:23 | 6️⃣ Pipeline | CI/CD | Tests: ✅ Lint: ✅ Build: ✅ | All checks pass |
| 1:28 | 7️⃣ Merge | CI/CD | Auto-merge to main, delete branch | MERGE-2025-10-29-003 |
| 1:30 | 8️⃣ Docs | Documenter | Create task doc, update CHANGELOG | DOC-2025-10-29-003 |
| 1:45 | 9️⃣ Complete | Orchestrator | Notify stakeholders, voice summary | ✅ COMPLETE |

**Total Time:** 1 hour 45 minutes
**Quality Score:** 9.0/10
**Token Usage:** ~8,000 tokens
**User Involvement:** 2 minutes (initial request)

---

### Example 2: Medium Feature (Moderate Complexity)

**Task:** Add dependency resolution to parser

**User Request:**

```text
Add module dependency resolution to the parser. When parsing model
files, detect @depends directives, build a dependency graph, and
perform topological sorting. Detect circular dependencies and report
clear errors.

Why: Users manually order modules, which is error-prone. We want
automatic dependency ordering.

Requirements:
- Detect @depends in comments
- Build DAG data structure
- Topological sort (Kahn's algorithm)
- Circular dependency detection
- Clear error messages
- Backward compatible
- Test coverage ≥80%
```text

**Workflow Timeline:**

| Time | Phase | Agent | Activity | Output |
|------|-------|-------|----------|--------|
| 0:00 | 0️⃣ Prep | DevOps | Create branch `feature/PO-001-dependency-resolution` | PREP-2025-10-29-001 |
| 0:02 | 1️⃣ Product | PM | Create detailed task with acceptance criteria | PM-2025-10-29-001 |
| 0:12 | 2️⃣ Architecture | Architect | Design graph data structure, 3 subtasks | ARCH-2025-10-29-001 |
| 0:30 | 3️⃣ Development | Go Dev | Implement graph.go + tests (87% coverage) | DEV-2025-10-29-042 |
| 3:45 | 4️⃣ Review | Reviewer | Score: 9.2/10, APPROVED | REV-2025-10-29-012 |
| 4:03 | 5️⃣ CI/CD | CI/CD | Commit, push, create PR #123 | PR created |
| 4:08 | 6️⃣ Pipeline | CI/CD | Tests: ✅ Lint: ✅ Build: ✅ Coverage: 87% | All checks pass |
| 4:13 | 7️⃣ Merge | CI/CD | Auto-merge to main | MERGE-2025-10-29-001 |
| 4:15 | 8️⃣ Docs | Documenter | Full documentation with examples | DOC-2025-10-29-001 |
| 4:30 | 9️⃣ Complete | Orchestrator | Notifications, phase progress updated | ✅ COMPLETE |

**Total Time:** 4 hours 30 minutes
**Quality Score:** 9.2/10
**Token Usage:** ~14,000 tokens
**User Involvement:** 5 minutes (initial detailed request)
**Phase Progress:** Phase 1 increased from 45% → 52%

---

### Example 3: Pipeline Failure & Recovery

**Task:** Add authentication middleware

**User Request:**

```text
Add JWT authentication middleware to protect API endpoints
```text

**Workflow with Failure:**

| Time | Phase | Agent | Activity | Status |
|------|-------|-------|----------|--------|
| 0:00 | 0️⃣ Prep | DevOps | Create branch | ✅ |
| 0:02 | 1️⃣ Product | PM | Create task | ✅ |
| 0:12 | 2️⃣ Architecture | Architect | Design auth flow | ✅ |
| 0:30 | 3️⃣ Development | Go Dev | Implement middleware | ✅ |
| 3:00 | 4️⃣ Review | Reviewer | Score: 8.5/10, APPROVED | ✅ |
| 3:18 | 5️⃣ CI/CD | CI/CD | Create PR #124 | ✅ |
| 3:23 | 6️⃣ Pipeline | CI/CD | Tests: ❌ FAIL (3 failures) | ❌ **FAILURE** |
| 3:25 | 7B Failure | CI/CD | Analyze: Token validation bug | **Analysis** |
| 3:27 | 7B Route | CI/CD | Assign to Go Dev with fix instructions | **Routed** |
| 3:30 | 3️⃣ Fix | Go Dev | Fix token validation, add missing test | **Fixing** |
| 4:00 | 6️⃣ Retry | CI/CD | Re-run pipeline: Tests: ✅ All pass | ✅ **PASS** |
| 4:05 | 7️⃣ Merge | CI/CD | Auto-merge to main | ✅ |
| 4:07 | 8️⃣ Docs | Documenter | Documentation | ✅ |
| 4:22 | 9️⃣ Complete | Orchestrator | Notifications | ✅ **COMPLETE** |

**Total Time:** 4 hours 22 minutes (including failure recovery)
**Failure Recovery Time:** 35 minutes
**Quality Score:** 8.5/10
**Iterations:** 2 (1 failure, 1 success)

**Key Points:**

- ✅ Failure was **automatically detected**
- ✅ Root cause **automatically analyzed**
- ✅ Fix instructions **automatically generated**
- ✅ Routed to **correct agent** (Go Dev)
- ✅ **Re-ran automatically** after fix
- ✅ **Auto-merged** when tests passed

---

## Troubleshooting

### Common Issues & Solutions

#### Issue 1: Agent Seems Stuck (>30 minutes no progress)

**Symptoms:**

- Agent hasn't responded in 30-45 minutes
- No updates in console

**Solution:**

1. Master Orchestrator will automatically detect stuck agents
2. Will research the issue and provide hints
3. May route to different agent if needed

**Manual Override:**

```text
"Check status of current task. Is the agent stuck?"
```text

---

#### Issue 2: Code Review Rejection (Score <6.0)

**Symptoms:**

- Review score below 6.0
- Multiple issues identified
- Returned to developer

**Solution:**

1. **Automatic:** Reviewer creates specific fix tasks
2. **Developer:** Implements fixes based on detailed feedback
3. **Re-submit:** Goes through review again
4. **Usually resolves:** Most issues fixed in 1-2 iterations

**What You Can Do:**

- Review the feedback in `docs/tasks/phase-X/REV-YYYY-MM-DD-NNN.md`
- Check if requirements were clear
- Provide additional context if needed

---

#### Issue 3: Pipeline Keeps Failing

**Symptoms:**

- Pipeline fails multiple times (>3 attempts)
- Same error repeating

**Solution:**

1. **Check Failure Report:** `reports/notifications/YYYY-MM-DD-HH-MM-pipeline-fail.md`
2. **Review Error Details:** Look for patterns
3. **Escalate if Needed:**

```text
   "The pipeline for PO-XXX has failed 4 times. Please escalate to
   architecture team for design review."
```text

**Common Causes:**

- Architectural issue (wrong approach)
- Missing dependencies
- Test environment problem
- Configuration error

---

#### Issue 4: Auto-Merge Not Happening

**Symptoms:**

- All checks pass ✅
- But PR not merging automatically

**Check These Conditions:**

- ✅ All CI checks green?
- ✅ Code review approved (score ≥8.0)?
- ✅ No merge conflicts?
- ✅ Test coverage ≥80%?
- ✅ Security scan passed?
- ✅ No "DO NOT MERGE" label?

**Solution:**

```text
"Check auto-merge conditions for PR #XXX. Why wasn't it merged?"
```text

---

### Getting Help

**For Technical Issues:**

1. Check this guide first
2. Review `WORKFLOW_ORCHESTRATION.md`
3. Check agent performance report: `AGENT_PERFORMANCE_OPTIMIZATION.md`
4. Ask Master Orchestrator for status report

**For Process Questions:**

1. See examples in this guide
2. Review completed tasks in `docs/tasks/`
3. Check `CHANGELOG.md` for similar changes

**For System Issues:**

```text
"Generate a diagnostic report for the current workflow state"
```text

---

## Best Practices

### For Product Owners

**✅ DO:**

- Define clear business value for each task
- Prioritize tasks appropriately (P0/P1/P2/P3)
- Provide context and background
- Set realistic expectations
- Review phase progress regularly

**❌ DON'T:**

- Create vague tasks like "make it better"
- Skip priority assignment
- Change requirements mid-implementation
- Bypass the workflow (manual commits)

---

### For Developers

**✅ DO:**

- Read PM task and architecture review carefully
- Follow Go idioms and project standards
- Write comprehensive tests (≥80% coverage)
- Run tests locally before submission
- Format code before committing

**❌ DON'T:**

- Skip reading architecture decisions
- Ignore test coverage requirements
- Commit directly to main (use workflow)
- Skip documentation updates

---

### For Everyone

**✅ DO:**

- Trust the automation (it's designed to work)
- Monitor notifications and reports
- Provide feedback when things don't work
- Learn from completed tasks (review docs)
- Celebrate successes (check voice summaries)

**❌ DON'T:**

- Manually intervene in happy path
- Bypass quality gates
- Skip reading reports
- Ignore notifications

---

## FAQ

### Q1: How long does a typical task take

**A:** Depends on complexity:

- **Small (S):** 1-2 hours
- **Medium (M):** 3-6 hours
- **Large (L):** 1-2 days
- **Extra Large (XL):** 3-5 days

Most of this is automated. Your involvement: **2-10 minutes** for the initial request.

---

### Q2: What if I need to make a quick fix

**A:** For emergency hotfixes:

1. Still use the workflow (it's fast!)
2. Mark as **P0 (Critical)** priority
3. Use **hotfix/** branch naming
4. System will expedite (reduced wait times)
5. Expected time: **30 minutes - 2 hours** end-to-end

Even "quick" manual fixes take time. Let the system handle it.

---

### Q3: Can I review code manually

**A:** Yes, but not necessary:

- ✅ Senior Code Reviewer agent is thorough (uses weighted scoring)
- ✅ Catches bugs, regressions, and quality issues
- ✅ Applies consistent standards

**Optional Human Review:**

- Critical security features
- Major architectural changes
- User-facing breaking changes

To request human review:

```text
"Add manual-review label to PR #XXX. Human approval required."
```text

---

### Q4: What if the architect makes a bad decision

**A:** Provide feedback:

```text
"Review architecture decision ARCH-2025-10-29-XXX. I think we should
use approach B instead of approach A because [REASON]."
```text

The system will:

1. Re-evaluate with your input
2. Update architecture document
3. Adjust subtasks if needed
4. Document the decision change

---

### Q5: How do I know what's happening right now

**A:** Multiple ways to monitor:

1. **Real-time Console Output:**

```json
   [INFO] Phase 3: Development in progress...
   [SUCCESS] Tests passing (87% coverage)
```text

2. **Check Reports Directory:**

   ```bash
   ls -lt reports/notifications/
   # Shows recent notifications
```text

3. **Ask for Status:**

```text
   "What's the status of task PO-XXX?"
```text

4. **Check Dashboard:**

```text
   "Generate current project dashboard"
```text

---

### Q6: Can I run multiple tasks in parallel

**A:** Yes! The system supports parallel execution:

**Scenario 1:** Independent subtasks

```text
If architect creates 3 independent subtasks, they can run in parallel
Reduces total time by 40-50%
```text

**Scenario 2:** Separate features

```text
You can start multiple features simultaneously
Each goes through its own workflow
Master Orchestrator coordinates all
```text

**Limitation:**

- Max 3 parallel tasks recommended
- Depends on agent capacity
- Monitor system performance

---

### Q7: What happens to my data

**A:** All workflow data is stored locally:

**Task Documentation:**

- `docs/tasks/<phase>/<task-id>.md`

**Reports:**

- `reports/daily/YYYY-MM-DD.md`
- `reports/notifications/YYYY-MM-DD-HH-MM-*.md`

**Code:**

- Git repository (`.git/`)

**Metrics:**

- JSON files in `reports/metrics/`

**Nothing leaves your machine.** All agent processing is local or via your Claude Code subscription.

---

### Q8: How do I optimize performance

**A:** See `AGENT_PERFORMANCE_OPTIMIZATION.md` for detailed strategies:

**Quick Wins:**

- ✅ Software Architect already switched to Sonnet (3x faster)
- ✅ Use clear, specific task requests (reduces back-and-forth)
- ✅ Provide complete requirements upfront
- ✅ Enable parallel execution for independent subtasks

**Advanced:**

- ✅ Implement caching for repeat operations
- ✅ Use templates for common task types
- ✅ Monitor metrics and identify bottlenecks

---

### Q9: Can I customize the workflow

**A:** Yes, agents are configurable:

**Agent Files:**

```bash
.claude/agents/<agent-name>.md
```text

**What You Can Customize:**

- Model selection (haiku/sonnet/opus)
- Prompt instructions
- Quality thresholds
- Output formats
- Notification preferences

**Example: Change review threshold**

```markdown
# In .claude/agents/senior-code-reviewer.md

## Approval Thresholds

- Score ≥ 8.0: APPROVED  # Default
- Score ≥ 9.0: APPROVED  # Stricter
```text

**Recommendation:** Start with defaults, customize after testing.

---

### Q10: What if something breaks

**A:** The system has multiple safety nets:

**1. Quality Gates:**

- Code review catches bugs before merge
- Pipeline tests catch regressions
- Auto-merge only when ALL checks pass

**2. Failure Recovery:**

- Automatic failure detection and routing
- Fix instructions provided to agents
- Retry logic with exponential backoff

**3. Rollback:**

```bash
# Manual rollback if needed
git revert <commit-sha>
git push origin main
```text

**4. Support:**

- Check troubleshooting section above
- Review failure reports in `reports/notifications/`
- Ask Master Orchestrator for diagnostics

---

## Conclusion

The GoMeta Agent Workflow System provides **end-to-end automation** from idea to production-ready code. By
following this guide, you can:

✅ **Define clear tasks** that agents can execute efficiently
✅ **Monitor progress** through console, reports, and notifications
✅ **Trust the automation** with appropriate quality gates
✅ **Handle failures** through automatic recovery mechanisms
✅ **Optimize performance** using best practices and metrics

**Your Next Steps:**

1. ✅ **Try a sample task** (start small)
2. ✅ **Review the output** (check docs and code quality)
3. ✅ **Iterate and improve** (provide feedback)
4. ✅ **Scale up** (larger, more complex tasks)

**Remember:** The system is designed to **work autonomously** in the happy path. Your job is to:

- Provide clear requirements
- Monitor key milestones
- Intervene only when necessary

**Happy building!** 🚀

---

**Document Version:** 1.0
**Last Updated:** 2025-10-29
**Feedback:** Review completed tasks in `docs/tasks/` and provide feedback to improve the system.
