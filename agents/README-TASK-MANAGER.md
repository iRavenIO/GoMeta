# Task Manager Agent Documentation

## Overview

The **task-manager-agent** is an autonomous GitHub Project Board-driven **batch processing system**. It processes all tasks from the "Ready" column (typically 5-20 at a time), executes each through a 5-stage workflow, creates **one commit per task** with `Fixes #issue` format, updates each GitHub issue with completion details, and creates a **single Pull Request** after the batch completes. When the PR is merged, **GitHub automatically closes all issues**.

## Key Differences from manager-agent

| Feature | manager-agent | task-manager-agent v2.0 |
|---------|---------------|-------------------|
| Task Selection | Manual (specific task ID) | Automatic (from GitHub Project Ready column) |
| Priority Handling | N/A | Sorts by P0 > P1 > P2 > P3 |
| Execution Mode | Single task | Batch processing (5-20 tasks) |
| Commits | One per task | One per task (accumulated on branch) |
| Release Behavior | Merges to main | **One commit per task + Single PR after batch** |
| Issue Tracking | No | **Yes - updates each issue with commit details** |
| Issue Closure | Manual | **Automatic via GitHub (Fixes #issue)** |
| GitHub Actions | One per task | **One per batch (much more efficient)** |
| Use Case | Manual execution | Autonomous batch processing |

## How It Works

### 1. Task Discovery (Stage 0)
```bash
# Query GitHub Project Board
gh project item-list 1 --owner koushamad --format json
```

- Queries the "Ready" column
- Accepts any task format (markdown, YAML, plain text)
- Extracts priority from title (P0, P1, P2, P3)
- Sorts by priority (highest first)
- Selects first task

### 2. Architecture Stage
- **task-reader**: Analyzes requirements → `./outputs/task-reader-analysis.yaml`
- **architect-a**: Designs solution → `./architecture/architect-a-design.md`
- **architect-b**: Reviews design → `./architecture/architect-b-review.md`
- **Loop**: Continues until architect-b approves

### 3. Implementation Stage
- **test-generator**: Creates tests → `./outputs/test-generator-output.md`
- **dev-agent**: Implements code in `GoMeta-HTTP/`
- **tester**: Runs `go test ./...`
- **Loop**: Continues until all tests pass

### 4. Review Stage (Optional)
- **change-agent**: Handles PR review feedback
- Skipped if no comments

### 5. Documentation Stage
- **doc-agent**: Creates documentation in `./docs/` and `./reports/`
- Updates CHANGELOG.md

### 6. Release Stage (PER-TASK)
- **release-agent** (per task): 
  - ✅ Creates commit: `Fixes #{IssueNumber}: {TaskTitle}`
  - ✅ Pushes commit to feature branch (feature/batch-release-YYYYMMDD)
  - ✅ Updates GitHub issue with comment (commit hash, branch, timestamp)
  - ✅ Moves task from "Ready" → "Review" column
  - ✅ Tracks issue number for final PR
  - ❌ Does NOT create PR yet (waits for batch to complete)

### 7. Loop Back (PER-TASK)
- Waits 5 seconds
- Returns to Stage 0 (Task Discovery)
- Processes next Ready task
- Continues until Ready column is empty

### 8. Final Release (BATCH-END)
- **release-agent** (when Ready empty):
  - ✅ Creates **SINGLE Pull Request** with all commits
  - ✅ PR title: "Batch Release: {N} tasks completed ({date})"
  - ✅ PR body: Lists all tasks with "Fixes #195, Fixes #196, ..." format
  - ✅ Contains all commits (one per task)
  - ❌ Does NOT merge (requires human approval)
  - ✅ **When human merges PR**: GitHub auto-closes all issues

## Usage

### Start the task-manager-agent
```bash
# Add tasks to GitHub Project "Ready" column manually
# Then run:
claude --agent task-manager-agent.json

# Or use with OpenCode:
# The agent will automatically:
# 1. Query Ready column
# 2. Pick highest priority task
# 3. Execute all 5 stages
# 4. Create PR and move to Review
# 5. Loop to next task
```

### Expected Task Format in Ready Column

The task-manager-agent accepts **any format**. Priority is extracted from:
- Title: `PO-076 P0: v1.0.0 Release`
- Labels: `priority: P1`
- Content: Anywhere in description

Priority levels:
- **P0**: Critical (processed first)
- **P1**: High
- **P2**: Normal (default)
- **P3**: Low (processed last)

### Example Execution Flow

```
Ready Column has 10 tasks (issues #195-#204):
- Task-1: "#195 P0: Feature X"
- Task-2: "#196 P1: Feature Y"
- ... (8 more tasks)
- Task-10: "#204 P2: Update docs"

Task Manager Execution:
1. Query Ready → Found 10 tasks
2. Sort by priority → P0 first, then P1, then P2
3. Create branch: feature/batch-release-20251107

--- LOOP START (Per Task) ---
4. Pick Task-1 (#195, P0)
5. Execute: Architecture → Implementation → Review → Docs
6. Release stage: Create commit "Fixes #195: Feature X"
7. Push commit to feature/batch-release-20251107
8. Update issue #195: "✅ completed in commit abc123"
9. Move Task-1 from Ready → Review

10. Loop back, Pick Task-2 (#196, P1)
11. Execute stages, Create commit "Fixes #196: Feature Y"
12. Update issue #196, Move to Review

... (Continue for all 10 tasks)

--- BATCH COMPLETE ---
After Task-10:
13. Query Ready → Empty
14. Create SINGLE PR:
    - Title: "Batch Release: 10 tasks completed (2025-11-07)"
    - Body: "Fixes #195, Fixes #196, ..., Fixes #204"
    - Contains: 10 commits (one per task)
15. Exit: "Batch complete. 1 PR created with 10 commits."

--- WHEN HUMAN MERGES PR ---
16. GitHub detects "Fixes #195" → closes issue #195 ✓
17. GitHub detects "Fixes #196" → closes issue #196 ✓
... (all 10 issues auto-close)
18. All 10 issues now Closed in GitHub
```

## State Tracking

Task state is stored in `./status/task_state.yaml`:

```yaml
task_id: "PO-076"
github_issue: "#199"
github_project_item_id: "PVTI_..."
priority: "P0"
title: "v1.0.0 Release Preparation"
stage: "release"
status: "in_progress"
last_agent: "doc-agent"
next_agent: "release-agent"
github_board_column: "Ready"
pr_created: true
pr_url: "https://github.com/koushamad/GoMeta-HTTP/pull/225"
pr_number: 225
errors: []
summary: "Task executed successfully, PR created, moved to Review"
loop_iteration: 1
```

## Quality Gates

All tasks must meet these criteria:
- ✅ Test coverage ≥ 90%
- ✅ All tests pass (100% pass rate)
- ✅ Zero race conditions
- ✅ Zero security vulnerabilities
- ✅ All CI checks pass (build-test, lint-vet, vulnerability-scan, code-coverage)
- ✅ Documentation complete
- ✅ CHANGELOG.md updated

## Failure Handling

### Task Failure
- Adds "FAILED" label to GitHub issue
- Moves task to "Blocked" column
- Logs error details
- **Continues to next task** (does not stop loop)

### Critical Failure
- Stops execution loop immediately
- Reports final status in task_state.yaml
- Summarizes unresolved issues

### Recovery
- Max 3 retries per stage
- Max 3 consecutive failures before stopping
- Failed tasks are skipped, loop continues

## Monitoring

### Logs
Location: `./status/task-manager-execution.log`
Format: JSON with timestamps

### Metrics
Location: `./status/task-manager-metrics.json`

Tracks:
- Total tasks processed
- Tasks successful/failed
- PRs created
- Average task duration
- Total execution time
- Last run timestamp

## GitHub Commands Used

```bash
# Query project items
gh project item-list 1 --owner koushamad --format json

# Get issue details
gh issue view <number> --json title,body,labels

# Create PR
gh pr create --title "PO-076: Release v1.0.0" --body "..." --base main

# Move project item to Review column
gh project item-edit --project-id 1 --id <item-id> --field-id Status --single-select-option-id Review
```

## Configuration Files

| File | Purpose |
|------|---------|
| `agents/manager-agent.json` | Original manual task execution (unchanged) |
| `agents/task-manager-agent.json` | **New** automated GitHub Project execution |
| `status/task_state.yaml` | Current task execution state |
| `status/task-manager-execution.log` | Execution logs |
| `status/task-manager-metrics.json` | Performance metrics |

## Best Practices

1. **Add tasks manually** to GitHub Project "Ready" column
2. **Include priority** in task title (P0, P1, P2, or P3)
3. **Review PRs** in "Review" column before merging
4. **Monitor logs** for execution status
5. **Check metrics** for performance tracking

## Troubleshooting

**Q: Ready column is empty but agent keeps running**
A: Agent will exit gracefully after checking empty column

**Q: Task failed but agent stopped**
A: Check if 3 consecutive failures occurred (critical failure threshold)

**Q: PR not created**
A: Check release-agent logs in `./outputs/`, verify GitHub CLI access

**Q: Task not moved to Review column**
A: Verify GitHub Project field IDs and column names match configuration

## Human Approval Required

⚠️ **IMPORTANT**: This agent creates Pull Requests but **DOES NOT MERGE** them automatically. All PRs require:
- Human code review
- Manual approval
- Manual merge to main branch

This ensures safety and quality control in the development workflow.

---

**Version**: 1.0.0  
**Created**: 2025-11-07  
**Author**: Task Manager Agent System
