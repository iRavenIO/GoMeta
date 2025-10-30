#!/bin/bash

# Fast Phase 1 Batch Processing - Optimized for speed
# Uses parallel processing where safe

set -e

REPO_ROOT="/Users/kousha/Sites/Local/GoMeta"
SCRIPTS_DIR="${REPO_ROOT}/ai_management/scripts"
PYTHON_SCRIPT="${SCRIPTS_DIR}/apply_phase1_frontmatter.py"

TOTAL_PROCESSED=0
TOTAL_SKIPPED=0
TOTAL_ERRORS=0

process_file() {
    local file="$1"
    local full_path="${REPO_ROOT}/${file}"

    if [ ! -f "$full_path" ]; then
        return 2  # Skip
    fi

    python3 "$PYTHON_SCRIPT" --file "$full_path" --preserve-content > /dev/null 2>&1
    return $?
}

export -f process_file
export REPO_ROOT PYTHON_SCRIPT

# Define all files to process
ALL_FILES=(
    # Batch 1: Root Documentation (7 files - CONTRIBUTING.md doesn't exist)
    "README.md"
    "ARCHITECTURE.md"
    "DEVELOPMENT_PHASES.md"
    "HANDOVER_DOCUMENT.md"
    "CHANGELOG.md"
    "GETTING_STARTED.md"
    "ROADMAP.md"

    # Batch 2: Task Definitions (17 files)
    "tasks/phase-1-core-foundation/PO-001-basic-runtime.md"
    "tasks/phase-1-core-foundation/PO-002-basic-context-implementation.md"
    "tasks/phase-1-core-foundation/PO-003-basic-registry-implementation.md"
    "tasks/phase-1-core-foundation/PO-004-enhanced-context-transactions.md"
    "tasks/phase-1-core-foundation/PO-005-event-pubsub-mechanism.md"
    "tasks/phase-1-core-foundation/PO-006-advanced-registry-dag.md"
    "tasks/phase-1-core-foundation/PO-007-circular-dependency-detection.md"
    "tasks/phase-1-core-foundation/PO-008-module-prioritization.md"
    "tasks/phase-1-core-foundation/PO-009-configuration-viper.md"
    "tasks/phase-1-core-foundation/PO-010-configuration-validation.md"
    "tasks/phase-1-core-foundation/PO-011-pipeline-stage-management.md"
    "tasks/phase-1-core-foundation/PO-012-error-handling-system.md"
    "tasks/phase-1-core-foundation/PO-013-error-recovery-strategies.md"
    "tasks/phase-1-core-foundation/PO-014-structured-logging.md"
    "tasks/phase-1-core-foundation/PO-015-core-test-suite.md"
    "tasks/phase-1-core-foundation/README.md"
    "tasks/PHASES.md"

    # Batch 3: Documentation (10 files)
    "docs/CIRCULAR_DEPENDENCY_DETECTION.md"
    "docs/MODULE_PRIORITY_SYSTEM.md"
    "docs/PIPELINE_STAGES.md"
    "docs/PRIORITY_SYSTEM_USER_GUIDE.md"
    "docs/EVENT-PUBSUB-GUIDE.md"
    "docs/REGISTRY-DAG-GUIDE.md"
    "docs/REGISTRY-DAG-API.md"
    "docs/REGISTRY-DAG-MIGRATION.md"
    "docs/README-REGISTRY-DAG.md"
    "docs/EVENT-PUBSUB-API.md"

    # Batch 4: GoMeta-HTTP (2 files)
    "GoMeta-HTTP/README.md"
    "GoMeta-HTTP/VALIDATION.md"
)

echo "Phase 1 Batch Processing - Fast Mode"
echo "===================================="
echo "Total files to process: ${#ALL_FILES[@]}"
echo ""

for file in "${ALL_FILES[@]}"; do
    full_path="${REPO_ROOT}/${file}"

    if [ ! -f "$full_path" ]; then
        echo "SKIP: $file (not found)"
        ((TOTAL_SKIPPED++))
    else
        if python3 "$PYTHON_SCRIPT" --file "$full_path" --preserve-content > /dev/null 2>&1; then
            echo "OK:   $file"
            ((TOTAL_PROCESSED++))
        else
            echo "ERR:  $file"
            ((TOTAL_ERRORS++))
        fi
    fi
done

echo ""
echo "===================================="
echo "Phase 1 Batch Processing - Complete"
echo "===================================="
echo "Processed: $TOTAL_PROCESSED"
echo "Skipped:   $TOTAL_SKIPPED"
echo "Errors:    $TOTAL_ERRORS"
echo "Total:     $((TOTAL_PROCESSED + TOTAL_SKIPPED + TOTAL_ERRORS))"

if [ $TOTAL_ERRORS -eq 0 ]; then
    echo ""
    echo "Status: ALL FILES PROCESSED SUCCESSFULLY"
    exit 0
else
    echo ""
    echo "Status: SOME ERRORS OCCURRED"
    exit 1
fi
