# plugins/examples - Example Plugins

## Overview

This directory contains example plugin implementations demonstrating various plugin patterns and capabilities.

## Examples

Each subdirectory contains a complete, working plugin example:

- **Basic Plugin**: Minimal plugin implementation
- **Generator Plugin**: Custom code generation
- **Validator Plugin**: Custom validation rules
- **Middleware Plugin**: HTTP middleware injection
- **Hook Plugin**: Lifecycle hook implementation

## Using Examples

```bash
cd plugins/examples/basic
go build -o basic-plugin .
gometa plugin install ./basic-plugin
```

## See Also

- [../README.md](../README.md) - Plugin system
- [../../PLUGIN_DEVELOPMENT_GUIDE.md](../../PLUGIN_DEVELOPMENT_GUIDE.md) - Development guide
- [../../examples/plugins/](../../examples/plugins/) - More examples
