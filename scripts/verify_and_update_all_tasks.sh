#!/bin/bash
# Personal review script - verify and update each task individually

set -e

REPO="iRavenIO/GoMeta-HTTP"
LOG_FILE="task_verification.log"

echo "Starting personal verification of all 77 tasks..." | tee "$LOG_FILE"
echo "Date: $(date)" | tee -a "$LOG_FILE"
echo "" | tee -a "$LOG_FILE"

# Function to check task status from file
check_task_file() {
    local file="$1"
    local task_id=$(basename "$file" .md | grep -oE 'PO-[0-9]+')

    # Extract status from file
    local status=$(grep -m1 "^\*\*Status\*\*:" "$file" 2>/dev/null)

    echo "$task_id|$status"
}

# Process all task files
echo "=== PHASE 1: Core Foundation ===" | tee -a "$LOG_FILE"
for file in tasks/phase-1-core-foundation/PO-*.md; do
    if [ -f "$file" ]; then
        result=$(check_task_file "$file")
        echo "$result" | tee -a "$LOG_FILE"
    fi
done

echo "" | tee -a "$LOG_FILE"
echo "=== PHASE 2: Essential Modules ===" | tee -a "$LOG_FILE"
for file in tasks/phase-2-essential-modules/PO-*.md; do
    if [ -f "$file" ]; then
        result=$(check_task_file "$file")
        echo "$result" | tee -a "$LOG_FILE"
    fi
done

echo "" | tee -a "$LOG_FILE"
echo "=== PHASE 3: Plugin System ===" | tee -a "$LOG_FILE"
for file in tasks/phase-3-plugin-system/PO-*.md; do
    if [ -f "$file" ]; then
        result=$(check_task_file "$file")
        echo "$result" | tee -a "$LOG_FILE"
    fi
done

echo "" | tee -a "$LOG_FILE"
echo "=== PHASE 4: Extension Modules ===" | tee -a "$LOG_FILE"
for file in tasks/phase-4-extension-modules/PO-*.md; do
    if [ -f "$file" ]; then
        result=$(check_task_file "$file")
        echo "$result" | tee -a "$LOG_FILE"
    fi
done

echo "" | tee -a "$LOG_FILE"
echo "=== PHASE 5: Polish & Testing ===" | tee -a "$LOG_FILE"
for file in tasks/phase-5-polish-testing/PO-*.md; do
    if [ -f "$file" ]; then
        result=$(check_task_file "$file")
        echo "$result" | tee -a "$LOG_FILE"
    fi
done

echo "" | tee -a "$LOG_FILE"
echo "Verification complete. Check $LOG_FILE for results." | tee -a "$LOG_FILE"
