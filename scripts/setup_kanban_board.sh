#!/bin/bash

# Setup Kanban Board - Set all issues to correct status columns
# This script uses GitHub CLI to update project item statuses

set -e

PROJECT_NUMBER="4"
ORG="iRavenIO"
REPO="GoMeta-HTTP"

echo "🚀 Setting up Kanban Board for Project #${PROJECT_NUMBER}"
echo "=================================================="
echo ""

# Get project ID
echo "📋 Getting project ID..."
PROJECT_ID=$(gh api graphql -f query='
  query {
    organization(login: "'$ORG'") {
      projectV2(number: '$PROJECT_NUMBER') {
        id
      }
    }
  }
' --jq '.data.organization.projectV2.id' 2>/dev/null || echo "")

if [ -z "$PROJECT_ID" ]; then
    echo "❌ Could not get project ID. Waiting for rate limit to reset..."
    echo "⏰ Please wait 50 minutes and run this script again"
    exit 1
fi

echo "✅ Project ID: $PROJECT_ID"
echo ""

# Get Status field ID and option IDs
echo "📋 Getting Status field configuration..."
STATUS_FIELD=$(gh api graphql -f query='
  query {
    organization(login: "'$ORG'") {
      projectV2(number: '$PROJECT_NUMBER') {
        field(name: "Status") {
          ... on ProjectV2SingleSelectField {
            id
            options {
              id
              name
            }
          }
        }
      }
    }
  }
' --jq '.data.organization.projectV2.field' 2>/dev/null || echo "")

if [ -z "$STATUS_FIELD" ]; then
    echo "❌ Could not get Status field. Rate limit issue."
    exit 1
fi

STATUS_FIELD_ID=$(echo "$STATUS_FIELD" | jq -r '.id')
DONE_OPTION_ID=$(echo "$STATUS_FIELD" | jq -r '.options[] | select(.name=="Done") | .id')
READY_OPTION_ID=$(echo "$STATUS_FIELD" | jq -r '.options[] | select(.name=="Ready") | .id')
IN_PROGRESS_OPTION_ID=$(echo "$STATUS_FIELD" | jq -r '.options[] | select(.name=="In progress") | .id')

echo "✅ Status Field ID: $STATUS_FIELD_ID"
echo "✅ Done option: $DONE_OPTION_ID"
echo "✅ Ready option: $READY_OPTION_ID"
echo "✅ In Progress option: $IN_PROGRESS_OPTION_ID"
echo ""

# Read task mapping
if [ ! -f "task_to_issue_mapping.json" ]; then
    echo "❌ task_to_issue_mapping.json not found!"
    exit 1
fi

echo "📊 Processing issues..."
echo ""

DONE_COUNT=0
READY_COUNT=0
FAILED_COUNT=0

# Process each issue
for ISSUE_NUM in $(jq -r '.[]' task_to_issue_mapping.json); do
    echo -n "Processing issue #$ISSUE_NUM... "

    # Get issue labels
    LABELS=$(gh api "repos/$ORG/$REPO/issues/$ISSUE_NUM" --jq '.labels[].name' 2>/dev/null || echo "")

    if [ -z "$LABELS" ]; then
        echo "❌ Failed to get labels"
        ((FAILED_COUNT++))
        continue
    fi

    # Determine status based on labels
    if echo "$LABELS" | grep -q "status:completed"; then
        STATUS_OPTION_ID="$DONE_OPTION_ID"
        STATUS_NAME="Done"
        ((DONE_COUNT++))
    elif echo "$LABELS" | grep -q "status:in-progress"; then
        STATUS_OPTION_ID="$IN_PROGRESS_OPTION_ID"
        STATUS_NAME="In Progress"
    else
        STATUS_OPTION_ID="$READY_OPTION_ID"
        STATUS_NAME="Ready"
        ((READY_COUNT++))
    fi

    # Get project item ID for this issue
    ITEM_ID=$(gh api graphql -f query='
      query {
        organization(login: "'$ORG'") {
          projectV2(number: '$PROJECT_NUMBER') {
            items(first: 100) {
              nodes {
                id
                content {
                  ... on Issue {
                    number
                  }
                }
              }
            }
          }
        }
      }
    ' --jq '.data.organization.projectV2.items.nodes[] | select(.content.number=='$ISSUE_NUM') | .id' 2>/dev/null || echo "")

    if [ -z "$ITEM_ID" ]; then
        echo "❌ Failed to get item ID"
        ((FAILED_COUNT++))
        continue
    fi

    # Update status
    gh api graphql -f query='
      mutation {
        updateProjectV2ItemFieldValue(input: {
          projectId: "'$PROJECT_ID'"
          itemId: "'$ITEM_ID'"
          fieldId: "'$STATUS_FIELD_ID'"
          value: {
            singleSelectOptionId: "'$STATUS_OPTION_ID'"
          }
        }) {
          projectV2Item {
            id
          }
        }
      }
    ' >/dev/null 2>&1

    if [ $? -eq 0 ]; then
        echo "✅ Set to '$STATUS_NAME'"
    else
        echo "❌ Failed to update"
        ((FAILED_COUNT++))
    fi

    # Rate limiting
    sleep 0.5
done

echo ""
echo "=================================================="
echo "✅ Kanban Board Setup Complete!"
echo ""
echo "📊 Summary:"
echo "   - Done column: $DONE_COUNT issues"
echo "   - Ready column: $READY_COUNT issues"
echo "   - Failed: $FAILED_COUNT issues"
echo ""
echo "🎯 View your board at:"
echo "   https://github.com/orgs/$ORG/projects/$PROJECT_NUMBER"
echo ""
echo "💡 Create a Board view grouped by 'Status' to see the kanban columns!"
echo "=================================================="
