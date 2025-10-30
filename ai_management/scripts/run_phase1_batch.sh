#!/bin/bash

# Phase 1 Batch Processing Executor
# Processes all 4 batches of files for markdown optimization

set -e

REPO_ROOT="/Users/kousha/Sites/Local/GoMeta"
SCRIPTS_DIR="${REPO_ROOT}/ai_management/scripts"
METRICS_DIR="${REPO_ROOT}/ai_management/metrics"

mkdir -p "${METRICS_DIR}"

echo "======================================"
echo "Phase 1 Batch Processing - Starting"
echo "======================================"

TOTAL_PROCESSED=0
TOTAL_SKIPPED=0
TOTAL_ERRORS=0

# Function to process a batch
process_batch() {
    local batch_name="$1"
    shift
    local files=("$@")

    echo ""
    echo "Batch: $batch_name"
    echo "---"

    local batch_processed=0
    local batch_skipped=0

    for file in "${files[@]}"; do
        [ -z "$file" ] && continue

        local full_path="${REPO_ROOT}/${file}"

        if [ ! -f "$full_path" ]; then
            echo "  SKIP: $file (not found)"
            ((batch_skipped++))
            continue
        fi

        echo "  Processing: $file"
        if python3 "${SCRIPTS_DIR}/apply_phase1_frontmatter.py" \
            --file "$full_path" \
            --preserve-content > /dev/null 2>&1; then
            echo "    ✓ SUCCESS"
            ((batch_processed++))
        else
            echo "    ✗ ERROR"
            ((TOTAL_ERRORS++))
        fi
    done

    echo "$batch_name Summary: $batch_processed processed, $batch_skipped skipped"
    ((TOTAL_PROCESSED += batch_processed))
    ((TOTAL_SKIPPED += batch_skipped))
}

# Batch 1: Root Documentation Files
BATCH_1=(
    "README.md"
    "ARCHITECTURE.md"
    "DEVELOPMENT_PHASES.md"
    "HANDOVER_DOCUMENT.md"
    "CHANGELOG.md"
    "GETTING_STARTED.md"
    "ROADMAP.md"
)

process_batch "Batch 1: Root Documentation" "${BATCH_1[@]}"

# Batch 2: Task Definition Files
BATCH_2=(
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
)

process_batch "Batch 2: Task Definitions" "${BATCH_2[@]}"

# Batch 3: Documentation Files
BATCH_3=(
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
)

process_batch "Batch 3: Documentation" "${BATCH_3[@]}"

# Batch 4: GoMeta-HTTP Files
BATCH_4=(
    "GoMeta-HTTP/README.md"
    "GoMeta-HTTP/VALIDATION.md"
)

process_batch "Batch 4: GoMeta-HTTP" "${BATCH_4[@]}"

# Final summary
echo ""
echo "======================================"
echo "Phase 1 Batch Processing - Complete"
echo "======================================"
echo "Total Processed: $TOTAL_PROCESSED"
echo "Total Skipped: $TOTAL_SKIPPED"
echo "Total Errors: $TOTAL_ERRORS"

if [ $TOTAL_ERRORS -eq 0 ]; then
    echo "Status: ✓ ALL BATCHES SUCCESSFUL"
    exit 0
else
    echo "Status: ✗ SOME ERRORS OCCURRED"
    exit 1
fi
