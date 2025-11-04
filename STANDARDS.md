---
title: "GoMeta Documentation Standards"
type: "Reference"
description: "Comprehensive documentation standards including naming conventions, frontmatter templates, file organization, and quality criteria"
status: "published"
created: "2025-10-31"
updated: "2025-11-04"
tags:
  - "standards"
  - "documentation"
  - "frontmatter"
  - "organization"
  - "quality"
audience:
  - "developers"
  - "contributors"
  - "ai-systems"
  - "documentation-writers"
complexity: "beginner"
related_documents:
  - "CLAUDE.md"
  - "MASTER_INDEX.md"
  - "README.md"
---

# GoMeta Documentation Standards

## Document Types

1. **Tasks (PO-*):** Work items and deliverables
2. **Architecture (ARCH-*):** Design decisions
3. **Guides:** How-to and tutorial documents
4. **References:** Technical documentation
5. **Reports:** Status and completion reports
6. **Templates:** Reusable document templates

## Naming Conventions

- Tasks: `PO-{NUMBER}-{NAME}.md`
- Architecture: `ARCHITECTURE-{NAME}.md` or `ARCH-{NAME}.md`
- Reports: `{TYPE}_{NAME}.md`
- General: `descriptive-name.md` (lowercase with hyphens)

## Frontmatter Template

All documentation files should include YAML frontmatter:

```yaml
---
title: Document Title
type: [Task|Architecture|Guide|Reference|Report]
description: Brief description
status: [Draft|Ready|In Progress|Complete|Deprecated]
priority: [P0|P1|P2|P3]
phase: [1|2|3|4|5]
created: YYYY-MM-DD
updated: YYYY-MM-DD
tags:
  - tag1
  - tag2
---
```

## File Organization

All files organized into:
- `tasks/` - All work items organized by phase
- `docs/` - All guides and references organized by category
- `reports/` - All status and reports organized by type
- `.archive/` - Old/deprecated files preserved for reference

### Task Organization

Each phase directory contains:
- `ARCHITECTURE/` - Design decisions and architecture docs
- `CORE/` - Core implementation tasks
- `DOCUMENTATION/` - Documentation tasks
- `COMPLETION/` - Completion reports and summaries

### Documentation Organization

- `docs/GUIDES/` - How-to guides and tutorials
- `docs/TECHNICAL/` - Technical references and specifications
- `docs/EXAMPLES/` - Code examples and patterns
- `docs/QUICK-START/` - Getting started materials
- `docs/PATTERNS/` - Design patterns and best practices

### Reports Organization

- `reports/STATUS/` - Current status and next steps
- `reports/COMPLETION/` - Phase and task completion reports
- `reports/ORCHESTRATION/` - Orchestration logs and summaries
- `reports/DAILY/` - Daily updates and session summaries
- `reports/ANALYSIS/` - Analysis and metrics reports

## Writing Style

### General Principles

1. **Clear and Concise:** Write for clarity, not complexity
2. **Structured:** Use headings, lists, and tables for organization
3. **Actionable:** Provide specific, actionable information
4. **Complete:** Include all necessary context and details
5. **Consistent:** Follow established patterns and conventions

### Headings

- Use Title Case for main headings
- Use sentence case for subheadings
- Include clear hierarchy (# > ## > ### > ####)

### Code Blocks

Always specify the language for syntax highlighting:

```go
// Example Go code
func main() {
    fmt.Println("Hello, GoMeta!")
}
```

### Links

Use relative links within the project:
- `[Architecture](ARCHITECTURE.md)` - same directory
- `[Status](reports/STATUS/CURRENT_STATUS.md)` - from root
- `[../MASTER_INDEX.md](../MASTER_INDEX.md)` - from subdirectory

### Tables

Use tables for structured comparisons and data:

| Column 1 | Column 2 | Column 3 |
|----------|----------|----------|
| Data 1   | Data 2   | Data 3   |

## Task Documentation

### Task Structure

Every task file should include:

1. **Header:** Frontmatter with metadata
2. **Overview:** What the task accomplishes
3. **Goals:** Specific objectives
4. **Requirements:** What must be delivered
5. **Acceptance Criteria:** How to verify completion
6. **Dependencies:** What must be done first
7. **Implementation Notes:** Technical details
8. **Testing Requirements:** How to verify quality

### Task Status Values

- **Not Started:** Task is defined but work hasn't begun
- **In Progress:** Task is actively being worked on
- **Blocked:** Task is waiting on dependencies or decisions
- **Review:** Task is complete and awaiting review
- **Complete:** Task is finished and verified

### Priority Levels

- **P0 (Critical):** Must be done, blocks other work
- **P1 (High):** Important, should be done soon
- **P2 (Normal):** Regular priority
- **P3 (Low):** Nice to have, can be deferred

## Documentation Best Practices

### AI-Friendly Documentation

1. **Use frontmatter:** Helps AI systems understand context
2. **Include metadata:** tags, status, priority, dependencies
3. **Structure clearly:** Use consistent heading hierarchy
4. **Link comprehensively:** Connect related documents
5. **Provide examples:** Show, don't just tell

### Maintenance

1. **Update regularly:** Keep documentation current
2. **Version control:** Track changes with git
3. **Review periodically:** Ensure accuracy and relevance
4. **Archive old content:** Move deprecated docs to .archive/
5. **Update links:** Fix broken references when moving files

### Cross-References

When referencing other documents:
1. Use relative paths
2. Include descriptive link text
3. Verify links work
4. Update when moving files

## Quality Standards

### Documentation Quality Criteria

- **Completeness:** All necessary information included
- **Accuracy:** Information is correct and current
- **Clarity:** Easy to understand for target audience
- **Consistency:** Follows project standards
- **Maintainability:** Easy to update and extend

### Code Quality Standards

See [CLAUDE.md](CLAUDE.md) for complete Go coding standards.

Key principles:
- 90%+ test coverage
- No race conditions
- Zero security vulnerabilities
- 10.0/10.0 code review scores

## Quick Reference

### Essential Files

- `README.md` - Project overview
- `GETTING_STARTED.md` - Quick orientation
- `MASTER_INDEX.md` - Complete navigation
- `ARCHITECTURE.md` - System design
- `STANDARDS.md` - This file

### Navigation

- [Master Index](MASTER_INDEX.md) - Find any document
- [Tasks Hub](tasks/README.md) - Browse all tasks
- [Docs Hub](docs/README.md) - Browse all documentation
- [Reports Hub](reports/README.md) - Browse all reports

### When in Doubt

1. Check [Master Index](MASTER_INDEX.md) for navigation
2. Follow existing patterns in similar documents
3. Ask in code review if uncertain
4. Refer to [CLAUDE.md](CLAUDE.md) for AI-specific guidance

---

**Last Updated:** October 31, 2025
**Status:** Published
**Version:** 1.0

For complete project guidelines, see [CLAUDE.md](CLAUDE.md)
