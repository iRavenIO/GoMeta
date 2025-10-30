# GoMeta Agent Guidelines

## Commands

- Build: `go build -o bin/gometa`
- Test all: `go test ./...`
- Test single: `go test ./core -run TestContext_Set`
- Lint: `golangci-lint run`
- Format: `goimports -w .`

## Code Style

- **Naming**: PascalCase types/functions, UPPER_SNAKE_CASE constants, camelCase private
- **Imports**: stdlib → third-party → local (blank lines between groups)
- **Errors**: Wrap with context, return early, use structured types
- **Docs**: Godoc all exported symbols explaining what, not how
- **Testing**: Table-driven tests, testify assertions, cover happy/error/edge cases
- **Types**: Meaningful names, json tags, pointer receivers for mutations, single responsibility
