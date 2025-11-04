---
title: "GitHub Project Status Setup Guide"
type: "Report"
description: "**Project**: GoMeta Project #4"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "project-reporting"
audience:
  - "developers"
  - "project-managers"
complexity: "intermediate"
---

# GitHub Project Status Setup Guide

**Project**: GoMeta Project #4
**URL**: https://github.com/orgs/iRavenIO/projects/4

---

## Current Status

✅ **Completed:**
- All 76 issues created (#123-#199)
- All issues added to Project #4
- Status field exists with correct options:
  - Backlog
  - Ready
  - In Progress
  - In Review
  - Done

⏳ **Remaining:**
- Set status values for all issues based on their labels

---

## Option 1: Manual Setup via GitHub Web UI (Recommended)

### Step 1: Open the Project Board

Visit: https://github.com/orgs/iRavenIO/projects/4

### Step 2: Create a Board View

1. Click on the current view name (top left)
2. Select "New view" → "Board"
3. Name it "Status Board"
4. Group by: **Status**

This will create columns for:
- Backlog
- Ready
- In Progress
- In Review
- Done

### Step 3: Bulk Update Issue Statuses

#### For Completed Tasks (status:completed label):

1. Click "Filter" button
2. Add filter: `label:status:completed`
3. Select all items (checkbox at top)
4. Click "..." menu → "Set field value"
5. Select "Status" → "Done"
6. Clear filter

#### For To-Do Tasks (status:todo label):

1. Click "Filter" button
2. Add filter: `label:status:todo`
3. Select all items
4. Set Status → "Ready"
5. Clear filter

#### For In-Progress Tasks (status:in-progress label):

1. Click "Filter" button
2. Add filter: `label:status:in-progress`
3. Select all items
4. Set Status → "In Progress"
5. Clear filter

### Step 4: Verify

All 76 issues should now be in the correct status columns!

---

## Option 2: Using GitHub CLI (After Rate Limit Resets)

The rate limit will reset in ~1 hour. After it resets, you can run:

```bash
cd /Users/kousha/Sites/Local/GoMeta
go run scripts/update_project_status_v2.go
```

I've created an improved script that will work once the API limit resets.

---

## Option 3: Manual Drag & Drop

You can also manually drag issues between columns in the board view. Each issue's status is indicated by its label:

- `status:completed` → **Done** column
- `status:todo` → **Ready** column
- `status:in-progress` → **In Progress** column

---

## Status Mapping

| Issue Label | Project Status |
|-------------|----------------|
| status:completed | Done |
| status:in-progress | In Progress |
| status:todo | Ready |
| (no status label) | Backlog |

---

## Expected Distribution

Based on the migration:

- **Done**: ~26 issues (completed tasks)
- **Ready**: ~51 issues (to-do tasks)
- **In Progress**: 0 issues (none currently in progress)
- **In Review**: 0 issues (can be set manually as needed)
- **Backlog**: 0 issues (optional future state)

---

## Creating Additional Views

### By Phase View

1. New view → Board
2. Name: "By Phase"
3. Group by: **Labels**
4. Filter: `label:phase-1,phase-2,phase-3,phase-4,phase-5`

### By Priority View

1. New view → Board/Table
2. Name: "By Priority"
3. Group by: **Priority** (if you set the Priority field)
4. Or filter: `label:priority:critical,priority:high`

### Sprint View

1. New view → Board
2. Name: "Current Sprint"
3. Group by: **Status**
4. Filter: `label:priority:critical,priority:high -label:status:completed`

This shows only high-priority incomplete tasks.

---

## Next Steps

1. ✅ Visit https://github.com/orgs/iRavenIO/projects/4
2. ✅ Create "Status Board" view (grouped by Status)
3. ✅ Bulk update statuses using filters:
   - Done: `label:status:completed`
   - Ready: `label:status:todo`
4. ✅ Create additional views as needed (by phase, priority, sprint)
5. ✅ Start using the board to track task progress!

---

## Tips

- **Drag & Drop**: Move issues between status columns to update status
- **Filtering**: Use label filters to find specific tasks
- **Automation**: GitHub can auto-move issues to "Done" when PRs are merged
- **Custom Fields**: Add "Estimate", "Start date", "Target date" fields for planning

---

**Estimated Time**: 5-10 minutes to set up status board and bulk update all issues.

**Result**: Full kanban board with Ready → In Progress → In Review → Done workflow! 🎉
