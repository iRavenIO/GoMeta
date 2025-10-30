#!/bin/bash

# Phase 1 Batch Processing Script
# Purpose: Automate optimization of 40 target markdown files
# Schema: ai_management/frontmatter_schema.yml
# Tools: optimize_markdown.sh + validate_frontmatter.py

set -e

# Configuration
REPO_ROOT="/Users/kousha/Sites/Local/GoMeta"
SCRIPTS_DIR="${REPO_ROOT}/ai_management/scripts"
SCHEMA_FILE="${REPO_ROOT}/ai_management/frontmatter_schema.yml"
METRICS_DIR="${REPO_ROOT}/ai_management/metrics"
LOG_FILE="${METRICS_DIR}/phase1_execution.log"

# Create metrics directory if needed
mkdir -p "${METRICS_DIR}"

# Initialize log
echo "=== Phase 1 Batch Processing Started ===" > "${LOG_FILE}"
echo "Start Time: $(date)" >> "${LOG_FILE}"
echo "Repo Root: ${REPO_ROOT}" >> "${LOG_FILE}"
echo "" >> "${LOG_FILE}"

# Function to log messages
log_message() {
    echo "$1"
    echo "$1" >> "${LOG_FILE}"
}

# Function to process a batch of files
process_batch() {
    local batch_name="$1"
    shift
    local files=("$@")

    log_message ""
    log_message "=========================================="
    log_message "Processing ${batch_name}"
    log_message "=========================================="
    log_message "Total files in batch: ${#files[@]}"

    local processed=0
    local failed=0

    for file in "${files[@]}"; do
        if [ -z "$file" ]; then
            continue
        fi

        local full_path="${REPO_ROOT}/${file}"

        if [ ! -f "$full_path" ]; then
            log_message "SKIP: $file (file not found)"
            ((failed++))
            continue
        fi

        log_message ""
        log_message "Processing: $file"

        # Create backup before optimization
        cp "$full_path" "${full_path}.backup_phase1"

        # Apply optimization
        if python3 "${SCRIPTS_DIR}/apply_pilot_frontmatter.py" \
            --file "$full_path" \
            --schema "$SCHEMA_FILE" \
            --preserve-content >> "${LOG_FILE}" 2>&1; then

            log_message "SUCCESS: $file optimized"
            ((processed++))
        else
            log_message "ERROR: Failed to optimize $file"
            # Restore backup on failure
            mv "${full_path}.backup_phase1" "$full_path"
            ((failed++))
        fi
    done

    log_message ""
    log_message "Batch Summary: $batch_name"
    log_message "  Processed: $processed"
    log_message "  Failed: $failed"
    log_message "  Success Rate: $(( (processed * 100) / (processed + failed) ))%"

    return $failed
}

# Define batches
# Batch 1: Root Documentation (8 files)
BATCH_1=(
    "README.md"
    "ARCHITECTURE.md"
    "DEVELOPMENT_PHASES.md"
    "HANDOVER_DOCUMENT.md"
    "CHANGELOG.md"
    "GETTING_STARTED.md"
    "ROADMAP.md"
    "CONTRIBUTING.md"
)

# Batch 2: Task Definitions (20 files)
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

# Batch 3: Documentation Guides (10 files)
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

# Batch 4: GoMeta-HTTP (2 files)
BATCH_4=(
    "GoMeta-HTTP/README.md"
    "GoMeta-HTTP/VALIDATION.md"
)

# Main execution
main() {
    log_message "Starting Phase 1 batch processing..."
    log_message "Schema: $SCHEMA_FILE"

    local total_failed=0

    # Process batches
    process_batch "Batch 1: Root Documentation" "${BATCH_1[@]}"
    ((total_failed += $?))

    process_batch "Batch 2: Task Definitions" "${BATCH_2[@]}"
    ((total_failed += $?))

    process_batch "Batch 3: Documentation Guides" "${BATCH_3[@]}"
    ((total_failed += $?))

    process_batch "Batch 4: GoMeta-HTTP" "${BATCH_4[@]}"
    ((total_failed += $?))

    # Summary
    log_message ""
    log_message "=========================================="
    log_message "FINAL SUMMARY"
    log_message "=========================================="
    log_message "Total failures: $total_failed"
    log_message "End Time: $(date)"

    if [ $total_failed -eq 0 ]; then
        log_message "Status: ALL BATCHES COMPLETED SUCCESSFULLY"
        return 0
    else
        log_message "Status: SOME FILES FAILED - Review log for details"
        return 1
    fi
}

# Run main function
main
EXIT_CODE=$?

# Print log file for user
echo ""
echo "=== Execution Log ==="
cat "${LOG_FILE}"
echo "===================="

exit $EXIT_CODE
