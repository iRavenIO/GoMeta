# GitHub Project Board Sorting Guide

**Date**: November 7, 2025  
**Project**: GoMeta (Project #4)  
**URL**: https://github.com/orgs/iRavenIO/projects/4

---

## What Was Done

### 1. Created "Execution Order" Custom Field ✅

A new NUMBER field called **"Execution Order"** has been added to Project #4.

- **Field Type**: Number
- **Field Name**: Execution Order
- **Values**: 1-322 (one per task)
- **Purpose**: Sort tasks by execution priority

### 2. Populated All Tasks ✅

All 322 refactoring tasks have been assigned their execution order:

- Task 1.1.1 (Issue #266) → Execution Order: **1**
- Task 1.1.2 (Issue #267) → Execution Order: **2**
- ...
- Task 5.2.12 (Issue #587) → Execution Order: **322**

---

## How to Sort the Board

### Method 1: Using Project Board UI (Recommended)

1. **Go to the Project Board**:
   ```
   https://github.com/orgs/iRavenIO/projects/4
   ```

2. **Access View Settings**:
   - Click the **"⋮"** (three dots) menu in the top right
   - Select **"Settings"** or **"View settings"**

3. **Add Execution Order Column**:
   - Click **"+ Add field"**
   - Select **"Execution Order"** from the list
   - The column will appear on the board

4. **Sort by Execution Order**:
   - Click the **"Execution Order"** column header
   - Click the **↑↓** sort icon
   - Select **"Sort ascending"** (1 → 322)

5. **Save View**:
   - Click **"Save view"** to remember this sorting
   - Name it: **"Execution Order"** or **"Sprint Planning"**

### Method 2: Create a Custom View

1. **Create New View**:
   - Click **"+ New view"** at the top of the project
   - Name it: **"Execution Order"**

2. **Configure View**:
   - Layout: **Table** or **Board**
   - Group by: **Status** (Backlog, Ready, In Progress, Done)
   - Sort by: **Execution Order** (ascending)
   - Filter: (optional) **Phase 1** for current sprint

3. **Save and Switch**:
   - Click **"Save view"**
   - Switch to this view anytime you need sorted tasks

### Method 3: Filter and Sort by Phase

**For Phase 1 (Priorities 1-88):**

1. Click **"Filter"** button
2. Add filter: `Execution Order <= 88`
3. Sort by: **Execution Order** (ascending)
4. Result: Only Phase 1 tasks, in correct order

**For Phase 2 (Priorities 89-200):**

1. Filter: `Execution Order >= 89 AND Execution Order <= 200`
2. Sort by: **Execution Order** (ascending)

---

## How to Use the Sorted Board

### For Project Manager:

**Daily Sprint Planning:**
```
1. Open Project Board
2. Switch to "Execution Order" view
3. Check tasks with Execution Order 1-10
4. Assign to developers
5. Move to "Ready" status
```

**Weekly Planning:**
```
1. Review next 20-30 tasks by Execution Order
2. Verify dependencies are met
3. Prepare detailed acceptance criteria
4. Schedule with team
```

### For Developers:

**Find Your Next Task:**
```
1. Open Project Board
2. Filter: Status = "Ready"
3. Sort: Execution Order (ascending)
4. Take the FIRST task in the list
5. Move to "In Progress"
```

**Check Dependencies:**
```
1. Open your task (e.g., Execution Order 45)
2. Check "Dependencies" field in issue body
3. Verify all lower Execution Order tasks are complete
4. If not, wait or escalate to PM
```

---

## Board Columns Explanation

### Standard Columns:

| Column | Meaning |
|--------|---------|
| **Backlog** | Not yet ready for work |
| **Ready** | Dependencies met, can start immediately |
| **In Progress** | Currently being worked on |
| **In Review** | Code review or testing |
| **Done** | Completed and merged |

### Custom Fields:

| Field | Purpose |
|-------|---------|
| **Execution Order** | 1-322, defines execution sequence |
| **Priority** | P0/P1/P2, criticality level |
| **Size** | XS/S/M/L/XL, effort estimate |
| **Milestone** | Phase 1-5 grouping |

---

## Example Workflows

### Workflow 1: Start Next Sprint (Week 1)

**Goal**: Execute tasks 1-20

```
1. Filter: Execution Order >= 1 AND Execution Order <= 20
2. Review all 20 tasks
3. Move tasks 1-10 to "Ready"
4. Assign to team members
5. Team executes in order
6. As tasks complete, move 11-20 to "Ready"
```

### Workflow 2: Check What's Next

**Goal**: See upcoming work

```
1. Filter: Status = "Done"
2. Note highest Execution Order completed (e.g., 15)
3. Next task to execute: Execution Order 16
4. View task #16 details
5. Prepare for execution
```

### Workflow 3: Phase Planning

**Goal**: Plan entire Phase 1 (88 tasks)

```
1. Filter: Execution Order >= 1 AND Execution Order <= 88
2. Group by: Section (1.1, 1.2, 1.3, etc.)
3. Sort by: Execution Order
4. Estimate: 2 weeks for all 88 tasks
5. Assign sections to team members
```

---

## Troubleshooting

### Problem: "Execution Order" field not showing

**Solution**:
1. Click column header settings (⋮)
2. Select "Show field"
3. Check "Execution Order"
4. Field will appear

### Problem: Tasks not sorted correctly

**Solution**:
1. Click "Execution Order" column header
2. Ensure sort direction is **ascending** (↑)
3. Verify Execution Order values are populated
4. Refresh page if needed

### Problem: Some tasks missing Execution Order

**Solution**:
```bash
# Re-run population script
cd /Users/kousha/Sites/Local/GoMeta
./populate_execution_order.sh
```

### Problem: Want to sort by multiple fields

**Solution**:
1. Primary sort: **Execution Order** (ascending)
2. Secondary sort: **Priority** (P0 first)
3. Tertiary sort: **Status** (Ready first)

---

## API Access (Advanced)

### Query Project with Execution Order:

```bash
gh api graphql -f query='
query {
  organization(login: "iRavenIO") {
    projectV2(number: 4) {
      items(first: 20, orderBy: {field: EXECUTION_ORDER, direction: ASC}) {
        nodes {
          fieldValues(first: 10) {
            nodes {
              ... on ProjectV2ItemFieldNumberValue {
                number
                field {
                  ... on ProjectV2Field {
                    name
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}'
```

### Update Single Task's Execution Order:

```bash
# Get item ID first, then:
gh api graphql -f query='
mutation {
  updateProjectV2ItemFieldValue(input: {
    projectId: "PVT_kwDODlkMnM4BG_wU"
    itemId: "ITEM_ID_HERE"
    fieldId: "PVTF_lADODlkMnM4BG_wUzg4OmOk"
    value: {number: 42}
  }) {
    projectV2Item {
      id
    }
  }
}'
```

---

## Quick Reference

### URLs:

- **Project Board**: https://github.com/orgs/iRavenIO/projects/4
- **Repository**: https://github.com/iRavenIO/GoMeta-HTTP

### Field IDs:

- **Project ID**: `PVT_kwDODlkMnM4BG_wU`
- **Execution Order Field ID**: `PVTF_lADODlkMnM4BG_wUzg4OmOk`

### Task Ranges:

- **Phase 1**: Execution Order 1-88
- **Phase 2**: Execution Order 89-200
- **Phase 3**: Execution Order 201-272
- **Phase 4**: Execution Order 273-317
- **Phase 5**: Execution Order 318-322

---

## Next Steps

1. ✅ **Verify Board Sorting** - Open https://github.com/orgs/iRavenIO/projects/4
2. ✅ **Create "Execution Order" View** - Save as custom view
3. ✅ **Review First 10 Tasks** - Prepare for execution
4. ✅ **Start Sprint** - Move tasks 1-10 to "Ready"
5. ✅ **Begin Development** - Execute Task 1.1.1 first

---

**Status**: ✅ **READY TO USE**  
**Last Updated**: November 7, 2025
