# Review Manager Agent Documentation

## Overview

The **review-manager-agent** is an autonomous PR review and validation system that continuously processes all Pull Requests in the GitHub Project "Review" column. It validates branches, fixes conflicts, ensures all CI/CD pipelines pass, coordinates with architects and developers to fix failures, handles code review comments, and marks PRs "ready-to-merge" when all validations complete.

**Key Feature:** Uses **active 1-minute polling loops** for all wait states (pipelines, dev work, reviewer approvals) ensuring continuous progress without passive waiting.

---

## Key Features

| Feature | Description |
|---------|-------------|
| **Autonomous Processing** | Automatically processes all PRs in Review column by priority |
| **Branch Management** | Updates branches from main, auto-resolves merge conflicts |
| **Pipeline Validation** | Polls all 4 CI/CD pipelines every 60 seconds until pass/fail |
| **Failure Handling** | Coordinates architect + dev to diagnose and fix failures |
| **Code Review Integration** | Collects comments, architect replies, polls for approvals |
| **Active Polling** | 1-minute polling loops (never passive waiting) |
| **Master Loop** | Continues until Review column is empty |
| **Safety Gates** | Human review required for unresolvable issues |

---

## Complete Workflow

### Master Loop (Stage 0)
```
WHILE Review column has tasks:
  1. Query GitHub Project "Review" column
  2. Sort tasks by priority (P0 > P1 > P2 > P3)
  3. Select highest priority PR
  4. Process through Stages 1-7
  5. Loop back to step 1

WHEN Review column empty:
  → Exit with summary
```

### Stage 1: PR Discovery
```
1. Get all tasks from Review column
2. Extract PR numbers from each task
3. Extract priority from task title/labels
4. Sort by priority
5. Select highest priority PR
6. Load PR details (branch, commits, reviewers)
```

### Stage 2: Branch Management
```
1. Fetch latest main branch
2. Check if PR branch is behind main
3. IF behind:
   ├─> Merge main into PR branch
   └─> Detect merge conflicts
4. IF conflicts exist:
   ├─> Attempt auto-resolution
   ├─> Commit resolved conflicts
   └─> Push to origin
5. ELSE:
   └─> Branch clean, continue
```

### Stage 3: Pipeline Validation (with 1-min polling)
```
START POLLING LOOP:
  WHILE pipelines running AND timeout not reached:
    1. Check status of all 4 pipelines:
       ├─> build-test
       ├─> lint-vet
       ├─> vulnerability-scan
       └─> code-coverage
    
    2. IF all passed:
       └─> Exit loop → Go to Stage 5
    
    3. IF any failed:
       └─> Exit loop → Go to Stage 4
    
    4. IF any still running:
       ├─> Log current status
       ├─> WAIT 60 seconds
       └─> LOOP back to step 1
    
    5. IF timeout (30 minutes):
       └─> Flag for human review

Timeout: 30 minutes
Poll Interval: 60 seconds
```

### Stage 4: Failure Handling (when pipelines fail)
```
1. Collect all failure details:
   ├─> Which pipeline failed
   ├─> Error messages
   ├─> Test failures
   └─> Coverage issues

2. Collect all code review comments:
   ├─> Change requests
   ├─> Questions
   └─> Suggestions

3. Send to architecture-agent:
   └─> Analyze failures + comments

4. Architecture creates fix plan:
   ├─> Step-by-step instructions
   ├─> Replies to all PR comments
   └─> Send plan to dev-agent

5. Dev-agent implements fixes:
   └─> Creates commits and pushes

6. START DEV POLLING LOOP:
   WHILE no new commits AND timeout not reached:
     1. Check for new commits on PR branch
     2. IF new commits detected:
        └─> Exit loop → Return to Stage 3 (re-validate pipelines)
     3. IF no commits yet:
        ├─> WAIT 60 seconds
        └─> LOOP back to step 1
     4. IF timeout (2 hours):
        └─> Escalate to human

   Timeout: 2 hours
   Poll Interval: 60 seconds
```

### Stage 5: Code Review Management (with 1-min polling)
```
1. Collect all PR review comments:
   ├─> Change requests
   ├─> Approvals
   └─> Questions

2. Architecture-agent replies:
   ├─> Explain what was fixed
   ├─> Answer questions
   └─> Post replies on GitHub

3. START REVIEWER POLLING LOOP:
   WHILE not all approved AND timeout not reached:
     1. Check reviewer approval status
     2. Check for resolved comments
     3. Check for new change requests
     
     4. IF all approved AND all resolved:
        └─> Exit loop → Go to Stage 6
     
     5. IF new change requests:
        └─> Exit loop → Return to Stage 4 (implement new fixes)
     
     6. IF still waiting:
        ├─> Log current status
        ├─> WAIT 60 seconds
        └─> LOOP back to step 1
     
     7. IF timeout (24 hours):
        └─> Flag for human review

   Timeout: 24 hours
   Poll Interval: 60 seconds
```

### Stage 6: Final Safety Check
```
1. Verify all conditions:
   ├─> ✓ All pipelines passed
   ├─> ✓ All reviews approved
   ├─> ✓ All comments resolved
   ├─> ✓ No merge conflicts
   └─> ✓ Branch up-to-date

2. IF any condition NOT met:
   ├─> Add "needs-human-review" label
   └─> Flag for manual intervention

3. ELSE (all passed):
   └─> Proceed to Stage 7
```

### Stage 7: Mark Ready To Merge
```
1. Add labels:
   └─> "ready-to-merge"

2. Move task in GitHub Project:
   ├─> Move from "Review" column
   └─> Move to "Done" column

3. Log completion metrics:
   ├─> Processing time
   ├─> Pipelines run
   ├─> Conflicts resolved
   └─> Comments handled

4. Return to Master Loop (Stage 0)
```

---

## Polling Loops Summary

| Wait Scenario | Poll Interval | Timeout | Behavior |
|---------------|---------------|---------|----------|
| **Pipelines running** | 60 sec | 30 min | Check status → wait → check again |
| **Dev implementing** | 60 sec | 2 hours | Check commits → wait → check again |
| **Reviewer approval** | 60 sec | 24 hours | Check status → wait → check again |

**Key Advantage:** No passive waiting. Agent actively checks progress every minute, immediately responding to status changes.

---

## Example Execution

### Scenario: 3 PRs in Review Column

```
$ review-manager-agent start

→ Master Loop: Querying Review column...
→ Found 3 PRs: #225 (P0), #226 (P1), #227 (P2)

[PR 1/3] Processing #225 (P0: Add metrics)
  → Stage 1: PR Discovery
    ✓ PR #225 selected (highest priority)
    ✓ Branch: feature/batch-release-20251107
  
  → Stage 2: Branch Management
    ✓ Fetched main branch
    ✓ Branch is up-to-date (no conflicts)
  
  → Stage 3: Pipeline Validation
    [11:00:00] Starting pipeline polling loop...
    [11:00:00] build-test: running (20%)
    [11:00:00] lint-vet: passed ✓
    [11:00:00] vulnerability-scan: passed ✓
    [11:00:00] code-coverage: running (50%)
    → WAIT 60 seconds...
    
    [11:01:00] Polling...
    [11:01:00] build-test: running (60%)
    [11:01:00] code-coverage: running (80%)
    → WAIT 60 seconds...
    
    [11:02:00] Polling...
    [11:02:00] build-test: passed ✓
    [11:02:00] code-coverage: passed ✓
    ✓ All pipelines PASSED → Exit poll loop
  
  → Stage 5: Code Review
    [11:02:00] Collecting reviews...
    [11:02:00] Total comments: 3
    [11:02:00] Change requests: 2
    [11:02:00] Approvals: 1/2 reviewers
    → Architecture replies to 2 change requests
    [11:02:00] Starting reviewer polling loop...
    
    [11:03:00] Polling...
    [11:03:00] Approvals: 1/2 (still waiting)
    → WAIT 60 seconds...
    
    [11:04:00] Polling...
    [11:04:00] Approvals: 2/2 ✓
    [11:04:00] All comments resolved ✓
    ✓ All approved → Exit poll loop
  
  → Stage 6: Final Check
    ✓ All conditions met
  
  → Stage 7: Mark Ready
    ✓ Added "ready-to-merge" label
    ✓ Moved to Done column
  
  ✓ PR #225 completed in 4 minutes

→ Master Loop: Querying Review column...
→ Found 2 PRs remaining: #226 (P1), #227 (P2)

[PR 2/3] Processing #226 (P1: Performance)
  → Stage 1-2: ✓ PR loaded, branch updated
  
  → Stage 3: Pipeline Validation
    [11:05:00] Starting pipeline polling loop...
    [11:05:00] build-test: FAILED ✗
    [11:05:00] Error: TestPerformanceBaseline failed
    ✗ Pipeline failed → Go to Stage 4
  
  → Stage 4: Failure Handling
    [11:05:00] Collecting failure details...
    [11:05:00] Error: Expected 95%, got 85% performance
    [11:05:00] Collecting review comments (2 pending)
    → Sending to architecture-agent...
    
    [11:06:00] Architect analyzing...
    [11:06:00] Architect created fix plan (3 steps)
    → Sending plan to dev-agent...
    
    [11:06:00] Dev implementing fixes...
    [11:06:00] Starting dev commit polling loop...
    
    [11:07:00] Polling for commits...
    [11:07:00] No new commits yet
    → WAIT 60 seconds...
    
    [11:08:00] Polling...
    [11:08:00] No new commits yet
    → WAIT 60 seconds...
    
    [11:09:00] Polling...
    [11:09:00] New commits detected! (2 commits)
    ✓ Dev pushed fixes → Return to Stage 3
  
  → Stage 3: Pipeline Re-validation
    [11:09:00] Starting pipeline polling loop...
    [11:09:00] build-test: running (0%)
    → WAIT 60 seconds...
    
    [11:10:00] Polling...
    [11:10:00] build-test: running (40%)
    → WAIT 60 seconds...
    
    [11:11:00] Polling...
    [11:11:00] build-test: passed ✓
    ✓ All pipelines PASSED → Exit poll loop
  
  → Stage 5-7: Code review → Mark ready
    ✓ PR #226 completed in 8 minutes

→ Master Loop: Querying Review column...
→ Found 1 PR remaining: #227 (P2)

[PR 3/3] Processing #227 (P2: Documentation)
  ... (similar process)
  ✓ PR #227 completed in 3 minutes

→ Master Loop: Querying Review column...
→ Review column is EMPTY

✓ ALL DONE
═══════════════════════════════════════════
Summary:
  - Total PRs processed: 3
  - Ready to merge: 3
  - Needs human review: 0
  - Total time: ~15 minutes
  - Average per PR: 5 minutes
═══════════════════════════════════════════
```

---

## Configuration

### Polling Intervals
```json
"polling": {
  "interval_seconds": 60,
  "pipeline_check_interval": 60,
  "dev_commit_check_interval": 60,
  "reviewer_status_check_interval": 60
}
```

### Timeouts
```json
"timeouts": {
  "pipeline_validation_seconds": 1800,    // 30 minutes
  "dev_implementation_seconds": 7200,     // 2 hours
  "reviewer_approval_seconds": 86400,     // 24 hours
  "conflict_resolution_seconds": 3600     // 1 hour
}
```

### Required Pipelines
```json
"ci_pipelines": {
  "required": [
    "build-test",
    "lint-vet",
    "vulnerability-scan",
    "code-coverage"
  ],
  "all_must_pass": true
}
```

---

## Labels Used

| Label | When Applied | Meaning |
|-------|--------------|---------|
| `ready-to-merge` | Stage 7 | All validations passed, safe to merge |
| `needs-human-review` | Any stage | Automatic resolution failed, human needed |
| `conflict-resolution-needed` | Stage 2 | Merge conflicts couldn't auto-resolve |
| `pipeline-failures` | Stage 3-4 | CI/CD pipelines failing |
| `awaiting-reviewer` | Stage 5 | Waiting for reviewer approval |

---

## Integration with Other Agents

```
task-manager-agent              review-manager-agent
  (Ready column)                   (Review column)
       │                                  │
       ├─→ Creates PR                    │
       │   Batch complete                │
       │   Moves to Review ──────────────┤
       │                                  │
       │                          ┌───────┴────────┐
       │                          │                │
       │                  architecture-agent  dev-agent
       │                  (analyzes/plans)  (fixes/implements)
       │                          │                │
       │                          └───────┬────────┘
       │                                  │
       │                          Fixes applied
       │                          All checks pass
       │                                  │
       │                         ┌────────┴────────┐
       │                         │                 │
       │                  ready-to-merge      Done column
       │                    (labeled)         (moved)
       │                         │                 │
       │                         └─→ Human merges ←┘
       │                              to main
       │
       └──→ Issues auto-close on merge
```

---

## Error Handling

### Pipeline Timeout
**Problem:** Pipelines running for > 30 minutes

**Action:**
1. Flag PR with "needs-human-review"
2. Log timeout details
3. Continue to next PR

### Dev Non-Response
**Problem:** Dev doesn't push commits within 2 hours

**Action:**
1. Escalate to human
2. Add "needs-human-review" label
3. Continue to next PR

### Reviewer Non-Response
**Problem:** Reviewers don't approve within 24 hours

**Action:**
1. Send reminder notification
2. Flag PR for human attention
3. Continue to next PR

### Unresolvable Conflicts
**Problem:** Merge conflicts too complex for auto-resolution

**Action:**
1. Add "conflict-resolution-needed" label
2. Flag for human developer
3. Skip PR, continue to next

---

## Best Practices

### For Developers
1. Respond to architect fix plans within 2 hours
2. Push commits promptly after implementing fixes
3. Ensure all tests pass locally before pushing

### For Reviewers
1. Review and approve PRs within 24 hours
2. Mark comments as resolved when addressed
3. Provide clear change requests

### For Project Managers
1. Keep Review column organized
2. Set appropriate priorities on tasks
3. Monitor "needs-human-review" labels
4. Manually merge PRs after "ready-to-merge"

---

## Troubleshooting

### Agent Not Processing PRs

**Check:**
- Review column has tasks
- Tasks have associated PRs
- PR numbers extracted correctly

**Solution:**
```bash
gh project item-list 1 --owner koushamad --format json
```

### Polling Loop Stuck

**Check:**
- Pipeline status in GitHub Actions
- Commit history on PR branch
- Reviewer approval status

**Solution:**
- Wait for timeout (will auto-escalate)
- Or manually intervene

### PR Not Moving to Done

**Check:**
- All 4 pipelines passed
- All reviewers approved
- No unresolved comments

**Solution:**
- Review Stage 6 logs
- Check for "needs-human-review" label

---

## Metrics Tracked

```json
{
  "total_prs_processed": 15,
  "prs_ready_to_merge": 13,
  "prs_needs_human_review": 2,
  "average_pr_processing_time_seconds": 480,
  "total_pipeline_failures": 5,
  "total_conflicts_resolved": 2,
  "total_review_comments_handled": 28,
  "last_run_timestamp": "2025-11-07T11:30:00Z"
}
```

---

## Files Created

| File | Purpose |
|------|---------|
| `./status/pr_state.yaml` | Current PR processing state |
| `./status/pr_queue.yaml` | Queued PRs from Review column |
| `./status/branch_status.yaml` | Branch update results |
| `./status/pipeline_status.yaml` | CI/CD pipeline results |
| `./status/reviewer_status.yaml` | Reviewer approval tracking |
| `./outputs/pr-{number}-failure-analysis.yaml` | Pipeline failure details |
| `./architecture/pr-{number}-fix-plan.md` | Architect's fix instructions |
| `./outputs/pr-{number}-reviews.yaml` | Code review comments |
| `./status/review-manager-metrics.json` | Performance metrics |
| `./status/review-manager-execution.log` | Execution logs |

---

## Safety Features

✅ **Timeout Protection:** All polling loops have max timeout  
✅ **Human Override:** Critical issues flagged for manual review  
✅ **Graceful Degradation:** Failures don't stop entire workflow  
✅ **Audit Trail:** Complete logs of all actions  
✅ **No Auto-Merge:** Human must manually merge after validation  

---

## Summary

The **review-manager-agent** provides:

🎯 **Autonomous PR Validation:** Processes all PRs in Review column  
⏱️ **Active Polling:** 1-minute intervals for all wait states  
🔄 **Continuous Operation:** Master loop until Review empty  
🤖 **Intelligent Coordination:** Architect + Dev cooperation  
✅ **Complete Validation:** Branch, pipelines, reviews  
🛡️ **Safety Gates:** Human review for critical issues  
📊 **Full Metrics:** Track performance and success rates  

**Ready for production use! 🚀**

---

**Version:** 1.0.0  
**Created:** 2025-11-07  
**Author:** Review Manager Agent Development Team
