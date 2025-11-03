package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	// Read the mapping file
	mappingData, err := os.ReadFile("task_to_issue_mapping.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading mapping file: %v\n", err)
		os.Exit(1)
	}

	var mapping map[string]string
	if err := json.Unmarshal(mappingData, &mapping); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing mapping file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d issues to update\n", len(mapping))

	// Project details
	projectNumber := "4"
	owner := "iRavenIO"
	repo := "GoMeta-HTTP"

	// Status field options
	statusOptions := map[string]string{
		"Backlog":     "f75ad846",
		"Ready":       "61e4505c",
		"In progress": "47fc9ee4",
		"In review":   "df73e18b",
		"Done":        "98236657",
	}

	successCount := 0
	failCount := 0

	for taskID, issueNumber := range mapping {
		fmt.Printf("Processing %s (issue #%s)... ", taskID, issueNumber)

		// Get issue labels
		labels, err := getIssueLabels(owner, repo, issueNumber)
		if err != nil {
			fmt.Printf("❌ Failed to get labels: %v\n", err)
			failCount++
			continue
		}

		// Determine status based on labels
		var status string
		if containsLabel(labels, "status:completed") {
			status = "Done"
		} else if containsLabel(labels, "status:in-progress") {
			status = "In progress"
		} else if containsLabel(labels, "status:todo") {
			status = "Ready"
		} else {
			status = "Backlog"
		}

		// Get project item ID for this issue
		itemID, err := getProjectItemID(projectNumber, owner, issueNumber, repo)
		if err != nil {
			fmt.Printf("❌ Failed to get item ID: %v\n", err)
			failCount++
			continue
		}

		// Update status
		err = updateItemStatus(projectNumber, owner, itemID, statusOptions[status])
		if err != nil {
			fmt.Printf("❌ Failed to update status: %v\n", err)
			failCount++
			continue
		}

		fmt.Printf("✅ Set to '%s'\n", status)
		successCount++

		// Rate limiting
		time.Sleep(300 * time.Millisecond)
	}

	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Total issues: %d\n", len(mapping))
	fmt.Printf("Successfully updated: %d\n", successCount)
	fmt.Printf("Failed: %d\n", failCount)

	if failCount > 0 {
		os.Exit(1)
	}
}

func getIssueLabels(owner, repo, issueNumber string) ([]string, error) {
	cmd := exec.Command("gh", "issue", "view", issueNumber,
		"--repo", fmt.Sprintf("%s/%s", owner, repo),
		"--json", "labels",
		"--jq", ".labels[].name")

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	labels := strings.Split(strings.TrimSpace(string(output)), "\n")
	return labels, nil
}

func containsLabel(labels []string, label string) bool {
	for _, l := range labels {
		if l == label {
			return true
		}
	}
	return false
}

func getProjectItemID(projectNumber, owner, issueNumber, repo string) (string, error) {
	// List all items and find the one matching our issue
	cmd := exec.Command("gh", "project", "item-list", projectNumber,
		"--owner", owner,
		"--format", "json",
		"--limit", "200")

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	var items []map[string]interface{}
	if err := json.Unmarshal(output, &items); err != nil {
		return "", err
	}

	// Find item matching our issue number
	issueURL := fmt.Sprintf("https://github.com/%s/%s/issues/%s", owner, repo, issueNumber)
	for _, item := range items {
		if content, ok := item["content"].(map[string]interface{}); ok {
			if url, ok := content["url"].(string); ok && url == issueURL {
				if id, ok := item["id"].(string); ok {
					return id, nil
				}
			}
		}
	}

	return "", fmt.Errorf("item not found for issue #%s", issueNumber)
}

func updateItemStatus(projectNumber, owner, itemID, statusOptionID string) error {
	// Get project ID
	cmd := exec.Command("gh", "project", "view", projectNumber,
		"--owner", owner,
		"--format", "json",
		"--jq", ".id")

	output, err := cmd.Output()
	if err != nil {
		return err
	}

	projectID := strings.TrimSpace(string(output))

	// Get status field ID
	cmd = exec.Command("gh", "project", "field-list", projectNumber,
		"--owner", owner,
		"--format", "json",
		"--jq", `.fields[] | select(.name == "Status") | .id`)

	output, err = cmd.Output()
	if err != nil {
		return err
	}

	statusFieldID := strings.TrimSpace(string(output))

	// Update the item
	cmd = exec.Command("gh", "project", "item-edit",
		"--id", itemID,
		"--project-id", projectID,
		"--field-id", statusFieldID,
		"--single-select-option-id", statusOptionID)

	output, err = cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %s", err, string(output))
	}

	return nil
}
