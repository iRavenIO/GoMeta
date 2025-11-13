# Claude Quick Start Guide for GoMeta

A rapid reference for using Claude's specialized agents and workflows with the GoMeta framework.

## Available Resources

### 📁 Documentation Files Created
1. **CLAUDE_AGENTS_WORKFLOWS.md** - Complete agent definitions and workflows
2. **PROJECT_STRUCTURE.md** - Comprehensive codebase mapping (826 lines)
3. **.claude/copilot-instructions.md** - GoMeta-specific coding standards
4. **.claude/commands/** - Slash commands for common tasks
   - `gometa-module.md` - Create new modules
   - `gometa-test.md` - Generate comprehensive tests
   - `gometa-template.md` - Create code generation templates
   - `gometa-refactor.md` - Refactor code with best practices

## 🤖 10 Specialized Agents

### Quick Agent Activation

```bash
# Module Development
Task subagent_type=general-purpose prompt="Acting as gometa-module agent, create a validation module"

# Parser Specialist
Task subagent_type=Explore prompt="Acting as gometa-parser agent, analyze annotation processing"

# Template Engine
Task subagent_type=general-purpose prompt="Acting as gometa-template agent, create GraphQL template"

# Generator Agent
Task subagent_type=general-purpose prompt="Acting as gometa-generator agent, add gRPC generation"

# Testing Specialist
Task subagent_type=general-purpose prompt="Acting as gometa-test agent, create 95% coverage tests"

# Plugin Developer
Task subagent_type=general-purpose prompt="Acting as gometa-plugin agent, create Redis plugin"

# CLI Commander
Task subagent_type=general-purpose prompt="Acting as gometa-cli agent, add migrate command"

# Runtime Orchestrator
Task subagent_type=general-purpose prompt="Acting as gometa-runtime agent, optimize DAG execution"

# Error Handler
Task subagent_type=general-purpose prompt="Acting as gometa-errors agent, add retry strategies"

# Documentation Agent
Task subagent_type=general-purpose prompt="Acting as gometa-docs agent, generate API docs"
```

## 🔄 Essential Workflows

### 1. Create New Module (5 minutes)
```bash
# Use slash command
/gometa-module

# Or use agent
Task subagent_type=general-purpose prompt="Create a new GoMeta module named 'validator' that depends on 'parser', uses PriorityHigh, validates struct annotations"

# Module will be created with:
# - modules/validator/validator.go
# - modules/validator/validator_test.go
# - Registration in runtime
# - 90%+ test coverage
```

### 2. Add Code Generation Template (3 minutes)
```bash
# Use slash command
/gometa-template

# Or quick command
Task subagent_type=general-purpose prompt="Create a GraphQL resolver template in templates/graphql/ that generates resolvers from models"
```

### 3. Comprehensive Testing (5 minutes)
```bash
# Use slash command
/gometa-test

# Or for specific module
Task subagent_type=general-purpose prompt="Create table-driven tests for modules/validator with error cases, edge cases, and 95% coverage"
```

### 4. Refactor Code (10 minutes)
```bash
# Use slash command
/gometa-refactor

# Or analyze and refactor
Task subagent_type=general-purpose prompt="Refactor modules/generator to improve error handling, reduce complexity, and add retry strategies"
```

## ⚡ Quick Commands

### Build & Run
```bash
# Build GoMeta
go build -o bin/gometa .

# Initialize project
./bin/gometa init myproject --module github.com/user/myproject

# Create application
./bin/gometa create myapp

# Generate code
./bin/gometa compile

# Run tests
go test -cover ./...
```

### Development Tasks
```bash
# Find all modules
Glob pattern="modules/*/*.go"

# Search for patterns
Grep pattern="@gometa|@model" path="modules/parser"

# Explore codebase
Task subagent_type=Explore prompt="Find all error handling patterns"

# Run integration tests
Bash command="go test ./tests/integration/... -v"
```

## 📊 Project Metrics

- **Codebase**: 200,000+ LOC
- **Test Coverage**: 91.4%
- **Modules**: 12 core modules
- **Go Version**: 1.24.0
- **Status**: Production-ready (Phase 5)

## 🎯 Common Use Cases

### Add New Feature
```bash
# 1. Create module
Task subagent_type=general-purpose prompt="Acting as gometa-module agent, create a 'metrics' module for collecting code generation statistics"

# 2. Add tests
Task subagent_type=general-purpose prompt="Acting as gometa-test agent, create comprehensive tests for the metrics module"

# 3. Update documentation
Task subagent_type=general-purpose prompt="Acting as gometa-docs agent, document the metrics module with examples"
```

### Fix Bug
```bash
# 1. Investigate issue
Task subagent_type=Explore prompt="Find error handling in generator module"

# 2. Fix the bug
Edit file_path="/path/to/file.go" old_string="buggy code" new_string="fixed code"

# 3. Add test case
Task subagent_type=general-purpose prompt="Add test case for the bug fix in generator module"
```

### Extend Code Generation
```bash
# 1. Create template
Task subagent_type=general-purpose prompt="Acting as gometa-template agent, create OpenAPI spec template"

# 2. Update generator
Task subagent_type=general-purpose prompt="Acting as gometa-generator agent, add OpenAPI generation"

# 3. Test generation
Bash command="./bin/gometa compile --verbose"
```

## 🏗️ Architecture Patterns

### Module Pattern
```go
type MyModule struct {
    *core.BaseModule
}

func New() *MyModule {
    return &MyModule{
        BaseModule: core.NewBaseModule("mymodule").
            WithDependencies("parser").
            WithPriority(core.PriorityNormal),
    }
}
```

### Error Pattern
```go
err := errors.NewModuleError(
    "module", "method", "message", cause,
).WithContext("key", value)
```

### Context Pattern
```go
// Store/Retrieve
ctx.Set("key", value)
value, ok := ctx.Get("key")

// Transactions
tx := ctx.BeginTransaction()
defer tx.Rollback()
// ... operations
tx.Commit()
```

### Test Pattern
```go
tests := []struct {
    name    string
    input   interface{}
    want    interface{}
    wantErr bool
}{
    {"success", validInput, expected, false},
    {"error", invalidInput, nil, true},
}
```

## 🔍 Debugging

```bash
# Debug mode
GOMETA_LOG_LEVEL=debug ./bin/gometa compile

# Trace execution
GOMETA_TRACE=1 ./bin/gometa compile

# Profile performance
./bin/gometa compile --profile

# Check coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 📚 Key Files Reference

### Core Understanding
- `/CLAUDE.md` - Project instructions
- `/README.md` - Overview with AI hints
- `/ARCHITECTURE.md` - System design
- `/core/doc.go` - Module system

### Module Development
- `/modules/*/doc.go` - Module docs
- `/modules/parser/parser.go` - Parser implementation
- `/modules/generator/generator.go` - Generator logic
- `/modules/template/functions.go` - Template functions

### Testing
- `/tests/integration/` - Integration tests
- `/tests/e2e/` - End-to-end tests
- `/*_test.go` - Unit tests

## 🚀 Quick Wins

### 1. Module in 2 Minutes
```bash
Task subagent_type=general-purpose prompt="Create a simple logging module that writes to context"
```

### 2. Test in 1 Minute
```bash
Task subagent_type=general-purpose prompt="Create basic test for modules/builder/builder.go"
```

### 3. Template in 3 Minutes
```bash
Task subagent_type=general-purpose prompt="Create a simple DTO template for data transfer objects"
```

## 💡 Pro Tips

1. **Use Agents**: Prefix tasks with "Acting as gometa-X agent"
2. **Parallel Tasks**: Run independent operations concurrently
3. **Context First**: Always pass context, never use globals
4. **Test Everything**: Aim for >90% coverage
5. **Document Why**: Focus on reasoning, not just what
6. **Use Transactions**: For atomic context operations
7. **Handle Errors**: Never ignore, always wrap with context
8. **Follow Patterns**: Use existing code as reference

## 🆘 Getting Help

```bash
# View documentation locally
godoc -http=:6060

# Search for examples
Grep pattern="func Test" path="modules/"

# Find similar implementations
Task subagent_type=Explore prompt="Find modules similar to what I'm building"

# Check module dependencies
Grep pattern="WithDependencies" path="modules/"
```

## ✅ Validation Checklist

Before committing:
- [ ] Module implements core.Module
- [ ] Tests achieve >90% coverage
- [ ] Documentation updated
- [ ] No linter warnings: `golangci-lint run`
- [ ] Tests pass: `go test ./...`
- [ ] No race conditions: `go test -race ./...`

---

**Remember**: This is a production-ready framework with 91.4% test coverage. Maintain these high standards in all contributions!