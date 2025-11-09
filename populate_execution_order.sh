#!/bin/bash

PROJECT_ID="PVT_kwDODlkMnM4BG_wU"
FIELD_ID="PVTF_lADODlkMnM4BG_wUzg4OmOk"
REPO="iRavenIO/GoMeta-HTTP"

echo "Populating Execution Order field for all 322 tasks..."

UPDATED=0
FAILED=0

while IFS=',' read -r issue_number task_number priority; do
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
  
  # Update the Execution Order field
  RESULT=$(gh api graphql -f query="
    mutation {
      updateProjectV2ItemFieldValue(input: {
        projectId: \"$PROJECT_ID\"
        itemId: \"$ITEM_ID\"
        fieldId: \"$FIELD_ID\"
        value: {
          number: $priority
        }
      }) {
        projectV2Item {
          id
        }
      }
    }" 2>/dev/null)
  
  if [ $? -eq 0 ]; then
    UPDATED=$((UPDATED + 1))
    echo "✓ [$priority/322] Issue #$issue_number (Task $task_number)"
  else
    FAILED=$((FAILED + 1))
    echo "✗ [$priority/322] Issue #$issue_number (Task $task_number) - FAILED"
  fi
  
  # Rate limiting
  if [ $((priority % 10)) -eq 0 ]; then
    echo "... waiting 2 seconds..."
    sleep 2
  fi
done < task_priority_mapping.csv.sorted

echo ""
echo "========================================="
echo "COMPLETE"
echo "========================================="
echo "Updated: $UPDATED"
echo "Failed: $FAILED"
