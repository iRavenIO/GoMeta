# GoMeta Agent Guidelines

## Build Commands
- Build binary: `go build -o bin/gometa`
- Build with optimizations: `go build -ldflags="-s -w" -o bin/gometa`

## Test Commands
- Run all tests: `go test ./...`
- Run single test: `go test ./core -run TestContext_Set`
- Run with coverage: `go test -cover ./...`
- Run with race detector: `go test -race ./...`

## Lint & Format Commands
- Lint code: `golangci-lint run`
- Format code: `goimports -w .`
- Vet code: `go vet ./...`

## Code Style Guidelines

### Naming Conventions
- Types: PascalCase (e.g., `ModuleRegistry`)
- Functions: PascalCase for exported, camelCase for private
- Constants: UPPER_SNAKE_CASE for exported, camelCase for private
- Interfaces: Noun or adjective (e.g., `Module`, `Validator`)

### Documentation
- Every exported symbol must have godoc comment
- Comments explain what, not how
- Example: `// Context holds shared state between all modules.`

### Error Handling
- Wrap errors with context: `fmt.Errorf("failed to load config: %w", err)`
- Return errors early, don't ignore them
- Use structured error types for complex cases

### Imports
- Standard library first
- Third-party packages second
- Local packages last
- Group with blank lines between sections

### Testing
- Use table-driven tests
- Use testify for assertions
- Test file naming: `*_test.go`
- Cover happy path, error cases, and edge cases

### Types & Structs
- Use meaningful field names
- Add json tags for serialization
- Use pointer receivers for methods that modify state
- Keep structs focused on single responsibility