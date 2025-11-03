package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type Task struct {
	ID              string
	FilePath        string
	Title           string
	Status          string
	Priority        string
	Phase           string
	EstimatedEffort string
	ActualEffort    string
	Score           string
	Created         string
	Completed       string
	Body            string
	Dependencies    []string
	PRLinks         []string
	Labels          []string
}

func main() {
	tasksDir := "tasks"

	// Find all PO-*.md files
	tasks, err := findTaskFiles(tasksDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding task files: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d task files\n", len(tasks))

	// Parse each task file
	parsedTasks := make([]Task, 0, len(tasks))
	for _, taskFile := range tasks {
		task, err := parseTaskFile(taskFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing %s: %v\n", taskFile, err)
			continue
		}
		parsedTasks = append(parsedTasks, task)
	}

	fmt.Printf("Successfully parsed %d tasks\n", len(parsedTasks))

	// Find PR links for completed tasks
	for i := range parsedTasks {
		if strings.Contains(strings.ToLower(parsedTasks[i].Status), "complete") {
			prs := findPRLinks(parsedTasks[i].ID)
			parsedTasks[i].PRLinks = prs
		}
	}

	// Create GitHub issues
	createdIssues := make(map[string]string) // taskID -> issue number
	for _, task := range parsedTasks {
		issueNumber, err := createGitHubIssue(task)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating issue for %s: %v\n", task.ID, err)
			continue
		}
		createdIssues[task.ID] = issueNumber
		fmt.Printf("Created issue #%s for %s\n", issueNumber, task.ID)
	}

	// Save mapping
	if err := saveMappingFile(createdIssues); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving mapping file: %v\n", err)
	}

	fmt.Printf("\nMigration complete! Created %d GitHub issues\n", len(createdIssues))
}

func findTaskFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasPrefix(info.Name(), "PO-") && strings.HasSuffix(info.Name(), ".md") {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func parseTaskFile(filePath string) (Task, error) {
	task := Task{
		FilePath: filePath,
	}

	// Extract task ID from filename
	filename := filepath.Base(filePath)
	re := regexp.MustCompile(`PO-\d+`)
	if match := re.FindString(filename); match != "" {
		task.ID = match
	}

	// Determine phase from directory
	if strings.Contains(filePath, "phase-1") {
		task.Phase = "Phase 1"
		task.Labels = append(task.Labels, "phase-1")
	} else if strings.Contains(filePath, "phase-2") {
		task.Phase = "Phase 2"
		task.Labels = append(task.Labels, "phase-2")
	} else if strings.Contains(filePath, "phase-3") {
		task.Phase = "Phase 3"
		task.Labels = append(task.Labels, "phase-3")
	} else if strings.Contains(filePath, "phase-4") {
		task.Phase = "Phase 4"
		task.Labels = append(task.Labels, "phase-4")
	} else if strings.Contains(filePath, "phase-5") {
		task.Phase = "Phase 5"
		task.Labels = append(task.Labels, "phase-5")
	}

	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return task, err
	}

	lines := strings.Split(string(content), "\n")
	inFrontmatter := false
	frontmatterEnded := false
	bodyLines := []string{}

	for _, line := range lines {
		if strings.TrimSpace(line) == "---" {
			if !inFrontmatter && !frontmatterEnded {
				inFrontmatter = true
				continue
			} else if inFrontmatter {
				inFrontmatter = false
				frontmatterEnded = true
				continue
			}
		}

		if frontmatterEnded {
			bodyLines = append(bodyLines, line)

			// Extract metadata from body
			if strings.HasPrefix(line, "# ") && task.Title == "" {
				task.Title = strings.TrimPrefix(line, "# ")
			}
			if strings.HasPrefix(line, "**Status**:") {
				status := strings.TrimPrefix(line, "**Status**:")
				status = strings.TrimSpace(status)
				status = strings.TrimPrefix(status, "✅ ")
				status = strings.TrimPrefix(status, "🚧 ")
				status = strings.TrimPrefix(status, "📋 ")
				task.Status = status

				// Map status to label
				if strings.Contains(strings.ToLower(status), "complete") || strings.Contains(strings.ToLower(status), "done") {
					task.Labels = append(task.Labels, "status:completed")
				} else if strings.Contains(strings.ToLower(status), "progress") {
					task.Labels = append(task.Labels, "status:in-progress")
				} else {
					task.Labels = append(task.Labels, "status:todo")
				}
			}
			if strings.HasPrefix(line, "**Priority**:") {
				priority := strings.TrimPrefix(line, "**Priority**:")
				priority = strings.TrimSpace(priority)
				task.Priority = priority

				// Map priority to label
				if strings.Contains(priority, "P0") {
					task.Labels = append(task.Labels, "priority:critical")
				} else if strings.Contains(priority, "P1") {
					task.Labels = append(task.Labels, "priority:high")
				} else if strings.Contains(priority, "P2") {
					task.Labels = append(task.Labels, "priority:normal")
				} else if strings.Contains(priority, "P3") {
					task.Labels = append(task.Labels, "priority:low")
				}
			}
			if strings.HasPrefix(line, "**Score**:") {
				task.Score = strings.TrimSpace(strings.TrimPrefix(line, "**Score**:"))
			}
			if strings.HasPrefix(line, "**Estimated Effort**:") {
				task.EstimatedEffort = strings.TrimSpace(strings.TrimPrefix(line, "**Estimated Effort**:"))
			}
			if strings.HasPrefix(line, "**Actual Effort**:") {
				task.ActualEffort = strings.TrimSpace(strings.TrimPrefix(line, "**Actual Effort**:"))
			}
			if strings.HasPrefix(line, "**Created**:") {
				task.Created = strings.TrimSpace(strings.TrimPrefix(line, "**Created**:"))
			}
			if strings.HasPrefix(line, "**Completed**:") {
				task.Completed = strings.TrimSpace(strings.TrimPrefix(line, "**Completed**:"))
			}
		}
	}

	task.Body = strings.Join(bodyLines, "\n")

	return task, nil
}

func findPRLinks(taskID string) []string {
	var prs []string

	// Search for merged PRs mentioning this task ID in both repos
	repos := []string{"iRavenIO/GoMeta-HTTP", "iRavenIO/GoMeta"}

	for _, repo := range repos {
		cmd := exec.Command("gh", "pr", "list",
			"--repo", repo,
			"--state", "merged",
			"--search", taskID,
			"--json", "number,title,url",
			"--limit", "10")

		output, err := cmd.Output()
		if err != nil {
			continue
		}

		var results []map[string]interface{}
		if err := json.Unmarshal(output, &results); err != nil {
			continue
		}

		for _, pr := range results {
			if url, ok := pr["url"].(string); ok {
				prs = append(prs, url)
			}
		}
	}

	return prs
}

func createGitHubIssue(task Task) (string, error) {
	// Create issue body with all metadata
	body := fmt.Sprintf(`%s

---

## Task Metadata

- **Task ID**: %s
- **Status**: %s
- **Priority**: %s
- **Phase**: %s
- **Score**: %s
`, task.Body, task.ID, task.Status, task.Priority, task.Phase, task.Score)

	if task.EstimatedEffort != "" {
		body += fmt.Sprintf("- **Estimated Effort**: %s\n", task.EstimatedEffort)
	}
	if task.ActualEffort != "" {
		body += fmt.Sprintf("- **Actual Effort**: %s\n", task.ActualEffort)
	}
	if task.Created != "" {
		body += fmt.Sprintf("- **Created**: %s\n", task.Created)
	}
	if task.Completed != "" {
		body += fmt.Sprintf("- **Completed**: %s\n", task.Completed)
	}

	if len(task.PRLinks) > 0 {
		body += "\n## Related Pull Requests\n\n"
		for _, pr := range task.PRLinks {
			body += fmt.Sprintf("- %s\n", pr)
		}
	}

	// Create temporary file for body
	tmpFile, err := os.CreateTemp("", "gh-issue-*.md")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(body); err != nil {
		return "", err
	}
	tmpFile.Close()

	// Build gh issue create command
	args := []string{
		"issue", "create",
		"--repo", "iRavenIO/GoMeta-HTTP",
		"--title", task.Title,
		"--body-file", tmpFile.Name(),
	}

	// Add labels
	for _, label := range task.Labels {
		args = append(args, "--label", label)
	}

	cmd := exec.Command("gh", args...)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("gh command failed: %s", string(exitErr.Stderr))
		}
		return "", err
	}

	// Extract issue number from URL
	issueURL := strings.TrimSpace(string(output))
	parts := strings.Split(issueURL, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1], nil
	}

	return "", fmt.Errorf("could not extract issue number from: %s", issueURL)
}

func saveMappingFile(mapping map[string]string) error {
	data, err := json.MarshalIndent(mapping, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile("task_to_issue_mapping.json", data, 0644)
}
