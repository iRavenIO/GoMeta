# Fix Bugs in GoMeta

## Purpose
Systematically identify and fix bugs using agent system.

## When to Use
- Fixing reported bugs
- Addressing GitHub issues
- Performance degradation
- Memory leaks
- Race conditions
- Logic errors

## Command Format
```bash
/gometa-dev-bugfix <issue-id|description> [options]
```

## Options
- `--issue-id`: GitHub issue number
- `--description`: Bug description
- `--severity`: critical|high|medium|low
- `--affected-modules`: Affected modules
- `--research`: true|false (research similar issues)
- `--priority`: immediate|high|normal

## Agent Orchestration

### Stages
1. Analysis (Researcher or Issue Analyzer)
2. Investigation (Researcher - if complex)
3. Fix Implementation (GoMeta Developer)
4. Regression Testing (Test Engineer)
5. Validation (GoMeta Developer)
6. Documentation (Doc Specialist)

### Stage 1: Analysis
- Agent: Issue Analyzer or Researcher
- Tasks:
  * Analyze bug report
  * Reproduce issue
  * Identify affected components
  * Research root cause
  * Sub-questions:
    - Where does the bug occur?
    - Why does it occur?
    - What are similar issues?
    - Best fix approach?
- Duration: 30-45 minutes

### Stage 2: Investigation (if complex)
- Agent: Researcher Agent
- Tasks:
  * Research similar issues
  * Look for pattern solutions
  * Research best practices
  * Recommend fix approach
- Duration: 15-30 minutes (if needed)

### Stage 3: Fix Implementation
- Agent: GoMeta Developer Agent
- Tasks:
  * Implement fix
  * Add defensive programming
  * Improve error messages
  * Add logging
  * Test fix works
- Duration: 1-2 hours

### Stage 4: Regression Testing
- Agent: Test Engineer Agent
- Tasks:
  * Create test for bug
  * Ensure test fails with old code
  * Ensure test passes with fix
  * Test related functionality
- Duration: 1-2 hours

### Stage 5: Validation
- Agent: GoMeta Developer Agent
- Tasks:
  * Test in different scenarios
  * Run full test suite
  * Check performance impact
  * Validate backward compatibility
- Duration: 30 minutes

### Stage 6: Documentation
- Agent: Doc Specialist Agent
- Tasks:
  * Document root cause
  * Document fix approach
  * Add troubleshooting notes
  * Update CHANGELOG
- Duration: 30 minutes

## Bug Categories

### Critical Bugs
- System crashes
- Data corruption
- Security vulnerabilities
- Complete feature failures

### High Priority Bugs
- Memory leaks
- Performance degradation
- Race conditions
- Incorrect behavior

### Medium Priority Bugs
- Minor functionality issues
- Non-critical errors
- UI/UX problems

### Low Priority Bugs
- Cosmetic issues
- Documentation errors
- Minor improvements

## Reporting
- Root cause findings
- Fix approach documentation
- Test results
- Validation findings
- Performance impact

## Validation Checklist
- [ ] Bug reproduced
- [ ] Root cause identified
- [ ] Fix implemented
- [ ] Test case added
- [ ] No regressions
- [ ] Performance acceptable
- [ ] Backward compatible
- [ ] Documentation updated
- [ ] Related issues checked
- [ ] All tests pass

## Usage Examples

### Fix GitHub Issue
```bash
/gometa-dev-bugfix --issue-id 123 \
  --severity critical \
  --priority immediate
```

### Fix Memory Leak
```bash
/gometa-dev-bugfix "memory leak in plugin loader" \
  --severity high \
  --affected-modules plugin \
  --research true
```

### Fix Race Condition
```bash
/gometa-dev-bugfix "race condition in module registry" \
  --description "Registry access causes data race under concurrent load" \
  --severity critical \
  --affected-modules "core,runtime" \
  --priority immediate
```

### Performance Issue
```bash
/gometa-dev-bugfix "slow compilation" \
  --description "Compilation takes >5 minutes for large projects" \
  --severity medium \
  --affected-modules "parser,generator"
```

## Root Cause Analysis Template

When analyzing bugs, agents use this template:

```markdown
## Bug Report
- Issue ID: #123
- Description: [Brief description]
- Severity: [critical|high|medium|low]
- Affected Version: [version]

## Reproduction Steps
1. [Step 1]
2. [Step 2]
3. [Step 3]

## Root Cause Analysis
- Component: [affected component]
- Function: [specific function]
- Line: [file:line]
- Cause: [technical explanation]

## Fix Approach
- Strategy: [approach taken]
- Changes: [files modified]
- Testing: [tests added]

## Validation
- Tests pass: ✓
- No regressions: ✓
- Performance impact: [none|minimal|improved]
```

## Fix Patterns

### Defensive Programming
```go
// Before (buggy)
func Process(data *Data) error {
    return data.Validate()
}

// After (fixed)
func Process(data *Data) error {
    if data == nil {
        return errors.NewModuleError("processor", "Process",
            "data cannot be nil", nil)
    }
    return data.Validate()
}
```

### Race Condition Fix
```go
// Before (race condition)
func (r *Registry) Get(key string) interface{} {
    return r.data[key]
}

// After (thread-safe)
func (r *Registry) Get(key string) interface{} {
    r.mu.RLock()
    defer r.mu.RUnlock()
    return r.data[key]
}
```

### Memory Leak Fix
```go
// Before (leak)
func Watch() {
    for {
        event := <-eventChan
        handlers = append(handlers, event.Handler)
    }
}

// After (fixed)
func Watch() {
    for {
        event := <-eventChan
        if len(handlers) > maxHandlers {
            handlers = handlers[1:]
        }
        handlers = append(handlers, event.Handler)
    }
}
```

## Output Structure

Bug fix deliverables:
```
fixes/issue-{id}/
├── analysis/
│   ├── root-cause.md
│   └── reproduction.md
├── implementation/
│   ├── fix.patch
│   └── tests/
├── validation/
│   ├── test-results.md
│   └── regression-tests/
└── documentation/
    ├── changelog.md
    └── troubleshooting.md
```