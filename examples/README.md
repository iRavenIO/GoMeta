# examples - Example Projects and Plugins

## Overview

The `examples` directory contains example projects, plugins, and usage demonstrations for GoMeta.

## Contents

```
examples/
├── plugins/         # Example plugin implementations
│   ├── generator/  # Custom generator plugin
│   ├── logger/     # Logging plugin
│   └── validator/  # Validation plugin
└── prometheus/      # Prometheus monitoring example
```

## Plugin Examples

Each plugin example demonstrates different plugin capabilities:

### generator
Custom code generator plugin that extends GoMeta's generation

### logger
Logging plugin that intercepts and formats log output

### validator
Validation plugin that adds custom validation rules

## Using Examples

### Run Plugin Example

```bash
cd examples/plugins/generator
go build -o generator-plugin .

# Use with GoMeta
gometa plugin install ./generator-plugin
```

### Prometheus Example

```bash
cd examples/prometheus
docker-compose up
# Access Grafana: http://localhost:3000
```

## See Also

- [../plugins/](../plugins/) - Plugin system documentation
- [../PLUGIN_DEVELOPMENT_GUIDE.md](../PLUGIN_DEVELOPMENT_GUIDE.md) - Plugin development
