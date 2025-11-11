# Agent Development Guide

## Quick Commands
```bash
go test ./...                    # Run all tests
go test -run TestName ./pkg      # Run single test in package
go test -v -race ./...           # Run with race detection
golangci-lint run                # Lint code
go fmt ./...                     # Format code
```

## Code Style
- **Imports**: Standard library first, then external, then internal packages (separated by blank lines)
- **Naming**: Descriptive names, no abbreviations. Booleans: `isValid`, `hasError`, `canExecute`
- **Errors**: Always check and wrap with `fmt.Errorf("context: %w", err)`. Never panic for flow control
- **Interfaces**: Small (1-3 methods), named with `-er` suffix. Accept interfaces, return concrete types
- **Comments**: Document all exported items. Explain "why", not "what"

## Patterns
- **Configuration**: Use functional options pattern (`WithMaxAttempts(3)`)
- **Error Recovery**: Use `errors.NewRetryStrategy()`, `errors.NewCircuitBreaker()`, `errors.NewFallbackStrategy()`
- **Module Development**: Embed `core.BaseModule`, implement `Init/Process/Shutdown`
- **Testing**: Table-driven tests with subtests. Tag integration tests: `//go:build integration`

## Architecture
- **Dependency Direction**: core/errors (low) ← modules (mid) ← cmd/cli (high). No circular imports
- **Thread Safety**: Use `sync.Mutex` or `atomic` for shared state
- **Context**: Pass `*core.Context` (not `context.Context`) through modules for data sharing

See `.github/copilot-instructions.md` for comprehensive standards and `CLAUDE.md` for detailed patterns.
