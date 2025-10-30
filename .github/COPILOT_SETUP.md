# GitHub Copilot Setup Guide for GoMeta

**Purpose:** Enable GitHub Copilot for intelligent code reviews and development assistance across GoMeta projects.

**Last Updated:** October 31, 2025

---

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Enable Copilot for PR Reviews](#enable-copilot-for-pr-reviews)
3. [Configure Copilot in Your IDE](#configure-copilot-in-your-ide)
4. [How Copilot Reviews Work](#how-copilot-reviews-work)
5. [Using Copilot Effectively](#using-copilot-effectively)
6. [Troubleshooting](#troubleshooting)

---

## Prerequisites

### 1. GitHub Copilot License

**Organization Level:**
```bash
# Check if your organization has Copilot Business/Enterprise
# Navigate to: https://github.com/organizations/iRavenIO/settings/copilot
```

**Personal Level:**
```bash
# If using personal Copilot subscription
# Navigate to: https://github.com/settings/copilot
```

### 2. Repository Access

Ensure Copilot has access to both repositories:
- ✅ `iRavenIO/GoMeta`
- ✅ `iRavenIO/GoMeta-HTTP`

---

## Enable Copilot for PR Reviews

### Step 1: Enable Copilot Pull Request Summaries

**For Organization Admins:**

1. Go to: `https://github.com/organizations/iRavenIO/settings/copilot`
2. Scroll to **"Policies"** section
3. Enable **"Pull Request Summaries"**
4. Enable **"Code Review"**
5. Click **"Save"**

**For Repository Settings:**

1. Go to repository **Settings** → **Code and automation** → **Copilot**
2. Enable: ✅ **Allow GitHub Copilot to review pull requests**
3. Enable: ✅ **Allow GitHub Copilot to generate pull request summaries**
4. Enable: ✅ **Allow GitHub Copilot code suggestions**

### Step 2: Configure Copilot Review Triggers

**Automatic Review Trigger:**

Copilot will automatically review PRs when:
- A new PR is opened
- New commits are pushed to an open PR
- A reviewer requests Copilot review with `@github-copilot review`

**Manual Trigger:**

Add a comment to any PR:
```
@github-copilot review
```

Or for specific files:
```
@github-copilot review path/to/file.go
```

---

## Configure Copilot in Your IDE

### Visual Studio Code

**1. Install Extensions:**
```bash
# Required extensions
code --install-extension GitHub.copilot
code --install-extension GitHub.copilot-chat

# Recommended for Go
code --install-extension golang.go
```

**2. Sign In:**
- Press `Cmd+Shift+P` (Mac) or `Ctrl+Shift+P` (Windows/Linux)
- Type: `GitHub Copilot: Sign In`
- Follow authentication flow

**3. Verify Installation:**
```bash
# Check Copilot status
# Look for GitHub Copilot icon in status bar (should show checkmark)
```

**4. Configure Settings:**

Settings are already configured in `.vscode/settings.json`:
- Copilot enabled for Go, Markdown, YAML, JSON
- GPT-4 engine configured
- Inline suggestions enabled
- Format on save configured

### GoLand / IntelliJ IDEA

**1. Install Plugin:**
- Go to: `Settings` → `Plugins` → `Marketplace`
- Search: `GitHub Copilot`
- Click: `Install`
- Restart IDE

**2. Sign In:**
- Go to: `Settings` → `Tools` → `GitHub Copilot`
- Click: `Sign in to GitHub`
- Follow authentication flow

**3. Enable Copilot:**
- Check: ✅ **Enable GitHub Copilot**
- Check: ✅ **Show inline suggestions**

---

## How Copilot Reviews Work

### Review Scope

Copilot reviews PRs based on:

1. **Project Instructions** (`.github/copilot-instructions.md`):
   - Code style standards
   - Architecture patterns
   - Testing requirements
   - Anti-patterns to avoid
   - 10 comprehensive sections

2. **PR Template** (`.github/pull_request_template.md`):
   - Type of change
   - Code quality checklist
   - Testing requirements
   - Architecture compliance
   - Security considerations

3. **CODEOWNERS** (`.github/CODEOWNERS`):
   - Required reviewers
   - Code ownership

### What Copilot Checks

✅ **Code Quality:**
- Go idioms and conventions
- Error handling patterns
- Code complexity
- Code duplication

✅ **Architecture:**
- Module interface compliance
- Dependency management
- Design pattern usage
- Separation of concerns

✅ **Testing:**
- Test coverage
- Test quality
- Edge case coverage
- Table-driven tests

✅ **Performance:**
- Algorithm efficiency
- Resource management
- Race conditions
- Memory leaks

✅ **Security:**
- Vulnerability detection
- Input validation
- Secret detection
- Error message safety

✅ **Documentation:**
- Godoc comments
- Code clarity
- README updates
- API documentation

---

## Using Copilot Effectively

### In Development

**1. Code Suggestions:**
```go
// Start typing a comment describing what you want
// Copilot will suggest implementation

// Example:
// Function to parse user authentication token and validate expiry
func parseAuthToken(token string) (*AuthToken, error) {
    // Copilot suggests full implementation based on project patterns
}
```

**2. Test Generation:**
```go
// Type comment for test
// Copilot generates table-driven test following project standards

// TestParseAuthToken tests token parsing with various inputs
func TestParseAuthToken(t *testing.T) {
    // Copilot suggests complete table-driven test
}
```

**3. Code Refactoring:**
```go
// Highlight code, ask Copilot Chat:
// "Refactor this to use the Strategy pattern as per copilot-instructions.md"
```

### In Pull Requests

**1. Request Full Review:**
```
@github-copilot review
```

Copilot will check:
- All files changed
- Test coverage
- Architecture compliance
- Security issues
- Performance concerns

**2. Request Specific Review:**
```
@github-copilot review modules/plugin/process.go

Please focus on:
- Thread safety
- Race conditions
- Error handling
```

**3. Ask Questions:**
```
@github-copilot explain

Why is mutex protection needed in process.go line 125?
```

**4. Request Fixes:**
```
@github-copilot fix

The race condition in process.go needs to be fixed.
Please suggest code changes following the project patterns.
```

### In Code Chat

**Press `Cmd+I` (Mac) or `Ctrl+I` (Windows/Linux) for inline chat:**

```
# Ask about project patterns
"Show me the correct way to implement a module interface"

# Request refactoring
"Refactor this function to reduce complexity below 10"

# Get explanations
"Explain the DAG-based dependency resolution in this project"

# Generate tests
"Generate comprehensive tests for this function"
```

---

## Advanced Usage

### Custom Copilot Commands

**Add to PR comments for specialized reviews:**

```
@github-copilot review --focus=security
@github-copilot review --focus=performance
@github-copilot review --focus=architecture
@github-copilot review --focus=testing
```

### Integration with Workflows

Copilot works with:
- ✅ golangci-lint (respects `.golangci.yml`)
- ✅ go test (suggests test improvements)
- ✅ govulncheck (highlights security issues)
- ✅ CODEOWNERS (ensures proper reviews)

---

## Troubleshooting

### Copilot Not Responding in PRs

**Check:**
1. Is Copilot enabled for the organization?
2. Does repository have Copilot access?
3. Is PR from a fork? (Copilot limited on forks)
4. Are you using correct trigger: `@github-copilot review`

**Fix:**
```bash
# Verify organization settings
https://github.com/organizations/iRavenIO/settings/copilot

# Verify repository settings
https://github.com/iRavenIO/GoMeta/settings/copilot
```

### Copilot Not Following Project Standards

**Ensure:**
1. `.github/copilot-instructions.md` exists and is up to date
2. PR template is being used
3. Trigger review explicitly: `@github-copilot review`

**Regenerate Review:**
```
@github-copilot review

Please review according to .github/copilot-instructions.md
Focus on Go idioms and module interface compliance.
```

### Copilot Suggestions Not Working in IDE

**Check:**
1. Extension installed and enabled
2. Signed in to GitHub
3. Copilot icon shows ✓ in status bar
4. Internet connection active

**Reset:**
```bash
# VS Code
Cmd+Shift+P → "GitHub Copilot: Sign Out"
Cmd+Shift+P → "GitHub Copilot: Sign In"
```

### Rate Limiting

If you see rate limit errors:
- Wait 1 hour
- Use more specific queries
- Batch review requests instead of per-file

---

## Best Practices

### For Developers

1. ✅ **Write descriptive comments** - Helps Copilot understand intent
2. ✅ **Use PR template** - Provides context for reviews
3. ✅ **Reference patterns** - Mention pattern names in comments
4. ✅ **Ask for explanations** - Use `@github-copilot explain` when unclear
5. ✅ **Iterate on suggestions** - Refine Copilot output to match project style

### For Reviewers

1. ✅ **Request Copilot review first** - Let AI catch common issues
2. ✅ **Focus on architecture** - Copilot catches syntax, you check design
3. ✅ **Use Copilot insights** - AI may spot patterns you miss
4. ✅ **Verify suggestions** - Copilot is helpful but not infallible
5. ✅ **Update instructions** - Improve `.github/copilot-instructions.md` based on gaps

---

## Quick Reference

### Common Commands

| Command | Purpose |
|---------|---------|
| `@github-copilot review` | Full PR review |
| `@github-copilot explain` | Explain code/changes |
| `@github-copilot fix` | Suggest fixes |
| `@github-copilot generate tests` | Create tests |
| `Cmd+I` / `Ctrl+I` | Inline chat in IDE |

### Key Files

| File | Purpose |
|------|---------|
| `.github/copilot-instructions.md` | Project standards (37KB) |
| `.github/pull_request_template.md` | PR review checklist |
| `.github/CODEOWNERS` | Required reviewers |
| `.vscode/settings.json` | IDE configuration |
| `.golangci.yml` | Linter configuration |

### Resources

- [GitHub Copilot Docs](https://docs.github.com/en/copilot)
- [Copilot PR Reviews](https://docs.github.com/en/copilot/using-github-copilot/code-review)
- [Copilot Chat](https://docs.github.com/en/copilot/using-github-copilot/asking-github-copilot-questions-in-your-ide)

---

## Success Metrics

Track Copilot effectiveness:

- 📊 **Review Coverage**: % of PRs reviewed by Copilot
- 🐛 **Issues Found**: Number of issues caught before human review
- ⏱️ **Review Time**: Time saved on code review
- ✅ **Code Quality**: Improvement in lint/test scores
- 🎯 **Adherence**: How well code follows project standards

---

**Setup Complete!** 🎉

GitHub Copilot is now configured for intelligent code reviews and development assistance across both GoMeta repositories.

**Next Steps:**
1. Test Copilot in IDE with `Cmd+I` / `Ctrl+I`
2. Open a test PR and request: `@github-copilot review`
3. Review suggestions and iterate

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
