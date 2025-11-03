#!/bin/bash
# Check all issues for missing status labels

REPO="iRavenIO/GoMeta-HTTP"

echo "Checking all issues #123-#199 for status labels..."
echo ""

missing_status=()
has_completed=()
has_todo=()
has_progress=()

for num in {123..199}; do
    # Get labels
    labels=$(gh api "repos/$REPO/issues/$num" --jq '.labels[].name' 2>/dev/null)

    # Check for status labels
    if echo "$labels" | grep -q "status:completed"; then
        has_completed+=($num)
    elif echo "$labels" | grep -q "status:in-progress"; then
        has_progress+=($num)
    elif echo "$labels" | grep -q "status:todo"; then
        has_todo+=($num)
    else
        missing_status+=($num)
    fi

    # Rate limit protection
    sleep 0.1
done

echo "=== SUMMARY ==="
echo ""
echo "Issues with status:completed: ${#has_completed[@]}"
echo "${has_completed[@]}"
echo ""
echo "Issues with status:todo: ${#has_todo[@]}"
echo "${has_todo[@]}"
echo ""
echo "Issues with status:in-progress: ${#has_progress[@]}"
echo "${has_progress[@]}"
echo ""
echo "Issues with NO status label: ${#missing_status[@]}"
if [ ${#missing_status[@]} -gt 0 ]; then
    echo "${missing_status[@]}"
    echo ""
    echo "=== DETAILS OF ISSUES WITHOUT STATUS ==="
    for num in "${missing_status[@]}"; do
        title=$(gh api "repos/$REPO/issues/$num" --jq '.title' 2>/dev/null)
        echo "#$num: $title"
    done
fi
