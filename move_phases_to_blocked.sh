#!/bin/bash

PROJECT_ID="PVT_kwDODlkMnM4BG_wU"
STATUS_FIELD_ID="PVTSSF_lADODlkMnM4BG_wUzg34S1Q"
REPO="iRavenIO/GoMeta-HTTP"

# Get the "Blocked" status option ID
BLOCKED_OPTION_ID=$(gh api graphql -f query='
query {
  node(id: "PVTSSF_lADODlkMnM4BG_wUzg34S1Q") {
    ... on ProjectV2SingleSelectField {
      options {
        id
        name
      }
    }
  }
}' 2>/dev/null | jq -r '.data.node.options[] | select(.name=="Blocked") | .id')

echo "Blocked Status Option ID: $BLOCKED_OPTION_ID"
echo ""
echo "Moving Phase 2-5 tasks (Execution Order 89-322) to Blocked status..."
echo ""

MOVED=0
FAILED=0

# Process tasks with Execution Order >= 89 (Phase 2-5)
while IFS=',' read -r issue_number task_number priority; do
  # Skip Phase 1 tasks (priority 1-88)
  if [ "$priority" -le 88 ]; then
    continue
  fi
  
  # Get the project item ID for this issue
  ITEM_ID=$(gh api graphql -f query="
    query {
      repository(owner: \"iRavenIO\", name: \"GoMeta-HTTP\") {
        issue(number: $issue_number) {
          projectItems(first: 10) {
            nodes {
              id
              project {
                id
              }
            }
          }
        }
      }
    }" 2>/dev/null | jq -r ".data.repository.issue.projectItems.nodes[] | select(.project.id==\"$PROJECT_ID\") | .id")
  
  if [ -z "$ITEM_ID" ]; then
    echo "✗ Issue #$issue_number - Not in project, skipping"
    continue
  fi
  
  # Update status to Blocked
  RESULT=$(gh api graphql -f query="
    mutation {
      updateProjectV2ItemFieldValue(input: {
        projectId: \"$PROJECT_ID\"
        itemId: \"$ITEM_ID\"
        fieldId: \"$STATUS_FIELD_ID\"
        value: {
          singleSelectOptionId: \"$BLOCKED_OPTION_ID\"
        }
      }) {
        projectV2Item {
          id
        }
      }
    }" 2>/dev/null)
  
  if [ $? -eq 0 ]; then
    MOVED=$((MOVED + 1))
    echo "✓ [$priority/322] Issue #$issue_number (Task $task_number) → Blocked"
  else
    FAILED=$((FAILED + 1))
    echo "✗ [$priority/322] Issue #$issue_number (Task $task_number) - FAILED"
  fi
  
  # Rate limiting
  if [ $((MOVED % 10)) -eq 0 ] && [ $MOVED -gt 0 ]; then
    echo "... waiting 2 seconds..."
    sleep 2
  fi
done < task_priority_mapping.csv.sorted

echo ""
echo "========================================="
echo "COMPLETE"
echo "========================================="
echo "Moved to Blocked: $MOVED"
echo "Failed: $FAILED"
echo ""
echo "Phase 1 tasks (1-88): Remain in Backlog"
echo "Phase 2-5 tasks (89-322): Now in Blocked"
