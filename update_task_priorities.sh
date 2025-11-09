#!/bin/bash

# ============================================================================
# GitHub Task Priority Bulk Update Script
# Purpose: Update all 312 GoMeta-HTTP refactoring tasks with correct execution order
# ============================================================================

# Configuration
REPO="iRavenIO/GoMeta-HTTP"
WORKSPACE="/Users/kousha/Sites/Local/GoMeta"
OUTPUT_FILE="$WORKSPACE/task_priority_mapping.csv"
LOG_FILE="$WORKSPACE/task_updates.log"

# Color codes for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Initialize log
> "$LOG_FILE"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}GitHub Task Priority Bulk Update${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "Repository: $REPO"
echo "Workspace: $WORKSPACE"
echo "Output Log: $LOG_FILE"
echo ""

# ============================================================================
# STEP 1: Extract all task mappings (Issue# → Task#)
# ============================================================================

echo -e "${YELLOW}STEP 1: Extracting all task numbers from GitHub issues...${NC}"

cd "$WORKSPACE"

# Get all open issues with task info
gh issue list --repo "$REPO" --state open --limit 500 2>/dev/null | \
  grep -E "Task [0-9]" | \
  awk -F'\t' '{
    issue=$1
    title=$3
    if (match(title, /Task ([0-9]+\.[0-9]+\.[0-9]+)/)) {
      task = substr(title, RSTART+5, RLENGTH-5)
      print issue "," task
    }
  }' > "$OUTPUT_FILE"

TOTAL_TASKS=$(wc -l < "$OUTPUT_FILE" | tr -d ' ')
echo -e "${GREEN}✓ Found $TOTAL_TASKS tasks${NC}"
echo ""

# ============================================================================
# STEP 2: Sort tasks by task number and assign priority order
# ============================================================================

echo -e "${YELLOW}STEP 2: Sorting tasks and assigning priority order...${NC}"

awk -F',' '{
  issue=$1
  task=$2
  split(task, parts, ".")
  phase=parts[1]
  section=parts[2]
  item=parts[3]
  sortkey=sprintf("%06d%06d%06d", phase, section, item)
  print sortkey "," issue "," task
}' "$OUTPUT_FILE" | sort | awk -F',' '{
  issue=$2
  task=$3
  priority=NR
  print issue "," task "," priority
}' > "${OUTPUT_FILE}.sorted"

echo -e "${GREEN}✓ Tasks sorted by execution order${NC}"
echo ""
echo -e "${YELLOW}First 10 tasks:${NC}"
head -10 "${OUTPUT_FILE}.sorted"
echo ""
echo -e "${YELLOW}Last 10 tasks:${NC}"
tail -10 "${OUTPUT_FILE}.sorted"
echo ""

# ============================================================================
# STEP 3: Update each issue with priority order
# ============================================================================

echo -e "${YELLOW}STEP 3: Updating GitHub issues with priority order...${NC}"
echo ""

UPDATED=0
FAILED=0

while IFS=',' read -r issue task priority; do
  CURRENT_BODY=$(gh issue view "$issue" --repo "$REPO" --json body -q '.body' 2>/dev/null || echo "")
  
  if echo "$CURRENT_BODY" | grep -q "**Priority Order**"; then
    NEW_BODY=$(echo "$CURRENT_BODY" | sed "s/\*\*Priority Order\*\*:.*/\*\*Priority Order\*\*: $priority of $TOTAL_TASKS (Task $task)/")
  else
    NEW_BODY=$(echo "$CURRENT_BODY" | awk -v priority="$priority" -v total="$TOTAL_TASKS" -v task="$task" '
      /\*\*Objective\*\*:/ {
        print
        getline
        print
        print ""
        print "**Priority Order**: " priority " of " total " (Task " task ")"
        next
      }
      {print}
    ')
  fi
  
  if echo "$NEW_BODY" | gh issue edit "$issue" --repo "$REPO" --body-file - 2>/dev/null; then
    UPDATED=$((UPDATED + 1))
    echo -e "${GREEN}✓ [$priority/$TOTAL_TASKS] Issue #$issue (Task $task)${NC}" | tee -a "$LOG_FILE"
  else
    FAILED=$((FAILED + 1))
    echo -e "${RED}✗ [$priority/$TOTAL_TASKS] Issue #$issue (Task $task) - FAILED${NC}" | tee -a "$LOG_FILE"
  fi
  
  if [ $((priority % 10)) -eq 0 ]; then
    echo -e "${YELLOW}... processed $priority tasks, waiting 3 seconds...${NC}"
    sleep 3
  fi
done < "${OUTPUT_FILE}.sorted"

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}BULK UPDATE COMPLETE${NC}"
echo -e "${GREEN}========================================${NC}"
echo "Total Tasks: $TOTAL_TASKS"
echo -e "${GREEN}Updated: $UPDATED${NC}"
if [ $FAILED -gt 0 ]; then
  echo -e "${RED}Failed: $FAILED${NC}"
fi
echo ""
echo "Full log: $LOG_FILE"
