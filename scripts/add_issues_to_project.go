package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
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

	fmt.Printf("Found %d issues to add to project\n", len(mapping))

	// Project details
	projectNumber := "4"
	owner := "iRavenIO"
	repo := "GoMeta-HTTP"

	// Get project ID
	projectID, err := getProjectID(owner, projectNumber)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting project ID: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Project ID: %s\n", projectID)

	// Add each issue to the project
	successCount := 0
	failCount := 0

	for taskID, issueNumber := range mapping {
		fmt.Printf("Adding %s (issue #%s) to project... ", taskID, issueNumber)

		issueURL := fmt.Sprintf("https://github.com/%s/%s/issues/%s", owner, repo, issueNumber)

		err := addIssueToProject(projectID, issueURL)
		if err != nil {
			fmt.Printf("❌ FAILED: %v\n", err)
			failCount++
		} else {
			fmt.Printf("✅ SUCCESS\n")
			successCount++
		}

		// Rate limiting: sleep briefly between requests
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Total issues: %d\n", len(mapping))
	fmt.Printf("Successfully added: %d\n", successCount)
	fmt.Printf("Failed: %d\n", failCount)

	if failCount > 0 {
		os.Exit(1)
	}
}

func getProjectID(owner, projectNumber string) (string, error) {
	cmd := exec.Command("gh", "project", "view", projectNumber,
		"--owner", owner,
		"--format", "json",
		"--jq", ".id")

	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("gh command failed: %s", string(exitErr.Stderr))
		}
		return "", err
	}

	projectID := string(output)
	projectID = projectID[:len(projectID)-1] // Remove trailing newline

	return projectID, nil
}

func addIssueToProject(projectNumber, issueURL string) error {
	// Use project number (4) instead of project ID
	cmd := exec.Command("gh", "project", "item-add", "4",
		"--owner", "iRavenIO",
		"--url", issueURL)

	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check if item already exists
		outputStr := string(output)
		if outputStr != "" && (
			containsString(outputStr, "already exists") ||
			containsString(outputStr, "duplicate") ||
			containsString(outputStr, "already in project")) {
			return nil // Not an error, just already added
		}
		return fmt.Errorf("%s", outputStr)
	}

	return nil
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
