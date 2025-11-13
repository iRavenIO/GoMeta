# internal - Internal Packages

## Overview

The `internal` directory contains packages that are internal to GoMeta and not part of the public API. These packages cannot be imported by external projects.

## Package Structure

```
internal/
├── runtime/         # Module orchestration and execution
├── context/         # Shared context for modules
├── config/          # Configuration loading
├── events/          # Event bus for pub/sub
├── pipeline/        # Pipeline stages
├── dag/             # DAG dependency resolution
├── logger/          # Internal logging
├── output/          # Terminal output formatting
├── observability/   # Metrics and monitoring
├── ui/              # Terminal UI components
└── version/         # Version management
```

## Key Packages

### runtime
Module orchestration, execution order, lifecycle management

### context
Thread-safe shared state with transaction support

### config
YAML/JSON/TOML configuration loading with validation

### events
Pub/sub event bus for inter-module communication

### dag
Directed Acyclic Graph for dependency resolution

### observability
Prometheus metrics, tracing, health checks

## See Individual Package READMEs

- [runtime/](./runtime/) - Runtime orchestration
- [config/](./config/) - Configuration
- [events/](./events/) - Event bus
- [dag/](./dag/) - DAG implementation
- [logger/](./logger/) - Logging
- [output/](./output/) - Terminal output

## See Also

- [../CLAUDE.md](../CLAUDE.md) - Internal architecture
- [../PROJECT_STRUCTURE.md](../PROJECT_STRUCTURE.md) - Project organization
- [../pkg/](../pkg/) - Public packages
