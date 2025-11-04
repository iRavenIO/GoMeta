#!/bin/bash
TASK_ID=$1

claude --dangerously-skip-permissions -c task-reader "Read issue #$TASK_ID"
claude --dangerously-skip-permissions -c architect-a "Design architecture for task_$TASK_ID.json"
claude --dangerously-skip-permissions -c architect-b "Review architecture/task_$TASK_ID.md"
claude --dangerously-skip-permissions -c test-generator "Generate tests for task_$TASK_ID"
claude --dangerously-skip-permissions -c dev-agent "Implement Go code for task_$TASK_ID"
claude --dangerously-skip-permissions -c tester "Run tests for branch feat/task_$TASK_ID"
claude --dangerously-skip-permissions -c change-agent "Apply valid PR comments for task_$TASK_ID"
claude --dangerously-skip-permissions -c doc-agent "Document implementation for task_$TASK_ID"
claude --dangerously-skip-permissions -c release-agent "Merge and release task_$TASK_ID"
