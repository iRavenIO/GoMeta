---
title: "Workflow Quick Reference Guide"
type: "quick-reference"
description: "Fast reference for triggering and using GoMeta workflows with Claude Code"
status: "published"
version: "1.0.0"
last_updated: "2025-10-31"
created: "2025-10-31"
updated: "2025-11-04"
tags:
  - "workflows"
  - "quick-reference"
  - "claude"
  - "automation"
audience:
  - "developers"
  - "ai-systems"
complexity: "beginner"
---

# GoMeta Workflow Quick Reference

Quick guide for triggering workflows with Claude Code. For complete workflow details, see [WORKFLOWS.md](./WORKFLOWS.md).

---

## How to Trigger Workflows

Simply state your request naturally. Claude Code will automatically:
1. Detect the workflow type
2. Generate execution plan
3. Launch appropriate agents
4. Report results with quality scores

---

## Workflow Trigger Phrases

### Feature Development
**Phrases:**
- "Add [feature name]"
- "Implement [functionality]"
- "Create [new module/component]"
- "Build [feature description]"

**Example:**
```
"Add a new validation module for struct annotations"
```

**Workflow:** Feature Development (7 phases, ~6 hours)

**Agents:**
- product-manager → software-architect → go-backend-developer
- → senior-code-reviewer → cicd-tester → technical-documenter
- → master-orchestrator (final report)

---

### Bug Fix
**Phrases:**
- "Fix [issue description]"
- "Bug in [component]"
- "Issue with [functionality]"
- "Broken [feature]"

**Example:**
```
"Fix the circular dependency error in the parser module"
```

**Workflow:** Bug Fix (6 phases, ~2 hours)

**Agents:**
- product-manager → software-architect/developer → developer
- → senior-code-reviewer → cicd-tester → technical-documenter

---

### Research & Investigation
**Phrases:**
- "Research [topic]"
- "Investigate [technology/approach]"
- "Compare [option A] vs [option B]"
- "What's the best way to [problem]"
- "How should we [decision]"

**Example:**
```
"Research best practices for Go plugin hot reload"
```

**Workflow:** Research & Investigation (4 phases, ~4 hours)

**Agents:**
- technical-researcher || architecture-research (parallel)
- → software-architect → architecture-advisor
- → handover-document-generator

---

### Code Review
**Phrases:**
- "Review [code/PR]"
- "Assess quality of [component]"
- "Check [implementation]"

**Example:**
```
"Review the implementation in modules/parser/"
```

**Workflow:** Code Review (2 phases, ~1 hour)

**Agents:**
- senior-code-reviewer → master-orchestrator (report)

---

### Refactoring
**Phrases:**
- "Refactor [component]"
- "Optimize [code]"
- "Improve [implementation]"
- "Clean up [module]"

**Example:**
```
"Refactor the context module to reduce complexity"
```

**Workflow:** Refactoring (4 phases, ~4 hours)

**Agents:**
- software-architect → go-backend-developer
- → senior-code-reviewer → cicd-tester

---

### Infrastructure & Deployment
**Phrases:**
- "Deploy [component]"
- "Set up [infrastructure]"
- "Configure [CI/CD/K8s/Docker]"
- "Create [monitoring/pipeline]"

**Example:**
```
"Set up Kubernetes deployment for GoMeta"
```

**Workflow:** Infrastructure & Deployment (4 phases, ~6 hours)

**Agents:**
- software-architect → devops-infrastructure-engineer
- → cicd-tester → technical-documenter

---

### Documentation
**Phrases:**
- "Document [feature]"
- "Write guide for [topic]"
- "Create documentation for [component]"
- "Update docs for [feature]"

**Example:**
```
"Document the new plugin system architecture"
```

**Workflow:** Documentation (2 phases, ~2 hours)

**Agents:**
- technical-documenter || wiki-documentation-writer (parallel)

---

### Emergency Hotfix
**Phrases:**
- "URGENT: [issue]"
- "CRITICAL: [problem]"
- "Production down: [cause]"
- "HOTFIX: [description]"

**Example:**
```
"URGENT: Fix memory leak in production parser"
```

**Workflow:** Emergency Hotfix (5 phases, ~1 hour)

**Priority:** Overrides all other work

**Agents:**
- master-orchestrator → developer (expedited)
- → senior-code-reviewer (15 min) → cicd-tester (fast-track)
- → technical-documenter

---

### Task Execution
**Phrases:**
- "Start PO-###"
- "Execute task PO-###"
- "Begin PO-###"
- "Work on PO-###"

**Example:**
```
"Start PO-034"
```

**Workflow:** Task Execution (varies by task)

**Agent:**
- task-coordinator (orchestrates all necessary agents)

---

### Project Maintenance
**Phrases:**
- "Update dependencies"
- "Run maintenance"
- "Clean up project"
- "Sync project status"

**Example:**
```
"Update Go dependencies and run tests"
```

**Workflow:** Project Maintenance (5 phases, ~4 hours)

**Agents:**
- product-owner-backlog-manager → go-backend-developer
- → technical-documenter

---

## Quality Score Reference

Every workflow produces quality scores (0-10 scale):

| Score | Meaning | Action |
|-------|---------|--------|
| 10/10 | Perfect | Approve immediately |
| 9/10 | Excellent | Minor optional improvements |
| 8/10 | Good | Meets standards, approve |
| 7/10 | Acceptable | Review improvements, may approve |
| 6/10 | Below standard | Requires improvements |
| ≤5/10 | Failing | Major rework needed |

### Quality Gates (Blocking Thresholds)

- **Architecture:** Minimum 7/10 (blocks if < 7)
- **Implementation:** Minimum 7/10 (blocks if < 7)
- **Code Review:** Minimum 8/10 (blocks if < 8)
- **CI/CD:** Must be 10/10 (blocks if any failure)
- **Test Coverage:** Minimum 80% (blocks if < 80%)

---

## Workflow Status Tracking

### During Execution

You'll see phase-by-phase updates:
```
✅ Phase 1: Requirements Definition (9/10) - Complete
🔄 Phase 2: Technical Design - In Progress
⏳ Phase 3: Implementation - Pending
⏳ Phase 4: Code Review - Pending
```

### Completion Report

Final report includes:
- All phase scores
- Overall workflow score
- Quality gate results
- Deliverables produced
- Follow-up actions (if any)

---

## Common Workflow Patterns

### 1. Simple Feature (No UI, Backend Only)

**Request:** "Add logging to the parser module"

**Flow:**
```
product-manager (15 min)
  ↓
software-architect (30 min)
  ↓
go-backend-developer (2 hours)
  ↓
senior-code-reviewer (30 min)
  ↓
cicd-tester (20 min)
  ↓
technical-documenter (30 min)
```

**Total:** ~4 hours

---

### 2. Complex Feature (Backend + iOS)

**Request:** "Add biometric authentication with backend API"

**Flow:**
```
product-manager (30 min)
  ↓
software-architect (1 hour)
  ↓
┌─────────────────┴─────────────────┐
│                                   │
go-backend-developer (3 hours)     ios-swiftui-developer (3 hours)
│                                   │
└─────────────────┬─────────────────┘
  ↓
senior-code-reviewer (1 hour)
  ↓
cicd-tester (30 min)
  ↓
technical-documenter (1 hour)
```

**Total:** ~7 hours (some parallel work)

---

### 3. Quick Bug Fix

**Request:** "Fix NPE in context.Get() method"

**Flow:**
```
product-manager (10 min)
  ↓
go-backend-developer (30 min)
  ↓
senior-code-reviewer (15 min)
  ↓
cicd-tester (10 min)
  ↓
technical-documenter (10 min)
```

**Total:** ~1.5 hours

---

### 4. Research Question

**Request:** "What's the best approach for plugin sandboxing?"

**Flow:**
```
┌──────────────────┬─────────────────┐
│                  │                 │
technical-researcher    architecture-research
│                  │                 │
└──────────────────┴─────────────────┘
  ↓
software-architect (synthesis)
  ↓
architecture-advisor (recommendations)
  ↓
handover-document-generator
```

**Total:** ~4 hours

---

## Tips for Effective Workflow Usage

### 1. Be Specific in Requests

**Good:**
```
"Add a validation module that checks struct field types
and returns descriptive errors for invalid annotations"
```

**Bad:**
```
"Add validation"
```

### 2. Provide Context When Needed

**Good:**
```
"Fix the race condition in EventBus - I'm seeing it fail
in TestConcurrentPublish when running with -race flag"
```

**Bad:**
```
"Fix the test"
```

### 3. Mention Priority for Urgent Work

**Good:**
```
"URGENT: Production API returning 500 errors due to
nil pointer in parser.Process()"
```

**Normal:**
```
"Fix the nil pointer error in parser"
```

### 4. Request Multiple Tasks Efficiently

**For related tasks (sequential):**
```
"Implement plugin loader, then add hot reload support"
```
*Claude will run Feature Development twice, in sequence*

**For independent tasks (parallel):**
```
"Update Go dependencies and write documentation for
the new module"
```
*Claude can run these workflows in parallel*

---

## Customizing Workflow Execution

### Skip Phases (Not Recommended)

If you want to skip a phase:
```
"Implement the cache module but skip the architecture
phase - I already have the design"
```

**Caution:** May result in lower quality scores

### Request Specific Agent

If you need a specific agent:
```
"I need the architecture-advisor to review my design
for the plugin system"
```

### Expedite Review

For faster turnaround:
```
"Quick review of the bugfix in commit abc123 -
focus on correctness only"
```

---

## Monitoring Workflow Progress

### Real-Time Updates

Claude provides updates as workflows execute:
- Phase start/completion
- Agent actions
- Quality scores
- Blocking issues

### Interrupting Workflows

If you need to stop:
```
"Stop the current workflow"
```

Claude will:
1. Complete current phase
2. Generate partial report
3. Save progress
4. Allow resumption later

### Resuming Workflows

To resume:
```
"Resume the previous workflow"
```

Claude will:
1. Load saved state
2. Continue from last completed phase
3. Maintain quality tracking

---

## Workflow Outputs

### Standard Deliverables

Every workflow produces:
1. **Phase Reports** - Individual agent outputs
2. **Quality Scores** - Numerical ratings per phase
3. **Completion Report** - Final summary
4. **Artifacts** - Code, docs, configs, etc.

### Where to Find Results

- **Code:** `GoMeta-HTTP/` repository
- **Documentation:** `GoMeta/docs/`
- **Task Files:** `GoMeta/tasks/phase-X/`
- **Reports:** `GoMeta/reports/`
- **PRs:** GitHub (after CI/CD phase)

---

## Troubleshooting Workflows

### Workflow Blocked at Quality Gate

**Symptom:** Agent score below threshold

**Action:**
1. Review agent report for issues
2. Address identified problems
3. Re-run blocked phase
4. Continue workflow

**Example:**
```
"Review the issues from code review and fix them"
```

### CI/CD Pipeline Failures

**Symptom:** cicd-tester reports failures

**Action:**
1. Check pipeline logs
2. Fix identified issues
3. Re-run CI/CD phase

**Example:**
```
"Check the CI failures and fix the test errors"
```

### Workflow Taking Too Long

**Symptom:** Phase duration exceeds estimate

**Action:**
1. Check current phase status
2. Identify bottleneck
3. Adjust approach if needed

**Example:**
```
"What's the status of the current workflow?"
```

---

## Advanced Workflow Features

### Conditional Workflows

Some workflows adapt based on context:

**Example:**
```
"Add authentication - use OAuth if external,
JWT if internal"
```

Claude will:
1. Ask for clarification
2. Adjust workflow based on answer
3. Select appropriate implementation path

### Multi-Phase Projects

For large projects:

**Example:**
```
"Implement complete plugin system per PO-034 through PO-048"
```

Claude will:
1. Use task-coordinator for each task
2. Track dependencies
3. Execute in correct order
4. Report overall progress

---

## Quick Command Reference

| Command | Action |
|---------|--------|
| `"Start [workflow]"` | Begin workflow |
| `"Status"` | Check current workflow status |
| `"Stop"` | Pause current workflow |
| `"Resume"` | Continue paused workflow |
| `"Report"` | Generate current status report |
| `"Skip [phase]"` | Skip phase (not recommended) |
| `"Retry [phase]"` | Re-run failed phase |

---

## Getting Help

### For Workflow Questions

```
"Explain the Feature Development workflow"
"What agents are used for infrastructure tasks?"
"How long does a typical bug fix take?"
```

### For Workflow Customization

```
"Can we add a performance testing phase to this workflow?"
"I want to change the code review threshold to 9/10"
```

### For Troubleshooting

```
"Why did the workflow fail at the review phase?"
"What's blocking the CI/CD phase?"
"How do I fix the quality gate failure?"
```

---

## Example Conversations

### Example 1: Feature Request

**You:**
```
Add a caching layer to the parser module to improve
performance for repeated parses of the same file
```

**Claude:**
```
I've analyzed your request and will execute the
Feature Development workflow:

Workflow: Feature Development
Estimated Duration: 6 hours
Agents: 7 phases

Starting Phase 1: Requirements Definition...
[product-manager launches]
```

**[After completion]**

**Claude:**
```
Feature Development workflow complete!

Overall Score: 8.7/10

Phase Results:
✅ Requirements: 9/10
✅ Architecture: 9/10
✅ Implementation: 8/10
✅ Code Review: 9/10
✅ CI/CD: 10/10
✅ Documentation: 8/10

Deliverables:
- modules/parser/cache.go (new)
- modules/parser/cache_test.go (new)
- Updated MODULES.md
- PR #47 created and merged

Next Actions: None - feature complete
```

---

### Example 2: Bug Report

**You:**
```
Fix: Context.Get() panics when called with empty string key
```

**Claude:**
```
I've detected this as a Bug Fix workflow.

Workflow: Bug Fix
Estimated Duration: 2 hours
Agents: 6 phases

Starting Phase 1: Issue Analysis...
[product-manager reproducing issue]
```

**[After completion]**

**Claude:**
```
Bug Fix workflow complete!

Overall Score: 9.2/10

Issue: Nil pointer panic on empty key
Root Cause: Missing validation in Get()
Fix: Added key validation with descriptive error

Phase Results:
✅ Analysis: 9/10
✅ Root Cause: 10/10
✅ Implementation: 9/10
✅ Review: 9/10
✅ CI/CD: 10/10
✅ Documentation: 8/10

Deliverables:
- core/context.go (fixed)
- core/context_test.go (regression test added)
- CHANGELOG.md updated

Bug Status: RESOLVED
```

---

### Example 3: Research Request

**You:**
```
Research: What are the security implications of allowing
arbitrary Go plugins to access the GoMeta context?
```

**Claude:**
```
I've identified this as a Research & Investigation workflow.

Workflow: Research & Investigation
Estimated Duration: 4 hours
Agents: 4 phases (2 parallel researchers)

Starting Phase 1: Research Execution...
[technical-researcher || architecture-research launching]
```

**[After completion]**

**Claude:**
```
Research & Investigation workflow complete!

Overall Score: 9.5/10

Research Topic: Plugin Context Access Security

Key Findings:
1. Unrestricted context access = high security risk
2. Recommended: Capability-based security model
3. Best practice: Sandboxed plugin execution
4. Industry standard: Allowlist of safe context keys

Phase Results:
✅ Research: 9/10 (15 sources cited)
✅ Synthesis: 10/10
✅ Advisory: 10/10
✅ Handover: 9/10

Deliverables:
- Research report (HANDOVER_DOCUMENT.md)
- Security recommendations
- Implementation roadmap
- 3 architectural alternatives analyzed

Recommended Next Action:
Implement capability-based context access (estimated 8 hours)
```

---

## Summary

**To use GoMeta workflows with Claude Code:**

1. **State your request naturally** - Claude detects the workflow type
2. **Provide context** - More detail = better results
3. **Monitor progress** - Claude reports phase-by-phase
4. **Review results** - Check quality scores and deliverables
5. **Iterate if needed** - Address quality gates, retry phases

**All workflows ensure:**
- ✅ Quality standards met (minimum scores enforced)
- ✅ Tests pass (80%+ coverage required)
- ✅ Code reviewed (minimum 8/10)
- ✅ CI/CD validated (must be 10/10)
- ✅ Documented (technical + user docs)

---

**For complete workflow details, see:** [WORKFLOWS.md](./WORKFLOWS.md)

**For agent details, see:** [AGENT_LIST_WITH_DETAIL.md](./AGENT_LIST_WITH_DETAIL.md)

**For project structure, see:** [CLAUDE.md](./CLAUDE.md)

---

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
