#!/bin/bash

PROJECT_ID="PVT_kwDODlkMnM4BG_wU"
STATUS_FIELD_ID="PVTSSF_lADODlkMnM4BG_wUzg34S1Q"
REPO="iRavenIO/GoMeta-HTTP"

# Get the "Ready" status option ID  
READY_OPTION_ID=$(gh api graphql -f query='
query {
  node(id: "PVTSSF_lADODlkMnM4BG_wUzg34S1Q") {
    ... on ProjectV2SingleSelectField {
      options {
        id
        name
      }
    }
  }
}' 2>/dev/null | jq -r '.data.node.options[] | select(.name=="Ready") | .id')

echo "Ready Status Option ID: $READY_OPTION_ID"
echo ""
echo "Moving Phase 1.1 tasks (Issues 266-271) to Ready status..."
echo ""

MOVED=0

for issue_number in 266 267 268 269 270 271; do
  # Get the project item ID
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
    echo "✗ Issue #$issue_number - Not in project"
    continue
  fi
  
  # Update status to Ready
  gh api graphql -f query="
    mutation {
      updateProjectV2ItemFieldValue(input: {
        projectId: \"$PROJECT_ID\"
        itemId: \"$ITEM_ID\"
        fieldId: \"$STATUS_FIELD_ID\"
        value: {
          singleSelectOptionId: \"$READY_OPTION_ID\"
        }
      }) {
        projectV2Item {
          id
        }
      }
    }" 2>/dev/null
  
  if [ $? -eq 0 ]; then
    MOVED=$((MOVED + 1))
    echo "✓ Issue #$issue_number → Ready"
  else
    echo "✗ Issue #$issue_number - Failed"
  fi
done

echo ""
echo "========================================="
echo "COMPLETE"
echo "========================================="
echo "Moved to Ready: $MOVED/6"
echo ""
echo "Phase 1.1 tasks are now ready for execution!"

