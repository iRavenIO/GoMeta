# scripts - Build and Utility Scripts

## Overview

The `scripts` directory contains shell scripts for building, testing, and maintaining GoMeta.

## Scripts

### build.sh
Build GoMeta binary with version information

```bash
./scripts/build.sh
# Output: bin/gometa
```

### test.sh
Run complete test suite with coverage

```bash
./scripts/test.sh
# Runs: go test -cover ./...
```

### lint.sh
Run linters (golangci-lint, go vet, gofmt)

```bash
./scripts/lint.sh
```

### release.sh
Create release builds for multiple platforms

```bash
./scripts/release.sh v1.0.0
# Creates: dist/gometa-{linux,darwin,windows}-{amd64,arm64}
```

### install-hooks.sh
Install Git hooks for pre-commit checks

```bash
./scripts/install-hooks.sh
```

## Git Hooks

**Location**: `scripts/hooks/`

Pre-commit hooks for:
- Code formatting (gofmt)
- Linting (golangci-lint)
- Unit tests
- Documentation checks

See [hooks/README.md](./hooks/README.md)

## See Also

- [../Makefile](../Makefile) - Make targets
- [../.github/workflows/](../.github/workflows/) - CI/CD workflows
