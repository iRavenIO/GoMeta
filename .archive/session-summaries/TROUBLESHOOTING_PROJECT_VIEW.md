# Troubleshooting: Issues Not Showing in Project View

**Problem**: Can't see issues at https://github.com/orgs/iRavenIO/projects/4/views/1

**Diagnosis**: The issues ARE in the project (we successfully added all 76), but the view might have filters hiding them.

---

## Solution 1: Check View Filters (Most Likely)

### Step 1: Open the Project
Go to: https://github.com/orgs/iRavenIO/projects/4/views/1

### Step 2: Look for Active Filters
- At the top of the view, look for a **"Filter"** button or chip
- If you see any active filters (like a blue pill/chip), that's hiding your issues
- Common filters that might be active:
  - Status filters (showing only specific statuses)
  - Label filters
  - Assignee filters
  - Repository filters

### Step 3: Clear All Filters
- Click on each filter chip and remove it
- Or look for a "Clear filters" or "X" button
- The issues should appear immediately

---

## Solution 2: Check View Layout

### If the view is set to "Board" grouped by Status:

The issues won't show up in columns until their Status field is set. Currently, all 76 issues have:
- Labels (phase, priority, status)
- But NO Status field value yet

**Fix:**
1. Switch view to **"Table"** layout temporarily
2. You should see all 76 issues in a table
3. Then set up the Status field (see instructions below)

### How to Switch to Table View:

1. Click the view name dropdown (top left)
2. Look for "Layout" option
3. Select "Table" instead of "Board"
4. All 76 issues should now be visible!

---

## Solution 3: Create a New Simple View

If the existing view has complex settings, create a fresh view:

### Step 1: Create New View
1. Click view dropdown (top left)
2. Click "+ New view"
3. Choose "Table"
4. Name it "All Tasks"

### Step 2: Verify Issues Are There
You should see all 76 issues in the table!

### Step 3: Then Create Status Board
1. Create another new view
2. Choose "Board"
3. Name it "Status Board"
4. Group by: **Status**

**Important**: Issues won't show in board columns until you set their Status field values!

---

## Solution 4: Set Status Field Values

Once you can see the issues in a Table view, bulk-set their Status:

### Method A: Using Table View

1. Switch to Table view
2. Click the checkbox at the top to select all items
3. Look for "Set field value" in the toolbar
4. Choose "Status" field
5. Set to "Ready" (or appropriate status)

### Method B: Using Filters + Bulk Edit

1. In Table view, click "Filter"
2. Add filter: `label:status:completed`
3. Select all visible items
4. Set Status field to "Done"
5. Clear filter
6. Repeat for `label:status:todo` → set to "Ready"

---

## Verification Steps

### Quick Check:
1. Go to: https://github.com/orgs/iRavenIO/projects/4
2. Switch to **Table** view (not Board)
3. Remove all filters
4. You should see 76 items

### Item Count:
- Total issues: 76
- Range: #123 to #199
- Repository: iRavenIO/GoMeta-HTTP

### Sample Issues to Look For:
- PO-001: Basic Runtime Implementation (#124)
- PO-034: Plugin Manager Core (#157)
- PO-076: v1.0.0 Release Preparation (#199)

---

## Common Issues & Fixes

### Issue: "No items match your filters"
**Fix**: Clear all filters (click X on filter chips)

### Issue: "Board view is empty"
**Fix**: Switch to Table view. Board needs Status field set.

### Issue: "Only seeing 2-3 items"
**Fix**:
1. Check for repository filter (should show iRavenIO/GoMeta-HTTP)
2. Check for status filter
3. Look for date range filter

### Issue: "View shows old issues but not new ones"
**Fix**:
1. Refresh the page (F5)
2. Check if filtered by issue numbers (should include #123-#199)

---

## Expected View Setup

### Table View (For Initial Setup):
- Layout: Table
- Sort by: Issue number (ascending)
- Filters: None
- Should show: All 76 issues

### Board View (After Status is Set):
- Layout: Board
- Group by: Status
- Columns: Backlog, Ready, In Progress, In Review, Done
- Should show: Issues distributed across columns based on Status field

---

## If Still Not Showing

### Last Resort: Re-add Issues

If issues are truly missing (not just hidden by filters), you can re-run:

```bash
cd /Users/kousha/Sites/Local/GoMeta
go run scripts/add_issues_to_project.go
```

This script is idempotent - it won't create duplicates, just ensures all issues are in the project.

**Note**: Wait for API rate limit to reset (check with `gh api rate_limit`)

---

## Need More Help?

### Check API Rate Limit:
```bash
gh api rate_limit
```

### Verify Issues Exist:
```bash
gh issue list --repo iRavenIO/GoMeta-HTTP --label phase-1 --limit 20
```

### Check Project Exists:
Visit: https://github.com/orgs/iRavenIO/projects/4

---

## Most Likely Solution

**95% of the time, it's one of these:**

1. ✅ **View has a filter active** → Clear all filters
2. ✅ **Board view with no Status set** → Switch to Table view first
3. ✅ **Looking at wrong view/project** → Verify URL is /projects/4/views/1

**After clearing filters and switching to Table view, you should see all 76 issues!** 🎉

---

## Next Steps After Issues Are Visible

1. ✅ Verify all 76 issues are visible in Table view
2. ✅ Bulk set Status field values (see PROJECT_STATUS_SETUP_GUIDE.md)
3. ✅ Create Board view grouped by Status
4. ✅ Start using your kanban board!

---

**Created**: November 2, 2025
**Issues Range**: #123-#199 (76 total)
**Project**: https://github.com/orgs/iRavenIO/projects/4
