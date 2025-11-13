# tests - Test Suite

## Overview

The `tests` directory contains integration tests and end-to-end tests that verify GoMeta functionality across multiple modules and components.

## Test Structure

```
tests/
├── integration/     # Integration tests (multi-module)
└── e2e/             # End-to-end tests (full pipeline)
```

## Integration Tests

**Location**: `tests/integration/`

Test inter-module communication and data flow:
- Parser → Generator integration
- Generator → Scaffold integration
- Complete pipeline integration
- Plugin system integration

**Run**:
```bash
go test ./tests/integration/...
```

## E2E Tests

**Location**: `tests/e2e/`

Test complete workflows from CLI commands to generated output:
- `gometa init` creates project
- `gometa make model` creates models
- `gometa compile` generates code
- Generated code compiles and runs

**Run**:
```bash
go test ./tests/e2e/...
```

## Test Coverage

Current coverage: **91.4%** across all packages

Run coverage report:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## See Also

- [integration/](./integration/) - Integration test documentation
- [e2e/](./e2e/) - E2E test documentation
- [../FINAL_VERIFICATION_CHECKLIST.md](../FINAL_VERIFICATION_CHECKLIST.md) - Testing checklist and verification
- [../CLAUDE.md](../CLAUDE.md) - Testing strategy
