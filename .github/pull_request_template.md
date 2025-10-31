## Description

<!-- Provide a clear and concise description of the changes -->

## Type of Change

<!-- Mark the relevant option with an "x" -->

- [ ] 📝 Documentation update
- [ ] ✨ New feature (non-breaking change which adds functionality)
- [ ] 🐛 Bug fix (non-breaking change which fixes an issue)
- [ ] 💥 Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] 🔨 Refactoring (no functional changes, code improvement)
- [ ] ⚡ Performance improvement
- [ ] 🧪 Test update (adding or updating tests)
- [ ] 🔧 Configuration change

## Related Issues

<!-- Link to related issues using #issue_number -->

Closes #
Related to #

## Changes Made

<!-- List the main changes in this PR -->

-
-
-

## Copilot Review Checklist

<!-- GitHub Copilot will automatically review these aspects -->

### Code Quality
- [ ] Code follows project style guidelines (see `.github/copilot-instructions.md`)
- [ ] No code duplication or unnecessary complexity
- [ ] Proper error handling with context
- [ ] Thread-safe operations where needed
- [ ] No race conditions (verified with `go test -race`)

### Documentation
- [ ] Code is self-documenting with clear names
- [ ] Complex logic has explanatory comments
- [ ] Public functions have godoc comments
- [ ] README updated if needed
- [ ] Frontmatter added to markdown files

### Testing
- [ ] Tests added for new functionality
- [ ] All existing tests pass (`go test ./...`)
- [ ] Test coverage maintained or improved (target: 80%+)
- [ ] Edge cases covered
- [ ] Table-driven tests used where appropriate

### Architecture
- [ ] Changes align with project architecture
- [ ] No circular dependencies introduced
- [ ] Proper separation of concerns
- [ ] Interfaces used appropriately
- [ ] Patterns documented (Strategy, Factory, etc.)

### Performance
- [ ] No obvious performance regressions
- [ ] Efficient algorithms used
- [ ] Resources properly released (defer close, etc.)
- [ ] Benchmarks added if performance-critical

### Security
- [ ] No security vulnerabilities introduced
- [ ] Input validation present
- [ ] No hardcoded secrets or credentials
- [ ] Error messages don't leak sensitive info

## Testing Performed

<!-- Describe the testing you performed -->

```bash
# Commands run
go test ./...
go test -race ./...
go test -cover ./...
```

**Test Results:**
- Tests passing: X/X
- Coverage: X%
- Race conditions: 0

## Screenshots (if applicable)

<!-- Add screenshots for UI changes -->

## Additional Context

<!-- Add any other context about the PR here -->

## Pre-Merge Checklist

- [ ] Branch is up to date with target branch
- [ ] All CI checks passing
- [ ] Code reviewed and approved
- [ ] Documentation updated
- [ ] No merge conflicts

---

**📖 For Reviewers:**

Please reference `.github/copilot-instructions.md` for comprehensive review guidelines including:
- Code style standards
- Architecture patterns
- Common patterns to use
- Anti-patterns to avoid
- Review checklist

🤖 **GitHub Copilot** will automatically review this PR against project standards.
